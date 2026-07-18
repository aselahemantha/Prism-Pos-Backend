package inventory

import (
	"sync"
	"testing"
	"time"

	"prism-pos/internal/catalog"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type testSpyPublisher struct {
	mu     sync.Mutex
	alerts []StockAlertPayload
}

func (p *testSpyPublisher) PublishAlert(payload StockAlertPayload) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.alerts = append(p.alerts, payload)
	return nil
}

func (p *testSpyPublisher) GetAlerts() []StockAlertPayload {
	p.mu.Lock()
	defer p.mu.Unlock()
	copied := make([]StockAlertPayload, len(p.alerts))
	copy(copied, p.alerts)
	return copied
}

func setupInventoryDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test SQLite in-memory db: %v", err)
	}

	// Migrate models including catalog.Product because the stock alerts lookup queries products table
	err = db.AutoMigrate(&Inventory{}, &StockMovement{}, &catalog.Product{})
	if err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return db
}

func TestInventoryService(t *testing.T) {
	db := setupInventoryDB(t)
	repo := NewRepository(db)
	spyPub := &testSpyPublisher{}
	svc := NewService(repo, spyPub)

	storeID := uuid.New()
	productID := uuid.New()

	// Seed product in database for SQS alert lookup
	prod := catalog.Product{
		ID:        productID,
		CompanyID: uuid.New(),
		Name:      "Filter Coffee",
		SKU:       "SKU-FIL-COF",
		Price:     2.50,
	}
	if err := db.Create(&prod).Error; err != nil {
		t.Fatalf("failed to seed test product: %v", err)
	}

	t.Run("Record stock increment (receive)", func(t *testing.T) {
		move, err := svc.RecordMovement(storeID, productID, 10.0, "receive", "PO-100", "Initial stock reception")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if move.Quantity != 10.0 {
			t.Errorf("expected quantity 10.0, got %f", move.Quantity)
		}

		inv, err := svc.GetInventory(storeID, productID)
		if err != nil {
			t.Fatalf("expected inventory record to exist: %v", err)
		}
		if inv.Quantity != 10.0 {
			t.Errorf("expected stock quantity to be 10.0, got %f", inv.Quantity)
		}
	})

	t.Run("Record stock decrement (sale) without crossing threshold", func(t *testing.T) {
		// Set reorder level to 2.0
		_, err := svc.SetReorderLevel(storeID, productID, 2.0)
		if err != nil {
			t.Fatalf("expected no error setting reorder level: %v", err)
		}

		// Decrement by 5.0 (resulting stock = 5.0, which is > reorder level 2.0)
		_, err = svc.RecordMovement(storeID, productID, -5.0, "sale", "INV-200", "Customer sale")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		inv, _ := svc.GetInventory(storeID, productID)
		if inv.Quantity != 5.0 {
			t.Errorf("expected stock quantity to be 5.0, got %f", inv.Quantity)
		}

		// Wait briefly and verify no alerts were sent (since 5.0 > 2.0)
		time.Sleep(50 * time.Millisecond)
		if len(spyPub.GetAlerts()) != 0 {
			t.Errorf("expected no alerts to be published, got %d alerts", len(spyPub.GetAlerts()))
		}
	})

	t.Run("Record stock decrement crossing reorder level threshold triggers alert", func(t *testing.T) {
		// Decrement by 4.0 (resulting stock = 1.0, which is < reorder level 2.0)
		_, err := svc.RecordMovement(storeID, productID, -4.0, "sale", "INV-201", "Customer sale")
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		inv, _ := svc.GetInventory(storeID, productID)
		if inv.Quantity != 1.0 {
			t.Errorf("expected stock quantity to be 1.0, got %f", inv.Quantity)
		}

		// Wait briefly for background goroutine to publish the alert
		time.Sleep(50 * time.Millisecond)
		alerts := spyPub.GetAlerts()
		if len(alerts) != 1 {
			t.Fatalf("expected exactly 1 low stock alert, got %d", len(alerts))
		}

		alert := alerts[0]
		if alert.ProductID != productID.String() {
			t.Errorf("expected product ID %s, got %s", productID, alert.ProductID)
		}
		if alert.SKU != "SKU-FIL-COF" {
			t.Errorf("expected SKU SKU-FIL-COF, got %s", alert.SKU)
		}
		if alert.Quantity != 1.0 {
			t.Errorf("expected reported quantity 1.0, got %f", alert.Quantity)
		}
		if alert.ReorderLevel != 2.0 {
			t.Errorf("expected reported reorder level 2.0, got %f", alert.ReorderLevel)
		}
	})
}
