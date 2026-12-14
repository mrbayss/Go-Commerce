package controller

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	apperrors "github.com/mrbayss/Go-Commerce/internal/domain"
	"github.com/mrbayss/Go-Commerce/internal/middleware"
	"github.com/mrbayss/Go-Commerce/internal/model"
	"github.com/mrbayss/Go-Commerce/internal/model/response"
	"github.com/mrbayss/Go-Commerce/internal/service"
)

type OrderController struct {
	OrderService service.OrderService
}

func NewOrderController(orderService service.OrderService) *OrderController {
	return &OrderController{
		OrderService: orderService,
	}
}

func (oc *OrderController) Checkout(c fiber.Ctx) error {
	var request model.CheckoutReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	res, err := oc.OrderService.Checkout(c.Context(), userID, request)
	if err != nil {
		return err
	}

	return response.CreatedResponse(c, "checkout completed successfully", res)
}

func (oc *OrderController) ListByBuyer(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	page, limit := pagination(c)
	items, total, err := oc.OrderService.ListByBuyer(c.Context(), userID, page, limit)
	if err != nil {
		return err
	}

	return response.PaginatedResponse(c, "orders retrieved successfully", items, page, limit, int(total))
}

func (oc *OrderController) GetByBuyer(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	orderID, err := parseOrderID(c)
	if err != nil {
		return err
	}

	res, err := oc.OrderService.GetByBuyer(c.Context(), userID, orderID)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "order retrieved successfully", res)
}

func (oc *OrderController) ListByStore(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	page, limit := pagination(c)
	items, total, err := oc.OrderService.ListByStore(c.Context(), userID, page, limit)
	if err != nil {
		return err
	}

	return response.PaginatedResponse(c, "orders retrieved successfully", items, page, limit, int(total))
}

func (oc *OrderController) GetByStore(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	orderID, err := parseOrderID(c)
	if err != nil {
		return err
	}

	res, err := oc.OrderService.GetByStore(c.Context(), userID, orderID)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "order retrieved successfully", res)
}

func parseOrderID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apperrors.Wrap(nil, http.StatusBadRequest, "invalid order id")
	}
	return id, nil
}
