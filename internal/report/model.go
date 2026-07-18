package report

import (
	"github.com/google/uuid"
)

type DailySalesSummary struct {
	TotalRevenue      float64            `json:"total_revenue"`
	OrderCount        int64              `json:"order_count"`
	AverageOrderValue float64            `json:"average_order_value"`
	TaxCollected      float64            `json:"tax_collected"`
	DiscountAmount    float64            `json:"discount_amount"`
	VoidedOrderCount  int64              `json:"voided_order_count"`
	VoidedOrderAmount float64            `json:"voided_order_amount"`
	PaymentsBreakdown map[string]float64 `json:"payments_breakdown"`
}

type TopProductSummary struct {
	ProductID    uuid.UUID `json:"product_id"`
	ProductName  string    `json:"product_name"`
	ProductSKU   string    `json:"product_sku"`
	QuantitySold float64   `json:"quantity_sold"`
	TotalRevenue float64   `json:"total_revenue"`
}

type CategoryValuation struct {
	CategoryName string  `json:"category_name"`
	TotalItems   float64 `json:"total_items"`
	RetailValue  float64 `json:"retail_value"`
	CostValue    float64 `json:"cost_value"`
}

type InventoryValuationSummary struct {
	TotalItemsInStock float64                      `json:"total_items_in_stock"`
	TotalRetailValue  float64                      `json:"total_retail_value"`
	TotalCostValue    float64                      `json:"total_cost_value"`
	PotentialProfit   float64                      `json:"potential_profit"`
	ProfitMargin      float64                      `json:"profit_margin"`
	CategoryBreakdown map[string]CategoryValuation `json:"category_breakdown"`
}
