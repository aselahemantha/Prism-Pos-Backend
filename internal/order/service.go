package order

import (
	"errors"
	"fmt"
	"math"
	"time"

	"prism-pos/internal/catalog"
	"prism-pos/internal/inventory"
	"prism-pos/internal/platform/logger"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CreateOrderItemInput struct {
	ProductID     uuid.UUID `json:"product_id" binding:"required"`
	Quantity      float64   `json:"quantity" binding:"required,gt=0"`
	DiscountType  string    `json:"discount_type"`  // "percentage", "flat", ""
	DiscountValue float64   `json:"discount_value"` // percentage rate or flat amount
}

type CreateOrderInput struct {
	TerminalID    uuid.UUID              `json:"terminal_id" binding:"required"`
	CustomerID    *uuid.UUID             `json:"customer_id,omitempty"`
	Notes         string                 `json:"notes"`
	DiscountType  string                 `json:"discount_type"`
	DiscountValue float64                `json:"discount_value"`
	ClientID      string                 `json:"client_id"`
	Items         []CreateOrderItemInput `json:"items" binding:"required,dive,required"`
	Status        string                 `json:"status"` // Can be ACTIVE or DRAFT
}

type PaymentInput struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
	Method string  `json:"method" binding:"required"` // e.g. "CASH", "CARD"
}

type Service interface {
	CreateOrder(storeID uuid.UUID, userID uuid.UUID, input CreateOrderInput) (*Order, error)
	GetOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error)
	UpdateOrder(storeID uuid.UUID, orderID uuid.UUID, input CreateOrderInput) (*Order, error)
	ListOrders(storeID uuid.UUID, status string) ([]Order, error)
	ListParkedOrders(storeID uuid.UUID) ([]Order, error)
	ParkOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error)
	ResumeOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error)
	ProcessPayment(storeID uuid.UUID, orderID uuid.UUID, input PaymentInput) (*Order, *Payment, error)
	VoidOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error)
}

type orderService struct {
	repo               Repository
	inventoryRepo      inventory.Repository
	inventoryPublisher inventory.QueuePublisher
	uploader           ReceiptUploader
	publisher          OrderEventPublisher
}

func NewService(
	repo Repository,
	inventoryRepo inventory.Repository,
	inventoryPublisher inventory.QueuePublisher,
	uploader ReceiptUploader,
	publisher OrderEventPublisher,
) Service {
	return &orderService{
		repo:               repo,
		inventoryRepo:      inventoryRepo,
		inventoryPublisher: inventoryPublisher,
		uploader:           uploader,
		publisher:          publisher,
	}
}

