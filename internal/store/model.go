package store

import (
	"time"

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
