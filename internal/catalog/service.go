package catalog

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	// Category Service
	CreateCategory(companyID uuid.UUID, name string, description string, parentID *uuid.UUID) (*Category, error)
	GetCategory(id uuid.UUID) (*Category, error)
	ListCategories(companyID uuid.UUID) ([]Category, error)
	UpdateCategory(id uuid.UUID, name string, description string, parentID *uuid.UUID) (*Category, error)
	DeleteCategory(id uuid.UUID) error

	// Product Service
	CreateProduct(companyID uuid.UUID, categoryID *uuid.UUID, name string, sku string, barcode string, description string, price float64, costPrice float64, taxRate float64) (*Product, error)
	GetProduct(id uuid.UUID) (*Product, error)
	GetProductWithOverride(id uuid.UUID, storeID uuid.UUID) (*ProductResponse, error)
	ListProducts(companyID uuid.UUID, storeID *uuid.UUID) (interface{}, error)
	UpdateProduct(id uuid.UUID, categoryID *uuid.UUID, name string, sku string, barcode string, description string, price *float64, costPrice *float64, taxRate *float64, status string) (*Product, error)
	DeleteProduct(id uuid.UUID) error

	// ProductStoreOverride Service
	UpsertOverride(storeID uuid.UUID, productID uuid.UUID, price *float64, taxRate *float64, isAvailable *bool) (*ProductStoreOverride, error)
	DeleteOverride(storeID uuid.UUID, productID uuid.UUID) error
}

type catalogService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &catalogService{repo: repo}
}

// Category Service Implementations

func (s *catalogService) CreateCategory(companyID uuid.UUID, name string, description string, parentID *uuid.UUID) (*Category, error) {
	if name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	if parentID != nil && *parentID != uuid.Nil {
		parent, err := s.repo.GetCategoryByID(*parentID)
		if err != nil {
			return nil, errors.New("parent category not found")
		}
		if parent.CompanyID != companyID {
			return nil, errors.New("parent category must belong to the same company")
		}
	}

	cat := &Category{
		CompanyID:   companyID,
		Name:        name,
		Description: description,
		ParentID:    parentID,
		SyncVersion: 1,
	}

	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *catalogService) GetCategory(id uuid.UUID) (*Category, error) {
	return s.repo.GetCategoryByID(id)
}

func (s *catalogService) ListCategories(companyID uuid.UUID) ([]Category, error) {
	return s.repo.ListCategories(companyID)
}

func (s *catalogService) UpdateCategory(id uuid.UUID, name string, description string, parentID *uuid.UUID) (*Category, error) {
	cat, err := s.repo.GetCategoryByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		cat.Name = name
	}
	cat.Description = description

	if parentID != nil {
		if *parentID == uuid.Nil {
			cat.ParentID = nil
		} else {
			if *parentID == id {
				return nil, errors.New("category cannot be its own parent")
			}
			parent, err := s.repo.GetCategoryByID(*parentID)
			if err != nil {
				return nil, errors.New("parent category not found")
			}
			if parent.CompanyID != cat.CompanyID {
				return nil, errors.New("parent category must belong to the same company")
			}
			cat.ParentID = parentID
		}
	}

	cat.SyncVersion++

	if err := s.repo.UpdateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *catalogService) DeleteCategory(id uuid.UUID) error {
	return s.repo.DeleteCategory(id)
}

// Product Service Implementations

func (s *catalogService) CreateProduct(companyID uuid.UUID, categoryID *uuid.UUID, name string, sku string, barcode string, description string, price float64, costPrice float64, taxRate float64) (*Product, error) {
	if name == "" {
		return nil, errors.New("product name cannot be empty")
	}
	if sku == "" {
		return nil, errors.New("product SKU cannot be empty")
	}
	if price < 0 {
		return nil, errors.New("product price cannot be negative")
	}

	if categoryID != nil && *categoryID != uuid.Nil {
		cat, err := s.repo.GetCategoryByID(*categoryID)
		if err != nil {
			return nil, errors.New("category not found")
		}
		if cat.CompanyID != companyID {
			return nil, errors.New("category must belong to the same company")
		}
	}

	prod := &Product{
		CompanyID:   companyID,
		CategoryID:  categoryID,
		Name:        name,
		SKU:         sku,
		Barcode:     barcode,
		Description: description,
		Price:       price,
		CostPrice:   costPrice,
		TaxRate:     taxRate,
		Status:      "active",
		SyncVersion: 1,
	}

	if err := s.repo.CreateProduct(prod); err != nil {
		return nil, err
	}
	return prod, nil
}

