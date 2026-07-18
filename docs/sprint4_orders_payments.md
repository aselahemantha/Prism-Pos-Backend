# Sprint 4 - Orders & Payments Detail Documentation

This document describes in detail the orders, cart calculations, payments processing, receipt generation, event publishing, and point of sale client interface implemented in **Sprint 4 — Orders + Payments**.

---

## 1. Directory Structure Additions

We organized the orders and checkout domain into a single cohesive package in `internal/` to encapsulate core transaction logic, invoice PDF templates, and event queues:
* **`internal/order/`**:
  - `model.go`: Database models for `Order`, `OrderItem`, and `Payment`.
  - `repository.go`: Database operations, GORM preloading logic, and transactional hooks.
  - `service.go`: Flow state controls (calculations, state transitions, stock deductions).
  - `handler.go`: HTTP controllers binding payload bodies, handling order operations.
  - `routes.go`: Routing paths mapping orders and payments with permission bindings.
  - `receipt.go`: Formats order details and calculates tables into a receipt PDF template.
  - `s3_uploader.go`: Core contract and implementation for uploading receipt files to AWS S3, with local directory fallback.
  - `sqs_publisher.go`: Abstraction for SQS events queue, with fallback printing to stdout.

---

## 2. Database Models & Schema Relationships

The following GORM models were registered in the database schema:

### Order (`internal/order/model.go`)
Represents a transaction receipt or draft session. Scoped at the Store level.
* `ID`: Primary key, auto-generated UUIDv7.
* `CompanyID`: Scopes the order to a company tenant.
* `StoreID`: Scopes the order to a branch.
* `TerminalID`: Scopes the order to the POS register device.
* `CashierID`: Reference to the user who processed the order.
* `OrderNumber`: Human-readable sequence number (e.g. `ORD-20260718-0001`).
* `Status`: Lifecycle enum (`DRAFT`, `ACTIVE`, `PARKED`, `COMPLETED`, `VOIDED`).
* `Subtotal`: Combined gross item values.
* `DiscountType`: Order-level discount mechanism (`percentage`, `flat`, or empty).
* `DiscountValue`: Value input for order-level discount.
* `DiscountAmount`: Total order-level discount deduction.
* `TaxAmount`: Calculated cumulative item taxes.
* `TotalAmount`: Grand total amount due.
* `PaidAmount`: Cash amount tendered.
* `ChangeAmount`: Cash change returned.
* `ReceiptURL`: Link to download or print the generated receipt PDF.
* `Notes`: Private cashier notes / customer reference text.
* `Items`: One-to-many relationship mapping to `OrderItem`.
* `Payments`: One-to-many relationship mapping to `Payment`.

### OrderItem (`internal/order/model.go`)
Represents an individual line item inside an order.
* `ID`: Primary key, auto-generated UUIDv7.
* `OrderID`: Foreign key linking back to `Order`.
* `ProductID`: Link to Catalog product.
* `Quantity`: Number of units sold.
* `UnitPrice`: Product active store price at the time of sale.
* `TaxRate`: Product active store tax rate percentage at the time of sale.
* `DiscountType`: Line-level discount mechanism (`percentage`, `flat`, or empty).
* `DiscountValue`: Value input for line-level discount.
* `DiscountAmount`: Calculated line-level discount deduction.
* `Subtotal`: Gross amount (`Quantity * UnitPrice`).
* `TaxAmount`: Tax applied on the discounted subtotal.
* `TotalAmount`: Net line total (`Subtotal - DiscountAmount + TaxAmount`).

### Payment (`internal/order/model.go`)
Represents financial payment logs for completing a transaction.
* `ID`: Primary key, auto-generated UUIDv7.
* `OrderID`: Foreign key linking back to `Order`.
* `Amount`: Cash tendered by the customer.
* `Method`: Payment type (currently `CASH`).
* `Status`: Transaction completion status (`COMPLETED`, `FAILED`).

---

## 3. Order Calculations & Discount Resolution

The calculations engine operates in real time during order sync:
1. **Line-item Calculations**:
   - For each item: `Gross = Price * Qty`.
   - Apply item-level discount:
     - If percentage: `ItemDiscount = Gross * (Value / 100)`.
     - If flat: `ItemDiscount = Value`.
     - Limit `ItemDiscount = min(ItemDiscount, Gross)`.
   - Calculate tax on net line amount: `LineTax = (Gross - ItemDiscount) * (TaxRate / 100)`.
   - Final line total: `LineTotal = Gross - ItemDiscount + LineTax`.
2. **Order-level Calculations**:
   - `OrderSubtotal = sum(Gross)`.
   - `OrderDiscountTotal = sum(ItemDiscount)`.
   - `OrderTaxTotal = sum(LineTax)`.
   - Subtotal after item discounts & tax: `OrderNetSubtotal = OrderSubtotal - OrderDiscountTotal + OrderTaxTotal`.
   - Apply order-level discount:
     - If percentage: `OrderDiscount = OrderNetSubtotal * (Value / 100)`.
     - If flat: `OrderDiscount = Value`.
     - Limit `OrderDiscount = min(OrderDiscount, OrderNetSubtotal)`.
   - Grand total: `GrandTotal = max(0, OrderNetSubtotal - OrderDiscount)`.

