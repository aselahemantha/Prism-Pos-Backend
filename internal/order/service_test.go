package order

import (
	"math"
	"sync"
	"testing"

	"prism-pos/internal/auth"
	"prism-pos/internal/catalog"
	"prism-pos/internal/inventory"
	"prism-pos/internal/store"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Spy uploader
type testSpyUploader struct {
	mu      sync.Mutex
	uploads map[string][]byte
}

func (u *testSpyUploader) UploadReceipt(orderID string, pdfBytes []byte) (string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.uploads[orderID] = pdfBytes
	return "https://mock-s3.example.com/receipts/" + orderID + ".pdf", nil
}

// Spy publisher
type testSpyPublisher struct {
	mu     sync.Mutex
	events []OrderCompletedEvent
}

func (p *testSpyPublisher) PublishOrderCompleted(event OrderCompletedEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
	return nil
}

type mockQueuePublisher struct{}

func (mq *mockQueuePublisher) PublishAlert(payload inventory.StockAlertPayload) error {
	return nil
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test SQLite in-memory db: %v", err)
	}

	err = db.AutoMigrate(
		&Order{},
		&OrderItem{},
		&Payment{},
		&catalog.Product{},
		&catalog.ProductStoreOverride{},
		&inventory.Inventory{},
		&inventory.StockMovement{},
		&store.Store{},
		&auth.User{},
	)
	if err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	var tables []string
	db.Raw("SELECT name FROM sqlite_master WHERE type='table'").Scan(&tables)
	t.Logf("Migrated tables: %v", tables)

	return db
}

