package report

import (
	"time"

	"github.com/google/uuid"
)

type Service interface {
	GetDailySales(storeID uuid.UUID, start time.Time, end time.Time) (*DailySalesSummary, error)
	GetTopProducts(storeID uuid.UUID, start time.Time, end time.Time, limit int) ([]TopProductSummary, error)
	GetInventoryValuation(storeID uuid.UUID) (*InventoryValuationSummary, error)
}

type reportService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &reportService{repo: repo}
}

func (s *reportService) GetDailySales(storeID uuid.UUID, start time.Time, end time.Time) (*DailySalesSummary, error) {
	return s.repo.GetDailySales(storeID, start, end)
}

func (s *reportService) GetTopProducts(storeID uuid.UUID, start time.Time, end time.Time, limit int) ([]TopProductSummary, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.GetTopProducts(storeID, start, end, limit)
}

func (s *reportService) GetInventoryValuation(storeID uuid.UUID) (*InventoryValuationSummary, error) {
	rows, err := s.repo.GetInventoryValuationRows(storeID)
	if err != nil {
		return nil, err
	}

	var summary InventoryValuationSummary
	summary.CategoryBreakdown = make(map[string]CategoryValuation)

	for _, row := range rows {
		// Determine active price: override wins over master price
		activePrice := row.MasterPrice
		if row.OverridePrice != nil {
			activePrice = *row.OverridePrice
		}

		retailVal := row.Quantity * activePrice
		costVal := row.Quantity * row.CostPrice

		summary.TotalItemsInStock += row.Quantity
		summary.TotalRetailValue += retailVal
		summary.TotalCostValue += costVal

		catName := row.CategoryName
		if catName == "" {
			catName = "Uncategorized"
		}

		catVal, ok := summary.CategoryBreakdown[catName]
		if !ok {
			catVal = CategoryValuation{
				CategoryName: catName,
			}
		}
		catVal.TotalItems += row.Quantity
		catVal.RetailValue += retailVal
		catVal.CostValue += costVal
		summary.CategoryBreakdown[catName] = catVal
	}

	summary.PotentialProfit = summary.TotalRetailValue - summary.TotalCostValue
	if summary.TotalRetailValue > 0 {
		summary.ProfitMargin = (summary.PotentialProfit / summary.TotalRetailValue) * 100.0
	}

	return &summary, nil
}
