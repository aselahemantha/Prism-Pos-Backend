package store

import (
	"time"

	"prism-pos/internal/core/common"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Store represents a branch/location under a company
type Store struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	CompanyID   uuid.UUID      `gorm:"type:uuid;index;not null" json:"company_id"`
	Name        string         `gorm:"size:255;not null" json:"name"`
	Address     string         `gorm:"type:text" json:"address,omitempty"`
	Phone       string         `gorm:"size:50" json:"phone,omitempty"`
	Status      string         `gorm:"size:50;default:'active'" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	SyncVersion int64          `gorm:"default:0;index" json:"sync_version"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (s *Store) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		s.ID = id
	}
	return nil
}

// StoreSetting represents a store's default tax rates, receipt templates, and currency
type StoreSetting struct {
	common.BaseModel
	TaxRateDefault float64 `gorm:"type:numeric(5,2);default:0.0;not null" json:"tax_rate_default"`
	ReceiptHeader  string  `gorm:"type:text" json:"receipt_header,omitempty"`
	ReceiptFooter  string  `gorm:"type:text" json:"receipt_footer,omitempty"`
	ReceiptLogoURL string  `gorm:"size:1024" json:"receipt_logo_url,omitempty"`
	Currency       string  `gorm:"size:10;default:'USD';not null" json:"currency"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (s *StoreSetting) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		s.ID = id
	}
	return nil
}

// StoreModule maps active modules to a specific store
type StoreModule struct {
	common.BaseModel
	StoreID   uuid.UUID `gorm:"type:uuid;uniqueIndex:idx_store_module;not null" json:"store_id"`
	ModuleKey string    `gorm:"size:100;uniqueIndex:idx_store_module;not null" json:"module_key"` // e.g. "retail", "restaurant"
	IsActive  bool      `gorm:"default:true;not null" json:"is_active"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (sm *StoreModule) BeforeCreate(tx *gorm.DB) error {
	if sm.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		sm.ID = id
	}
	return nil
}
