package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrCartItemNotFound signals the item does not exist or belongs to another user.
	ErrCartItemNotFound = errors.New("cart item not found")
	// ErrVariantUnavailable signals the variant is missing or not purchasable
	// (inactive variant, or its product/store/category is not active).
	ErrVariantUnavailable = errors.New("variant not found or not available")
	// ErrInsufficientStock signals the requested quantity exceeds current stock.
	ErrInsufficientStock = errors.New("quantity exceeds available stock")
)

type CartRepository interface {
	Repository[entity.CartItem]
	ListByUser(ctx context.Context, userID uuid.UUID) ([]entity.CartItem, error)
	GetOwnedByID(ctx context.Context, userID, id uuid.UUID) (*entity.CartItem, error)
	AddItemChecked(ctx context.Context, item *entity.CartItem) (*entity.CartItem, error)
	UpdateQuantityChecked(ctx context.Context, userID, id uuid.UUID, quantity int) error
	DeleteOwned(ctx context.Context, userID, id uuid.UUID) error
	ClearByUser(ctx context.Context, userID uuid.UUID) error
}

type cartRepository struct {
	RepositoryImpl[entity.CartItem]
	db *gorm.DB
}

// NewCartRepository creates a new cart repository.
func NewCartRepository(db *gorm.DB) CartRepository {
	return &cartRepository{
		RepositoryImpl: RepositoryImpl[entity.CartItem]{db: db},
		db:             db,
	}
}

// ListByUser returns every cart item of the user with its product and
// variant preloaded, ordered so items of one store stay together (checkout
// later splits the cart per store).
func (r *cartRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]entity.CartItem, error) {
	items := make([]entity.CartItem, 0)
	err := r.db.WithContext(ctx).
		Preload("Product").
		Preload("Variant").
		Where("user_id = ?", userID).
		Order("store_id ASC, created_at ASC").
		Find(&items).Error
	return items, err
}

// GetOwnedByID scopes the lookup to the owner so foreign items stay 404.
func (r *cartRepository) GetOwnedByID(ctx context.Context, userID, id uuid.UUID) (*entity.CartItem, error) {
	var item entity.CartItem
	err := r.db.WithContext(ctx).
		Preload("Product").
		Preload("Variant").
		First(&item, "id = ? AND user_id = ?", id, userID).Error
	return &item, err
}

// AddItemChecked inserts the item, or merges its quantity into the existing
// row for the same (user, variant), in one transaction. The variant row is
// locked first, so concurrent adds of the same variant serialize and the
// merged quantity is always checked against committed stock. ProductID and
// StoreID are copied from the variant, never taken from the caller.
func (r *cartRepository) AddItemChecked(ctx context.Context, item *entity.CartItem) (*entity.CartItem, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		variant, err := lockPurchasableVariant(ctx, tx, item.VariantID)
		if err != nil {
			return err
		}

		var existing entity.CartItem
		err = tx.First(&existing, "user_id = ? AND variant_id = ?", item.UserID, item.VariantID).Error
		if err == nil {
			merged := existing.Quantity + item.Quantity
			if merged > variant.Stock {
				return ErrInsufficientStock
			}
			if err := tx.Model(&entity.CartItem{}).Where("id = ?", existing.ID).
				Update("quantity", merged).Error; err != nil {
				return err
			}
			existing.Quantity = merged
			*item = existing
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if item.Quantity > variant.Stock {
			return ErrInsufficientStock
		}
		item.ProductID = variant.ProductID
		item.StoreID = variant.StoreID
		return tx.Create(item).Error
	})
	return item, err
}

// UpdateQuantityChecked sets the quantity of an owned item in one
// transaction. The variant is re-locked and re-validated (purchasable and
// stock) so a quantity can never be set above current stock.
func (r *cartRepository) UpdateQuantityChecked(ctx context.Context, userID, id uuid.UUID, quantity int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item entity.CartItem
		if err := tx.First(&item, "id = ? AND user_id = ?", id, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCartItemNotFound
			}
			return err
		}

		variant, err := lockPurchasableVariant(ctx, tx, item.VariantID)
		if err != nil {
			return err
		}
		if quantity > variant.Stock {
			return ErrInsufficientStock
		}

		res := tx.Model(&entity.CartItem{}).Where("id = ? AND user_id = ?", id, userID).
			Update("quantity", quantity)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrCartItemNotFound
		}
		return nil
	})
}

// DeleteOwned soft-deletes one owned item. A missing or foreign item
// affects zero rows and answers ErrCartItemNotFound.
func (r *cartRepository) DeleteOwned(ctx context.Context, userID, id uuid.UUID) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&entity.CartItem{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrCartItemNotFound
	}
	return nil
}

// ClearByUser soft-deletes every item of the user. An already empty cart
// is a no-op, not an error.
func (r *cartRepository) ClearByUser(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&entity.CartItem{}).Error
}

// lockPurchasableVariant locks the variant row (UPDATE) and verifies the
// full catalog rule set: active variant, active product, active store and
// active category. Anything missing or inactive is ErrVariantUnavailable.
func lockPurchasableVariant(ctx context.Context, tx *gorm.DB, variantID uuid.UUID) (*entity.ProductVariant, error) {
	var variant entity.ProductVariant
	if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&variant, "id = ?", variantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantUnavailable
		}
		return nil, err
	}
	if !variant.IsActive {
		return nil, ErrVariantUnavailable
	}

	var product entity.Product
	if err := tx.WithContext(ctx).First(&product, "id = ?", variant.ProductID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantUnavailable
		}
		return nil, err
	}
	if product.Status != entity.ProductStatusActive || !product.IsActive {
		return nil, ErrVariantUnavailable
	}

	var store entity.Store
	if err := tx.WithContext(ctx).First(&store, "id = ?", variant.StoreID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantUnavailable
		}
		return nil, err
	}
	if store.Status != entity.StoreStatusActive {
		return nil, ErrVariantUnavailable
	}

	var category entity.Category
	if err := tx.WithContext(ctx).First(&category, "id = ?", product.CategoryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrVariantUnavailable
		}
		return nil, err
	}
	if !category.IsActive {
		return nil, ErrVariantUnavailable
	}

	return &variant, nil
}
