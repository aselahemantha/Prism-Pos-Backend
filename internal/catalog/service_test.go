package catalog

import (
	"testing"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test SQLite in-memory db: %v", err)
	}

	// Migrate models
	err = db.AutoMigrate(&Category{}, &Product{}, &ProductStoreOverride{})
	if err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}

	return db
}

func TestCategoryService(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	companyID := uuid.New()

	t.Run("Create Category successfully", func(t *testing.T) {
		cat, err := svc.CreateCategory(companyID, "Beverages", "Drinks and Soda", nil)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if cat.Name != "Beverages" {
			t.Errorf("expected Beverages, got %s", cat.Name)
		}
		if cat.CompanyID != companyID {
			t.Errorf("expected companyID %s, got %s", companyID, cat.CompanyID)
		}
	})

	t.Run("Create Category validation failure - empty name", func(t *testing.T) {
		_, err := svc.CreateCategory(companyID, "", "No Name", nil)
		if err == nil {
			t.Fatal("expected validation error for empty name, got nil")
		}
	})

	t.Run("Create Category with hierarchical ParentID", func(t *testing.T) {
		parent, _ := svc.CreateCategory(companyID, "Food", "Edibles", nil)
		parentID := parent.ID

		child, err := svc.CreateCategory(companyID, "Snacks", "Light food", &parentID)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if child.ParentID == nil || *child.ParentID != parentID {
			t.Errorf("expected parent ID %v, got %v", parentID, child.ParentID)
		}
	})

	t.Run("Create Category with non-existent ParentID", func(t *testing.T) {
		fakeParentID := uuid.New()
		_, err := svc.CreateCategory(companyID, "InvalidChild", "No Parent", &fakeParentID)
		if err == nil {
			t.Fatal("expected error for non-existent parent, got nil")
		}
	})
}

func TestProductServiceAndOverrides(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRepository(db)
	svc := NewService(repo)

	companyID := uuid.New()
	storeID := uuid.New()

	var productID uuid.UUID

	t.Run("Create Product successfully", func(t *testing.T) {
		prod, err := svc.CreateProduct(companyID, nil, "Espresso", "SKU-ESP", "BAR-ESP", "Strong Coffee", 3.50, 1.20, 8.0)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if prod.Name != "Espresso" {
			t.Errorf("expected Espresso, got %s", prod.Name)
		}
		if prod.Price != 3.50 {
			t.Errorf("expected 3.50, got %f", prod.Price)
		}
		productID = prod.ID
	})

	t.Run("Create Product validation failure - negative price", func(t *testing.T) {
		_, err := svc.CreateProduct(companyID, nil, "Negative Coffee", "SKU-NEG", "", "", -1.0, 0, 0)
		if err == nil {
			t.Fatal("expected validation error for negative price, got nil")
		}
	})

	t.Run("Add Store Override for Product price and tax", func(t *testing.T) {
		overridePrice := 4.20
		overrideTax := 10.0
		isAvailable := true

		override, err := svc.UpsertOverride(storeID, productID, &overridePrice, &overrideTax, &isAvailable)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if override.Price == nil || *override.Price != overridePrice {
			t.Errorf("expected overridden price to be 4.20, got %v", override.Price)
		}

		// Retrieve product with store override context
		response, err := svc.GetProductWithOverride(productID, storeID)
		if err != nil {
			t.Fatalf("expected no error getting product with override: %v", err)
		}
		if !response.IsOverridden {
			t.Error("expected IsOverridden to be true")
		}
		if response.ActivePrice != 4.20 {
			t.Errorf("expected active price to be 4.20, got %f", response.ActivePrice)
		}
		if response.ActiveTaxRate != 10.0 {
			t.Errorf("expected active tax rate to be 10.0, got %f", response.ActiveTaxRate)
		}
		if response.Price != 3.50 {
			t.Errorf("expected base product price to remain 3.50, got %f", response.Price)
		}
	})

	t.Run("Delete Store Override and check fallback", func(t *testing.T) {
		err := svc.DeleteOverride(storeID, productID)
		if err != nil {
			t.Fatalf("expected no error deleting override: %v", err)
		}

		// Retrieve product again and confirm fallback to base values
		response, err := svc.GetProductWithOverride(productID, storeID)
		if err != nil {
			t.Fatalf("expected no error: %v", err)
		}
		if response.IsOverridden {
			t.Error("expected IsOverridden to be false after override deletion")
		}
		if response.ActivePrice != 3.50 {
			t.Errorf("expected active price to fallback to base price 3.50, got %f", response.ActivePrice)
		}
	})
}
