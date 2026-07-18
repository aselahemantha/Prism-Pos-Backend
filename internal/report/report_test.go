package report

import (
	"testing"
	"time"

	"prism-pos/internal/catalog"
	"prism-pos/internal/inventory"
	"prism-pos/internal/order"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupReportDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	err = db.AutoMigrate(
		&catalog.Category{},
		&catalog.Product{},
		&catalog.ProductStoreOverride{},
		&inventory.Inventory{},
		&order.Order{},
		&order.OrderItem{},
		&order.Payment{},
	)
	if err != nil {
		t.Fatalf("failed to migrate models: %v", err)
	}

	return db
}

func TestReportService(t *testing.T) {
	db := setupReportDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	storeID := uuid.New()
	companyID := uuid.New()

	// Seed catalog data
	cat1 := catalog.Category{
		Name:      "Beverages",
		CompanyID: companyID,
	}
	cat1.ID = uuid.New()
	db.Create(&cat1)

	prod1 := catalog.Product{
		Name:       "Coca Cola",
		SKU:        "COKE123",
		Price:      2.50,
		CostPrice:  1.00,
		CompanyID:  companyID,
		CategoryID: &cat1.ID,
		Status:     "active",
	}
	prod1.ID = uuid.New()
	db.Create(&prod1)

	prod2 := catalog.Product{
		Name:      "Pepsi",
		SKU:       "PEPSI123",
		Price:     2.00,
		CostPrice: 0.80,
		CompanyID: companyID,
		Status:    "active",
	}
	prod2.ID = uuid.New()
	db.Create(&prod2)

	// Seed Inventory
	db.Create(&inventory.Inventory{
		StoreID:   storeID,
		ProductID: prod1.ID,
		Quantity:  50,
	})
	db.Create(&inventory.Inventory{
		StoreID:   storeID,
		ProductID: prod2.ID,
		Quantity:  30,
	})

	// Seed Store Override for Pepsi
	overridePrice := 2.20
	db.Create(&catalog.ProductStoreOverride{
		StoreID:   storeID,
		ProductID: prod2.ID,
		Price:     &overridePrice,
	})

	// Seed Orders
	now := time.Now()
	order1 := order.Order{
		TerminalID:  uuid.New(),
		UserID:      uuid.New(),
		OrderNumber: "ORD-001",
		Status:      "COMPLETED",
		Subtotal:    4.70,
		TotalAmount: 4.70,
	}
	order1.ID = uuid.New()
	order1.StoreID = storeID
	order1.CreatedAt = now
	db.Create(&order1)

	db.Create(&order.OrderItem{
		OrderID:     order1.ID,
		ProductID:   prod1.ID,
		ProductName: prod1.Name,
		ProductSKU:  prod1.SKU,
		Quantity:    1,
		UnitPrice:   2.50,
		TotalAmount: 2.50,
	})
	db.Create(&order.OrderItem{
		OrderID:     order1.ID,
		ProductID:   prod2.ID,
		ProductName: prod2.Name,
		ProductSKU:  prod2.SKU,
		Quantity:    1,
		UnitPrice:   2.20,
		TotalAmount: 2.20,
	})

	db.Create(&order.Payment{
		OrderID: order1.ID,
		Amount:  4.70,
		Method:  "CASH",
		Status:  "COMPLETED",
	})

	t.Run("Daily Sales Report", func(t *testing.T) {
		start := now.Add(-1 * time.Hour)
		end := now.Add(1 * time.Hour)
		summary, err := svc.GetDailySales(storeID, start, end)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if summary.TotalRevenue != 4.70 {
			t.Errorf("expected revenue 4.70, got %f", summary.TotalRevenue)
		}
		if summary.OrderCount != 1 {
			t.Errorf("expected 1 order, got %d", summary.OrderCount)
		}
		if summary.PaymentsBreakdown["CASH"] != 4.70 {
			t.Errorf("expected 4.70 cash payment, got %f", summary.PaymentsBreakdown["CASH"])
		}
	})

	t.Run("Top Products Report", func(t *testing.T) {
		start := now.Add(-1 * time.Hour)
		end := now.Add(1 * time.Hour)
		list, err := svc.GetTopProducts(storeID, start, end, 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(list) != 2 {
			t.Errorf("expected 2 top products, got %d", len(list))
		}
		if list[0].QuantitySold != 1 {
			t.Errorf("expected quantity sold 1, got %f", list[0].QuantitySold)
		}
	})

	t.Run("Inventory Valuation Report", func(t *testing.T) {
		summary, err := svc.GetInventoryValuation(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Coke: 50 Qty * 2.50 = 125 Retail, 50 * 1.00 = 50 Cost
		// Pepsi: 30 Qty * 2.20 (override) = 66 Retail, 30 * 0.80 = 24 Cost
		// Total: 80 Items. Retail = 191, Cost = 74. Profit = 117
		if summary.TotalItemsInStock != 80 {
			t.Errorf("expected 80 total items, got %f", summary.TotalItemsInStock)
		}
		if summary.TotalRetailValue != 191.0 {
			t.Errorf("expected 191 retail value, got %f", summary.TotalRetailValue)
		}
		if summary.TotalCostValue != 74.0 {
			t.Errorf("expected 74 cost value, got %f", summary.TotalCostValue)
		}
		if summary.PotentialProfit != 117.0 {
			t.Errorf("expected 117 potential profit, got %f", summary.PotentialProfit)
		}

		// Category breakdown
		bevCat, ok := summary.CategoryBreakdown["Beverages"]
		if !ok {
			t.Fatal("expected category Beverages breakdown, got nothing")
		}
		if bevCat.TotalItems != 50 {
			t.Errorf("expected 50 items in beverages category, got %f", bevCat.TotalItems)
		}

		uncat, ok := summary.CategoryBreakdown["Uncategorized"]
		if !ok {
			t.Fatal("expected category Uncategorized breakdown, got nothing")
		}
		if uncat.TotalItems != 30 {
			t.Errorf("expected 30 items in uncategorized category, got %f", uncat.TotalItems)
		}
	})
}
