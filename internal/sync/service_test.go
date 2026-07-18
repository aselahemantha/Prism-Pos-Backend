package sync

import (
	"testing"

	"prism-pos/internal/auth"
	"prism-pos/internal/catalog"
	"prism-pos/internal/inventory"
	"prism-pos/internal/order"
	"prism-pos/internal/store"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type mockQueuePublisher struct{}

func (m *mockQueuePublisher) PublishAlert(payload inventory.StockAlertPayload) error {
	return nil
}

type mockOrderEventPublisher struct {
	events []order.OrderCompletedEvent
}

func (m *mockOrderEventPublisher) PublishOrderCompleted(event order.OrderCompletedEvent) error {
	m.events = append(m.events, event)
	return nil
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test SQLite in-memory db: %v", err)
	}

	err = db.AutoMigrate(
		&DeviceSyncAudit{},
		&catalog.Category{},
		&catalog.Product{},
		&catalog.ProductStoreOverride{},
		&inventory.Inventory{},
		&inventory.StockMovement{},
		&order.Order{},
		&order.OrderItem{},
		&order.Payment{},
		&store.Store{},
		&auth.User{},
	)
	if err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return db
}

func TestSyncService_Pull(t *testing.T) {
	db := setupTestDB(t)

	companyID := uuid.New()
	storeID := uuid.New()
	terminalID := uuid.New()

	// Seed database with test entities
	cat := catalog.Category{
		ID:          uuid.New(),
		CompanyID:   companyID,
		Name:        "Cat A",
		SyncVersion: 1,
	}
	db.Create(&cat)

	prod := catalog.Product{
		ID:          uuid.New(),
		CompanyID:   companyID,
		Name:        "Prod A",
		SKU:         "SKU-A",
		SyncVersion: 2,
	}
	db.Create(&prod)

	override := catalog.ProductStoreOverride{
		ID:          uuid.New(),
		StoreID:     storeID,
		ProductID:   prod.ID,
		SyncVersion: 3,
	}
	db.Create(&override)

	inv := inventory.Inventory{
		ID:          uuid.New(),
		StoreID:     storeID,
		ProductID:   prod.ID,
		Quantity:    10.0,
		SyncVersion: 4,
	}
	db.Create(&inv)

	ord := order.Order{
		TerminalID:  terminalID,
		OrderNumber: "ORD-001",
		Status:      "ACTIVE",
	}
	ord.ID = uuid.New()
	ord.StoreID = storeID
	ord.SyncVersion = 5
	db.Create(&ord)

	syncRepo := NewRepository(db)
	invRepo := inventory.NewRepository(db)
	svc := NewService(syncRepo, invRepo, &mockQueuePublisher{}, &mockOrderEventPublisher{})

	// Pull since 0
	res, err := svc.Pull(storeID, companyID, terminalID, 0)
	if err != nil {
		t.Fatalf("Pull failed: %v", err)
	}

	if len(res.Categories) != 1 || res.Categories[0].Name != "Cat A" {
		t.Errorf("expected 1 category, got: %d", len(res.Categories))
	}
	if len(res.Products) != 1 || res.Products[0].Name != "Prod A" {
		t.Errorf("expected 1 product, got: %d", len(res.Products))
	}
	if len(res.Overrides) != 1 {
		t.Errorf("expected 1 override, got: %d", len(res.Overrides))
	}
	if len(res.Inventory) != 1 {
		t.Errorf("expected 1 inventory, got: %d", len(res.Inventory))
	}
	if len(res.Orders) != 1 {
		t.Errorf("expected 1 order, got: %d", len(res.Orders))
	}
	if res.LastSyncVersion != 5 {
		t.Errorf("expected LastSyncVersion to be 5, got %d", res.LastSyncVersion)
	}

	// Pull since 3
	res2, err := svc.Pull(storeID, companyID, terminalID, 3)
	if err != nil {
		t.Fatalf("Pull failed: %v", err)
	}
	if len(res2.Categories) != 0 {
		t.Errorf("expected 0 categories, got: %d", len(res2.Categories))
	}
	if len(res2.Products) != 0 {
		t.Errorf("expected 0 products, got: %d", len(res2.Products))
	}
	if len(res2.Overrides) != 0 {
		t.Errorf("expected 0 overrides, got: %d", len(res2.Overrides))
	}
	if len(res2.Inventory) != 1 {
		t.Errorf("expected 1 inventory, got: %d", len(res2.Inventory))
	}
	if len(res2.Orders) != 1 {
		t.Errorf("expected 1 order, got: %d", len(res2.Orders))
	}

	// Verify Audit Log
	var audits []DeviceSyncAudit
	db.Order("created_at asc").Find(&audits)
	if len(audits) != 2 {
		t.Fatalf("expected 2 audit logs, got %d", len(audits))
	}
	if audits[0].SyncType != "pull" || audits[0].RecordsPulled != 5 {
		t.Errorf("invalid pull audit data: %+v", audits[0])
	}
}

