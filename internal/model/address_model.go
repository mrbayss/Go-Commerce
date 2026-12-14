package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateAddressReq struct {
	Label         *string `json:"label" validate:"omitempty,max=100"`
	RecipientName string  `json:"recipient_name" validate:"required,notblank,min=1,max=100"`
	Phone         string  `json:"phone" validate:"required,id_phone"`
	Street        string  `json:"street" validate:"required,notblank,min=1,max=255"`
	Province      string  `json:"province" validate:"required,notblank,min=1,max=100"`
	City          string  `json:"city" validate:"required,notblank,min=1,max=100"`
	District      string  `json:"district" validate:"required,notblank,min=1,max=100"`
	PostalCode    string  `json:"postal_code" validate:"required,numeric,min=5,max=5"`
	Country       *string `json:"country" validate:"omitempty,max=100"`
	IsDefault     bool    `json:"is_default"`
}

type UpdateAddressReq struct {
	Label         *string `json:"label" validate:"omitempty,max=100"`
	RecipientName *string `json:"recipient_name" validate:"omitempty,notblank,min=1,max=100"`
	Phone         *string `json:"phone" validate:"omitempty,id_phone"`
	Street        *string `json:"street" validate:"omitempty,notblank,min=1,max=255"`
	Province      *string `json:"province" validate:"omitempty,notblank,min=1,max=100"`
	City          *string `json:"city" validate:"omitempty,notblank,min=1,max=100"`
	District      *string `json:"district" validate:"omitempty,notblank,min=1,max=100"`
	PostalCode    *string `json:"postal_code" validate:"omitempty,numeric,min=5,max=5"`
	Country       *string `json:"country" validate:"omitempty,notblank,max=100"`
	IsDefault     *bool   `json:"is_default"`
}

type AddressRes struct {
	ID            uuid.UUID `json:"id"`
	UserID        uuid.UUID `json:"user_id"`
	Label         *string   `json:"label"`
	RecipientName string    `json:"recipient_name"`
	Phone         string    `json:"phone"`
	Street        string    `json:"street"`
	Province      string    `json:"province"`
	City          string    `json:"city"`
	District      string    `json:"district"`
	PostalCode    string    `json:"postal_code"`
	Country       string    `json:"country"`
	IsDefault     bool      `json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
