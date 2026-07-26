package restaurant

import (
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	err = db.AutoMigrate(&FloorPlan{}, &Table{}, &KitchenTicket{}, &KitchenTicketItem{})
	if err != nil {
		t.Fatalf("failed to migrate models: %v", err)
	}

	return db
}

func TestRestaurantFlows(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	storeID := uuid.New()

	t.Run("Create and List Floor Plans", func(t *testing.T) {
		fp, err := svc.CreateFloorPlan(storeID, "Main Hall")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if fp.Name != "Main Hall" {
			t.Errorf("expected floor plan name 'Main Hall', got %s", fp.Name)
		}

		plans, err := svc.ListFloorPlans(storeID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(plans) != 1 {
			t.Errorf("expected 1 floor plan, got %d", len(plans))
		}
		if plans[0].Name != "Main Hall" {
			t.Errorf("retrieved name mismatch: %s", plans[0].Name)
		}
	})

	t.Run("Create and Update Tables", func(t *testing.T) {
		plans, _ := svc.ListFloorPlans(storeID)
		floorPlanID := plans[0].ID

		table, err := svc.CreateTable(storeID, floorPlanID, "Table 1", 4)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if table.Name != "Table 1" || table.Capacity != 4 || table.Status != "EMPTY" {
			t.Errorf("unexpected table fields: %+v", table)
		}

		// Update Table Status
		updated, err := svc.UpdateTableStatus(table.ID, "OCCUPIED")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if updated.Status != "OCCUPIED" {
			t.Errorf("expected status OCCUPIED, got %s", updated.Status)
		}

		// Validate database record
		dbTable, err := repo.GetTableByID(table.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dbTable.Status != "OCCUPIED" {
			t.Errorf("database record status mismatch: %s", dbTable.Status)
		}
	})

	t.Run("Create and Complete Kitchen Tickets", func(t *testing.T) {
		orderID := uuid.New()
		items := []KitchenTicketItem{
			{
				ProductID:   uuid.New(),
				ProductName: "Cheeseburger",
				Quantity:    2.0,
				Status:      "PENDING",
			},
			{
				ProductID:   uuid.New(),
				ProductName: "French Fries",
				Quantity:    1.0,
				Status:      "PENDING",
			},
		}

		ticket, err := svc.CreateKitchenTicket(storeID, orderID, "KOT-101", items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ticket.TicketNumber != "KOT-101" || ticket.Status != "PENDING" {
			t.Errorf("unexpected ticket fields: %+v", ticket)
		}
		if len(ticket.Items) != 2 {
			t.Errorf("expected 2 ticket items, got %d", len(ticket.Items))
		}

		// Cook ticket
		updated, err := svc.UpdateKitchenTicketStatus(ticket.ID, "COOKING")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if updated.Status != "COOKING" {
			t.Errorf("expected ticket status COOKING, got %s", updated.Status)
		}
		for _, item := range updated.Items {
			if item.Status != "COOKING" {
				t.Errorf("expected item status COOKING, got %s", item.Status)
			}
		}
	})
}
