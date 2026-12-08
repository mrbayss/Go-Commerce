package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/controller"
)

// SetupCategoryRoutes registers category endpoints.
// Static segments must precede /:id routes (StrictRouting is on).
func SetupCategoryRoutes(api fiber.Router, cc *controller.CategoryController, requireAuth, requireAdmin fiber.Handler) {
	cats := api.Group("/categories", requireAuth)
	cats.Get("", cc.List) // active categories only
	cats.Get("/:id", cc.Get)

	adminCats := api.Group("/admin/categories", requireAuth, requireAdmin)
	adminCats.Get("", cc.ListAll) // includes inactive
	adminCats.Post("", cc.Create)
	adminCats.Patch("/:id", cc.Update)
	adminCats.Delete("/:id", cc.Delete)
}
