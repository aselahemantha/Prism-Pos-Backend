package crm

import (
	"errors"

	"github.com/google/uuid"
)

type Service interface {
	CreateCustomer(companyID uuid.UUID, storeID uuid.UUID, name string, email string, phone string) (*Customer, error)
	GetCustomer(id uuid.UUID) (*Customer, error)
	ListCustomers(companyID uuid.UUID, search string) ([]Customer, error)
	UpdateCustomer(id uuid.UUID, name string, email string, phone string, loyaltyPoints *int) (*Customer, error)
	DeleteCustomer(id uuid.UUID) error
}

type crmService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &crmService{repo: repo}
}

func (s *crmService) CreateCustomer(companyID uuid.UUID, storeID uuid.UUID, name string, email string, phone string) (*Customer, error) {
	if name == "" {
		return nil, errors.New("customer name cannot be empty")
	}

	cust := &Customer{
		CompanyID:     companyID,
		Name:          name,
		Email:         email,
		Phone:         phone,
		LoyaltyPoints: 0,
		LoyaltyTier:   "BRONZE",
	}
	cust.StoreID = storeID
	cust.SyncVersion = 1

	if err := s.repo.Create(cust); err != nil {
		return nil, err
	}

	return cust, nil
}

func (s *crmService) GetCustomer(id uuid.UUID) (*Customer, error) {
	return s.repo.GetByID(id)
}

func (s *crmService) ListCustomers(companyID uuid.UUID, search string) ([]Customer, error) {
	return s.repo.ListByCompany(companyID, search)
}

func (s *crmService) UpdateCustomer(id uuid.UUID, name string, email string, phone string, loyaltyPoints *int) (*Customer, error) {
	cust, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		cust.Name = name
	}
	if email != "" {
		cust.Email = email
	}
	if phone != "" {
		cust.Phone = phone
	}
	if loyaltyPoints != nil {
		cust.LoyaltyPoints = *loyaltyPoints
		cust.LoyaltyTier = calculateTier(cust.LoyaltyPoints)
	}

	cust.SyncVersion++

	if err := s.repo.Update(cust); err != nil {
		return nil, err
	}

	return cust, nil
}

func (s *crmService) DeleteCustomer(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func calculateTier(points int) string {
	if points >= 500 {
		return "GOLD"
	}
	if points >= 100 {
		return "SILVER"
	}
	return "BRONZE"
}