func (s *orderService) CreateOrder(storeID uuid.UUID, userID uuid.UUID, input CreateOrderInput) (*Order, error) {
	if len(input.Items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	orderStatus := StatusActive
	if input.Status == StatusDraft {
		orderStatus = StatusDraft
	}

	ordID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	ord := &Order{
		TerminalID:    input.TerminalID,
		UserID:        userID,
		CustomerID:    input.CustomerID,
		OrderNumber:   generateOrderNumber(),
		Status:        orderStatus,
		DiscountType:  input.DiscountType,
		DiscountValue: input.DiscountValue,
		Notes:         input.Notes,
	}
	ord.ID = ordID
	ord.StoreID = storeID
	ord.ClientID = input.ClientID

	err = s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		// Resolve prices, discounts, taxes for items
		var items []OrderItem
		var orderSubtotal float64
		var orderTaxTotal float64

		for _, itemInput := range input.Items {
			// Get product details
			var prod struct {
				ID        uuid.UUID
				Name      string
				SKU       string
				Price     float64
				TaxRate   float64
				Status    string
				DeletedAt gorm.DeletedAt
			}
			err := tx.Table("products").
				Select("id, name, sku, price, tax_rate, status, deleted_at").
				Where("id = ? AND deleted_at IS NULL", itemInput.ProductID).
				First(&prod).Error
			if err != nil {
				return fmt.Errorf("product %s not found", itemInput.ProductID)
			}
			if prod.Status != "active" {
				return fmt.Errorf("product %s is not active", prod.Name)
			}

			// Check override
			var override struct {
				Price       *float64
				TaxRate     *float64
				IsAvailable *bool
			}
			overrideErr := tx.Table("product_store_overrides").
				Select("price, tax_rate, is_available").
				Where("product_id = ? AND store_id = ? AND deleted_at IS NULL", itemInput.ProductID, storeID).
				First(&override).Error

			activePrice := prod.Price
			activeTaxRate := prod.TaxRate
			if overrideErr == nil {
				if override.IsAvailable != nil && !*override.IsAvailable {
					return fmt.Errorf("product %s is not available in this store", prod.Name)
				}
				if override.Price != nil {
					activePrice = *override.Price
				}
				if override.TaxRate != nil {
					activeTaxRate = *override.TaxRate
				}
			}

			// Compute item amounts
			itemSubtotal := activePrice * itemInput.Quantity
			var itemDiscount float64
			if itemInput.DiscountType == "percentage" {
				itemDiscount = itemSubtotal * (itemInput.DiscountValue / 100.0)
			} else if itemInput.DiscountType == "flat" {
				itemDiscount = itemInput.DiscountValue
			}
			itemDiscount = math.Min(itemDiscount, itemSubtotal) // cannot exceed subtotal

			taxableAmount := itemSubtotal - itemDiscount
			itemTax := taxableAmount * (activeTaxRate / 100.0)
			itemTotal := taxableAmount + itemTax

			orderSubtotal += itemTotal
			orderTaxTotal += itemTax

			items = append(items, OrderItem{
				OrderID:        ordID,
				ProductID:      itemInput.ProductID,
				ProductName:    prod.Name,
				ProductSKU:     prod.SKU,
				Quantity:       itemInput.Quantity,
				UnitPrice:      activePrice,
				DiscountType:   itemInput.DiscountType,
				DiscountValue:  itemInput.DiscountValue,
				DiscountAmount: itemDiscount,
				TaxRate:        activeTaxRate,
				TaxAmount:      itemTax,
				Subtotal:       itemSubtotal,
				TotalAmount:    itemTotal,
			})
		}

		// Calculate order-level discount
		var orderDiscount float64
		if input.DiscountType == "percentage" {
			orderDiscount = orderSubtotal * (input.DiscountValue / 100.0)
		} else if input.DiscountType == "flat" {
			orderDiscount = input.DiscountValue
		}
		orderDiscount = math.Min(orderDiscount, orderSubtotal)

		ord.Subtotal = orderSubtotal
		ord.DiscountAmount = orderDiscount
		ord.TaxAmount = orderTaxTotal
		ord.TotalAmount = orderSubtotal - orderDiscount
		ord.Items = items

		txRepo := s.repo.WithTx(tx)
		return txRepo.CreateOrder(ord)
	})

	if err != nil {
		return nil, err
	}

	return s.repo.GetOrderWithItemsAndPayments(ord.ID)
}

func (s *orderService) GetOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error) {
	ord, err := s.repo.GetOrderWithItemsAndPayments(orderID)
	if err != nil {
		return nil, err
	}
	if ord.StoreID != storeID {
		return nil, errors.New("unauthorized to access order from this store")
	}
	return ord, nil
}

