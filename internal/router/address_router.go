package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/controller"
)

// SetupAddressRoutes registers address endpoints (own addresses only).
func SetupAddressRoutes(api fiber.Router, ac *controller.AddressController, requireAuth fiber.Handler) {
	addrs := api.Group("/addresses", requireAuth)
	addrs.Get("", ac.List)
	addrs.Post("", ac.Create)
	addrs.Patch("/:id", ac.Update)
	addrs.Delete("/:id", ac.Delete)
}
