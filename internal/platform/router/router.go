package router

import (
	"net/http"

	"prism-pos/internal/auth"
	"prism-pos/internal/catalog"
	"prism-pos/internal/company"
	"prism-pos/internal/crm"
	"prism-pos/internal/inventory"
	"prism-pos/internal/order"
	"prism-pos/internal/platform/config"
	"prism-pos/internal/platform/middleware"
	"prism-pos/internal/report"
	"prism-pos/internal/restaurant"
	"prism-pos/internal/store"
	"prism-pos/internal/sync"
	"prism-pos/internal/terminal"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// SetupRouter configures the gin engine with global middlewares and base router groups
func SetupRouter(cfg *config.Config, db *gorm.DB, rdb *redis.Client) *gin.Engine {
	// Set gin mode from configuration
	gin.SetMode(cfg.GinMode)

	// Create new gin engine without defaults to register custom middleware
	r := gin.New()

	// Global middlewares
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS())

	// Static route for serving receipt PDFs locally
	r.Static("/receipts", "./storage/receipts")

	// Root-level health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, response.Success(gin.H{
			"status": "healthy",
			"env":    cfg.AppEnv,
		}, nil))
	})

	// Initialize repositories, session stores, and services
	sessionStore := auth.NewSessionStore(rdb)
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(cfg, authRepo, db, sessionStore)
	authHandler := auth.NewHandler(authService)

	companyRepo := company.NewRepository(db)
	companyService := company.NewService(companyRepo)
	companyHandler := company.NewHandler(companyService)

	storeRepo := store.NewRepository(db)
	storeService := store.NewService(storeRepo)
	storeHandler := store.NewHandler(storeService)

	terminalRepo := terminal.NewRepository(db)
	terminalService := terminal.NewService(terminalRepo)
	terminalHandler := terminal.NewHandler(terminalService, db)

	catalogRepo := catalog.NewRepository(db)
	catalogService := catalog.NewService(catalogRepo)
	catalogHandler := catalog.NewHandler(catalogService, db)

	queuePublisher := inventory.NewQueuePublisher(cfg)
	inventoryRepo := inventory.NewRepository(db)
	inventoryService := inventory.NewService(inventoryRepo, queuePublisher)
	inventoryHandler := inventory.NewHandler(inventoryService)

	receiptUploader := order.NewReceiptUploader(cfg)
	orderEventPublisher := order.NewOrderEventPublisher(cfg)
	orderRepo := order.NewRepository(db)
	orderService := order.NewService(orderRepo, inventoryRepo, queuePublisher, receiptUploader, orderEventPublisher)
	orderHandler := order.NewHandler(orderService)

	syncRepo := sync.NewRepository(db)
	syncService := sync.NewService(syncRepo, inventoryRepo, queuePublisher, orderEventPublisher)
	syncHandler := sync.NewHandler(syncService)

	crmRepo := crm.NewRepository(db)
	crmService := crm.NewService(crmRepo)
	crmHandler := crm.NewHandler(crmService)

	reportRepo := report.NewRepository(db)
	reportService := report.NewService(reportRepo)
	reportHandler := report.NewHandler(reportService)

	restaurantRepo := restaurant.NewRepository(db)
	restaurantService := restaurant.NewService(restaurantRepo)
	restaurantHandler := restaurant.NewHandler(restaurantService)

	// API version v1 group
	v1 := r.Group("/api/v1")
	{
		// Register module routers
		auth.RegisterRoutes(v1, authHandler, cfg)

		// Define middlewares for protected routes
		authMiddleware := auth.AuthMiddleware(cfg)
		storeIDMiddleware := auth.StoreIDMiddleware(db)
		rbacMiddleware := auth.RequirePermissions

		company.RegisterRoutes(v1, companyHandler, authMiddleware, rbacMiddleware, cfg)
		store.RegisterRoutes(v1, storeHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		terminal.RegisterRoutes(v1, terminalHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		catalog.RegisterRoutes(v1, catalogHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		inventory.RegisterRoutes(v1, inventoryHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		order.RegisterRoutes(v1, orderHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		sync.RegisterRoutes(v1, syncHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		crm.RegisterRoutes(v1, crmHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)
		report.RegisterRoutes(v1, reportHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)

		// Restaurant module (guarded by active module middleware)
		restaurantGroup := v1.Group("")
		restaurantGroup.Use(middleware.RequireActiveModule(db, "restaurant"))
		restaurant.RegisterRoutes(restaurantGroup, restaurantHandler, authMiddleware, storeIDMiddleware, rbacMiddleware, cfg)

		v1.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.Success("pong", nil))
		})
	}

	return r
}
