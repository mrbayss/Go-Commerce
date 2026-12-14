package model

import (
	"time"

	"github.com/google/uuid"
)

// AddCartItemReq adds one variant to the caller's cart. Price, product and
// store are derived from the variant row on the server, never from the client.
type AddCartItemReq struct {
	VariantID uuid.UUID `json:"variant_id" validate:"required,uuid"`
	Quantity  int       `json:"quantity" validate:"required,min=1"`
}

// UpdateCartItemReq sets the absolute quantity of one cart item.
type UpdateCartItemReq struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

type CartItemRes struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	ProductID   uuid.UUID `json:"product_id"`
	ProductName string    `json:"product_name"`
	VariantID   uuid.UUID `json:"variant_id"`
	VariantName string    `json:"variant_name"`
	SKU         string    `json:"sku"`
	StoreID     uuid.UUID `json:"store_id"`
	Price       int64     `json:"price"`
	Quantity    int       `json:"quantity"`
	Subtotal    int64     `json:"subtotal"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CartRes is the caller's whole cart with server-computed totals.
type CartRes struct {
	UserID        uuid.UUID     `json:"user_id"`
	Items         []CartItemRes `json:"items"`
	Subtotal      int64         `json:"subtotal"`
	TotalQuantity int           `json:"total_quantity"`
}
