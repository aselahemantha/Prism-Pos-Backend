package restaurant

import (
	"time"

	"prism-pos/internal/core/common"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FloorPlan represents a dining section or area in a restaurant (e.g. Main Hall, Garden)
type FloorPlan struct {
	common.BaseModel
	Name   string  `gorm:"size:100;not null" json:"name"`
	Tables []Table `gorm:"foreignKey:FloorPlanID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"tables,omitempty"`
}

// Table represents a dining table in a floor plan
type Table struct {
	common.BaseModel
	FloorPlanID uuid.UUID `gorm:"type:uuid;index;not null" json:"floor_plan_id"`
	Name        string    `gorm:"size:100;not null" json:"name"`
	Capacity    int       `gorm:"default:4;not null" json:"capacity"`
	Status      string    `gorm:"size:50;default:'EMPTY';index" json:"status"` // EMPTY, OCCUPIED, RESERVED
}

// KitchenTicket represents a kitchen order ticket (KOT) directed to kitchen staff
type KitchenTicket struct {
	common.BaseModel
	OrderID      uuid.UUID           `gorm:"type:uuid;index;not null" json:"order_id"`
	TicketNumber string              `gorm:"size:100;not null" json:"ticket_number"`
	Status       string              `gorm:"size:50;default:'PENDING';index" json:"status"` // PENDING, COOKING, READY, SERVED
	Items        []KitchenTicketItem `gorm:"foreignKey:KitchenTicketID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"items"`
}

// KitchenTicketItem represents a specific dish or drink in a kitchen ticket
type KitchenTicketItem struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	KitchenTicketID uuid.UUID      `gorm:"type:uuid;index;not null" json:"kitchen_ticket_id"`
	ProductID       uuid.UUID      `gorm:"type:uuid;index;not null" json:"product_id"`
	ProductName     string         `gorm:"size:255;not null" json:"product_name"`
	Quantity        float64        `gorm:"type:numeric(10,3);default:1.0;not null" json:"quantity"`
	Notes           string         `gorm:"type:text" json:"notes,omitempty"`
	Status          string         `gorm:"size:50;default:'PENDING';index" json:"status"` // PENDING, COOKING, READY, SERVED
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook generates a UUID v7 for KitchenTicketItem
func (ki *KitchenTicketItem) BeforeCreate(tx *gorm.DB) error {
	if ki.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		ki.ID = id
	}
	return nil
}
