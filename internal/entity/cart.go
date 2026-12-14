package entity

import "github.com/google/uuid"

// CartItem is one variant line in a user's cart. ProductID and StoreID are
// denormalized from the variant when the item is added so cart reads and
// the later per-store checkout split need no extra joins. Price is never
// stored here: cart totals always use the variant's current server price.
type CartItem struct {
	BaseModel
	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_cart_items_user_variant,priority:1,where:deleted_at IS NULL"`
	ProductID uuid.UUID `gorm:"type:uuid;not null;index"`
	VariantID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_cart_items_user_variant,priority:2,where:deleted_at IS NULL"`
	StoreID   uuid.UUID `gorm:"type:uuid;not null;index"`
	Quantity  int       `gorm:"not null;default:1"`

	User    User           `gorm:"foreignKey:UserID"`
	Product Product        `gorm:"foreignKey:ProductID"`
	Variant ProductVariant `gorm:"foreignKey:VariantID"`
}
