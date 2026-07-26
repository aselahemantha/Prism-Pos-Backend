package store

import (
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupStoreModulesDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	err = db.AutoMigrate(&Store{}, &StoreSetting{}, &StoreModule{})
	if err != nil {
		t.Fatalf("failed to migrate models: %v", err)
	}

	return db
}

func TestStoreModules(t *testing.T) {
	db := setupStoreModulesDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	storeID := uuid.New()

	t.Run("List modules when none exist", func(t *testing.T) {
		modules, err := svc.ListModules(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(modules) != 0 {
			t.Errorf("expected 0 modules, got %d", len(modules))
		}
	})

	t.Run("Activate a module", func(t *testing.T) {
		module, err := svc.UpdateModule(storeID, "restaurant", true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if module.ModuleKey != "restaurant" {
			t.Errorf("expected module key 'restaurant', got %s", module.ModuleKey)
		}
		if !module.IsActive {
			t.Errorf("expected module to be active")
		}

		// Retrieve list
		modules, err := svc.ListModules(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(modules) != 1 {
			t.Errorf("expected 1 module, got %d", len(modules))
		}
		if modules[0].ModuleKey != "restaurant" || !modules[0].IsActive {
			t.Errorf("retrieved module invalid: %+v", modules[0])
		}
	})

	t.Run("Deactivate a module", func(t *testing.T) {
		module, err := svc.UpdateModule(storeID, "restaurant", false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if module.IsActive {
			t.Errorf("expected module to be inactive")
		}

		// Retrieve list
		modules, err := svc.ListModules(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(modules) != 1 {
			t.Errorf("expected 1 module, got %d", len(modules))
		}
		if modules[0].IsActive {
			t.Errorf("retrieved module should be inactive")
		}
	})
}