---

## 4. Order Lifecycle & Status Transitions

State shifts are restricted to prevent logical corruption:
- `DRAFT / ACTIVE`: The cashier is building the shopping cart.
- `PARKED`: Cart is temporarily suspended to allow another customer to checkout. Can be resumed back to `ACTIVE`.
- `COMPLETED`: Payment is received, stock is deducted, and receipt is printed. Locked.
- `VOIDED`: Cart or completed sale is cancelled. Returns stock to inventory if completed previously. Locked.

```mermaid
stateDiagram-v2
    [*] --> DRAFT : Create Order
    DRAFT --> ACTIVE : Add Items
    ACTIVE --> PARKED : Suspend Sale
    PARKED --> ACTIVE : Resume Sale
    ACTIVE --> COMPLETED : Add Payment
    ACTIVE --> VOIDED : Cancel Cart
    COMPLETED --> VOIDED : Refund/Void Order
    VOIDED --> [*]
    COMPLETED --> [*]
```

---

## 5. Receipt PDF Generation & Storage Fallbacks

Upon order completion, a PDF receipt is generated dynamically:
1. Uses `github.com/jung-kurt/gofpdf` to render a clean, standard 80mm POS receipt.
2. Layout prints: Organization details, Store branch address, cashier name, itemized quantity/pricing grid, discount reductions, tax breakdowns, grand total, and payment change return.
3. **Storage Fallback Mechanism**:
   - The file is pushed to an AWS S3 bucket.
   - If S3 environment parameters (`AWS_S3_RECEIPTS_BUCKET`) are unconfigured or fail, the system falls back to saving files inside a local workspace directory (`storage/receipts/`).
   - The server hosts a static file route `/receipts/*` mapping to `storage/receipts/` so cashiers can still fetch and print receipt PDFs in local environments.

---

## 6. SQS Completion Events & Fallbacks

To feed reporting pipelines and warehouse analytics:
1. When an order transitions to `COMPLETED`, a structured JSON transaction log is built containing order metadata and line items.
2. The publisher dispatches the message to an AWS SQS queue.
3. **Queue Fallback Mechanism**:
   - If SQS queue URLs are unconfigured, the system automatically falls back to outputting the serialized JSON transaction summary directly to standard console output (`stdout`).

---

## 7. Permissions & Role Mapping

Seeded in `internal/auth/seeder.go`:
* **New Permissions**:
  - `order:read`: Read orders history, view and print transaction receipts.
  - `order:write`: Create orders, update cart items, change status (park/void), and process payments.
* **Role Maps**:
  - **Company Admin**: Gets `order:read` and `order:write`.
  - **Store Manager**: Gets `order:read` and `order:write`.
  - **Cashier**: Gets `order:read` and `order:write`.

---

## 8. API Endpoints

All order endpoints require authentication and active store header context scoping:

* `POST /orders`: Creates a new order in `ACTIVE` state (requires `order:write`).
* `GET /orders`: Lists history of completed and voided orders (requires `order:read`).
* `GET /orders/parked`: Lists currently suspended/parked transactions (requires `order:read`).
* `GET /orders/:id`: Fetches full details, preloads line items and payment logs of a specific order (requires `order:read`).
* `PUT /orders/:id`: Updates cart items, order-level discount, and notes of an active order (requires `order:write`).
* `PUT /orders/:id/status`: Shift order status (e.g. `PARKED`, `VOIDED`, `ACTIVE`) (requires `order:write`).
* `POST /orders/:id/payments`: Submit cash amount tendered. If payment meets total, computes change, generates PDF, processes inventory deductions, dispatches SQS payload, and changes order status to `COMPLETED` (requires `order:write`).

---

## 9. Frontend Point of Sale Client

An interactive client dashboard was built in the React web application:

### POS Dashboard (`🛒 Point of Sale` Tab)
- **Left Column**: Live searchable inventory catalog grid. Cashiers search by SKU or name, filter by category taxonomy, and add products to checkout with a single click.
- **Right Column**: Active checkout cart showing quantities, inline unit item discount configurations, notes, and order discounts.
- **Checkout Modal**: cash preset keys (`$5`, `$10`, `$20`, `$50`, `$100`, `Exact Change`) calculating cash change-due in real time. Shows printable PDF receipts upon success.

### Transactions Logs (`🧾 Sales History` Tab)
- Lists chronological records of store transactions.
- Shows status badges (`COMPLETED`, `VOIDED`, `PARKED`).
- Provides clickable **Receipt** action links to view/print PDFs.
- Provides a **Void Order** link that handles customer returns, triggering backend inventory recovery.
