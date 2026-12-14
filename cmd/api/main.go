package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/mrbayss/Go-Commerce/infrastructure/app"
	"github.com/mrbayss/Go-Commerce/infrastructure/config"
	"github.com/mrbayss/Go-Commerce/infrastructure/datastore"
	"github.com/mrbayss/Go-Commerce/infrastructure/logger"
	"github.com/mrbayss/Go-Commerce/infrastructure/pkg/mailer"
	"github.com/mrbayss/Go-Commerce/infrastructure/validation"
	"github.com/mrbayss/Go-Commerce/internal/controller"
	"github.com/mrbayss/Go-Commerce/internal/entity"
	"github.com/mrbayss/Go-Commerce/internal/middleware"
	"github.com/mrbayss/Go-Commerce/internal/pkg/jwt"
	"github.com/mrbayss/Go-Commerce/internal/repository"
	"github.com/mrbayss/Go-Commerce/internal/router"
	"github.com/mrbayss/Go-Commerce/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.NewLogger(cfg)
	validator := validation.NewValidation()
	database := datastore.NewDatabase(cfg, log)
	redisClient := datastore.NewRedis(cfg)
	mailClient, err := mailer.NewClient(&mailer.SMTPConfig{
		Host:        cfg.SMTP.Host,
		Port:        cfg.SMTP.Port,
		Username:    cfg.SMTP.Username,
		Password:    cfg.SMTP.Password,
		FromAddress: cfg.SMTP.FromAddress,
		FromName:    cfg.SMTP.FromName,
		TLSMode:     cfg.SMTP.TLSMode,
		Timeout:     cfg.SMTP.Timeout,
	})
	if err != nil {
		log.Fatalf("failed to initialize mailer: %v", err)
	}

	// jwt tokenizer
	jwtTokenizer, err := jwt.NewTokenizer(jwt.Config{
		Secret:        cfg.JWT.Secret,
		Issuer:        cfg.JWT.Issuer,
		AccessExpiry:  cfg.JWT.AccessExpiry,
		RefreshExpiry: cfg.JWT.RefreshExpiry,
	})
	if err != nil {
		log.Fatalf("failed to initialize jwt tokenizer: %v", err)
	}

	// repository
	authRepo := repository.NewAuthRepository(database)
	userRepo := repository.NewUserRepository(database)
	storeRepo := repository.NewStoreRepository(database)
	categoryRepo := repository.NewCategoryRepository(database)
	productRepo := repository.NewProductRepository(database)
	addressRepo := repository.NewAddressRepository(database)
	cartRepo := repository.NewCartRepository(database)
	orderRepo := repository.NewOrderRepository(database)

	// service
	authService := service.NewAuthService(
		authRepo,
		log,
		redisClient,
		validator.Validator,
		mailClient,
		cfg.Auth.OTPTtl,
		cfg.Auth.MaxResendPerSession,
		cfg.JWT.Secret,
		jwtTokenizer,
	)
	userService := service.NewUserService(userRepo, log, redisClient, validator.Validator, cfg.Upload.Dir, cfg.Upload.MaxAvatarSize)
	storeService := service.NewStoreService(storeRepo, userRepo, log, validator.Validator, cfg.Store.CommissionRate, cfg.Upload.Dir, cfg.Store.MaxLogoSize, cfg.Store.MaxBannerSize)
	categoryService := service.NewCategoryService(categoryRepo, log, validator.Validator)
	productService := service.NewProductService(productRepo, storeRepo, categoryRepo, log, validator.Validator, cfg.Upload.Dir, cfg.Product.MaxImageSize, cfg.Product.MaxImagesPerProduct)
	addressService := service.NewAddressService(addressRepo, log, validator.Validator)
	cartService := service.NewCartService(cartRepo, log, validator.Validator)
	orderService := service.NewOrderService(orderRepo, storeRepo, log, validator.Validator)

	// controller
	authController := controller.NewAuthController(authService)
	userController := controller.NewUserController(userService)
	storeController := controller.NewStoreController(storeService)
	categoryController := controller.NewCategoryController(categoryService)
	productController := controller.NewProductController(productService)
	addressController := controller.NewAddressController(addressService)
	cartController := controller.NewCartController(cartService)
	orderController := controller.NewOrderController(orderService)

	// HTTP server
	appInstance := app.NewFiber(cfg, log, validator)

	// HTTP middleware guards
	authMiddleware := middleware.RequireAuth(jwtTokenizer, redisClient)
	requireAdmin := middleware.RequireRoles(entity.UserRoleAdmin)

	//router
	router.SetupRoutes(
		appInstance,
		authController,
		userController,
		storeController,
		categoryController,
		productController,
		addressController,
		cartController,
		orderController,
		authMiddleware,
		requireAdmin,
	)

	// health check
	appInstance.Get("/api/v1/health", func(c fiber.Ctx) error {
		return app.HealthCheck(c, database, redisClient)
	})

	// Start server in a goroutine so we can wait for signals
	go func() {
		if err := appInstance.Listen(":" + cfg.App.Port); err != nil {
			log.Fatalf("server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = appInstance.ShutdownWithContext(ctx)
}
