package terminal

import (
	"errors"

	"prism-pos/internal/core/common"

	"github.com/google/uuid"
)

type Service interface {
	CreateTerminal(storeID uuid.UUID, name string, deviceCode string) (*Terminal, error)
	GetTerminal(id uuid.UUID) (*Terminal, error)
	ListTerminals(storeID uuid.UUID) ([]Terminal, error)
	UpdateTerminal(id uuid.UUID, name string, deviceCode string, status string) (*Terminal, error)
	DeleteTerminal(id uuid.UUID) error
}

type terminalService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &terminalService{repo: repo}
}

func (s *terminalService) CreateTerminal(storeID uuid.UUID, name string, deviceCode string) (*Terminal, error) {
	if name == "" {
		return nil, errors.New("terminal name cannot be empty")
	}
	if deviceCode == "" {
		return nil, errors.New("device code cannot be empty")
	}

	t := &Terminal{
		BaseModel: common.BaseModel{
			StoreID: storeID,
		},
		Name:       name,
		DeviceCode: deviceCode,
		Status:     "active",
	}

	if err := s.repo.Create(t); err != nil {
		return nil, err
	}

	return t, nil
}

func (s *terminalService) GetTerminal(id uuid.UUID) (*Terminal, error) {
	return s.repo.GetByID(id)
}

func (s *terminalService) ListTerminals(storeID uuid.UUID) ([]Terminal, error) {
	return s.repo.ListByStore(storeID)
}

func (s *terminalService) UpdateTerminal(id uuid.UUID, name string, deviceCode string, status string) (*Terminal, error) {
	t, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		t.Name = name
	}
	if deviceCode != "" {
		t.DeviceCode = deviceCode
	}
	if status != "" {
		t.Status = status
	}

	t.SyncVersion++

	if err := s.repo.Update(t); err != nil {
		return nil, err
	}

	return t, nil
}

func (s *terminalService) DeleteTerminal(id uuid.UUID) error {
	return s.repo.Delete(id)
}
