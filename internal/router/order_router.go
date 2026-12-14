package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/controller"
)

// SetupOrderRoutes registers buyer order endpoints (/orders), seller order
// endpoints (/seller/orders, scoped to the caller's store), and the admin
// payment-confirmation endpoint (/admin/orders).
func SetupOrderRoutes(api fiber.Router, oc *controller.OrderController, requireAuth, requireAdmin fiber.Handler) {
	orders := api.Group("/orders", requireAuth)
	orders.Post("", oc.Checkout)
	orders.Get("", oc.ListByBuyer)
	orders.Get("/:id", oc.GetByBuyer)
	orders.Patch("/:id/complete", oc.CompleteByBuyer)
	orders.Patch("/:id/cancel", oc.CancelByBuyer)

	seller := api.Group("/seller/orders", requireAuth)
	seller.Get("", oc.ListByStore)
	seller.Get("/:id", oc.GetByStore)
	seller.Patch("/:id/confirm-payment", oc.ConfirmPaymentByStore)
	seller.Patch("/:id/ship", oc.ShipByStore)
	seller.Patch("/:id/cancel", oc.CancelByStore)

	admin := api.Group("/admin/orders", requireAuth, requireAdmin)
	admin.Patch("/:id/confirm-payment", oc.ConfirmPaymentByAdmin)
}
