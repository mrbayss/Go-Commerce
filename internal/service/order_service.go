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

type OrderService interface {
	Checkout(ctx context.Context, buyerID uuid.UUID, request model.CheckoutReq) (*model.CheckoutRes, error)
	ListByBuyer(ctx context.Context, buyerID uuid.UUID, page, limit int) ([]model.OrderRes, int64, error)
	GetByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*model.OrderRes, error)
	ListByStore(ctx context.Context, sellerUserID uuid.UUID, page, limit int) ([]model.OrderRes, int64, error)
	GetByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error)
	ConfirmPaymentByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error)
	ConfirmPaymentByAdmin(ctx context.Context, orderID uuid.UUID) (*model.OrderRes, error)
	ShipByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error)
	CompleteByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*model.OrderRes, error)
	CancelByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*model.OrderRes, error)
	CancelByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error)
}

type orderService struct {
	OrderRepo  repository.OrderRepository
	StoreRepo  repository.StoreRepository
	Log        *logrus.Logger
	Validation *validator.Validate
}

func NewOrderService(
	orderRepo repository.OrderRepository,
	storeRepo repository.StoreRepository,
	log *logrus.Logger,
	validation *validator.Validate,
) OrderService {
	return &orderService{
		OrderRepo:  orderRepo,
		StoreRepo:  storeRepo,
		Log:        log,
		Validation: validation,
	}
}

func (os *orderService) Checkout(ctx context.Context, buyerID uuid.UUID, request model.CheckoutReq) (*model.CheckoutRes, error) {
	log := serviceLogger(ctx, os.Log, "Checkout").WithField("user_id", buyerID.String())

	if err := validateStruct(log, os.Validation, request); err != nil {
		return nil, err
	}

	orders, err := os.OrderRepo.Checkout(ctx, buyerID, request.AddressID)
	if err != nil {
		if errors.Is(err, repository.ErrCartEmpty) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "cart is empty")
		}
		if errors.Is(err, repository.ErrAddressNotFound) {
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "address not found")
		}
		if errors.Is(err, repository.ErrVariantUnavailable) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "variant not found or not available")
		}
		if errors.Is(err, repository.ErrInsufficientStock) {
			return nil, apperrors.Wrap(nil, http.StatusUnprocessableEntity, "quantity exceeds available stock")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("user not found")
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "user not found")
		}
		log.WithError(err).Error("failed to checkout")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to checkout")
	}

	res := &model.CheckoutRes{
		Orders: make([]model.OrderRes, 0, len(orders)),
	}
	for _, order := range orders {
		res.Orders = append(res.Orders, *orderResponse(order))
		res.TotalAmount += order.TotalAmount
	}

	log.WithField("order_count", len(orders)).Info("checkout completed")
	return res, nil
}

func (os *orderService) ListByBuyer(ctx context.Context, buyerID uuid.UUID, page, limit int) ([]model.OrderRes, int64, error) {
	log := serviceLogger(ctx, os.Log, "ListByBuyer").WithField("user_id", buyerID.String())

	orders, total, err := os.OrderRepo.ListByBuyer(ctx, buyerID, page, limit)
	if err != nil {
		log.WithError(err).Error("failed to list orders")
		return nil, 0, apperrors.Wrap(err, http.StatusInternalServerError, "failed to list orders")
	}
	return orderListResponse(orders), total, nil
}

func (os *orderService) GetByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "GetByBuyer").WithField("order_id", orderID.String())

	order, err := os.OrderRepo.GetByBuyer(ctx, buyerID, orderID)
	if err != nil {
		return nil, os.notFoundOr500(log, err, "failed to retrieve order")
	}
	return orderResponse(order), nil
}

func (os *orderService) ListByStore(ctx context.Context, sellerUserID uuid.UUID, page, limit int) ([]model.OrderRes, int64, error) {
	log := serviceLogger(ctx, os.Log, "ListByStore").WithField("user_id", sellerUserID.String())

	store, err := os.sellerStore(ctx, log, sellerUserID)
	if err != nil {
		return nil, 0, err
	}

	orders, total, err := os.OrderRepo.ListByStore(ctx, store.ID, page, limit)
	if err != nil {
		log.WithError(err).Error("failed to list orders")
		return nil, 0, apperrors.Wrap(err, http.StatusInternalServerError, "failed to list orders")
	}
	return orderListResponse(orders), total, nil
}

func (os *orderService) GetByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "GetByStore").WithField("order_id", orderID.String())

	store, err := os.sellerStore(ctx, log, sellerUserID)
	if err != nil {
		return nil, err
	}

	order, err := os.OrderRepo.GetByStore(ctx, store.ID, orderID)
	if err != nil {
		return nil, os.notFoundOr500(log, err, "failed to retrieve order")
	}
	return orderResponse(order), nil
}

func (os *orderService) ConfirmPaymentByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "ConfirmPaymentByStore").WithField("order_id", orderID.String())

	store, err := os.sellerStore(ctx, log, sellerUserID)
	if err != nil {
		return nil, err
	}

	order, err := os.OrderRepo.ConfirmPaymentByStore(ctx, store.ID, orderID)
	if err != nil {
		return nil, os.transitionError(log, err, "order cannot be confirmed for payment in its current status")
	}
	log.Info("order payment confirmed")
	return orderResponse(order), nil
}

