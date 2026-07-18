package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"prism-pos/internal/platform/config"
	"prism-pos/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DummyStore represents stores table for middleware verification
type DummyStore struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	CompanyID uuid.UUID `gorm:"type:uuid"`
	Name      string
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (DummyStore) TableName() string {
	return "stores"
}

func TestMiddlewares(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Setup Config
	cfg := &config.Config{
		JWTSecret:           "middleware_test_secret_key_should_be_long",
		JWTAccessTTLMinutes: 1,
	}

	// Setup In-Memory SQLite DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite db: %v", err)
	}

	if err := db.AutoMigrate(&DummyStore{}); err != nil {
		t.Fatalf("failed to migrate dummy store: %v", err)
	}

	// Setup Mock Data
	companyID := uuid.New()
	storeID := uuid.New()
	wrongStoreID := uuid.New()

	dbStore := DummyStore{
		ID:        storeID,
		CompanyID: companyID,
		Name:      "Test Store Branch",
	}
	if err := db.Create(&dbStore).Error; err != nil {
		t.Fatalf("failed to create dummy store: %v", err)
	}

	// Helper to create token
	createToken := func(sID *uuid.UUID, role string, perms []string) string {
		tok, _ := GenerateAccessToken(uuid.New(), companyID, sID, role, perms, cfg.JWTSecret, 1*time.Minute)
		return tok
	}

	t.Run("AuthMiddleware - Missing Token", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.Success("ok", nil))
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", w.Code)
		}
	})

	t.Run("AuthMiddleware - Valid Token", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.Success("ok", nil))
		})

		token := createToken(&storeID, "Cashier", []string{"store:read"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("RequirePermissions - Insufficient Permissions", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.Use(RequirePermissions("store:write"))
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.Success("ok", nil))
		})

		token := createToken(&storeID, "Cashier", []string{"store:read"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected status 403, got %d", w.Code)
		}
	})

	t.Run("RequirePermissions - Sufficient Permissions", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.Use(RequirePermissions("store:read", "store:write"))
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.Success("ok", nil))
		})

		token := createToken(&storeID, "Store Manager", []string{"store:read", "store:write"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("StoreIDMiddleware - Enforced Scoped Token", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.Use(StoreIDMiddleware(db))
		r.GET("/test", func(c *gin.Context) {
			sID, _ := c.Get("store_id")
			c.JSON(http.StatusOK, response.Success(sID.(uuid.UUID).String(), nil))
		})

		token := createToken(&storeID, "Cashier", []string{"store:read"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("StoreIDMiddleware - Unscoped Token (Company Admin) with valid X-Store-ID header", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.Use(StoreIDMiddleware(db))
		r.GET("/test", func(c *gin.Context) {
			sID, _ := c.Get("store_id")
			c.JSON(http.StatusOK, response.Success(sID.(uuid.UUID).String(), nil))
		})

		token := createToken(nil, "Company Admin", []string{"store:read", "store:write"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Store-ID", storeID.String())
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("StoreIDMiddleware - Unscoped Token (Company Admin) with invalid store ownership", func(t *testing.T) {
		r := gin.New()
		r.Use(AuthMiddleware(cfg))
		r.Use(StoreIDMiddleware(db))
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, response.Success("ok", nil))
		})

		token := createToken(nil, "Company Admin", []string{"store:read", "store:write"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("X-Store-ID", wrongStoreID.String())
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected status 403, got %d", w.Code)
		}
	})
}