func TestSyncService_Push(t *testing.T) {
	db := setupTestDB(t)

	storeID := uuid.New()
	userID := uuid.New()
	terminalID := uuid.New()
	productID := uuid.New()

	// Setup master catalog product and store inventory
	prod := catalog.Product{
		ID:     productID,
		Name:   "Snickers",
		SKU:    "SNICKERS-BAR",
		Price:  2.50,
		Status: "active",
	}
	db.Create(&prod)

	inv := inventory.Inventory{
		ID:           uuid.New(),
		StoreID:      storeID,
		ProductID:    productID,
		Quantity:     10.0,
		ReorderLevel: 2.0,
	}
	db.Create(&inv)

	syncRepo := NewRepository(db)
	invRepo := inventory.NewRepository(db)
	eventPublisher := &mockOrderEventPublisher{}
	svc := NewService(syncRepo, invRepo, &mockQueuePublisher{}, eventPublisher)

	// Create request
	orderID := uuid.New()
	req := PushRequest{
		Orders: []order.Order{
			{
				TerminalID:  terminalID,
				UserID:      userID,
				OrderNumber: "ORD-TEST-001",
				Status:      order.StatusCompleted,
				Subtotal:    5.0,
				TotalAmount: 5.0,
				PaidAmount:  5.0,
				Items: []order.OrderItem{
					{
						ID:          uuid.New(),
						ProductID:   productID,
						ProductName: "Snickers",
						ProductSKU:  "SNICKERS-BAR",
						Quantity:    2.0,
						UnitPrice:   2.50,
						Subtotal:    5.0,
						TotalAmount: 5.0,
					},
				},
				Payments: []order.Payment{
					{
						ID:     uuid.New(),
						Amount: 5.0,
						Method: "CASH",
						Status: "COMPLETED",
					},
				},
			},
		},
	}
	req.Orders[0].ID = orderID
	req.Orders[0].StoreID = storeID

	// Push completed order (new order)
	pushedCount, err := svc.Push(storeID, userID, terminalID, req)
	if err != nil {
		t.Fatalf("Push failed: %v", err)
	}

	if pushedCount != 1 {
		t.Errorf("expected 1 record pushed, got: %d", pushedCount)
	}

	// Verify order was saved on server
	var ord order.Order
	if err := db.Preload("Items").Preload("Payments").First(&ord, "id = ?", orderID).Error; err != nil {
		t.Fatalf("failed to find order: %v", err)
	}
	if ord.Status != order.StatusCompleted || len(ord.Items) != 1 || len(ord.Payments) != 1 {
		t.Errorf("order details mismatch: %+v", ord)
	}

	// Verify inventory was adjusted (10.0 - 2.0 = 8.0)
	var updatedInv inventory.Inventory
	if err := db.First(&updatedInv, "store_id = ? AND product_id = ?", storeID, productID).Error; err != nil {
		t.Fatalf("failed to find inventory: %v", err)
	}
	if updatedInv.Quantity != 8.0 {
		t.Errorf("expected inventory to be 8.0, got %f", updatedInv.Quantity)
	}

	// Verify stock movement
	var moves []inventory.StockMovement
	db.Find(&moves)
	if len(moves) != 1 || moves[0].Quantity != -2.0 {
		t.Errorf("invalid stock movements recorded: %+v", moves)
	}

	// Verify order completed event was published
	if len(eventPublisher.events) != 1 || eventPublisher.events[0].OrderID != orderID.String() {
		t.Errorf("expected 1 order completed event, got: %d", len(eventPublisher.events))
	}

	// Verify audit log
	var audits []DeviceSyncAudit
	db.Find(&audits)
	if len(audits) != 1 || audits[0].RecordsPushed != 1 || audits[0].Status != "success" {
		t.Errorf("invalid audit logging: %+v", audits)
	}
}

