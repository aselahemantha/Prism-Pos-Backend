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
	GetSettings(storeID uuid.UUID) (*StoreSetting, error)
	UpdateSettings(storeID uuid.UUID, taxRateDefault float64, receiptHeader string, receiptFooter string, receiptLogoURL string, currency string) (*StoreSetting, error)
	ListModules(storeID uuid.UUID) ([]StoreModule, error)
	UpdateModule(storeID uuid.UUID, moduleKey string, isActive bool) (*StoreModule, error)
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

func (s *storeService) GetSettings(storeID uuid.UUID) (*StoreSetting, error) {
	settings, err := s.repo.GetSettings(storeID)
	if err != nil {
		// If not found, return default settings (don't save yet, or save and return)
		// Let's create and save default settings
		defaultSettings := &StoreSetting{
			TaxRateDefault: 0.0,
			Currency:       "USD",
		}
		defaultSettings.StoreID = storeID
		defaultSettings.SyncVersion = 1

		if err := s.repo.UpsertSettings(defaultSettings); err != nil {
			return nil, err
		}
		return defaultSettings, nil
	}
	return settings, nil
}

func (s *storeService) UpdateSettings(storeID uuid.UUID, taxRateDefault float64, receiptHeader string, receiptFooter string, receiptLogoURL string, currency string) (*StoreSetting, error) {
	settings, err := s.repo.GetSettings(storeID)
	if err != nil {
		settings = &StoreSetting{
			TaxRateDefault: taxRateDefault,
			ReceiptHeader:  receiptHeader,
			ReceiptFooter:  receiptFooter,
			ReceiptLogoURL: receiptLogoURL,
			Currency:       currency,
		}
		settings.StoreID = storeID
		settings.SyncVersion = 1
	} else {
		settings.TaxRateDefault = taxRateDefault
		settings.ReceiptHeader = receiptHeader
		settings.ReceiptFooter = receiptFooter
		settings.ReceiptLogoURL = receiptLogoURL
		if currency != "" {
			settings.Currency = currency
		}
		settings.SyncVersion++
	}

	if err := s.repo.UpsertSettings(settings); err != nil {
		return nil, err
	}
	return settings, nil
}

func (s *storeService) ListModules(storeID uuid.UUID) ([]StoreModule, error) {
	return s.repo.ListModules(storeID)
}

func (s *storeService) UpdateModule(storeID uuid.UUID, moduleKey string, isActive bool) (*StoreModule, error) {
	if moduleKey == "" {
		return nil, errors.New("module key cannot be empty")
	}

	sm := &StoreModule{
		StoreID:   storeID,
		ModuleKey: moduleKey,
		IsActive:  isActive,
	}

	if err := s.repo.UpsertModule(sm); err != nil {
		return nil, err
	}

	return sm, nil
}
