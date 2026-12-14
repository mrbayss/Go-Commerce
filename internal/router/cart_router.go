package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/controller"
)

// SetupCartRoutes registers cart endpoints (own cart only).
func SetupCartRoutes(api fiber.Router, cc *controller.CartController, requireAuth fiber.Handler) {
	cart := api.Group("/cart", requireAuth)
	cart.Get("", cc.Get)
	cart.Post("/items", cc.AddItem)
	cart.Patch("/items/:id", cc.UpdateItem)
	cart.Delete("/items/:id", cc.RemoveItem)
	cart.Delete("", cc.Clear)
}
