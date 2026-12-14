package model

import (
	"time"

	"github.com/google/uuid"
)

// CheckoutReq turns the caller's whole cart into orders (one per store).
// Items and totals are never taken from the client: cart lines and
// current variant prices on the server are the only source.
type CheckoutReq struct {
	AddressID uuid.UUID `json:"address_id" validate:"required,uuid"`
}

type OrderItemRes struct {
	ID          uuid.UUID `json:"id"`
	OrderID     uuid.UUID `json:"order_id"`
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	VariantID   uuid.UUID `json:"variant_id"`
	VariantName string    `json:"variant_name"`
	SKU         string    `json:"sku"`
	Price       int64     `json:"price"`
	Quantity    int       `json:"quantity"`
	Subtotal    int64     `json:"subtotal"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type OrderRes struct {
	ID            uuid.UUID      `json:"id"`
	BuyerID       uuid.UUID      `json:"buyer_id"`
	StoreID       uuid.UUID      `json:"store_id"`
	AddressID     uuid.UUID      `json:"address_id"`
	RecipientName string         `json:"recipient_name"`
	Phone         string         `json:"phone"`
	Street        string         `json:"street"`
	Province      string         `json:"province"`
	City          string         `json:"city"`
	District      string         `json:"district"`
	PostalCode    string         `json:"postal_code"`
	Country       string         `json:"country"`
	Status        string         `json:"status"`
	TotalAmount   int64          `json:"total_amount"`
	PaidAt        *time.Time     `json:"paid_at"`
	Items         []OrderItemRes `json:"items"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// CheckoutRes is the result of one checkout: one order per store in the
// cart, plus the grand total across all of them.
type CheckoutRes struct {
	Orders      []OrderRes `json:"orders"`
	TotalAmount int64      `json:"total_amount"`
}
