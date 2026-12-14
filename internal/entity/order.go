package entity

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusPendingPayment OrderStatus = "pending_payment"
	OrderStatusPaid           OrderStatus = "paid"
	OrderStatusShipped        OrderStatus = "shipped"
	OrderStatusCompleted      OrderStatus = "completed"
	OrderStatusCancelled      OrderStatus = "cancelled"
)

// Order is one buyer's checkout split per store. Shipping address fields
// are a snapshot copied from the buyer's Address at checkout, so later
// address edits never rewrite order history. TotalAmount is the
// server-computed sum of item subtotals (no shipping/tax/discount in MVP).
type Order struct {
	BaseModel
	BuyerID       uuid.UUID   `gorm:"type:uuid;not null;index"`
	StoreID       uuid.UUID   `gorm:"type:uuid;not null;index"`
	AddressID     uuid.UUID   `gorm:"type:uuid;not null;index"`
	RecipientName string      `gorm:"type:varchar(100);not null"`
	Phone         string      `gorm:"type:varchar(20);not null"`
	Street        string      `gorm:"type:varchar(255);not null"`
	Province      string      `gorm:"type:varchar(100);not null"`
	City          string      `gorm:"type:varchar(100);not null"`
	District      string      `gorm:"type:varchar(100);not null"`
	PostalCode    string      `gorm:"type:varchar(10);not null"`
	Country       string      `gorm:"type:varchar(100);not null;default:'Indonesia'"`
	Status        OrderStatus `gorm:"type:varchar(20);not null;default:'pending_payment';index"`
	TotalAmount   int64       `gorm:"not null;default:0"`
	PaidAt        *time.Time  `gorm:"index"`

	Buyer   User        `gorm:"foreignKey:BuyerID"`
	Store   Store       `gorm:"foreignKey:StoreID"`
	Address Address     `gorm:"foreignKey:AddressID"`
	Items   []OrderItem `gorm:"foreignKey:OrderID"`
}

// OrderItem is one variant line of an order. Product/variant names, SKU
// and Price are snapshots taken at checkout, so later catalog edits or
// deletions never change what the buyer actually ordered.
type OrderItem struct {
	BaseModel
	OrderID     uuid.UUID `gorm:"type:uuid;not null;index"`
	ProductID   uuid.UUID `gorm:"type:uuid;not null;index"`
	VariantID   uuid.UUID `gorm:"type:uuid;not null;index"`
	ProductName string    `gorm:"type:varchar(255);not null"`
	VariantName string    `gorm:"type:varchar(255);not null"`
	SKU         string    `gorm:"type:varchar(100);not null"`
	Price       int64     `gorm:"not null"`
	Quantity    int       `gorm:"not null"`
	Subtotal    int64     `gorm:"not null;default:0"`

	Order   Order          `gorm:"foreignKey:OrderID"`
	Product Product        `gorm:"foreignKey:ProductID"`
	Variant ProductVariant `gorm:"foreignKey:VariantID"`
}
