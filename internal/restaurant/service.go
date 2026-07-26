package restaurant

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	CreateFloorPlan(storeID uuid.UUID, name string) (*FloorPlan, error)
	GetFloorPlan(id uuid.UUID) (*FloorPlan, error)
	ListFloorPlans(storeID uuid.UUID) ([]FloorPlan, error)
	DeleteFloorPlan(id uuid.UUID) error

	CreateTable(storeID uuid.UUID, floorPlanID uuid.UUID, name string, capacity int) (*Table, error)
	UpdateTableStatus(id uuid.UUID, status string) (*Table, error)
	ListTables(storeID uuid.UUID) ([]Table, error)
	DeleteTable(id uuid.UUID) error

	CreateKitchenTicket(storeID uuid.UUID, orderID uuid.UUID, ticketNumber string, items []KitchenTicketItem) (*KitchenTicket, error)
	UpdateKitchenTicketStatus(id uuid.UUID, status string) (*KitchenTicket, error)
	ListKitchenTickets(storeID uuid.UUID, status string) ([]KitchenTicket, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// FloorPlan
func (s *service) CreateFloorPlan(storeID uuid.UUID, name string) (*FloorPlan, error) {
	if name == "" {
		return nil, errors.New("floor plan name cannot be empty")
	}

	fp := &FloorPlan{
		Name: name,
	}
	fp.StoreID = storeID

	if err := s.repo.CreateFloorPlan(fp); err != nil {
		return nil, err
	}
	return fp, nil
}

func (s *service) GetFloorPlan(id uuid.UUID) (*FloorPlan, error) {
	return s.repo.GetFloorPlanByID(id)
}

func (s *service) ListFloorPlans(storeID uuid.UUID) ([]FloorPlan, error) {
	return s.repo.ListFloorPlans(storeID)
}

func (s *service) DeleteFloorPlan(id uuid.UUID) error {
	return s.repo.DeleteFloorPlan(id)
}

// Table
func (s *service) CreateTable(storeID uuid.UUID, floorPlanID uuid.UUID, name string, capacity int) (*Table, error) {
	if name == "" {
		return nil, errors.New("table name cannot be empty")
	}
	if capacity <= 0 {
		return nil, errors.New("table capacity must be greater than zero")
	}

	// Verify floor plan exists
	_, err := s.repo.GetFloorPlanByID(floorPlanID)
	if err != nil {
		return nil, err
	}

	t := &Table{
		FloorPlanID: floorPlanID,
		Name:        name,
		Capacity:    capacity,
		Status:      "EMPTY",
	}
	t.StoreID = storeID

	if err := s.repo.CreateTable(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *service) UpdateTableStatus(id uuid.UUID, status string) (*Table, error) {
	t, err := s.repo.GetTableByID(id)
	if err != nil {
		return nil, err
	}

	switch status {
	case "EMPTY", "OCCUPIED", "RESERVED":
		t.Status = status
	default:
		return nil, errors.New("invalid table status")
	}

	t.SyncVersion++

	if err := s.repo.UpdateTable(t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *service) ListTables(storeID uuid.UUID) ([]Table, error) {
	return s.repo.ListTables(storeID)
}

func (s *service) DeleteTable(id uuid.UUID) error {
	return s.repo.DeleteTable(id)
}

// Kitchen Tickets
func (s *service) CreateKitchenTicket(storeID uuid.UUID, orderID uuid.UUID, ticketNumber string, items []KitchenTicketItem) (*KitchenTicket, error) {
	if orderID == uuid.Nil {
		return nil, errors.New("order ID is required")
	}
	if len(items) == 0 {
		return nil, errors.New("kitchen ticket must contain at least one item")
	}

	kt := &KitchenTicket{
		OrderID:      orderID,
		TicketNumber: ticketNumber,
		Status:       "PENDING",
		Items:        items,
	}
	kt.StoreID = storeID

	if err := s.repo.CreateKitchenTicket(kt); err != nil {
		return nil, err
	}
	return kt, nil
}

func (s *service) UpdateKitchenTicketStatus(id uuid.UUID, status string) (*KitchenTicket, error) {
	kt, err := s.repo.GetKitchenTicketByID(id)
	if err != nil {
		return nil, err
	}

	switch status {
	case "PENDING", "COOKING", "READY", "SERVED":
		kt.Status = status
		// Propagate status to items
		for i := range kt.Items {
			kt.Items[i].Status = status
			kt.Items[i].UpdatedAt = time.Now()
		}
	default:
		return nil, errors.New("invalid kitchen ticket status")
	}

	kt.SyncVersion++

	if err := s.repo.UpdateKitchenTicket(kt); err != nil {
		return nil, err
	}
	return kt, nil
}

func (s *service) ListKitchenTickets(storeID uuid.UUID, status string) ([]KitchenTicket, error) {
	return s.repo.ListKitchenTickets(storeID, status)
}