// ConfirmPaymentByAdmin confirms payment for any order. Admin-only is
// enforced by the router guard (RequireRoles), like store approve/reject.
func (os *orderService) ConfirmPaymentByAdmin(ctx context.Context, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "ConfirmPaymentByAdmin").WithField("order_id", orderID.String())

	order, err := os.OrderRepo.ConfirmPaymentByID(ctx, orderID)
	if err != nil {
		return nil, os.transitionError(log, err, "order cannot be confirmed for payment in its current status")
	}
	log.Info("order payment confirmed")
	return orderResponse(order), nil
}

func (os *orderService) ShipByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "ShipByStore").WithField("order_id", orderID.String())

	store, err := os.sellerStore(ctx, log, sellerUserID)
	if err != nil {
		return nil, err
	}

	order, err := os.OrderRepo.ShipByStore(ctx, store.ID, orderID)
	if err != nil {
		return nil, os.transitionError(log, err, "order cannot be shipped in its current status")
	}
	log.Info("order shipped")
	return orderResponse(order), nil
}

func (os *orderService) CompleteByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "CompleteByBuyer").WithField("order_id", orderID.String())

	order, err := os.OrderRepo.CompleteByBuyer(ctx, buyerID, orderID)
	if err != nil {
		return nil, os.transitionError(log, err, "order cannot be completed in its current status")
	}
	log.Info("order completed")
	return orderResponse(order), nil
}

func (os *orderService) CancelByBuyer(ctx context.Context, buyerID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "CancelByBuyer").WithField("order_id", orderID.String())

	order, err := os.OrderRepo.CancelByBuyer(ctx, buyerID, orderID)
	if err != nil {
		return nil, os.transitionError(log, err, "order cannot be cancelled in its current status")
	}
	log.Info("order cancelled")
	return orderResponse(order), nil
}

func (os *orderService) CancelByStore(ctx context.Context, sellerUserID, orderID uuid.UUID) (*model.OrderRes, error) {
	log := serviceLogger(ctx, os.Log, "CancelByStore").WithField("order_id", orderID.String())

	store, err := os.sellerStore(ctx, log, sellerUserID)
	if err != nil {
		return nil, err
	}

	order, err := os.OrderRepo.CancelByStore(ctx, store.ID, orderID)
	if err != nil {
		return nil, os.transitionError(log, err, "order cannot be cancelled in its current status")
	}
	log.Info("order cancelled")
	return orderResponse(order), nil
}

// sellerStore resolves the caller's store for seller order endpoints.
// Unlike the product endpoints (requireActiveStore), order history stays
// visible even if the store later becomes suspended or rejected — only a
// missing store answers 404.
func (os *orderService) sellerStore(ctx context.Context, log *logrus.Entry, userID uuid.UUID) (*entity.Store, error) {
	store, err := os.StoreRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			log.Warn("store not found")
			return nil, apperrors.Wrap(nil, http.StatusNotFound, "store not found")
		}
		log.WithError(err).Error("failed to retrieve store")
		return nil, apperrors.Wrap(err, http.StatusInternalServerError, "failed to retrieve store")
	}
	return store, nil
}

// transitionError maps a failed status transition: foreign or missing
// orders answer 404 (same privacy rule as reads), a status that does not
// allow the transition answers 409 with the action-specific message.
func (os *orderService) transitionError(log *logrus.Entry, err error, conflictMessage string) error {
	if errors.Is(err, repository.ErrOrderNotFound) {
		log.Warn("order not found")
		return apperrors.Wrap(nil, http.StatusNotFound, "order not found")
	}
	if errors.Is(err, repository.ErrInvalidOrderTransition) {
		log.Warn("invalid order transition")
		return apperrors.Wrap(nil, http.StatusConflict, conflictMessage)
	}
	log.WithError(err).Error("failed to update order status")
	return apperrors.Wrap(err, http.StatusInternalServerError, "failed to update order status")
}

// notFoundOr500 maps a scoped order lookup failure: foreign or missing
// orders answer 404 so their existence stays private.
func (os *orderService) notFoundOr500(log *logrus.Entry, err error, message string) error {
	if errors.Is(err, repository.ErrOrderNotFound) {
		log.Warn("order not found")
		return apperrors.Wrap(nil, http.StatusNotFound, "order not found")
	}
	log.WithError(err).Error("failed to retrieve order")
	return apperrors.Wrap(err, http.StatusInternalServerError, message)
}

func orderListResponse(orders []entity.Order) []model.OrderRes {
	res := make([]model.OrderRes, 0, len(orders))
	for i := range orders {
		res = append(res, *orderResponse(&orders[i]))
	}
	return res
}

func orderResponse(order *entity.Order) *model.OrderRes {
	res := &model.OrderRes{
		ID:            order.ID,
		BuyerID:       order.BuyerID,
		StoreID:       order.StoreID,
		AddressID:     order.AddressID,
		RecipientName: order.RecipientName,
		Phone:         order.Phone,
		Street:        order.Street,
		Province:      order.Province,
		City:          order.City,
		District:      order.District,
		PostalCode:    order.PostalCode,
		Country:       order.Country,
		Status:        string(order.Status),
		TotalAmount:   order.TotalAmount,
		PaidAt:        order.PaidAt,
		Items:         make([]model.OrderItemRes, 0, len(order.Items)),
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
	}
	for _, item := range order.Items {
		res.Items = append(res.Items, model.OrderItemRes{
			ID:          item.ID,
			OrderID:     item.OrderID,
			ProductID:   item.ProductID,
			ProductName: item.ProductName,
			VariantID:   item.VariantID,
			VariantName: item.VariantName,
			SKU:         item.SKU,
			Price:       item.Price,
			Quantity:    item.Quantity,
			Subtotal:    item.Subtotal,
			CreatedAt:   item.CreatedAt,
			UpdatedAt:   item.UpdatedAt,
		})
	}
	return res
}
