package restaurant

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrFloorPlanNotFound     = errors.New("floor plan not found")
	ErrTableNotFound         = errors.New("table not found")
	ErrKitchenTicketNotFound = errors.New("kitchen ticket not found")
)

type Repository interface {
	CreateFloorPlan(fp *FloorPlan) error
	GetFloorPlanByID(id uuid.UUID) (*FloorPlan, error)
	ListFloorPlans(storeID uuid.UUID) ([]FloorPlan, error)
	DeleteFloorPlan(id uuid.UUID) error

	CreateTable(t *Table) error
	GetTableByID(id uuid.UUID) (*Table, error)
	ListTables(storeID uuid.UUID) ([]Table, error)
	UpdateTable(t *Table) error
	DeleteTable(id uuid.UUID) error

	CreateKitchenTicket(kt *KitchenTicket) error
	GetKitchenTicketByID(id uuid.UUID) (*KitchenTicket, error)
	ListKitchenTickets(storeID uuid.UUID, status string) ([]KitchenTicket, error)
	UpdateKitchenTicket(kt *KitchenTicket) error
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

// FloorPlan
func (r *gormRepository) CreateFloorPlan(fp *FloorPlan) error {
	return r.db.Create(fp).Error
}

func (r *gormRepository) GetFloorPlanByID(id uuid.UUID) (*FloorPlan, error) {
	var fp FloorPlan
	err := r.db.Preload("Tables").First(&fp, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrFloorPlanNotFound
	}
	return &fp, err
}

func (r *gormRepository) ListFloorPlans(storeID uuid.UUID) ([]FloorPlan, error) {
	var plans []FloorPlan
	err := r.db.Preload("Tables").Where("store_id = ?", storeID).Find(&plans).Error
	return plans, err
}

func (r *gormRepository) DeleteFloorPlan(id uuid.UUID) error {
	return r.db.Delete(&FloorPlan{}, "id = ?", id).Error
}

// Table
func (r *gormRepository) CreateTable(t *Table) error {
	return r.db.Create(t).Error
}

func (r *gormRepository) GetTableByID(id uuid.UUID) (*Table, error) {
	var t Table
	err := r.db.First(&t, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrTableNotFound
	}
	return &t, err
}

func (r *gormRepository) ListTables(storeID uuid.UUID) ([]Table, error) {
	var tables []Table
	err := r.db.Where("store_id = ?", storeID).Find(&tables).Error
	return tables, err
}

func (r *gormRepository) UpdateTable(t *Table) error {
	return r.db.Save(t).Error
}

func (r *gormRepository) DeleteTable(id uuid.UUID) error {
	return r.db.Delete(&Table{}, "id = ?", id).Error
}

// Kitchen Tickets
func (r *gormRepository) CreateKitchenTicket(kt *KitchenTicket) error {
	return r.db.Create(kt).Error
}

func (r *gormRepository) GetKitchenTicketByID(id uuid.UUID) (*KitchenTicket, error) {
	var kt KitchenTicket
	err := r.db.Preload("Items").First(&kt, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrKitchenTicketNotFound
	}
	return &kt, err
}

func (r *gormRepository) ListKitchenTickets(storeID uuid.UUID, status string) ([]KitchenTicket, error) {
	var tickets []KitchenTicket
	query := r.db.Preload("Items").Where("store_id = ?", storeID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Find(&tickets).Error
	return tickets, err
}

func (r *gormRepository) UpdateKitchenTicket(kt *KitchenTicket) error {
	return r.db.Save(kt).Error
}
