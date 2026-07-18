package crm

import (
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupCRMDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}

	err = db.AutoMigrate(&Customer{})
	if err != nil {
		t.Fatalf("failed to migrate models: %v", err)
	}

	return db
}

func TestCRMService(t *testing.T) {
	db := setupCRMDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	companyID := uuid.New()
	storeID := uuid.New()

	var customerID uuid.UUID

	t.Run("Create customer", func(t *testing.T) {
		cust, err := svc.CreateCustomer(companyID, storeID, "John Doe", "john@example.com", "1234567890")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cust.Name != "John Doe" {
			t.Errorf("expected name John Doe, got %s", cust.Name)
		}
		if cust.LoyaltyPoints != 0 {
			t.Errorf("expected initial loyalty points 0, got %d", cust.LoyaltyPoints)
		}
		if cust.LoyaltyTier != "BRONZE" {
			t.Errorf("expected initial tier BRONZE, got %s", cust.LoyaltyTier)
		}
		customerID = cust.ID
	})

	t.Run("Get customer", func(t *testing.T) {
		cust, err := svc.GetCustomer(customerID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cust.Name != "John Doe" {
			t.Errorf("expected name John Doe, got %s", cust.Name)
		}
	})

	t.Run("List customers by company", func(t *testing.T) {
		list, err := svc.ListCustomers(companyID, "Doe")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 1 {
			t.Errorf("expected 1 customer, got %d", len(list))
		}

		// Non-matching search
		list, err = svc.ListCustomers(companyID, "Jane")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 0 {
			t.Errorf("expected 0 customers, got %d", len(list))
		}
	})

	t.Run("Update customer profile and loyalty tier", func(t *testing.T) {
		points := 150
		updated, err := svc.UpdateCustomer(customerID, "Johnathan Doe", "johnathan@example.com", "0987654321", &points)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if updated.Name != "Johnathan Doe" {
			t.Errorf("expected name Johnathan Doe, got %s", updated.Name)
		}
		if updated.LoyaltyPoints != 150 {
			t.Errorf("expected points 150, got %d", updated.LoyaltyPoints)
		}
		if updated.LoyaltyTier != "SILVER" {
			t.Errorf("expected tier SILVER, got %s", updated.LoyaltyTier)
		}

		// Upgrade to Gold
		pointsGold := 600
		updatedGold, err := svc.UpdateCustomer(customerID, "", "", "", &pointsGold)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if updatedGold.LoyaltyTier != "GOLD" {
			t.Errorf("expected tier GOLD, got %s", updatedGold.LoyaltyTier)
		}
	})

	t.Run("Delete customer", func(t *testing.T) {
		err := svc.DeleteCustomer(customerID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		_, err = svc.GetCustomer(customerID)
		if err == nil {
			t.Fatal("expected error finding deleted customer, got nil")
		}
	})
}
