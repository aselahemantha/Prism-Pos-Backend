package catalog

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrProductNotFound  = errors.New("product not found")
	ErrOverrideNotFound = errors.New("override not found")
)

type Repository interface {
	// Category operations
	CreateCategory(cat *Category) error
	GetCategoryByID(id uuid.UUID) (*Category, error)
	ListCategories(companyID uuid.UUID) ([]Category, error)
	UpdateCategory(cat *Category) error
	DeleteCategory(id uuid.UUID) error

	// Product operations
	CreateProduct(prod *Product) error
	GetProductByID(id uuid.UUID) (*Product, error)
	GetProductByIDWithOverride(id uuid.UUID, storeID uuid.UUID) (*ProductResponse, error)
	ListProducts(companyID uuid.UUID) ([]Product, error)
	ListProductsWithOverride(companyID uuid.UUID, storeID uuid.UUID) ([]ProductResponse, error)
	UpdateProduct(prod *Product) error
	DeleteProduct(id uuid.UUID) error

	// ProductStoreOverride operations
	UpsertOverride(override *ProductStoreOverride) error
	GetOverride(storeID uuid.UUID, productID uuid.UUID) (*ProductStoreOverride, error)
	DeleteOverride(storeID uuid.UUID, productID uuid.UUID) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

// Category Repository Methods

func (r *gormRepository) CreateCategory(cat *Category) error {
	return r.db.Create(cat).Error
}

func (r *gormRepository) GetCategoryByID(id uuid.UUID) (*Category, error) {
	var cat Category
	err := r.db.First(&cat, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCategoryNotFound
	}
	return &cat, err
}

func (r *gormRepository) ListCategories(companyID uuid.UUID) ([]Category, error) {
	var categories []Category
	err := r.db.Where("company_id = ?", companyID).Find(&categories).Error
	return categories, err
}

func (r *gormRepository) UpdateCategory(cat *Category) error {
	return r.db.Save(cat).Error
}

func (r *gormRepository) DeleteCategory(id uuid.UUID) error {
	return r.db.Delete(&Category{}, "id = ?", id).Error
}

// Product Repository Methods

func (r *gormRepository) CreateProduct(prod *Product) error {
	return r.db.Create(prod).Error
}

func (r *gormRepository) GetProductByID(id uuid.UUID) (*Product, error) {
	var prod Product
	err := r.db.First(&prod, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}
	return &prod, err
}

// FlatProductRow facilitates SQL scan mapping
type flatProductRow struct {
	ID                uuid.UUID
	CompanyID         uuid.UUID
	CategoryID        *uuid.UUID
	Name              string
	SKU               string
	Barcode           string
	Description       string
	Price             float64
	CostPrice         float64
	TaxRate           float64
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	SyncVersion       int64
	ActivePrice       float64
	ActiveTaxRate     float64
	ActiveIsAvailable bool
	IsOverridden      bool
}

func (r *gormRepository) GetProductByIDWithOverride(id uuid.UUID, storeID uuid.UUID) (*ProductResponse, error) {
	var row flatProductRow
	err := r.db.Table("products").
		Select("products.*, "+
			"COALESCE(o.price, products.price) as active_price, "+
			"COALESCE(o.tax_rate, products.tax_rate) as active_tax_rate, "+
			"COALESCE(o.is_available, true) as active_is_available, "+
			"CASE WHEN o.id IS NOT NULL THEN true ELSE false END as is_overridden").
		Joins("LEFT JOIN product_store_overrides o ON o.product_id = products.id AND o.store_id = ? AND o.deleted_at IS NULL", storeID).
		Where("products.id = ? AND products.deleted_at IS NULL", id).
		Scan(&row).Error

	if err != nil {
		return nil, err
	}
	if row.ID == uuid.Nil {
		return nil, ErrProductNotFound
	}

	return &ProductResponse{
		Product: Product{
			ID:          row.ID,
			CompanyID:   row.CompanyID,
			CategoryID:  row.CategoryID,
			Name:        row.Name,
			SKU:         row.SKU,
			Barcode:     row.Barcode,
			Description: row.Description,
			Price:       row.Price,
			CostPrice:   row.CostPrice,
			TaxRate:     row.TaxRate,
			Status:      row.Status,
			CreatedAt:   row.CreatedAt,
			UpdatedAt:   row.UpdatedAt,
			SyncVersion: row.SyncVersion,
		},
		ActivePrice:       row.ActivePrice,
		ActiveTaxRate:     row.ActiveTaxRate,
		ActiveIsAvailable: row.ActiveIsAvailable,
		IsOverridden:      row.IsOverridden,
	}, nil
}

func (r *gormRepository) ListProducts(companyID uuid.UUID) ([]Product, error) {
	var products []Product
	err := r.db.Where("company_id = ?", companyID).Find(&products).Error
	return products, err
}

func (r *gormRepository) ListProductsWithOverride(companyID uuid.UUID, storeID uuid.UUID) ([]ProductResponse, error) {
	var rows []flatProductRow
	err := r.db.Table("products").
		Select("products.*, "+
			"COALESCE(o.price, products.price) as active_price, "+
			"COALESCE(o.tax_rate, products.tax_rate) as active_tax_rate, "+
			"COALESCE(o.is_available, true) as active_is_available, "+
			"CASE WHEN o.id IS NOT NULL THEN true ELSE false END as is_overridden").
		Joins("LEFT JOIN product_store_overrides o ON o.product_id = products.id AND o.store_id = ? AND o.deleted_at IS NULL", storeID).
		Where("products.company_id = ? AND products.deleted_at IS NULL", companyID).
		Scan(&rows).Error

	if err != nil {
		return nil, err
	}

	responses := make([]ProductResponse, len(rows))
	for i, row := range rows {
		responses[i] = ProductResponse{
			Product: Product{
				ID:          row.ID,
				CompanyID:   row.CompanyID,
				CategoryID:  row.CategoryID,
				Name:        row.Name,
				SKU:         row.SKU,
				Barcode:     row.Barcode,
				Description: row.Description,
				Price:       row.Price,
				CostPrice:   row.CostPrice,
				TaxRate:     row.TaxRate,
				Status:      row.Status,
				CreatedAt:   row.CreatedAt,
				UpdatedAt:   row.UpdatedAt,
				SyncVersion: row.SyncVersion,
			},
			ActivePrice:       row.ActivePrice,
			ActiveTaxRate:     row.ActiveTaxRate,
			ActiveIsAvailable: row.ActiveIsAvailable,
			IsOverridden:      row.IsOverridden,
		}
	}
	return responses, nil
}

func (r *gormRepository) UpdateProduct(prod *Product) error {
	return r.db.Save(prod).Error
}

func (r *gormRepository) DeleteProduct(id uuid.UUID) error {
	return r.db.Delete(&Product{}, "id = ?", id).Error
}

// ProductStoreOverride Repository Methods

func (r *gormRepository) UpsertOverride(override *ProductStoreOverride) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "store_id"}, {Name: "product_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"price", "tax_rate", "is_available", "sync_version", "updated_at", "deleted_at"}),
	}).Create(override).Error
}

func (r *gormRepository) GetOverride(storeID uuid.UUID, productID uuid.UUID) (*ProductStoreOverride, error) {
	var override ProductStoreOverride
	err := r.db.First(&override, "store_id = ? AND product_id = ?", storeID, productID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOverrideNotFound
	}
	return &override, err
}

func (r *gormRepository) DeleteOverride(storeID uuid.UUID, productID uuid.UUID) error {
	// Hard delete the override, or soft delete?
	// Let's soft delete to preserve synch checkpoint capability if needed, or hard delete since overrides are simple config.
	// BaseModel includes soft delete. So we should soft delete.
	return r.db.Where("store_id = ? AND product_id = ?", storeID, productID).Delete(&ProductStoreOverride{}).Error
}
