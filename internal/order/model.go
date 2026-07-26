package order

import (
	"time"

	"prism-pos/internal/core/common"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Order status constants
const (
	StatusDraft     = "DRAFT"
	StatusActive    = "ACTIVE"
	StatusParked    = "PARKED"
	StatusCompleted = "COMPLETED"
	StatusVoided    = "VOIDED"
)

// Order represents a sales order
type Order struct {
	common.BaseModel
	TerminalID     uuid.UUID   `gorm:"type:uuid;index;not null" json:"terminal_id"`
	UserID         uuid.UUID   `gorm:"type:uuid;index;not null" json:"user_id"` // Cashier ID
	CustomerID     *uuid.UUID  `gorm:"type:uuid;index" json:"customer_id,omitempty"`
	OrderNumber    string      `gorm:"size:100;uniqueIndex;not null" json:"order_number"`
	Status         string      `gorm:"size:50;default:'ACTIVE';index" json:"status"`
	Subtotal       float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"subtotal"`
	DiscountType   string      `gorm:"size:50;default:''" json:"discount_type"` // "percentage", "flat" or ""
	DiscountValue  float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"discount_value"`
	DiscountAmount float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"discount_amount"`
	TaxAmount      float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"tax_amount"`
	TotalAmount    float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"total_amount"`
	PaidAmount     float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"paid_amount"`
	ChangeAmount   float64     `gorm:"type:numeric(10,2);default:0.0;not null" json:"change_amount"`
	Notes          string      `gorm:"type:text" json:"notes,omitempty"`
	ReceiptURL     string      `gorm:"size:1024" json:"receipt_url,omitempty"`
	Items          []OrderItem `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"items"`
	Payments       []Payment   `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"payments"`

	// Restaurant extensions
	TableID       *uuid.UUID `gorm:"type:uuid;index" json:"table_id,omitempty"`
	ServiceCharge float64    `gorm:"type:numeric(10,2);default:0.0;not null" json:"service_charge"`
	TipsAmount    float64    `gorm:"type:numeric(10,2);default:0.0;not null" json:"tips_amount"`
	GuestCount    int        `gorm:"default:0;not null" json:"guest_count"`
}

// OrderItem represents a line item in an order
type OrderItem struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID        uuid.UUID      `gorm:"type:uuid;index;not null" json:"order_id"`
	ProductID      uuid.UUID      `gorm:"type:uuid;index;not null" json:"product_id"`
	ProductName    string         `gorm:"size:255;not null" json:"product_name"`
	ProductSKU     string         `gorm:"size:100;not null" json:"product_sku"`
	Quantity       float64        `gorm:"type:numeric(10,3);default:1.0;not null" json:"quantity"`
	UnitPrice      float64        `gorm:"type:numeric(10,2);default:0.0;not null" json:"unit_price"`
	DiscountType   string         `gorm:"size:50;default:''" json:"discount_type"` // "percentage", "flat" or ""
	DiscountValue  float64        `gorm:"type:numeric(10,2);default:0.0;not null" json:"discount_value"`
	DiscountAmount float64        `gorm:"type:numeric(10,2);default:0.0;not null" json:"discount_amount"`
	TaxRate        float64        `gorm:"type:numeric(5,2);default:0.0;not null" json:"tax_rate"`
	TaxAmount      float64        `gorm:"type:numeric(10,2);default:0.0;not null" json:"tax_amount"`
	Subtotal       float64        `gorm:"type:numeric(10,2);default:0.0;not null" json:"subtotal"`
	TotalAmount    float64        `gorm:"type:numeric(10,2);default:0.0;not null" json:"total_amount"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook generates a UUID v7 for OrderItem
func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		oi.ID = id
	}
	return nil
}

// Payment represents a transaction payment against an order
type Payment struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID   uuid.UUID      `gorm:"type:uuid;index;not null" json:"order_id"`
	Amount    float64        `gorm:"type:numeric(10,2);not null" json:"amount"`
	Method    string         `gorm:"size:50;not null" json:"method"` // e.g. "CASH", "CARD"
	Status    string         `gorm:"size:50;default:'COMPLETED';index" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook generates a UUID v7 for Payment
func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		p.ID = id
	}
	return nil
}
