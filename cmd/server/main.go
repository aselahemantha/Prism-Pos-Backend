package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"prism-pos/internal/auth"
	"prism-pos/internal/catalog"
	"prism-pos/internal/company"
	"prism-pos/internal/inventory"
	"prism-pos/internal/order"
	"prism-pos/internal/platform/cache"
	"prism-pos/internal/platform/config"
	"prism-pos/internal/platform/database"
	"prism-pos/internal/platform/logger"
	"prism-pos/internal/platform/router"
	"prism-pos/internal/restaurant"
	"prism-pos/internal/store"
	"prism-pos/internal/sync"
	"prism-pos/internal/terminal"
)

func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load configuration: " + err.Error())
	}

	// 2. Init logger
	logger.Init(cfg.AppEnv)
	logger.Info("Starting Prism POS Backend in %s mode...", cfg.AppEnv)

	// 3. Connect to Postgres DB
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		logger.Fatal(err, "Failed to connect to database")
	}

	// Run DB Migrations
	logger.Info("Running database migrations...")
	err = db.AutoMigrate(
		&company.Company{},
		&store.Store{},
		&store.StoreSetting{},
		&store.StoreModule{},
		&terminal.Terminal{},
		&auth.Permission{},
		&auth.Role{},
		&auth.User{},
		&auth.UserInvite{},
		&catalog.Category{},
		&catalog.Product{},
		&catalog.ProductStoreOverride{},
		&inventory.Inventory{},
		&inventory.StockMovement{},
		&order.Order{},
		&order.OrderItem{},
		&order.Payment{},
		&sync.DeviceSyncAudit{},
		&restaurant.FloorPlan{},
		&restaurant.Table{},
		&restaurant.KitchenTicket{},
		&restaurant.KitchenTicketItem{},
	)
	if err != nil {
		logger.Fatal(err, "Database migration failed")
	}

	// Seed Roles and Permissions
	logger.Info("Seeding database...")
	if err := auth.SeedRolesAndPermissions(db); err != nil {
		logger.Fatal(err, "Database seeding failed")
	}

	// 4. Connect to Redis
	rdb, err := cache.ConnectRedis(cfg)
	if err != nil {
		logger.Fatal(err, "Failed to connect to redis")
	}

	// 5. Setup Router
	r := router.SetupRouter(cfg, db, rdb)

	// 6. Setup HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: r,
	}

	// Run server in a goroutine so it doesn't block graceful shutdown
	go func() {
		logger.Info("Server listening on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal(err, "Failed to start server")
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	// kill (no param) default send syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so no need to add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal(err, "Server forced to shutdown")
	}

	logger.Info("Server exiting successfully")
}
