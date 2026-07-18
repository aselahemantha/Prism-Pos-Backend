# Sprint 6 - Reports, CRM, and Store Settings Documentation

This document describes the design, architecture, database schemas, API endpoints, and React frontend integrations implemented in **Sprint 6 — Reports + Polish**.

---

## 1. Directory Structure Additions

We implemented the features using clean, decoupled backend packages and matched the logic with modular state forms and printable stylesheets in the frontend client.

### Go Backend Modules
- **`internal/crm/`**:
  - `model.go`: GORM schemas for `Customer` database persistence.
  - `repository.go`: Queries to search, read, write, and delete customers.
  - `service.go`: Loyalty points logic, customer registration, and calculations.
  - `handler.go`: HTTP endpoints for customer profile management.
  - `routes.go`: Scopes route access under CRM RBAC scopes (`crm:read`, `crm:write`).
- **`internal/report/`**:
  - `model.go`: Struct definitions formatting report statistics (Daily Sales, Top Products, Inventory Valuation).
  - `repository.go`: DB queries calculating aggregate sums, grouping top sellers, and fetching stock cost value.
  - `service.go`: Business logic computing AOVs, potential gross profits, and profit margins.
  - `handler.go`: JSON formatting controllers.
  - `routes.go`: Exposes endpoints under Report RBAC permission scopes (`report:read`).
- **`internal/store/` (Extended)**:
  - `model.go`: Added `StoreSetting` struct mapping default tax rates, currency, and receipt headers/footers.
  - `routes.go`, `handler.go`, `service.go`, `repository.go`: Extended to support store settings GET/PUT.

### React Frontend Modules (`src/App.tsx` & `src/index.css`)
- Extended layout sections for **Customers & CRM**, **Business Reports**, and **Store Settings** panels.
- Configured a customer loyalty association dropdown in the POS Cart panel.
- Added custom `@media print` style formatting to support PDF report exports using `window.print()`.

---

## 2. Database Models & Schema Additions

### Customer (`internal/crm/model.go`)
Represents a registered customer under a company tenancy.
- `ID`: Unique UUID v7 identifier.
- `CompanyID`: Scopes customer records to a multi-tenant company.
- `Name`: Customer's full name (required).
- `Email`: Contact email address.
- `Phone`: Contact phone number.
- `LoyaltyPoints`: Integer tracking loyalty balance.
- `LoyaltyTier`: Current loyalty bracket (`BRONZE`, `SILVER`, `GOLD`).

### StoreSetting (`internal/store/model.go`)
Represents customization attributes for individual store branches.
- `ID`: Unique UUID v7 identifier.
- `StoreID`: Scopes the configuration to a single store location.
- `TaxRateDefault`: Default tax rate percentage (e.g., `8.25`).
- `ReceiptHeader`: Custom welcome banner printed at the top of receipts.
- `ReceiptFooter`: Customized footer greeting or return policy info.
- `ReceiptLogoURL`: Image link for printing brand logos.
- `Currency`: Three-letter ISO code specifying transaction currencies (`USD`, `EUR`, `LKR`).

---

## 3. Business Logic & Integrations

### Loyalty Accrual Engine
- **Order Completion**: When an order changes to `COMPLETED` (either via online payment or sync push reconciliation), the system searches for a linked `CustomerID`. If linked, it accrues loyalty points equal to the total order amount (`1 point per $1 spent`).
- **Loyalty Tiering**:
  - `BRONZE`: `0` to `499` points.
  - `SILVER`: `500` to `1499` points.
  - `GOLD`: `1500+` points.
  - Tiers are updated automatically upon any point adjustments.
- **Order Voids**: If a completed transaction is voided, the points gained on that purchase are reversed from the customer's balance.

### Financial Valuation Formulas
- **Potential Profit**: \(\text{Potential Profit} = \text{Retail Value} - \text{Cost Value}\)
- **Profit Margin**: \(\text{Profit Margin} = \frac{\text{Potential Profit}}{\text{Retail Value}} \times 100\)

---

## 4. API Endpoints Map

### CRM (Customer Management)
- `GET /api/v1/customers`: Search and list customers (requires `crm:read`).
- `POST /api/v1/customers`: Create a new customer profile (requires `crm:write`).
- `GET /api/v1/customers/:id`: Retrieve single profile details (requires `crm:read`).
- `PUT /api/v1/customers/:id`: Update customer details or loyalty points (requires `crm:write`).
- `DELETE /api/v1/customers/:id`: Delete a customer (requires `crm:write`).

### Store Settings
- `GET /api/v1/stores/settings`: Retrieve settings for the active store branch (requires `settings:read`).
- `PUT /api/v1/stores/settings`: Update settings for the active store branch (requires `settings:write`).

### Reports
- `GET /api/v1/reports/daily-sales`: Fetch sales sums, order counts, AOV, tax collects, discounts, voids, and payment method summaries (requires `report:read`).
- `GET /api/v1/reports/top-products`: Lists products ranked by total volume sold and sales revenue (requires `report:read`).
- `GET /api/v1/reports/inventory-valuation`: Computes totals items, cost totals, potential profits, and category breakdowns (requires `report:read`).

---

## 5. React Frontend & PDF Export

### Tab Integrations
- **Customers & CRM Tab**: Grid splitting registration forms and searchable tabular layouts showing contact details and tier badges.
- **Store Settings Tab**: Forms to manage currencies, default taxes, and receipt fields.
- **Business Reports Tab**: Subtab selector rendering metrics cards, data grids, date inputs, and category lists.

### PDF Report Export
- Triggered using a custom **📄 Export PDF** action button executing `window.print()`.
- Utilizes CSS print styles in `src/index.css` to omit navigation sidebars, buttons, date filters, and headers.
- Displays a hidden print-only header formatting generating timestamps, active store context, and date scopes.
- Formats tables with clean black borders and removes dark gradients/backgrounds to ensure clear document styling when printing.
