package entity

import "github.com/google/uuid"

// Address is a shipping address owned by a user. Exactly one address per
// user is marked IsDefault while the user has at least one address.
type Address struct {
	BaseModel
	UserID        uuid.UUID `gorm:"type:uuid;not null;index"`
	Label         *string   `gorm:"type:varchar(100)"`
	RecipientName string    `gorm:"type:varchar(100);not null"`
	Phone         string    `gorm:"type:varchar(20);not null"`
	Street        string    `gorm:"type:varchar(255);not null"`
	Province      string    `gorm:"type:varchar(100);not null"`
	City          string    `gorm:"type:varchar(100);not null"`
	District      string    `gorm:"type:varchar(100);not null"`
	PostalCode    string    `gorm:"type:varchar(10);not null"`
	Country       string    `gorm:"type:varchar(100);not null;default:'Indonesia'"`
	IsDefault     bool      `gorm:"not null;default:false;index"`

	User User `gorm:"foreignKey:UserID"`
}