func (s *orderService) UpdateOrder(storeID uuid.UUID, orderID uuid.UUID, input CreateOrderInput) (*Order, error) {
	if len(input.Items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		ord, err := txRepo.GetOrderWithItemsAndPayments(orderID)
		if err != nil {
			return err
		}
		if ord.StoreID != storeID {
			return errors.New("unauthorized to update order from this store")
		}

		if ord.Status == StatusCompleted || ord.Status == StatusVoided {
			return fmt.Errorf("cannot edit an order that is already %s", ord.Status)
		}

		// Delete old items
		if err := tx.Where("order_id = ?", orderID).Delete(&OrderItem{}).Error; err != nil {
			return err
		}

		// Resolve new items
		var items []OrderItem
		var orderSubtotal float64
		var orderTaxTotal float64

		for _, itemInput := range input.Items {
			var prod struct {
				ID        uuid.UUID
				Name      string
				SKU       string
				Price     float64
				TaxRate   float64
				Status    string
				DeletedAt gorm.DeletedAt
			}
			err := tx.Table("products").
				Select("id, name, sku, price, tax_rate, status, deleted_at").
				Where("id = ? AND deleted_at IS NULL", itemInput.ProductID).
				First(&prod).Error
			if err != nil {
				return fmt.Errorf("product %s not found", itemInput.ProductID)
			}
			if prod.Status != "active" {
				return fmt.Errorf("product %s is not active", prod.Name)
			}

			// Check override
			var override struct {
				Price       *float64
				TaxRate     *float64
				IsAvailable *bool
			}
			overrideErr := tx.Table("product_store_overrides").
				Select("price, tax_rate, is_available").
				Where("product_id = ? AND store_id = ? AND deleted_at IS NULL", itemInput.ProductID, storeID).
				First(&override).Error

			activePrice := prod.Price
			activeTaxRate := prod.TaxRate
			if overrideErr == nil {
				if override.IsAvailable != nil && !*override.IsAvailable {
					return fmt.Errorf("product %s is not available in this store", prod.Name)
				}
				if override.Price != nil {
					activePrice = *override.Price
				}
				if override.TaxRate != nil {
					activeTaxRate = *override.TaxRate
				}
			}

			// Compute item amounts
			itemSubtotal := activePrice * itemInput.Quantity
			var itemDiscount float64
			if itemInput.DiscountType == "percentage" {
				itemDiscount = itemSubtotal * (itemInput.DiscountValue / 100.0)
			} else if itemInput.DiscountType == "flat" {
				itemDiscount = itemInput.DiscountValue
			}
			itemDiscount = math.Min(itemDiscount, itemSubtotal)

			taxableAmount := itemSubtotal - itemDiscount
			itemTax := taxableAmount * (activeTaxRate / 100.0)
			itemTotal := taxableAmount + itemTax

			orderSubtotal += itemTotal
			orderTaxTotal += itemTax

			items = append(items, OrderItem{
				OrderID:        orderID,
				ProductID:      itemInput.ProductID,
				ProductName:    prod.Name,
				ProductSKU:     prod.SKU,
				Quantity:       itemInput.Quantity,
				UnitPrice:      activePrice,
				DiscountType:   itemInput.DiscountType,
				DiscountValue:  itemInput.DiscountValue,
				DiscountAmount: itemDiscount,
				TaxRate:        activeTaxRate,
				TaxAmount:      itemTax,
				Subtotal:       itemSubtotal,
				TotalAmount:    itemTotal,
			})
		}

		// Calculate order-level discount
		var orderDiscount float64
		if input.DiscountType == "percentage" {
			orderDiscount = orderSubtotal * (input.DiscountValue / 100.0)
		} else if input.DiscountType == "flat" {
			orderDiscount = input.DiscountValue
		}
		orderDiscount = math.Min(orderDiscount, orderSubtotal)

		ord.Subtotal = orderSubtotal
		ord.DiscountType = input.DiscountType
		ord.DiscountValue = input.DiscountValue
		ord.DiscountAmount = orderDiscount
		ord.TaxAmount = orderTaxTotal
		ord.TotalAmount = orderSubtotal - orderDiscount
		ord.Notes = input.Notes
		ord.ClientID = input.ClientID
		ord.CustomerID = input.CustomerID
		ord.Items = items
		ord.SyncVersion++

		return txRepo.UpdateOrder(ord)
	})

	if err != nil {
		return nil, err
	}

	return s.repo.GetOrderWithItemsAndPayments(orderID)
}

func (s *orderService) ListOrders(storeID uuid.UUID, status string) ([]Order, error) {
	return s.repo.ListOrders(storeID, status)
}

func (s *orderService) ListParkedOrders(storeID uuid.UUID) ([]Order, error) {
	return s.repo.ListParkedOrders(storeID)
}

