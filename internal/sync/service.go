package sync

import (
	"errors"
	"fmt"
	"time"

	"prism-pos/internal/catalog"
	"prism-pos/internal/inventory"
	"prism-pos/internal/order"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PullResponseData struct {
	LastSyncVersion int64                          `json:"last_sync_version"`
	Categories      []catalog.Category             `json:"categories"`
	Products        []catalog.Product              `json:"products"`
	Overrides       []catalog.ProductStoreOverride `json:"overrides"`
	Inventory       []inventory.Inventory          `json:"inventory"`
	Orders          []order.Order                  `json:"orders"`
}

type PushRequest struct {
	Orders []order.Order `json:"orders" binding:"required"`
}

type Service interface {
	Pull(storeID uuid.UUID, companyID uuid.UUID, terminalID uuid.UUID, lastVersion int64) (*PullResponseData, error)
	Push(storeID uuid.UUID, userID uuid.UUID, terminalID uuid.UUID, req PushRequest) (int, error)
}

type syncService struct {
	repo                Repository
	inventoryRepo       inventory.Repository
	inventoryPublisher  inventory.QueuePublisher
	orderEventPublisher order.OrderEventPublisher
}

func NewService(
	repo Repository,
	inventoryRepo inventory.Repository,
	inventoryPublisher inventory.QueuePublisher,
	orderEventPublisher order.OrderEventPublisher,
) Service {
	return &syncService{
		repo:                repo,
		inventoryRepo:       inventoryRepo,
		inventoryPublisher:  inventoryPublisher,
		orderEventPublisher: orderEventPublisher,
	}
}

func (s *syncService) Pull(storeID uuid.UUID, companyID uuid.UUID, terminalID uuid.UUID, lastVersion int64) (*PullResponseData, error) {
	startTime := time.Now()
	var errResult error
	var recordsPulled int
	var maxVersion = lastVersion
	var data *PullResponseData

	defer func() {
		status := "success"
		var errMsg string
		if errResult != nil {
			status = "error"
			errMsg = errResult.Error()
		}
		latencyMs := time.Since(startTime).Milliseconds()

		audit := &DeviceSyncAudit{
			ID:              uuid.New(),
			StoreID:         storeID,
			TerminalID:      terminalID,
			SyncType:        "pull",
			LastSyncVersion: lastVersion,
			NewSyncVersion:  maxVersion,
			RecordsPulled:   recordsPulled,
			RecordsPushed:   0,
			Status:          status,
			ErrorMessage:    errMsg,
			LatencyMs:       latencyMs,
			CreatedAt:       time.Now(),
		}
		_ = s.repo.CreateAudit(audit)
	}()

	categories, err := s.repo.GetCategoriesSince(companyID, lastVersion)
	if err != nil {
		errResult = err
		return nil, err
	}
	products, err := s.repo.GetProductsSince(companyID, lastVersion)
	if err != nil {
		errResult = err
		return nil, err
	}
	overrides, err := s.repo.GetOverridesSince(storeID, lastVersion)
	if err != nil {
		errResult = err
		return nil, err
	}
	invs, err := s.repo.GetInventorySince(storeID, lastVersion)
	if err != nil {
		errResult = err
		return nil, err
	}
	orders, err := s.repo.GetOrdersSince(storeID, lastVersion)
	if err != nil {
		errResult = err
		return nil, err
	}

	for _, c := range categories {
		if c.SyncVersion > maxVersion {
			maxVersion = c.SyncVersion
		}
	}
	for _, p := range products {
		if p.SyncVersion > maxVersion {
			maxVersion = p.SyncVersion
		}
	}
	for _, o := range overrides {
		if o.SyncVersion > maxVersion {
			maxVersion = o.SyncVersion
		}
	}
	for _, i := range invs {
		if i.SyncVersion > maxVersion {
			maxVersion = i.SyncVersion
		}
	}
	for _, ord := range orders {
		if ord.SyncVersion > maxVersion {
			maxVersion = ord.SyncVersion
		}
	}

	recordsPulled = len(categories) + len(products) + len(overrides) + len(invs) + len(orders)

	data = &PullResponseData{
		LastSyncVersion: maxVersion,
		Categories:      categories,
		Products:        products,
		Overrides:       overrides,
		Inventory:       invs,
		Orders:          orders,
	}

	return data, nil
}

func (s *syncService) Push(storeID uuid.UUID, userID uuid.UUID, terminalID uuid.UUID, req PushRequest) (int, error) {
	startTime := time.Now()
	recordsPushed := len(req.Orders)
	var errResult error

	// Wrap in database transaction
	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		txInvRepo := s.inventoryRepo.WithTx(tx)

		for _, pushedOrd := range req.Orders {
			// Enforce store scope security
			if pushedOrd.StoreID != storeID {
				return fmt.Errorf("order %s store_id does not match active store scope", pushedOrd.ID)
			}

			// 1. Fetch existing order (unscoped to find deleted ones too)
			var existingOrder order.Order
			err := tx.Unscoped().
				Preload("Items").
				Preload("Payments").
				First(&existingOrder, "id = ?", pushedOrd.ID).Error

			orderExists := true
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					orderExists = false
				} else {
					return err
				}
			}

			// 2. Determine state transition and handle inventory
			wasCompleted := false
			if orderExists && existingOrder.Status == order.StatusCompleted {
				wasCompleted = true
			}

			isNewCompleted := pushedOrd.Status == order.StatusCompleted
			isNewVoided := pushedOrd.Status == order.StatusVoided

			// Handle inventory deduction/reversal
			if !orderExists {
				if isNewCompleted {
					// Deduct inventory
					if err := s.adjustInventory(txInvRepo, storeID, pushedOrd.Items, pushedOrd.ID, false); err != nil {
						return err
					}
					// Publish SQS Order Completed Event in background
					s.publishOrderCompletedEvent(pushedOrd)
				}
			} else {
				if wasCompleted && isNewVoided {
					// Restore inventory
					if err := s.adjustInventory(txInvRepo, storeID, existingOrder.Items, pushedOrd.ID, true); err != nil {
						return err
					}
					// Mark payments as refunded
					if err := tx.Table("payments").Where("order_id = ?", pushedOrd.ID).Update("status", "REFUNDED").Error; err != nil {
						return err
					}
				} else if !wasCompleted && isNewCompleted {
					// Deduct inventory
					if err := s.adjustInventory(txInvRepo, storeID, pushedOrd.Items, pushedOrd.ID, false); err != nil {
						return err
					}
					// Publish SQS Order Completed Event in background
					s.publishOrderCompletedEvent(pushedOrd)
				}
			}

			// Handle loyalty points update on sync push
			if !orderExists && isNewCompleted {
				if pushedOrd.CustomerID != nil && *pushedOrd.CustomerID != uuid.Nil {
					var cust struct {
						ID            uuid.UUID
						LoyaltyPoints int
						LoyaltyTier   string
					}
					if err := tx.Table("customers").Where("id = ? AND deleted_at IS NULL", *pushedOrd.CustomerID).First(&cust).Error; err == nil {
						newPoints := cust.LoyaltyPoints + int(pushedOrd.TotalAmount)
						newTier := "BRONZE"
						if newPoints >= 500 {
							newTier = "GOLD"
						} else if newPoints >= 100 {
							newTier = "SILVER"
						}
						tx.Table("customers").Where("id = ?", cust.ID).Updates(map[string]interface{}{
							"loyalty_points": newPoints,
							"loyalty_tier":   newTier,
							"sync_version":   gorm.Expr("sync_version + 1"),
							"updated_at":     time.Now(),
						})
					}
				}
			} else if orderExists {
				if wasCompleted && isNewVoided {
					if existingOrder.CustomerID != nil && *existingOrder.CustomerID != uuid.Nil {
						var cust struct {
							ID            uuid.UUID
							LoyaltyPoints int
							LoyaltyTier   string
						}
						if err := tx.Table("customers").Where("id = ? AND deleted_at IS NULL", *existingOrder.CustomerID).First(&cust).Error; err == nil {
							newPoints := cust.LoyaltyPoints - int(existingOrder.TotalAmount)
							if newPoints < 0 {
								newPoints = 0
							}
							newTier := "BRONZE"
							if newPoints >= 500 {
								newTier = "GOLD"
							} else if newPoints >= 100 {
								newTier = "SILVER"
							}
							tx.Table("customers").Where("id = ?", cust.ID).Updates(map[string]interface{}{
								"loyalty_points": newPoints,
								"loyalty_tier":   newTier,
								"sync_version":   gorm.Expr("sync_version + 1"),
								"updated_at":     time.Now(),
							})
						}
					}
				} else if !wasCompleted && isNewCompleted {
					if pushedOrd.CustomerID != nil && *pushedOrd.CustomerID != uuid.Nil {
						var cust struct {
							ID            uuid.UUID
							LoyaltyPoints int
							LoyaltyTier   string
						}
						if err := tx.Table("customers").Where("id = ? AND deleted_at IS NULL", *pushedOrd.CustomerID).First(&cust).Error; err == nil {
							newPoints := cust.LoyaltyPoints + int(pushedOrd.TotalAmount)
							newTier := "BRONZE"
							if newPoints >= 500 {
								newTier = "GOLD"
							} else if newPoints >= 100 {
								newTier = "SILVER"
							}
							tx.Table("customers").Where("id = ?", cust.ID).Updates(map[string]interface{}{
								"loyalty_points": newPoints,
								"loyalty_tier":   newTier,
								"sync_version":   gorm.Expr("sync_version + 1"),
								"updated_at":     time.Now(),
							})
						}
					}
				}
			}

			// 3. Update SyncVersion (Client wins for Orders: we increment version)
			newSyncVersion := int64(1)
			if orderExists {
				newSyncVersion = existingOrder.SyncVersion + 1
			}
			pushedOrd.SyncVersion = newSyncVersion

			// 4. Replace items and payments
			if orderExists {
				if err := tx.Unscoped().Where("order_id = ?", pushedOrd.ID).Delete(&order.OrderItem{}).Error; err != nil {
					return err
				}
				if err := tx.Unscoped().Where("order_id = ?", pushedOrd.ID).Delete(&order.Payment{}).Error; err != nil {
					return err
				}
			}

			// Save items and payments cleanly to avoid primary key/GORM association errors
			itemsToSave := pushedOrd.Items
			paymentsToSave := pushedOrd.Payments

			pushedOrd.Items = nil
			pushedOrd.Payments = nil

			// Force client's UserID to match cashier who pushes it (or keep it if it's set)
			if pushedOrd.UserID == uuid.Nil {
				pushedOrd.UserID = userID
			}

			if err := tx.Save(&pushedOrd).Error; err != nil {
				return err
			}

			for i := range itemsToSave {
				itemsToSave[i].OrderID = pushedOrd.ID
				if itemsToSave[i].ID == uuid.Nil {
					itemsToSave[i].ID, _ = uuid.NewV7()
				}
			}
			for i := range paymentsToSave {
				paymentsToSave[i].OrderID = pushedOrd.ID
				if paymentsToSave[i].ID == uuid.Nil {
					paymentsToSave[i].ID, _ = uuid.NewV7()
				}
			}

			if len(itemsToSave) > 0 {
				if err := tx.Create(&itemsToSave).Error; err != nil {
					return err
				}
			}
			if len(paymentsToSave) > 0 {
				if err := tx.Create(&paymentsToSave).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	status := "success"
	var errMsg string
	if err != nil {
		status = "error"
		errMsg = err.Error()
		errResult = err
	}

	// 5. Audit Logging
	latencyMs := time.Since(startTime).Milliseconds()
	audit := &DeviceSyncAudit{
		ID:              uuid.New(),
		StoreID:         storeID,
		TerminalID:      terminalID,
		SyncType:        "push",
		LastSyncVersion: 0,
		NewSyncVersion:  0,
		RecordsPulled:   0,
		RecordsPushed:   recordsPushed,
		Status:          status,
		ErrorMessage:    errMsg,
		LatencyMs:       latencyMs,
		CreatedAt:       time.Now(),
	}

	// Save audit log to DB
	_ = s.repo.CreateAudit(audit)

	return recordsPushed, errResult
}

func (s *syncService) adjustInventory(txInvRepo inventory.Repository, storeID uuid.UUID, items []order.OrderItem, orderID uuid.UUID, reverse bool) error {
	for _, item := range items {
		inv, err := txInvRepo.GetInventory(storeID, item.ProductID)
		if err != nil {
			if errors.Is(err, inventory.ErrInventoryNotFound) {
				inv = &inventory.Inventory{
					StoreID:      storeID,
					ProductID:    item.ProductID,
					Quantity:     0.0,
					ReorderLevel: 0.0,
					SyncVersion:  0,
				}
				if err := txInvRepo.CreateInventory(inv); err != nil {
					return err
				}
			} else {
				return err
			}
		}

		qtyChange := item.Quantity
		if reverse {
			inv.Quantity += qtyChange
		} else {
			inv.Quantity -= qtyChange
		}
		inv.SyncVersion++

		if err := txInvRepo.UpdateInventory(inv); err != nil {
			return err
		}

		// Create stock movement
		moveType := "sale"
		moveReason := "Order checkout completion (via Sync)"
		moveQty := -qtyChange
		if reverse {
			moveType = "return"
			moveReason = "Order voided: reversing inventory (via Sync)"
			moveQty = qtyChange
		}

		move := &inventory.StockMovement{
			StoreID:     storeID,
			ProductID:   item.ProductID,
			Quantity:    moveQty,
			Type:        moveType,
			ReferenceID: orderID.String(),
			Reason:      moveReason,
			SyncVersion: 1,
		}

		if err := txInvRepo.CreateStockMovement(move); err != nil {
			return err
		}

		// Trigger stock alert if quantity falls below reorder level (only on stock reduction)
		if !reverse && inv.Quantity < inv.ReorderLevel {
			var prod catalog.Product
			if err := txInvRepo.GetDB().First(&prod, "id = ? AND deleted_at IS NULL", item.ProductID).Error; err == nil {
				go func(p catalog.Product, store uuid.UUID, currentQty float64, reorderLvl float64) {
					_ = s.inventoryPublisher.PublishAlert(inventory.StockAlertPayload{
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
	}
	return nil
}

func (s *syncService) publishOrderCompletedEvent(ord order.Order) {
	event := order.OrderCompletedEvent{
		OrderID:     ord.ID.String(),
		StoreID:     ord.StoreID.String(),
		TerminalID:  ord.TerminalID.String(),
		TotalAmount: ord.TotalAmount,
		Timestamp:   time.Now(),
	}
	go func() {
		_ = s.orderEventPublisher.PublishOrderCompleted(event)
	}()
}
