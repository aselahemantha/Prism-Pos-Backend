package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type DummyStoreModule struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	StoreID   uuid.UUID `gorm:"type:uuid"`
	ModuleKey string    `gorm:"size:100"`
	IsActive  bool
}

func (DummyStoreModule) TableName() string {
	return "store_modules"
}

func TestRequireActiveModule(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	err = db.AutoMigrate(&DummyStoreModule{})
	if err != nil {
		t.Fatalf("failed to migrate schema: %v", err)
	}

	storeID := uuid.New()
	restaurantModule := DummyStoreModule{
		ID:        uuid.New(),
		StoreID:   storeID,
		ModuleKey: "restaurant",
		IsActive:  true,
	}
	inactiveModule := DummyStoreModule{
		ID:        uuid.New(),
		StoreID:   storeID,
		ModuleKey: "loyalty",
		IsActive:  false,
	}

	db.Create(&restaurantModule)
	db.Create(&inactiveModule)

	t.Run("Allow active module", func(t *testing.T) {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("store_id", storeID)
			c.Next()
		})
		r.Use(RequireActiveModule(db, "restaurant"))
		r.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "success")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("Block inactive module", func(t *testing.T) {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("store_id", storeID)
			c.Next()
		})
		r.Use(RequireActiveModule(db, "loyalty"))
		r.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "success")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected status 403, got %d", w.Code)
		}
	})

	t.Run("Block unregistered module", func(t *testing.T) {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("store_id", storeID)
			c.Next()
		})
		r.Use(RequireActiveModule(db, "crm"))
		r.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "success")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected status 403, got %d", w.Code)
		}
	})

	t.Run("Allow retail module by default if no store config exists", func(t *testing.T) {
		otherStoreID := uuid.New() // Has zero store_modules configs
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("store_id", otherStoreID)
			c.Next()
		})
		r.Use(RequireActiveModule(db, "retail"))
		r.GET("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "success")
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})
}
