package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/rashik-mahmud/argho/internal/config"
	"github.com/rashik-mahmud/argho/internal/domain"
	"github.com/rashik-mahmud/argho/internal/handler"
	"github.com/rashik-mahmud/argho/internal/middleware"
	"github.com/rashik-mahmud/argho/internal/repository"
	"github.com/rashik-mahmud/argho/internal/usecase"
	"github.com/rashik-mahmud/argho/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	log := logger.New(cfg.App.Env)

	// Initialize database
	db, err := initDB(cfg)
	if err != nil {
		log.ErrorRequest("Failed to initialize database", err)
		os.Exit(1)
	}

	// Auto migrate
	if err := migrateDB(db); err != nil {
		log.ErrorRequest("Failed to migrate database", err)
		os.Exit(1)
	}

	// Initialize Echo
	e := echo.New()

	// Middleware
	e.Use(middleware.CORSMiddleware())
	e.Use(middleware.LoggingMiddleware(log))
	e.Use(middleware.RecoveryMiddleware(log))
	e.Use(middleware.AuthMiddleware(cfg.JWT.Secret, log))

	// Initialize repositories
	productRepo := repository.NewProductRepository(db)
	warehouseRepo := repository.NewWarehouseRepository(db)
	stockMovementRepo := repository.NewStockMovementRepository(db)
	userRepo := repository.NewUserRepository(db)

	// Initialize usecases
	productUC := usecase.NewProductUsecase(productRepo, warehouseRepo)
	warehouseUC := usecase.NewWarehouseUsecase(warehouseRepo)
	stockMovementUC := usecase.NewStockMovementUsecase(stockMovementRepo, productRepo)
	userUC := usecase.NewUserUsecase(userRepo, cfg)

	// Initialize handlers
	v := validator.New()
	productHandler := handler.NewProductHandler(productUC, v)
	warehouseHandler := handler.NewWarehouseHandler(warehouseUC, v)
	stockMovementHandler := handler.NewStockMovementHandler(stockMovementUC, v)
	userHandler := handler.NewUserHandler(userUC, v)
	healthHandler := handler.NewHealthHandler()

	// Register routes
	registerRoutes(e, productHandler, warehouseHandler, stockMovementHandler, userHandler, healthHandler)

	// Start server
	go func() {
		addr := cfg.Server.Host + ":" + fmt.Sprintf("%d", cfg.Server.Port)
		log.InfoRequest("Starting server")
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.ErrorRequest("Server error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.InfoRequest("Shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.ErrorRequest("Server shutdown error", err)
	}
}

func registerRoutes(
	e *echo.Echo,
	ph *handler.ProductHandler,
	wh *handler.WarehouseHandler,
	smh *handler.StockMovementHandler,
	uh *handler.UserHandler,
	hh *handler.HealthHandler,
) {
	// Swagger UI
	e.GET("/swagger", func(c echo.Context) error {
		return c.HTML(http.StatusOK, swaggerHTML)
	})

	// Serve OpenAPI spec
	e.GET("/api/openapi.yaml", func(c echo.Context) error {
		return c.File("api/openapi.yaml")
	})

	// API v1
	v1 := e.Group("/api/v1")

	// Health checks
	v1.GET("/health", hh.Health)
	v1.GET("/ready", hh.Ready)

	// Authentication
	auth := v1.Group("/auth")
	auth.POST("/register", uh.Register)
	auth.POST("/login", uh.Login)

	// Users
	users := v1.Group("/users")
	users.GET("", uh.GetAllUsers)
	users.GET("/:id", uh.GetUser)

	// Warehouses
	warehouses := v1.Group("/warehouses")
	warehouses.POST("", wh.CreateWarehouse)
	warehouses.GET("", wh.GetAllWarehouses)
	warehouses.GET("/:id", wh.GetWarehouse)
	warehouses.PUT("/:id", wh.UpdateWarehouse)
	warehouses.DELETE("/:id", wh.DeleteWarehouse)

	// Products
	products := v1.Group("/products")
	products.POST("", ph.CreateProduct)
	products.GET("", ph.GetAllProducts)
	products.GET("/:id", ph.GetProduct)
	products.PUT("/:id", ph.UpdateProduct)
	products.DELETE("/:id", ph.DeleteProduct)
	products.GET("/:product_id/movements", smh.GetStockMovementsByProduct)

	// Warehouse Products
	warehouseProducts := v1.Group("/warehouses/:warehouse_id/products")
	warehouseProducts.GET("", ph.GetProductsByWarehouse)

	// Stock Movements
	movements := v1.Group("/stock-movements")
	movements.POST("", smh.CreateStockMovement)
	movements.GET("", smh.GetAllStockMovements)
	movements.GET("/:id", smh.GetStockMovement)
}

func initDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := cfg.Database.GetDSN()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func migrateDB(db *gorm.DB) error {
	// Auto migration for domain models
	return db.AutoMigrate(
		&domain.User{},
		&domain.Warehouse{},
		&domain.Product{},
		&domain.StockMovement{},
	)
}

const swaggerHTML = `
<!DOCTYPE html>
<html>
<head>
    <title>Argho API - Swagger UI</title>
    <meta charset="utf-8"/>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@4/swagger-ui.css">
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin: 0;
            padding: 0;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@4/swagger-ui-bundle.js"></script>
    <script>
        const ui = SwaggerUIBundle({
            url: "/api/openapi.yaml",
            dom_id: '#swagger-ui',
            presets: [
                SwaggerUIBundle.presets.apis,
                SwaggerUIBundle.SwaggerUIStandalonePreset
            ],
            layout: "BaseLayout",
            requestInterceptor: (request) => {
                request.headers['X-API-Key'] = localStorage.getItem('apiKey') || '';
                return request;
            }
        });
        window.ui = ui;
    </script>
</body>
</html>
`
