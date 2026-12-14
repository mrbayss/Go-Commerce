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

type CartController struct {
	CartService service.CartService
}

func NewCartController(cartService service.CartService) *CartController {
	return &CartController{
		CartService: cartService,
	}
}

func (cc *CartController) Get(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	res, err := cc.CartService.Get(c.Context(), userID)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "cart retrieved successfully", res)
}

func (cc *CartController) AddItem(c fiber.Ctx) error {
	var request model.AddCartItemReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	res, err := cc.CartService.AddItem(c.Context(), userID, request)
	if err != nil {
		return err
	}

	return response.CreatedResponse(c, "cart item added successfully", res)
}

func (cc *CartController) UpdateItem(c fiber.Ctx) error {
	var request model.UpdateCartItemReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	itemID, err := parseCartItemID(c)
	if err != nil {
		return err
	}

	res, err := cc.CartService.UpdateItem(c.Context(), userID, itemID, request)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "cart item updated successfully", res)
}

func (cc *CartController) RemoveItem(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	itemID, err := parseCartItemID(c)
	if err != nil {
		return err
	}

	if err := cc.CartService.RemoveItem(c.Context(), userID, itemID); err != nil {
		return err
	}

	return response.SuccessResponse(c, "cart item deleted successfully", nil)
}

func (cc *CartController) Clear(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	if err := cc.CartService.Clear(c.Context(), userID); err != nil {
		return err
	}

	return response.SuccessResponse(c, "cart cleared successfully", nil)
}

func parseCartItemID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apperrors.Wrap(nil, http.StatusBadRequest, "invalid cart item id")
	}
	return id, nil
}