func TestOrderService(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)

	invRepo := inventory.NewRepository(db)

	spyUploader := &testSpyUploader{uploads: make(map[string][]byte)}
	spyPublisher := &testSpyPublisher{}

	svc := NewService(repo, invRepo, &mockQueuePublisher{}, spyUploader, spyPublisher)

	storeID := uuid.New()
	userID := uuid.New()
	terminalID := uuid.New()

	// Seed products
	prod1 := catalog.Product{
		ID:        uuid.New(),
		CompanyID: uuid.New(),
		Name:      "Cappuccino",
		SKU:       "SKU-CAP-01",
		Price:     4.50,
		TaxRate:   10.0,
		Status:    "active",
	}
	prod2 := catalog.Product{
		ID:        uuid.New(),
		CompanyID: prod1.CompanyID,
		Name:      "Croissant",
		SKU:       "SKU-CRO-02",
		Price:     3.00,
		TaxRate:   5.0,
		Status:    "active",
	}
	if err := db.Create(&prod1).Error; err != nil {
		t.Fatalf("failed to seed product 1: %v", err)
	}
	if err := db.Create(&prod2).Error; err != nil {
		t.Fatalf("failed to seed product 2: %v", err)
	}

	// Seed product override for prod2 in this store (price 3.50, tax 8.0)
	overridePrice := 3.50
	overrideTax := 8.0
	override := catalog.ProductStoreOverride{
		StoreID:   storeID,
		ProductID: prod2.ID,
		Price:     &overridePrice,
		TaxRate:   &overrideTax,
	}
	if err := db.Create(&override).Error; err != nil {
		t.Fatalf("failed to seed product override: %v", err)
	}

	// Seed inventory for prod1 and prod2
	inv1 := inventory.Inventory{
		StoreID:      storeID,
		ProductID:    prod1.ID,
		Quantity:     10.0,
		ReorderLevel: 2.0,
	}
	inv2 := inventory.Inventory{
		StoreID:      storeID,
		ProductID:    prod2.ID,
		Quantity:     5.0,
		ReorderLevel: 1.0,
	}
	if err := db.Create(&inv1).Error; err != nil {
		t.Fatalf("failed to seed inventory 1: %v", err)
	}
	if err := db.Create(&inv2).Error; err != nil {
		t.Fatalf("failed to seed inventory 2: %v", err)
	}

	var activeOrderID uuid.UUID

	t.Run("Create active order with overriding product price and tax", func(t *testing.T) {
		input := CreateOrderInput{
			TerminalID: terminalID,
			Notes:      "First POS order",
			Items: []CreateOrderItemInput{
				{
					ProductID:     prod1.ID,
					Quantity:      2.0,
					DiscountType:  "percentage",
					DiscountValue: 10.0, // 10% off
				},
				{
					ProductID:     prod2.ID,
					Quantity:      1.0,
					DiscountType:  "flat",
					DiscountValue: 0.50, // 50 cents off
				},
			},
		}

		ord, err := svc.CreateOrder(storeID, userID, input)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		activeOrderID = ord.ID

		if ord.Status != StatusActive {
			t.Errorf("expected status %s, got %s", StatusActive, ord.Status)
		}

		// Verify calculations
		// Prod1: Qty 2.0, Price 4.50. Subtotal = 9.0. Discount = 0.90 (10%). Taxable = 8.10. Tax (10%) = 0.81. Total = 8.91
		// Prod2: Qty 1.0, Price 3.50 (overridden). Subtotal = 3.50. Discount = 0.50. Taxable = 3.00. Tax (8% overridden) = 0.24. Total = 3.24
		// Order Subtotal = 8.91 + 3.24 = 12.15
		// Order total = 12.15
		if math.Abs(ord.Subtotal-12.15) > 0.001 {
			t.Errorf("expected order subtotal 12.15, got %f", ord.Subtotal)
		}
		if math.Abs(ord.TotalAmount-12.15) > 0.001 {
			t.Errorf("expected order total 12.15, got %f", ord.TotalAmount)
		}

		if len(ord.Items) != 2 {
			t.Fatalf("expected 2 items, got %d", len(ord.Items))
		}
	})

	t.Run("Park active order", func(t *testing.T) {
		ord, err := svc.ParkOrder(storeID, activeOrderID)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if ord.Status != StatusParked {
			t.Errorf("expected status PARKED, got %s", ord.Status)
		}
	})

	t.Run("Resume parked order", func(t *testing.T) {
		ord, err := svc.ResumeOrder(storeID, activeOrderID)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if ord.Status != StatusActive {
			t.Errorf("expected status ACTIVE, got %s", ord.Status)
		}
	})

	t.Run("Update active order with order-level discount", func(t *testing.T) {
		input := CreateOrderInput{
			TerminalID:    terminalID,
			Notes:         "Updated notes",
			DiscountType:  "flat",
			DiscountValue: 2.15, // order-level discount
			Items: []CreateOrderItemInput{
				{
					ProductID: prod1.ID,
					Quantity:  1.0, // Reduced quantity
				},
			},
		}

		ord, err := svc.UpdateOrder(storeID, activeOrderID, input)
		if err != nil {
			t.Fatalf("expected no error updating order: %v", err)
		}

		// Prod1: Qty 1.0, Price 4.50. Subtotal = 4.50. Taxable = 4.50. Tax (10%) = 0.45. Total = 4.95
		// Order Subtotal = 4.95
		// Order Discount = 2.15 (flat)
		// Order Total = 4.95 - 2.15 = 2.80
		if math.Abs(ord.Subtotal-4.95) > 0.001 {
			t.Errorf("expected order subtotal 4.95, got %f", ord.Subtotal)
		}
		if math.Abs(ord.TotalAmount-2.80) > 0.001 {
			t.Errorf("expected order total 2.80, got %f", ord.TotalAmount)
		}
		if len(ord.Items) != 1 {
			t.Errorf("expected 1 item, got %d", len(ord.Items))
		}
	})

	t.Run("Process payment and complete order checkout", func(t *testing.T) {
		// Try partial payment first
		ord, pay, err := svc.ProcessPayment(storeID, activeOrderID, PaymentInput{
			Amount: 1.00,
			Method: "CASH",
		})
		if err != nil {
			t.Fatalf("expected no error on partial payment: %v", err)
		}
		if ord.Status != StatusActive {
			t.Errorf("expected order status to remain ACTIVE, got %s", ord.Status)
		}
		if pay.Amount != 1.00 {
			t.Errorf("expected payment amount 1.00, got %f", pay.Amount)
		}

		// Process final payment (1.00 already paid, need 1.80, paying 2.00 cash)
		ord, pay, err = svc.ProcessPayment(storeID, activeOrderID, PaymentInput{
			Amount: 2.00,
			Method: "CASH",
		})
		if err != nil {
			t.Fatalf("expected no error on checkout payment: %v", err)
		}
		if ord.Status != StatusCompleted {
			t.Errorf("expected order status to be COMPLETED, got %s", ord.Status)
		}
		if math.Abs(ord.PaidAmount-3.00) > 0.001 {
			t.Errorf("expected total paid 3.00, got %f", ord.PaidAmount)
		}
		if math.Abs(ord.ChangeAmount-0.20) > 0.001 {
			t.Errorf("expected change 0.20, got %f", ord.ChangeAmount)
		}

		// Verify inventory deduction (Prod1 stock should go from 10.0 -> 9.0)
		inv, err := invRepo.GetInventory(storeID, prod1.ID)
		if err != nil {
			t.Fatalf("failed to fetch inventory: %v", err)
		}
		if inv.Quantity != 9.0 {
			t.Errorf("expected stock quantity to be 9.0, got %f", inv.Quantity)
		}

		// Verify receipt was generated/uploaded
		spyUploader.mu.Lock()
		pdfBytes, uploaded := spyUploader.uploads[ord.ID.String()]
		spyUploader.mu.Unlock()
		if !uploaded || len(pdfBytes) == 0 {
			t.Error("expected PDF receipt to be uploaded")
		}

		// Verify SQS completed event was sent
		spyPublisher.mu.Lock()
		hasEvent := len(spyPublisher.events) == 1
		spyPublisher.mu.Unlock()
		if !hasEvent {
			t.Error("expected 1 order completion event to be published")
		}
	})

	t.Run("Reject updating completed order", func(t *testing.T) {
		input := CreateOrderInput{
			TerminalID: terminalID,
			Items: []CreateOrderItemInput{
				{ProductID: prod1.ID, Quantity: 1.0},
			},
		}
		_, err := svc.UpdateOrder(storeID, activeOrderID, input)
		if err == nil {
			t.Error("expected error trying to update a completed order")
		}
	})

	t.Run("Void completed order restores inventory", func(t *testing.T) {
		ord, err := svc.VoidOrder(storeID, activeOrderID)
		if err != nil {
			t.Fatalf("expected no error voiding order: %v", err)
		}
		if ord.Status != StatusVoided {
			t.Errorf("expected status VOIDED, got %s", ord.Status)
		}

		// Check database payments status
		var pay Payment
		if err := db.Where("order_id = ?", activeOrderID).First(&pay).Error; err != nil {
			t.Fatalf("failed to query payments: %v", err)
		}
		if pay.Status != "REFUNDED" {
			t.Errorf("expected payment status REFUNDED, got %s", pay.Status)
		}

		// Verify stock was returned (Prod1 stock should go back from 9.0 -> 10.0)
		inv, _ := invRepo.GetInventory(storeID, prod1.ID)
		if inv.Quantity != 10.0 {
			t.Errorf("expected stock quantity restored to 10.0, got %f", inv.Quantity)
		}
	})
}
