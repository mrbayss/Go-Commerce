package service

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	apperrors "github.com/mrbayss/Go-Commerce/internal/domain"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"github.com/mrbayss/Go-Commerce/internal/model"
	"github.com/mrbayss/Go-Commerce/internal/repository"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type CartService interface {
	Get(ctx context.Context, userID uuid.UUID) (*model.CartRes, error)
	AddItem(ctx context.Context, userID uuid.UUID, request model.AddCartItemReq) (*model.CartItemRes, error)
	UpdateItem(ctx context.Context, userID, itemID uuid.UUID, request model.UpdateCartItemReq) (*model.CartItemRes, error)
	RemoveItem(ctx context.Context, userID, itemID uuid.UUID) error
	Clear(ctx context.Context, userID uuid.UUID) error
}

type cartService struct {
	CartRepo   repository.CartRepository
	Log        *logrus.Logger
	Validation *validator.Validate
}

func NewCartService(
	cartRepo repository.CartRepository,
	log *logrus.Logger,
	validation *validator.Validate,
) CartService {
	return &cartService{
		CartRepo:   cartRepo,
		Log:        log,
		Validation: validation,
	}
}

func (cs *cartService) Get(ctx context.Context, userID uuid.UUID) (*model.CartRes, error) {
	log := serviceLogger(ctx, cs.Log, "Get").WithField("user_id", userID.String())

	items, err := cs.CartRepo.ListByUser(ctx, userID)
	if err != nil {
		log.WithError(err).Error("failed to list cart items")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to list cart items")
	}

	res := &model.CartRes{
		UserID:        userID,
		Items:         make([]model.CartItemRes, 0, len(items)),
		Subtotal:      0,
		TotalQuantity: 0,
	}
	for i := range items {
		item := cartItemResponse(&items[i])
		res.Items = append(res.Items, *item)
		res.Subtotal += item.Subtotal
		res.TotalQuantity += item.Quantity
	}

	return res, nil
}

func (cs *cartService) AddItem(ctx context.Context, userID uuid.UUID, request model.AddCartItemReq) (*model.CartItemRes, error) {
	log := serviceLogger(ctx, cs.Log, "AddItem").WithField("user_id", userID.String())

	if err := validateStruct(log, cs.Validation, request); err != nil {
		return nil, err
	}

	item := &entity.CartItem{
		UserID:    userID,
		VariantID: request.VariantID,
		Quantity:  request.Quantity,
	}

	created, err := cs.CartRepo.AddItemChecked(ctx, item)
	if err != nil {
		if errors.Is(err, repository.ErrVariantUnavailable) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "variant not found or not available")
		}
		if errors.Is(err, repository.ErrInsufficientStock) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "quantity exceeds available stock")
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperrors.Wrap(nil, http.StatusConflict, "cart item already exists")
		}
		log.WithError(err).Error("failed to add cart item")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to add cart item")
	}

	// Reload with product/variant preloaded for the response.
	loaded, err := cs.CartRepo.GetOwnedByID(ctx, userID, created.ID)
	if err != nil {
		log.WithError(err).Error("failed to retrieve cart item")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to add cart item")
	}

	log.Info("cart item added")
	return cartItemResponse(loaded), nil
}

func (cs *cartService) UpdateItem(ctx context.Context, userID, itemID uuid.UUID, request model.UpdateCartItemReq) (*model.CartItemRes, error) {
	log := serviceLogger(ctx, cs.Log, "UpdateItem").WithField("cart_item_id", itemID.String())

	if err := validateStruct(log, cs.Validation, request); err != nil {
		return nil, err
	}

	if err := cs.CartRepo.UpdateQuantityChecked(ctx, userID, itemID, request.Quantity); err != nil {
		if errors.Is(err, repository.ErrCartItemNotFound) {
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "cart item not found")
		}
		if errors.Is(err, repository.ErrVariantUnavailable) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "variant not found or not available")
		}
		if errors.Is(err, repository.ErrInsufficientStock) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "quantity exceeds available stock")
		}
		log.WithError(err).Error("failed to update cart item")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to update cart item")
	}

	updated, err := cs.CartRepo.GetOwnedByID(ctx, userID, itemID)
	if err != nil {
		log.WithError(err).Error("failed to retrieve cart item")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to update cart item")
	}

	log.Info("cart item updated")
	return cartItemResponse(updated), nil
}

func (cs *cartService) RemoveItem(ctx context.Context, userID, itemID uuid.UUID) error {
	log := serviceLogger(ctx, cs.Log, "RemoveItem").WithField("cart_item_id", itemID.String())

	if err := cs.CartRepo.DeleteOwned(ctx, userID, itemID); err != nil {
		if errors.Is(err, repository.ErrCartItemNotFound) {
			return apperrors.Wrap(nil, http.StatusNotFound, "cart item not found")
		}
		log.WithError(err).Error("failed to delete cart item")
		return apperrors.Wrap(err, http.StatusInternalServerError, "failed to delete cart item")
	}

	log.Info("cart item deleted")
	return nil
}

func (cs *cartService) Clear(ctx context.Context, userID uuid.UUID) error {
	log := serviceLogger(ctx, cs.Log, "Clear").WithField("user_id", userID.String())

	if err := cs.CartRepo.ClearByUser(ctx, userID); err != nil {
		log.WithError(err).Error("failed to clear cart")
		return apperrors.Wrap(err, http.StatusInternalServerError, "failed to clear cart")
	}

	log.Info("cart cleared")
	return nil
}

func cartItemResponse(item *entity.CartItem) *model.CartItemRes {
	return &model.CartItemRes{
		ID:          item.ID,
		UserID:      item.UserID,
		ProductID:   item.ProductID,
		ProductName: item.Product.Name,
		VariantID:   item.VariantID,
		VariantName: item.Variant.Name,
		SKU:         item.Variant.SKU,
		StoreID:     item.StoreID,
		Price:       item.Variant.Price,
		Quantity:    item.Quantity,
		Subtotal:    item.Variant.Price * int64(item.Quantity),
		Stock:       item.Variant.Stock,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