func (s *orderService) ParkOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error) {
	ord, err := s.repo.GetOrder(orderID)
	if err != nil {
		return nil, err
	}
	if ord.StoreID != storeID {
		return nil, errors.New("unauthorized to park order from this store")
	}
	if ord.Status != StatusActive && ord.Status != StatusDraft {
		return nil, fmt.Errorf("cannot park order in %s status", ord.Status)
	}

	ord.Status = StatusParked
	ord.SyncVersion++

	if err := s.repo.UpdateOrder(ord); err != nil {
		return nil, err
	}
	return s.repo.GetOrderWithItemsAndPayments(orderID)
}

func (s *orderService) ResumeOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error) {
	ord, err := s.repo.GetOrder(orderID)
	if err != nil {
		return nil, err
	}
	if ord.StoreID != storeID {
		return nil, errors.New("unauthorized to resume order from this store")
	}
	if ord.Status != StatusParked {
		return nil, fmt.Errorf("cannot resume order in %s status (must be PARKED)", ord.Status)
	}

	ord.Status = StatusActive
	ord.SyncVersion++

	if err := s.repo.UpdateOrder(ord); err != nil {
		return nil, err
	}
	return s.repo.GetOrderWithItemsAndPayments(orderID)
}

func (s *orderService) ProcessPayment(storeID uuid.UUID, orderID uuid.UUID, input PaymentInput) (*Order, *Payment, error) {
	var order *Order
	var payment *Payment

	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		ord, err := txRepo.GetOrderWithItemsAndPayments(orderID)
		if err != nil {
			return err
		}
		if ord.StoreID != storeID {
			return errors.New("unauthorized to pay order from this store")
		}

		if ord.Status == StatusCompleted || ord.Status == StatusVoided {
			return fmt.Errorf("cannot pay for an order in %s status", ord.Status)
		}

		// 1. Create Payment record
		payment = &Payment{
			OrderID: orderID,
			Amount:  input.Amount,
			Method:  input.Method,
			Status:  "COMPLETED",
		}
		if err := txRepo.CreatePayment(payment); err != nil {
			return err
		}

		// Calculate total payments so far
		var totalPaid float64
		for _, p := range ord.Payments {
			if p.Status == "COMPLETED" {
				totalPaid += p.Amount
			}
		}
		totalPaid += input.Amount

		// Update order amounts
		ord.PaidAmount = totalPaid

		// Check if fully paid
		if totalPaid >= ord.TotalAmount {
			ord.ChangeAmount = totalPaid - ord.TotalAmount
			ord.Status = StatusCompleted
			ord.SyncVersion++

			// Award loyalty points to the customer if present
			if ord.CustomerID != nil && *ord.CustomerID != uuid.Nil {
				var cust struct {
					ID            uuid.UUID
					LoyaltyPoints int
					LoyaltyTier   string
				}
				if err := tx.Table("customers").Where("id = ? AND deleted_at IS NULL", *ord.CustomerID).First(&cust).Error; err == nil {
					newPoints := cust.LoyaltyPoints + int(ord.TotalAmount)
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

			// 2. Adjust inventory for all items using atomic transaction repository
			txInvRepo := s.inventoryRepo.WithTx(tx)
			for _, item := range ord.Items {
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

				// Deduct quantity
				inv.Quantity -= item.Quantity
				inv.SyncVersion++

				if err := txInvRepo.UpdateInventory(inv); err != nil {
					return err
				}

				// Create stock movement
				move := &inventory.StockMovement{
					StoreID:     storeID,
					ProductID:   item.ProductID,
					Quantity:    -item.Quantity, // negative for sale
					Type:        "sale",
					ReferenceID: orderID.String(),
					Reason:      "Order checkout completion",
					SyncVersion: 1,
				}

				if err := txInvRepo.CreateStockMovement(move); err != nil {
					return err
				}

				// Trigger stock alert if quantity falls below reorder level (only on stock reduction)
				if inv.Quantity < inv.ReorderLevel {
					var prod catalog.Product
					if err := tx.First(&prod, "id = ? AND deleted_at IS NULL", item.ProductID).Error; err == nil {
						// Run in background to avoid delaying transaction commit with potential network/queue latency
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

			// Generate Receipt PDF
			// Query store details
			var store struct {
				Name    string
				Address string
			}
			tx.Table("stores").Select("name, address").Where("id = ?", storeID).First(&store)

			// Query cashier name
			var user struct {
				Name string
			}
			tx.Table("users").Select("name").Where("id = ?", ord.UserID).First(&user)
			cashierName := user.Name
			if cashierName == "" {
				cashierName = "Cashier"
			}

			// Prepare complete pre-populated order model for receipt generator
			tempOrd := *ord
			tempOrd.Payments = append(tempOrd.Payments, *payment)

			pdfBytes, err := GenerateReceiptPDF(&tempOrd, store.Name, store.Address, cashierName)
			if err != nil {
				logger.Error(err, "Failed to generate receipt PDF")
			} else {
				// Upload receipt PDF
				url, err := s.uploader.UploadReceipt(ord.ID.String(), pdfBytes)
				if err != nil {
					logger.Error(err, "Failed to upload receipt PDF")
				} else {
					ord.ReceiptURL = url
				}
			}

			// Publish SQS Order Completed Event in background (async)
			go func(o Order) {
				_ = s.publisher.PublishOrderCompleted(OrderCompletedEvent{
					OrderID:     o.ID.String(),
					StoreID:     o.StoreID.String(),
					TerminalID:  o.TerminalID.String(),
					TotalAmount: o.TotalAmount,
					Timestamp:   time.Now(),
				})
			}(*ord)
		}

		if err := txRepo.UpdateOrder(ord); err != nil {
			return err
		}

		order = ord
		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	// Fetch refreshed state
	refreshedOrder, err := s.repo.GetOrderWithItemsAndPayments(orderID)
	if err != nil {
		return order, payment, nil
	}
	return refreshedOrder, payment, nil
}

func (s *orderService) VoidOrder(storeID uuid.UUID, orderID uuid.UUID) (*Order, error) {
	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		txRepo := s.repo.WithTx(tx)
		ord, err := txRepo.GetOrderWithItemsAndPayments(orderID)
		if err != nil {
			return err
		}
		if ord.StoreID != storeID {
			return errors.New("unauthorized to void order from this store")
		}

		if ord.Status == StatusVoided {
			return errors.New("order is already voided")
		}

		wasCompleted := ord.Status == StatusCompleted

		ord.Status = StatusVoided
		ord.SyncVersion++

		// Reverse inventory if the order was completed
		if wasCompleted {
			txInvRepo := s.inventoryRepo.WithTx(tx)
			for _, item := range ord.Items {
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

				// Restore quantity
				inv.Quantity += item.Quantity
				inv.SyncVersion++

				if err := txInvRepo.UpdateInventory(inv); err != nil {
					return err
				}

				// Create stock movement
				move := &inventory.StockMovement{
					StoreID:     storeID,
					ProductID:   item.ProductID,
					Quantity:    item.Quantity, // positive to return items back
					Type:        "return",
					ReferenceID: orderID.String(),
					Reason:      "Order voided: reversing inventory",
					SyncVersion: 1,
				}

				if err := txInvRepo.CreateStockMovement(move); err != nil {
					return err
				}
			}

			// Mark payments as refunded/voided
			if err := tx.Table("payments").Where("order_id = ?", orderID).Update("status", "REFUNDED").Error; err != nil {
				return err
			}

			// Deduct loyalty points from the customer if present
			if ord.CustomerID != nil && *ord.CustomerID != uuid.Nil {
				var cust struct {
					ID            uuid.UUID
					LoyaltyPoints int
					LoyaltyTier   string
				}
				if err := tx.Table("customers").Where("id = ? AND deleted_at IS NULL", *ord.CustomerID).First(&cust).Error; err == nil {
					newPoints := cust.LoyaltyPoints - int(ord.TotalAmount)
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
		}

		if err := txRepo.UpdateOrder(ord); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.repo.GetOrderWithItemsAndPayments(orderID)
}

func generateOrderNumber() string {
	now := time.Now()
	// Unique Order Number format: ORD-YYYYMMDD-HHMMSS-rand
	randPart := uuid.New().String()[:8]
	return fmt.Sprintf("ORD-%s-%s", now.Format("20060102-150405"), randPart)
}
