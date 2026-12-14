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
	// ErrAddressNotFound signals the address does not exist or belongs to another user.
	ErrAddressNotFound = errors.New("address not found")
	// ErrDefaultAddress signals the default address cannot be deleted while
	// the user still has other addresses.
	ErrDefaultAddress = errors.New("cannot delete default address while other addresses exist")
)

type AddressRepository interface {
	Repository[entity.Address]
	ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]entity.Address, int64, error)
	GetOwnedByID(ctx context.Context, userID, id uuid.UUID) (*entity.Address, error)
	CreateWithDefault(ctx context.Context, addr *entity.Address) (*entity.Address, error)
	UpdateOwned(ctx context.Context, userID, id uuid.UUID, fields map[string]any, makeDefault bool) error
	DeleteOwnedChecked(ctx context.Context, userID, id uuid.UUID) error
}

type addressRepository struct {
	RepositoryImpl[entity.Address]
	db *gorm.DB
}

// NewAddressRepository creates a new address repository.
func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &addressRepository{
		RepositoryImpl: RepositoryImpl[entity.Address]{db: db},
		db:             db,
	}
}

func (r *addressRepository) ListByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]entity.Address, int64, error) {
	tx := r.db.WithContext(ctx).Model(&entity.Address{}).Where("user_id = ?", userID)

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	addresses := make([]entity.Address, 0)
	if err := tx.Order("is_default DESC, created_at DESC").Offset((page - 1) * limit).Limit(limit).Find(&addresses).Error; err != nil {
		return nil, 0, err
	}
	return addresses, total, nil
}

// GetOwnedByID scopes the lookup to the owner so foreign addresses stay 404.
func (r *addressRepository) GetOwnedByID(ctx context.Context, userID, id uuid.UUID) (*entity.Address, error) {
	var addr entity.Address
	err := r.db.WithContext(ctx).First(&addr, "id = ? AND user_id = ?", id, userID).Error
	return &addr, err
}

// CreateWithDefault inserts the address atomically: the first address is
// forced default, and a new default releases the previous one. The user row
// is locked so concurrent creates for the same user serialize.
func (r *addressRepository) CreateWithDefault(ctx context.Context, addr *entity.Address) (*entity.Address, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity.User{}, "id = ?", addr.UserID).Error; err != nil {
			return err
		}

		var count int64
		if err := tx.Model(&entity.Address{}).Where("user_id = ?", addr.UserID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			addr.IsDefault = true
		}
		if addr.IsDefault {
			if err := tx.Model(&entity.Address{}).
				Where("user_id = ? AND is_default = ?", addr.UserID, true).
				Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(addr).Error
	})
	return addr, err
}

// UpdateOwned applies fields to an owned address in one transaction. When
// makeDefault is set, every other default is released and this address
// becomes the sole default.
func (r *addressRepository) UpdateOwned(ctx context.Context, userID, id uuid.UUID, fields map[string]any, makeDefault bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity.User{}, "id = ?", userID).Error; err != nil {
			return err
		}

		var addr entity.Address
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&addr, "id = ? AND user_id = ?", id, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAddressNotFound
			}
			return err
		}

		if makeDefault {
			if err := tx.Model(&entity.Address{}).
				Where("user_id = ? AND is_default = ?", userID, true).
				Update("is_default", false).Error; err != nil {
				return err
			}
			fields = copyFields(fields)
			fields["is_default"] = true
		}
		if len(fields) > 0 {
			return tx.Model(&entity.Address{}).Where("id = ?", id).Updates(fields).Error
		}
		return nil
	})
}

// DeleteOwnedChecked soft-deletes an owned address in one transaction. The
// default address cannot be deleted while the user has other addresses
// (ErrDefaultAddress); deleting the sole address is allowed.
func (r *addressRepository) DeleteOwnedChecked(ctx context.Context, userID, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&entity.User{}, "id = ?", userID).Error; err != nil {
			return err
		}

		var addr entity.Address
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&addr, "id = ? AND user_id = ?", id, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAddressNotFound
			}
			return err
		}

		if addr.IsDefault {
			var count int64
			if err := tx.Model(&entity.Address{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
				return err
			}
			if count > 1 {
				return ErrDefaultAddress
			}
		}
		return tx.Delete(&entity.Address{}, "id = ?", id).Error
	})
}

func copyFields(fields map[string]any) map[string]any {
	copied := make(map[string]any, len(fields)+1)
	for k, v := range fields {
		copied[k] = v
	}
	return copied
}
