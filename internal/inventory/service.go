package inventory

import (
	"errors"
	"time"

	"prism-pos/internal/catalog"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service interface {
	RecordMovement(storeID uuid.UUID, productID uuid.UUID, quantity float64, moveType string, referenceID string, reason string) (*StockMovement, error)
	GetInventory(storeID uuid.UUID, productID uuid.UUID) (*Inventory, error)
	ListInventory(storeID uuid.UUID) ([]Inventory, error)
	SetReorderLevel(storeID uuid.UUID, productID uuid.UUID, reorderLevel float64) (*Inventory, error)
	ListMovements(storeID uuid.UUID) ([]StockMovement, error)
}

type inventoryService struct {
	repo      Repository
	publisher QueuePublisher
}

func NewService(repo Repository, publisher QueuePublisher) Service {
	return &inventoryService{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *inventoryService) RecordMovement(storeID uuid.UUID, productID uuid.UUID, quantity float64, moveType string, referenceID string, reason string) (*StockMovement, error) {
	if quantity == 0 {
		return nil, errors.New("movement quantity cannot be zero")
	}
	if moveType == "" {
		return nil, errors.New("movement type cannot be empty")
	}

	var move *StockMovement

	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)

		// 1. Get or create inventory record
		inv, err := txRepo.GetInventory(storeID, productID)
		if err != nil {
			if errors.Is(err, ErrInventoryNotFound) {
				inv = &Inventory{
					StoreID:      storeID,
					ProductID:    productID,
					Quantity:     0.0,
					ReorderLevel: 0.0,
					SyncVersion:  0,
				}
				if err := txRepo.CreateInventory(inv); err != nil {
					return err
				}
			} else {
				return err
			}
		}

		// 2. Adjust quantity
		inv.Quantity += quantity
		inv.SyncVersion++

		if err := txRepo.UpdateInventory(inv); err != nil {
			return err
		}

		// 3. Log stock movement
		move = &StockMovement{
			StoreID:     storeID,
			ProductID:   productID,
			Quantity:    quantity,
			Type:        moveType,
			ReferenceID: referenceID,
			Reason:      reason,
			SyncVersion: 1,
		}

		if err := txRepo.CreateStockMovement(move); err != nil {
			return err
		}

		// 4. Trigger stock alert if quantity falls below reorder level (only on stock reduction)
		if quantity < 0 && inv.Quantity < inv.ReorderLevel {
			var prod catalog.Product
			if err := tx.First(&prod, "id = ? AND deleted_at IS NULL", productID).Error; err == nil {
				// Run in background to avoid delaying transaction commit with potential network/queue latency
				go func(p catalog.Product, store uuid.UUID, currentQty float64, reorderLvl float64) {
					_ = s.publisher.PublishAlert(StockAlertPayload{
						StoreID:      store.String(),
						ProductID:    p.ID.String(),
						ProductName:  p.Name,
						SKU:          p.SKU,
						Quantity:     currentQty,
						ReorderLevel: reorderLvl,
						Timestamp:    time.Now(),
					})
				}(prod, storeID, inv.Quantity, inv.ReorderLevel)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return move, nil
}

func (s *inventoryService) GetInventory(storeID uuid.UUID, productID uuid.UUID) (*Inventory, error) {
	return s.repo.GetInventory(storeID, productID)
}

func (s *inventoryService) ListInventory(storeID uuid.UUID) ([]Inventory, error) {
	return s.repo.ListInventoryByStore(storeID)
}

func (s *inventoryService) SetReorderLevel(storeID uuid.UUID, productID uuid.UUID, reorderLevel float64) (*Inventory, error) {
	if reorderLevel < 0 {
		return nil, errors.New("reorder level cannot be negative")
	}

	var inv *Inventory
	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)

		var err error
		inv, err = txRepo.GetInventory(storeID, productID)
		if err != nil {
			if errors.Is(err, ErrInventoryNotFound) {
				inv = &Inventory{
					StoreID:      storeID,
					ProductID:    productID,
					Quantity:     0.0,
					ReorderLevel: reorderLevel,
					SyncVersion:  1,
				}
				return txRepo.CreateInventory(inv)
			}
			return err
		}

		inv.ReorderLevel = reorderLevel
		inv.SyncVersion++
		return txRepo.UpdateInventory(inv)
	})

	if err != nil {
		return nil, err
	}

	return inv, nil
}

func (s *inventoryService) ListMovements(storeID uuid.UUID) ([]StockMovement, error) {
	return s.repo.ListStockMovementsByStore(storeID)
}
