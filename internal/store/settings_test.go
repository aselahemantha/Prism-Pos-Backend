package store

import (
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupStoreDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	err = db.AutoMigrate(&Store{}, &StoreSetting{})
	if err != nil {
		t.Fatalf("failed to migrate models: %v", err)
	}

	return db
}

func TestStoreSettings(t *testing.T) {
	db := setupStoreDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	storeID := uuid.New()

	t.Run("Get default settings when none exist", func(t *testing.T) {
		settings, err := svc.GetSettings(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if settings.TaxRateDefault != 0.0 {
			t.Errorf("expected default tax rate 0.0, got %f", settings.TaxRateDefault)
		}
		if settings.Currency != "USD" {
			t.Errorf("expected default currency USD, got %s", settings.Currency)
		}
	})

	t.Run("Update settings", func(t *testing.T) {
		updated, err := svc.UpdateSettings(storeID, 8.25, "My Store", "Thank You", "http://logo", "EUR")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if updated.TaxRateDefault != 8.25 {
			t.Errorf("expected tax rate 8.25, got %f", updated.TaxRateDefault)
		}
		if updated.ReceiptHeader != "My Store" {
			t.Errorf("expected header My Store, got %s", updated.ReceiptHeader)
		}
		if updated.ReceiptFooter != "Thank You" {
			t.Errorf("expected footer Thank You, got %s", updated.ReceiptFooter)
		}
		if updated.ReceiptLogoURL != "http://logo" {
			t.Errorf("expected logo URL http://logo, got %s", updated.ReceiptLogoURL)
		}
		if updated.Currency != "EUR" {
			t.Errorf("expected currency EUR, got %s", updated.Currency)
		}

		// Retrieve again
		retrieved, err := svc.GetSettings(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if retrieved.TaxRateDefault != 8.25 {
			t.Errorf("expected retrieved tax rate 8.25, got %f", retrieved.TaxRateDefault)
		}
	})
}
