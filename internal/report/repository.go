package report

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetDailySales(storeID uuid.UUID, start time.Time, end time.Time) (*DailySalesSummary, error)
	GetTopProducts(storeID uuid.UUID, start time.Time, end time.Time, limit int) ([]TopProductSummary, error)
	GetInventoryValuationRows(storeID uuid.UUID) ([]InventoryValuationRow, error)
}

type InventoryValuationRow struct {
	Quantity      float64
	MasterPrice   float64
	CostPrice     float64
	OverridePrice *float64
	CategoryName  string
}

type gormRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &gormRepository{db: db}
}

func (r *gormRepository) GetDailySales(storeID uuid.UUID, start time.Time, end time.Time) (*DailySalesSummary, error) {
	var summary DailySalesSummary

	// Query completed orders metrics
	type completedMetrics struct {
		TotalRevenue      float64
		OrderCount        int64
		AverageOrderValue float64
		TaxCollected      float64
		DiscountAmount    float64
	}
	var comp completedMetrics
	err := r.db.Table("orders").
		Select("COALESCE(SUM(total_amount), 0) as total_revenue, COUNT(*) as order_count, COALESCE(AVG(total_amount), 0) as average_order_value, COALESCE(SUM(tax_amount), 0) as tax_collected, COALESCE(SUM(discount_amount), 0) as discount_amount").
		Where("store_id = ? AND status = 'COMPLETED' AND created_at >= ? AND created_at <= ? AND deleted_at IS NULL", storeID, start, end).
		Scan(&comp).Error
	if err != nil {
		return nil, err
	}

	summary.TotalRevenue = comp.TotalRevenue
	summary.OrderCount = comp.OrderCount
	summary.AverageOrderValue = comp.AverageOrderValue
	summary.TaxCollected = comp.TaxCollected
	summary.DiscountAmount = comp.DiscountAmount

	// Query voided orders metrics
	type voidedMetrics struct {
		VoidedOrderCount  int64
		VoidedOrderAmount float64
	}
	var void voidedMetrics
	err = r.db.Table("orders").
		Select("COUNT(*) as voided_order_count, COALESCE(SUM(total_amount), 0) as voided_order_amount").
		Where("store_id = ? AND status = 'VOIDED' AND created_at >= ? AND created_at <= ? AND deleted_at IS NULL", storeID, start, end).
		Scan(&void).Error
	if err != nil {
		return nil, err
	}

	summary.VoidedOrderCount = void.VoidedOrderCount
	summary.VoidedOrderAmount = void.VoidedOrderAmount

	// Query payments breakdown
	type payRow struct {
		Method      string
		TotalAmount float64
	}
	var pRows []payRow
	err = r.db.Table("payments").
		Select("payments.method, COALESCE(SUM(payments.amount), 0) as total_amount").
		Joins("JOIN orders ON orders.id = payments.order_id").
		Where("orders.store_id = ? AND orders.status = 'COMPLETED' AND payments.status = 'COMPLETED' AND orders.created_at >= ? AND orders.created_at <= ? AND orders.deleted_at IS NULL AND payments.deleted_at IS NULL", storeID, start, end).
		Group("payments.method").
		Scan(&pRows).Error
	if err != nil {
		return nil, err
	}

	summary.PaymentsBreakdown = make(map[string]float64)
	for _, row := range pRows {
		summary.PaymentsBreakdown[row.Method] = row.TotalAmount
	}

	return &summary, nil
}

func (r *gormRepository) GetTopProducts(storeID uuid.UUID, start time.Time, end time.Time, limit int) ([]TopProductSummary, error) {
	var list []TopProductSummary
	err := r.db.Table("order_items").
		Select("order_items.product_id, order_items.product_name, order_items.product_sku, COALESCE(SUM(order_items.quantity), 0) as quantity_sold, COALESCE(SUM(order_items.total_amount), 0) as total_revenue").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("orders.store_id = ? AND orders.status = 'COMPLETED' AND orders.created_at >= ? AND orders.created_at <= ? AND orders.deleted_at IS NULL AND order_items.deleted_at IS NULL", storeID, start, end).
		Group("order_items.product_id, order_items.product_name, order_items.product_sku").
		Order("quantity_sold DESC").
		Limit(limit).
		Scan(&list).Error
	return list, err
}

func (r *gormRepository) GetInventoryValuationRows(storeID uuid.UUID) ([]InventoryValuationRow, error) {
	var rows []InventoryValuationRow
	err := r.db.Table("inventories").
		Select("inventories.quantity, products.price as master_price, products.cost_price, product_store_overrides.price as override_price, categories.name as category_name").
		Joins("JOIN products ON products.id = inventories.product_id").
		Joins("LEFT JOIN product_store_overrides ON product_store_overrides.product_id = products.id AND product_store_overrides.store_id = inventories.store_id AND product_store_overrides.deleted_at IS NULL").
		Joins("LEFT JOIN categories ON categories.id = products.category_id AND categories.deleted_at IS NULL").
		Where("inventories.store_id = ? AND inventories.deleted_at IS NULL AND products.deleted_at IS NULL", storeID).
		Scan(&rows).Error
	return rows, err
}
