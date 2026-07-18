package terminal

import (
	"time"

	"prism-pos/internal/core/common"
)

// Terminal represents a physical POS terminal device registered to a store
type Terminal struct {
	common.BaseModel
	Name            string     `gorm:"size:255;not null" json:"name"`
	DeviceCode      string     `gorm:"size:100;uniqueIndex;not null" json:"device_code"`
	LastSyncAt      *time.Time `json:"last_sync_at,omitempty"`
	LastSyncVersion int64      `gorm:"default:0" json:"last_sync_version"`
	Status          string     `gorm:"size:50;default:'active'" json:"status"`
}
