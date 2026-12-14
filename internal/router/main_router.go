package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/internal/controller"
)

func SetupRoutes(
	app *fiber.App,
	authController *controller.AuthController,
	userController *controller.UserController,
	storeController *controller.StoreController,
	categoryController *controller.CategoryController,
	productController *controller.ProductController,
	addressController *controller.AddressController,
	cartController *controller.CartController,
	orderController *controller.OrderController,
	requireAuth fiber.Handler,
	requireAdmin fiber.Handler,
) {
	apiV1 := app.Group("/api/v1")
	SetupAuthRoutes(apiV1, authController, requireAuth)
	SetupUserRoutes(apiV1, userController, requireAuth)
	SetupStoreRoutes(apiV1, storeController, requireAuth, requireAdmin)
	SetupCategoryRoutes(apiV1, categoryController, requireAuth, requireAdmin)
	SetupProductRoutes(apiV1, productController, requireAuth)
	SetupAddressRoutes(apiV1, addressController, requireAuth)
	SetupCartRoutes(apiV1, cartController, requireAuth)
	SetupOrderRoutes(apiV1, orderController, requireAuth, requireAdmin)
}
