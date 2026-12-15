package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"gorm.io/gorm"
)

// AuthRepository defines auth-specific data access operations.
type AuthRepository interface {
	Repository[entity.User]
	// UpdatePasswordIfHashMatches replaces the password hash only when it still
	// equals oldHash, so two concurrent changes cannot both succeed.
	UpdatePasswordIfHashMatches(ctx context.Context, userID uuid.UUID, oldHash, newHash string) (bool, error)
}

// GormAuthRepository implements AuthRepository using GORM.
type authRepository struct {
	RepositoryImpl[entity.User]
	db *gorm.DB
}

// NewAuthRepository creates a new auth repository.
func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{
		RepositoryImpl: RepositoryImpl[entity.User]{db: db},
		db:             db,
	}
}

func (r *authRepository) UpdatePasswordIfHashMatches(ctx context.Context, userID uuid.UUID, oldHash, newHash string) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&entity.User{}).
		Where("id = ? AND password_hash = ?", userID, oldHash).
		Update("password_hash", newHash)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}