func TestSyncService_Push_ConflictClientWinsAndIdempotency(t *testing.T) {
	db := setupTestDB(t)

	storeID := uuid.New()
	userID := uuid.New()
	terminalID := uuid.New()
	productID := uuid.New()

	// Setup inventory
	inv := inventory.Inventory{
		ID:           uuid.New(),
		StoreID:      storeID,
		ProductID:    productID,
		Quantity:     20.0,
		ReorderLevel: 2.0,
	}
	db.Create(&inv)

	syncRepo := NewRepository(db)
	invRepo := inventory.NewRepository(db)
	svc := NewService(syncRepo, invRepo, &mockQueuePublisher{}, &mockOrderEventPublisher{})

	// 1. Create a DRAFT order on server
	orderID := uuid.New()
	existingOrd := order.Order{
		TerminalID:  terminalID,
		UserID:      userID,
		OrderNumber: "ORD-DRAFT-123",
		Status:      order.StatusDraft,
		Subtotal:    10.0,
		TotalAmount: 10.0,
		Items: []order.OrderItem{
			{
				ID:          uuid.New(),
				ProductID:   productID,
				ProductName: "Old Name",
				ProductSKU:  "OLD-SKU",
				Quantity:    4.0,
				UnitPrice:   2.50,
				Subtotal:    10.0,
				TotalAmount: 10.0,
			},
		},
	}
	existingOrd.ID = orderID
	existingOrd.StoreID = storeID
	existingOrd.SyncVersion = 1

	for i := range existingOrd.Items {
		existingOrd.Items[i].OrderID = orderID
	}
	db.Create(&existingOrd)

	// 2. Client pushes COMPLETED version of same order (Conflict scenario: client wins)
	pushedOrd := order.Order{
		TerminalID:  terminalID,
		UserID:      userID,
		OrderNumber: "ORD-DRAFT-123",
		Status:      order.StatusCompleted,
		Subtotal:    10.0,
		TotalAmount: 10.0,
		PaidAmount:  10.0,
		Notes:       "Updated Notes",
		Items: []order.OrderItem{
			{
				ID:          uuid.New(),
				ProductID:   productID,
				ProductName: "New Name",
				ProductSKU:  "NEW-SKU",
				Quantity:    4.0,
				UnitPrice:   2.50,
				Subtotal:    10.0,
				TotalAmount: 10.0,
			},
		},
		Payments: []order.Payment{
			{
				ID:     uuid.New(),
				Amount: 10.0,
				Method: "CARD",
				Status: "COMPLETED",
			},
		},
	}
	pushedOrd.ID = orderID
	pushedOrd.StoreID = storeID

	req := PushRequest{
		Orders: []order.Order{pushedOrd},
	}

	_, err := svc.Push(storeID, userID, terminalID, req)
	if err != nil {
		t.Fatalf("Push failed: %v", err)
	}

	// Verify order was updated with client version (client wins)
	var ord order.Order
	if err := db.Preload("Items").Preload("Payments").First(&ord, "id = ?", orderID).Error; err != nil {
		t.Fatalf("failed to find order: %v", err)
	}
	if ord.Status != order.StatusCompleted || ord.Notes != "Updated Notes" || len(ord.Items) != 1 || ord.Items[0].ProductName != "New Name" {
		t.Errorf("order details mismatch after conflict update: %+v", ord)
	}
	if ord.SyncVersion != 2 {
		t.Errorf("expected order SyncVersion to be incremented to 2, got %d", ord.SyncVersion)
	}

	// Verify inventory was adjusted (20.0 - 4.0 = 16.0)
	var updatedInv inventory.Inventory
	db.First(&updatedInv, "store_id = ? AND product_id = ?", storeID, productID)
	if updatedInv.Quantity != 16.0 {
		t.Errorf("expected inventory to be 16.0, got %f", updatedInv.Quantity)
	}

	// 3. Test Idempotency: push the exact same completed order again
	_, err = svc.Push(storeID, userID, terminalID, req)
	if err != nil {
		t.Fatalf("Push failed: %v", err)
	}

	// Verify inventory is STILL 16.0 (not decremented again)
	db.First(&updatedInv, "store_id = ? AND product_id = ?", storeID, productID)
	if updatedInv.Quantity != 16.0 {
		t.Errorf("inventory double decremented! expected 16.0, got %f", updatedInv.Quantity)
	}
}
