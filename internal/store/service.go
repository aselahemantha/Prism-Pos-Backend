package store

import (
	"errors"

	"github.com/google/uuid"
)

type Service interface {
	CreateStore(companyID uuid.UUID, name string, address string, phone string) (*Store, error)
	GetStore(id uuid.UUID) (*Store, error)
	ListStores(companyID uuid.UUID) ([]Store, error)
	UpdateStore(id uuid.UUID, name string, address string, phone string, status string) (*Store, error)
	DeleteStore(id uuid.UUID) error
}

type storeService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &storeService{repo: repo}
}

func (s *storeService) CreateStore(companyID uuid.UUID, name string, address string, phone string) (*Store, error) {
	if name == "" {
		return nil, errors.New("store name cannot be empty")
	}

	st := &Store{
		CompanyID: companyID,
		Name:      name,
		Address:   address,
		Phone:     phone,
		Status:    "active",
	}

	if err := s.repo.Create(st); err != nil {
		return nil, err
	}

	return st, nil
}

func (s *storeService) GetStore(id uuid.UUID) (*Store, error) {
	return s.repo.GetByID(id)
}

func (s *storeService) ListStores(companyID uuid.UUID) ([]Store, error) {
	return s.repo.ListByCompany(companyID)
}

func (s *storeService) UpdateStore(id uuid.UUID, name string, address string, phone string, status string) (*Store, error) {
	st, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		st.Name = name
	}
	if address != "" {
		st.Address = address
	}
	if phone != "" {
		st.Phone = phone
	}
	if status != "" {
		st.Status = status
	}

	st.SyncVersion++

	if err := s.repo.Update(st); err != nil {
		return nil, err
	}

	return st, nil
}

func (s *storeService) DeleteStore(id uuid.UUID) error {
	return s.repo.Delete(id)
}
