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

type AddressController struct {
	AddressService service.AddressService
}

func NewAddressController(addressService service.AddressService) *AddressController {
	return &AddressController{
		AddressService: addressService,
	}
}

func (ac *AddressController) List(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	page, limit := pagination(c)
	items, total, err := ac.AddressService.List(c.Context(), userID, page, limit)
	if err != nil {
		return err
	}

	return response.PaginatedResponse(c, "addresses retrieved successfully", items, page, limit, int(total))
}

func (ac *AddressController) Create(c fiber.Ctx) error {
	var request model.CreateAddressReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	res, err := ac.AddressService.Create(c.Context(), userID, request)
	if err != nil {
		return err
	}

	return response.CreatedResponse(c, "address created successfully", res)
}

func (ac *AddressController) Update(c fiber.Ctx) error {
	var request model.UpdateAddressReq
	if err := c.Bind().Body(&request); err != nil {
		return err
	}

	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	addressID, err := parseAddressID(c)
	if err != nil {
		return err
	}

	res, err := ac.AddressService.Update(c.Context(), userID, addressID, request)
	if err != nil {
		return err
	}

	return response.SuccessResponse(c, "address updated successfully", res)
}

func (ac *AddressController) Delete(c fiber.Ctx) error {
	userID, _, err := middleware.AuthIdentity(c)
	if err != nil {
		return err
	}

	addressID, err := parseAddressID(c)
	if err != nil {
		return err
	}

	if err := ac.AddressService.Delete(c.Context(), userID, addressID); err != nil {
		return err
	}

	return response.SuccessResponse(c, "address deleted successfully", nil)
}

func parseAddressID(c fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return uuid.Nil, apperrors.Wrap(nil, http.StatusBadRequest, "invalid address id")
	}
	return id, nil
}
