package order

import (
	"bytes"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"
)

// GenerateReceiptPDF generates a professional POS receipt PDF in-memory
func GenerateReceiptPDF(ord *Order, storeName string, storeAddress string, cashierName string) ([]byte, error) {
	// POS paper width is typically 80mm. Let's make a custom page size (80mm width, dynamic/long height like 220mm)
	pdf := gofpdf.NewCustom(&gofpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           gofpdf.SizeType{Wd: 80, Ht: 200},
	})
	pdf.SetMargins(4, 6, 4)
	pdf.AddPage()

	// Title Banner
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(72, 6, "PRISM POS", "", 1, "C", false, 0, "")

	// Store details
	pdf.SetFont("Arial", "", 8)
	if storeName != "" {
		pdf.CellFormat(72, 4, storeName, "", 1, "C", false, 0, "")
	}
	if storeAddress != "" {
		pdf.CellFormat(72, 4, storeAddress, "", 1, "C", false, 0, "")
	}
	pdf.Ln(2)

	// Divider
	pdf.CellFormat(72, 1, "----------------------------------------------------------------", "", 1, "C", false, 0, "")
	pdf.Ln(1)

	// Order metadata
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(18, 4, "Order No:", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(54, 4, ord.OrderNumber, "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(18, 4, "Date:", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(54, 4, ord.CreatedAt.Format("2006-01-02 15:04:05"), "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(18, 4, "Cashier:", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(54, 4, cashierName, "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(18, 4, "Terminal:", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(54, 4, ord.TerminalID.String()[:8], "", 1, "L", false, 0, "")
	pdf.Ln(2)

	// Divider
	pdf.CellFormat(72, 1, "==================================", "", 1, "C", false, 0, "")
	pdf.Ln(1)

	// Items Header
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(32, 4, "Item / SKU", "", 0, "L", false, 0, "")
	pdf.CellFormat(12, 4, "Qty", "", 0, "C", false, 0, "")
	pdf.CellFormat(14, 4, "Price", "", 0, "R", false, 0, "")
	pdf.CellFormat(14, 4, "Total", "", 1, "R", false, 0, "")

	pdf.CellFormat(72, 1, "----------------------------------------------------------------", "", 1, "C", false, 0, "")
	pdf.Ln(1)

	// Items rows
	pdf.SetFont("Arial", "", 8)
	for _, item := range ord.Items {
		// Row 1: Item Name
		pdf.SetFont("Arial", "B", 8)
		pdf.CellFormat(72, 4, item.ProductName, "", 1, "L", false, 0, "")

		// Row 2: SKU, Qty, Price, Total
		pdf.SetFont("Arial", "", 7)
		pdf.CellFormat(32, 4, fmt.Sprintf("  SKU: %s", item.ProductSKU), "", 0, "L", false, 0, "")
		pdf.CellFormat(12, 4, fmt.Sprintf("%.2f", item.Quantity), "", 0, "C", false, 0, "")
		pdf.CellFormat(14, 4, fmt.Sprintf("%.2f", item.UnitPrice), "", 0, "R", false, 0, "")
		pdf.CellFormat(14, 4, fmt.Sprintf("%.2f", item.TotalAmount), "", 1, "R", false, 0, "")

		if item.DiscountAmount > 0 {
			pdf.SetFont("Arial", "I", 7)
			pdf.CellFormat(72, 3, fmt.Sprintf("    Disc: -%.2f (%s)", item.DiscountAmount, item.DiscountType), "", 1, "L", false, 0, "")
		}
	}
	pdf.Ln(2)

	// Divider
	pdf.CellFormat(72, 1, "----------------------------------------------------------------", "", 1, "C", false, 0, "")
	pdf.Ln(1)

	// Summary
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(50, 4, "Subtotal:", "", 0, "R", false, 0, "")
	pdf.CellFormat(22, 4, fmt.Sprintf("%.2f", ord.Subtotal), "", 1, "R", false, 0, "")

	if ord.DiscountAmount > 0 {
		pdf.CellFormat(50, 4, fmt.Sprintf("Order Discount (%s):", ord.DiscountType), "", 0, "R", false, 0, "")
		pdf.CellFormat(22, 4, fmt.Sprintf("-%.2f", ord.DiscountAmount), "", 1, "R", false, 0, "")
	}

	pdf.CellFormat(50, 4, "Tax Amount:", "", 0, "R", false, 0, "")
	pdf.CellFormat(22, 4, fmt.Sprintf("%.2f", ord.TaxAmount), "", 1, "R", false, 0, "")

	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(50, 6, "Total Amount:", "", 0, "R", false, 0, "")
	pdf.CellFormat(22, 6, fmt.Sprintf("%.2f", ord.TotalAmount), "", 1, "R", false, 0, "")
	pdf.Ln(2)

	// Payments Breakdown
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(72, 4, "Payments:", "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	for _, p := range ord.Payments {
		pdf.CellFormat(50, 4, fmt.Sprintf("  %s (%s)", p.Method, p.CreatedAt.Format("15:04")), "", 0, "R", false, 0, "")
		pdf.CellFormat(22, 4, fmt.Sprintf("%.2f", p.Amount), "", 1, "R", false, 0, "")
	}

	if ord.Status == StatusCompleted {
		pdf.CellFormat(50, 4, "Change Amount:", "", 0, "R", false, 0, "")
		pdf.CellFormat(22, 4, fmt.Sprintf("%.2f", ord.ChangeAmount), "", 1, "R", false, 0, "")
	}
	pdf.Ln(4)

	// Divider
	pdf.CellFormat(72, 1, "==================================", "", 1, "C", false, 0, "")
	pdf.Ln(2)

	// Footer Message
	pdf.SetFont("Arial", "I", 8)
	pdf.CellFormat(72, 4, "Thank you for your purchase!", "", 1, "C", false, 0, "")
	pdf.CellFormat(72, 4, "Powered by Prism POS", "", 1, "C", false, 0, "")
	pdf.CellFormat(72, 4, time.Now().Format("2006-01-02 15:04 MST"), "", 1, "C", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
