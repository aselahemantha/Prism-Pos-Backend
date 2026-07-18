package sync

import (
	"time"

	"github.com/google/uuid"
)

// DeviceSyncAudit records auditing information for terminal sync requests
type DeviceSyncAudit struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	StoreID         uuid.UUID `gorm:"type:uuid;index;not null" json:"store_id"`
	TerminalID      uuid.UUID `gorm:"type:uuid;index;not null" json:"terminal_id"`
	SyncType        string    `gorm:"size:50;not null" json:"sync_type"` // "pull" or "push"
	LastSyncVersion int64     `json:"last_sync_version"`
	NewSyncVersion  int64     `json:"new_sync_version"`
	RecordsPulled   int       `json:"records_pulled"`
	RecordsPushed   int       `json:"records_pushed"`
	Status          string    `gorm:"size:50;not null" json:"status"` // "success" or "error"
	ErrorMessage    string    `gorm:"type:text" json:"error_message,omitempty"`
	LatencyMs       int64     `json:"latency_ms"`
	CreatedAt       time.Time `json:"created_at"`
}
