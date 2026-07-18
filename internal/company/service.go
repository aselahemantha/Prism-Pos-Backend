package company

import (
	"errors"

	"github.com/google/uuid"
)

type Service interface {
	CreateCompany(name string) (*Company, error)
	GetCompany(id uuid.UUID) (*Company, error)
	UpdateCompany(id uuid.UUID, name string, status string) (*Company, error)
	DeleteCompany(id uuid.UUID) error
	ListCompanies() ([]Company, error)
}

type companyService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &companyService{repo: repo}
}

func (s *companyService) CreateCompany(name string) (*Company, error) {
	if name == "" {
		return nil, errors.New("company name cannot be empty")
	}

	comp := &Company{
		Name:   name,
		Status: "active",
	}

	if err := s.repo.Create(comp); err != nil {
		return nil, err
	}

	return comp, nil
}

func (s *companyService) GetCompany(id uuid.UUID) (*Company, error) {
	return s.repo.GetByID(id)
}

func (s *companyService) UpdateCompany(id uuid.UUID, name string, status string) (*Company, error) {
	comp, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		comp.Name = name
	}
	if status != "" {
		comp.Status = status
	}

	// Increment sync version on update
	comp.SyncVersion++

	if err := s.repo.Update(comp); err != nil {
		return nil, err
	}

	return comp, nil
}

func (s *companyService) DeleteCompany(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *companyService) ListCompanies() ([]Company, error) {
	return s.repo.List()
}
