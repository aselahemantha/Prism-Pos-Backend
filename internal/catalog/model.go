package catalog

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Category represents a hierarchical product category taxonomy scoped by Company
type Category struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CompanyID   uuid.UUID      `gorm:"type:uuid;index;not null" json:"company_id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	Description string         `gorm:"type:text" json:"description,omitempty"`
	ParentID    *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	SyncVersion int64          `gorm:"default:0;index" json:"sync_version"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		c.ID = id
	}
	return nil
}

// Product represents a master catalog item scoped by Company
type Product struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CompanyID   uuid.UUID      `gorm:"type:uuid;index;not null" json:"company_id"`
	CategoryID  *uuid.UUID     `gorm:"type:uuid;index" json:"category_id,omitempty"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	SKU         string         `gorm:"size:100;uniqueIndex;not null" json:"sku"`
	Barcode     string         `gorm:"size:100;index" json:"barcode,omitempty"`
	Description string         `gorm:"type:text" json:"description,omitempty"`
	Price       float64        `gorm:"type:numeric(10,2);not null" json:"price"`
	CostPrice   float64        `gorm:"type:numeric(10,2)" json:"cost_price,omitempty"`
	TaxRate     float64        `gorm:"type:numeric(5,2);default:0.0" json:"tax_rate"`
	Status      string         `gorm:"size:50;default:'active'" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	SyncVersion int64          `gorm:"default:0;index" json:"sync_version"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		p.ID = id
	}
	return nil
}

// ProductStoreOverride allows overriding price, tax, and availability for a specific store branch
type ProductStoreOverride struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	StoreID     uuid.UUID      `gorm:"type:uuid;uniqueIndex:idx_store_product;not null" json:"store_id"`
	ProductID   uuid.UUID      `gorm:"type:uuid;uniqueIndex:idx_store_product;not null" json:"product_id"`
	Price       *float64       `gorm:"type:numeric(10,2)" json:"price,omitempty"`
	TaxRate     *float64       `gorm:"type:numeric(5,2)" json:"tax_rate,omitempty"`
	IsAvailable *bool          `gorm:"default:true" json:"is_available,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	SyncVersion int64          `gorm:"default:0;index" json:"sync_version"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (o *ProductStoreOverride) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		o.ID = id
	}
	return nil
}

// ProductResponse matches API output which resolves active store level overrides
type ProductResponse struct {
	Product
	ActivePrice       float64 `json:"active_price"`
	ActiveTaxRate     float64 `json:"active_tax_rate"`
	ActiveIsAvailable bool    `json:"active_is_available"`
	IsOverridden      bool    `json:"is_overridden"`
}
