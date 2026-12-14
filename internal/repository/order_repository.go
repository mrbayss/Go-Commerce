package repository

import (
	"context"
	"errors"
	"sort"

	"github.com/google/uuid"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrOrderNotFound signals the order does not exist or is not visible
	// to the caller (foreign buyer/store orders stay private).
	ErrOrderNotFound = errors.New("order not found")
	// ErrCartEmpty signals a checkout attempt with no items in the cart.
	ErrCartEmpty = errors.New("cart is empty")
)

type OrderRepository interface {
	Repository[entity.Order]
	Checkout(ctx context.Context, buyerID, addressID uuid.UUID) ([]*entity.Order, error)
	ListByBuyer(ctx context.Context, buyerID uuid.UUID, page, limit int) ([]entity.Order, int64, error)
	GetByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*entity.Order, error)
	ListByStore(ctx context.Context, storeID uuid.UUID, page, limit int) ([]entity.Order, int64, error)
	GetByStore(ctx context.Context, storeID, orderID uuid.UUID) (*entity.Order, error)
}

type orderRepository struct {
	RepositoryImpl[entity.Order]
	db *gorm.DB
}

// NewOrderRepository creates a new order repository.
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{
		RepositoryImpl: RepositoryImpl[entity.Order]{db: db},
		db:             db,
	}
}

// Checkout converts the buyer's whole cart into one order per store in a
// single transaction: the buyer row is locked (serializing concurrent
// checkouts of the same user), every variant is re-locked and re-validated
// as purchasable in a deterministic order, stock is decremented, orders
// and items are created with price/address snapshots, and the cart is
// cleared. Any failure rolls back everything — no partial orders, no
// partially deducted stock, cart untouched.
func (r *orderRepository) Checkout(ctx context.Context, buyerID, addressID uuid.UUID) ([]*entity.Order, error) {
	var created []*entity.Order
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&entity.User{}, "id = ?", buyerID).Error; err != nil {
			return err
		}

		var addr entity.Address
		if err := tx.First(&addr, "id = ? AND user_id = ?", addressID, buyerID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAddressNotFound
			}
			return err
		}

		items := make([]entity.CartItem, 0)
		if err := tx.Where("user_id = ?", buyerID).
			Order("store_id ASC, created_at ASC").Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return ErrCartEmpty
		}

		// Lock and validate every variant in a globally stable order so
		// concurrent checkouts cannot deadlock on opposite lock orders.
		lockOrder := make([]entity.CartItem, len(items))
		copy(lockOrder, items)
		sort.Slice(lockOrder, func(i, j int) bool {
			return lockOrder[i].VariantID.String() < lockOrder[j].VariantID.String()
		})

		locked := make(map[uuid.UUID]*entity.ProductVariant, len(items))
		productNames := make(map[uuid.UUID]string, len(items))
		for i := range lockOrder {
			item := &lockOrder[i]
			variant, err := lockPurchasableVariant(ctx, tx, item.VariantID)
			if err != nil {
				return err
			}
			if item.Quantity > variant.Stock {
				return ErrInsufficientStock
			}
			res := tx.Model(&entity.ProductVariant{}).
				Where("id = ? AND stock >= ?", variant.ID, item.Quantity).
				Update("stock", gorm.Expr("stock - ?", item.Quantity))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return ErrInsufficientStock
			}

			// Fresh product read for the name snapshot (the purchasable
			// helper validates the product but does not return it).
			var product entity.Product
			if err := tx.First(&product, "id = ?", variant.ProductID).Error; err != nil {
				return err
			}
			locked[variant.ID] = variant
			productNames[variant.ID] = product.Name
		}

		// Group by store, preserving first-appearance order (items are
		// already sorted by store_id, created_at).
		storeOrder := make([]uuid.UUID, 0)
		grouped := make(map[uuid.UUID][]entity.CartItem)
		for i := range items {
			storeID := items[i].StoreID
			if _, ok := grouped[storeID]; !ok {
				storeOrder = append(storeOrder, storeID)
			}
			grouped[storeID] = append(grouped[storeID], items[i])
		}

		created = make([]*entity.Order, 0, len(storeOrder))
		for _, storeID := range storeOrder {
			lines := grouped[storeID]
			var total int64
			for i := range lines {
				total += locked[lines[i].VariantID].Price * int64(lines[i].Quantity)
			}

			order := &entity.Order{
				BuyerID:       buyerID,
				StoreID:       storeID,
				AddressID:     addr.ID,
				RecipientName: addr.RecipientName,
				Phone:         addr.Phone,
				Street:        addr.Street,
				Province:      addr.Province,
				City:          addr.City,
				District:      addr.District,
				PostalCode:    addr.PostalCode,
				Country:       addr.Country,
				Status:        entity.OrderStatusPendingPayment,
				TotalAmount:   total,
			}
			if err := tx.Create(order).Error; err != nil {
				return err
			}

			orderItems := make([]entity.OrderItem, 0, len(lines))
			for i := range lines {
				variant := locked[lines[i].VariantID]
				orderItems = append(orderItems, entity.OrderItem{
					OrderID:     order.ID,
					ProductID:   variant.ProductID,
					VariantID:   variant.ID,
					ProductName: productNames[variant.ID],
					VariantName: variant.Name,
					SKU:         variant.SKU,
					Price:       variant.Price,
					Quantity:    lines[i].Quantity,
					Subtotal:    variant.Price * int64(lines[i].Quantity),
				})
			}
			if err := tx.Create(&orderItems).Error; err != nil {
				return err
			}
			order.Items = orderItems
			created = append(created, order)
		}

		return tx.Where("user_id = ?", buyerID).Delete(&entity.CartItem{}).Error
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (r *orderRepository) ListByBuyer(ctx context.Context, buyerID uuid.UUID, page, limit int) ([]entity.Order, int64, error) {
	return r.list(ctx, "buyer_id = ?", buyerID, page, limit)
}

func (r *orderRepository) ListByStore(ctx context.Context, storeID uuid.UUID, page, limit int) ([]entity.Order, int64, error) {
	return r.list(ctx, "store_id = ?", storeID, page, limit)
}

// list returns orders newest first without preloading items; detail
// endpoints load them.
func (r *orderRepository) list(ctx context.Context, where string, arg any, page, limit int) ([]entity.Order, int64, error) {
	tx := r.db.WithContext(ctx).Model(&entity.Order{}).Where(where, arg)

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	orders := make([]entity.Order, 0)
	if err := tx.Order("created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (r *orderRepository) GetByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*entity.Order, error) {
	return r.getScoped(ctx, "buyer_id = ?", buyerID, orderID)
}

func (r *orderRepository) GetByStore(ctx context.Context, storeID, orderID uuid.UUID) (*entity.Order, error) {
	return r.getScoped(ctx, "store_id = ?", storeID, orderID)
}

// getScoped loads one order with its items, scoped to the buyer or store
// so foreign orders answer ErrOrderNotFound.
func (r *orderRepository) getScoped(ctx context.Context, where string, ownerID, orderID uuid.UUID) (*entity.Order, error) {
	var order entity.Order
	err := r.db.WithContext(ctx).
		Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("created_at ASC") }).
		First(&order, "id = ? AND "+where, orderID, ownerID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	return &order, nil
}
