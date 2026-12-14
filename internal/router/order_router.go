package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/controller"
)

// SetupOrderRoutes registers buyer order endpoints (/orders) and seller
// order endpoints (/seller/orders, scoped to the caller's store).
func SetupOrderRoutes(api fiber.Router, oc *controller.OrderController, requireAuth fiber.Handler) {
	orders := api.Group("/orders", requireAuth)
	orders.Post("", oc.Checkout)
	orders.Get("", oc.ListByBuyer)
	orders.Get("/:id", oc.GetByBuyer)

	seller := api.Group("/seller/orders", requireAuth)
	seller.Get("", oc.ListByStore)
	seller.Get("/:id", oc.GetByStore)
}