func (s *catalogService) GetProduct(id uuid.UUID) (*Product, error) {
	return s.repo.GetProductByID(id)
}

func (s *catalogService) GetProductWithOverride(id uuid.UUID, storeID uuid.UUID) (*ProductResponse, error) {
	return s.repo.GetProductByIDWithOverride(id, storeID)
}

func (s *catalogService) ListProducts(companyID uuid.UUID, storeID *uuid.UUID) (interface{}, error) {
	if storeID != nil && *storeID != uuid.Nil {
		return s.repo.ListProductsWithOverride(companyID, *storeID)
	}
	return s.repo.ListProducts(companyID)
}

func (s *catalogService) UpdateProduct(id uuid.UUID, categoryID *uuid.UUID, name string, sku string, barcode string, description string, price *float64, costPrice *float64, taxRate *float64, status string) (*Product, error) {
	prod, err := s.repo.GetProductByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		prod.Name = name
	}
	if sku != "" {
		prod.SKU = sku
	}
	if barcode != "" {
		prod.Barcode = barcode
	}
	if description != "" {
		prod.Description = description
	}
	if price != nil {
		if *price < 0 {
			return nil, errors.New("product price cannot be negative")
		}
		prod.Price = *price
	}
	if costPrice != nil {
		prod.CostPrice = *costPrice
	}
	if taxRate != nil {
		prod.TaxRate = *taxRate
	}
	if status != "" {
		prod.Status = status
	}

	if categoryID != nil {
		if *categoryID == uuid.Nil {
			prod.CategoryID = nil
		} else {
			cat, err := s.repo.GetCategoryByID(*categoryID)
			if err != nil {
				return nil, errors.New("category not found")
			}
			if cat.CompanyID != prod.CompanyID {
				return nil, errors.New("category must belong to the same company")
			}
			prod.CategoryID = categoryID
		}
	}

	prod.SyncVersion++

	if err := s.repo.UpdateProduct(prod); err != nil {
		return nil, err
	}
	return prod, nil
}

func (s *catalogService) DeleteProduct(id uuid.UUID) error {
	return s.repo.DeleteProduct(id)
}

// ProductStoreOverride Service Implementations

func (s *catalogService) UpsertOverride(storeID uuid.UUID, productID uuid.UUID, price *float64, taxRate *float64, isAvailable *bool) (*ProductStoreOverride, error) {
	// First, check that the product exists
	_, err := s.repo.GetProductByID(productID)
	if err != nil {
		return nil, err
	}

	override, err := s.repo.GetOverride(storeID, productID)
	if err != nil {
		if errors.Is(err, ErrOverrideNotFound) {
			// Create new
			override = &ProductStoreOverride{
				StoreID:     storeID,
				ProductID:   productID,
				Price:       price,
				TaxRate:     taxRate,
				IsAvailable: isAvailable,
				SyncVersion: 1,
			}
		} else {
			return nil, err
		}
	} else {
		// Update existing
		if price != nil {
			override.Price = price
		}
		if taxRate != nil {
			override.TaxRate = taxRate
		}
		if isAvailable != nil {
			override.IsAvailable = isAvailable
		}
		override.SyncVersion++
	}

	// Double-check if deleted_at was set (e.g. from previous soft delete), clear it
	override.DeletedAt = gorm.DeletedAt{}

	// Let's verify override company limits if any (store belongs to same company as product? yes)
	// That validation is handled when validating store belongs to user company in Middleware.

	if err := s.repo.UpsertOverride(override); err != nil {
		return nil, err
	}
	return override, nil
}

func (s *catalogService) DeleteOverride(storeID uuid.UUID, productID uuid.UUID) error {
	// First, check if it exists
	_, err := s.repo.GetOverride(storeID, productID)
	if err != nil {
		return err
	}
	return s.repo.DeleteOverride(storeID, productID)
}
