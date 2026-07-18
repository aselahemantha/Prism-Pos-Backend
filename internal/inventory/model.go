package inventory

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Inventory tracks stock levels and thresholds for a product in a specific store
type Inventory struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	StoreID      uuid.UUID      `gorm:"type:uuid;uniqueIndex:idx_store_product_inv;not null" json:"store_id"`
	ProductID    uuid.UUID      `gorm:"type:uuid;uniqueIndex:idx_store_product_inv;not null" json:"product_id"`
	Quantity     float64        `gorm:"type:numeric(10,3);default:0.0;not null" json:"quantity"`
	ReorderLevel float64        `gorm:"type:numeric(10,3);default:0.0;not null" json:"reorder_level"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	SyncVersion  int64          `gorm:"default:0;index" json:"sync_version"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (i *Inventory) BeforeCreate(tx *gorm.DB) error {
	if i.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		i.ID = id
	}
	return nil
}

// StockMovement logs increments, decrements, adjustments, or damage audits
type StockMovement struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	StoreID     uuid.UUID      `gorm:"type:uuid;index;not null" json:"store_id"`
	ProductID   uuid.UUID      `gorm:"type:uuid;index;not null" json:"product_id"`
	Quantity    float64        `gorm:"type:numeric(10,3);not null" json:"quantity"`
	Type        string         `gorm:"size:50;not null" json:"type"` // e.g. "receive", "sale", "adjustment", "return", "damage"
	ReferenceID string         `gorm:"size:255" json:"reference_id,omitempty"`
	Reason      string         `gorm:"type:text" json:"reason,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	SyncVersion int64          `gorm:"default:0;index" json:"sync_version"`
}

// BeforeCreate hook generates a UUID v7 if one isn't already assigned
func (m *StockMovement) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		m.ID = id
	}
	return nil
}
