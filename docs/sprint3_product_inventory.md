# Sprint 3 - Product & Inventory Detail Documentation

This document describes in detail the product catalog, category taxonomy, store-level pricing/tax overrides, inventory tracking, stock movements audit logging, and SQS alert notification system implemented in **Sprint 3 — Product + Inventory**.

---

## 1. Directory Structure Additions

We organized the additions into two highly cohesive packages in `internal/` to keep catalog management decoupled from operational inventory tracking:
* **`internal/catalog/`**:
  * `model.go`: Database models for Categories, Products, and ProductStoreOverrides.
  * `repository.go`: Database operations, specifically including composite join queries to resolve store overrides.
  * `service.go`: Business logic validation (e.g. hierarchical category check, price range check).
  * `handler.go`: HTTP controllers parsing payloads, routing, and checking store contexts.
  * `routes.go`: Routing tables with RBAC permission bindings.
* **`internal/inventory/`**:
  * `model.go`: Database models for Inventory and StockMovements.
  * `sqs_publisher.go`: Abstraction for queue alerts, including the AWS SQS SDK implementation and mock log fallback.
  * `repository.go`: Database operations supporting transactional queries.
  * `service.go`: Transactional workflows to adjust stock, log movement records, and check alert thresholds in background goroutines.
  * `handler.go`: Controllers mapping HTTP requests to inventory services.
  * `routes.go`: Routing tables with RBAC bindings.

---

## 2. Database Models & Schema Relationships

The following models were registered for AutoMigration on startup:

### Category (`internal/catalog/model.go`)
Represents the taxonomy to classify products. Scoped at the Company level.
* `ID`: Primary key, auto-generated UUIDv7.
* `CompanyID`: Scopes the category to a company.
* `Name` / `Description`: Text details.
* `ParentID`: Nullable pointer to self category, allowing hierarchical sub-categories.

### Product (`internal/catalog/model.go`)
Represents the master catalog items. Scoped at the Company level.
* `ID`: Primary key, auto-generated UUIDv7.
* `CompanyID`: Scopes the catalog item to a company.
* `CategoryID`: Optional pointer to Category.
* `Name` / `SKU` / `Barcode` / `Description`: Core identifying metadata. SKU is unique.
* `Price` / `CostPrice` / `TaxRate`: Base financial and taxation values.

### ProductStoreOverride (`internal/catalog/model.go`)
Allows individual stores to customize pricing, taxes, or availability.
* `ID`: Primary key, auto-generated UUIDv7.
* `StoreID` / `ProductID`: Scopes the override to a branch and item (with a joint unique index `idx_store_product`).
* `Price` / `TaxRate`: Overridden values (nullable, falls back to base Product fields if nil).
* `IsAvailable`: Overridden availability flag.

### Inventory (`internal/inventory/model.go`)
Tracks the real-time stock balance in each store.
* `ID`: Primary key, auto-generated UUIDv7.
* `StoreID` / `ProductID`: Unique index `idx_store_product_inv` mapping product stock per store.
* `Quantity`: Numeric decimal supporting fractional items (e.g., weighted food).
* `ReorderLevel`: Safety threshold. Stock dropping below this triggers alerts.

### StockMovement (`internal/inventory/model.go`)
Chronological audit logs of all mutations.
* `StoreID` / `ProductID`: Scopes where and what item moved.
* `Quantity`: Positive for increments (receptions, returns, corrections) and negative for decrements (sales, damages).
* `Type`: Enums representing the transaction (`receive`, `sale`, `adjustment`, `return`, `damage`).
* `ReferenceID` / `Reason`: References transaction source (e.g. Invoice ID, PO number) and explanations.

---

## 3. Product Store Overrides & Fallback Resolution

To allow offline terminals to fetch correct prices dynamically:
1. When products are listed or retrieved under a store context (headers `X-Store-ID` or query params), the database performs a `LEFT JOIN`:
   ```sql
   LEFT JOIN product_store_overrides o ON o.product_id = products.id AND o.store_id = ? AND o.deleted_at IS NULL
   ```
2. The values are scanned into a flat struct and compiled into a `ProductResponse` carrying computed active values:
   * **Active Price**: `COALESCE(override.Price, product.Price)`
   * **Active Tax Rate**: `COALESCE(override.TaxRate, product.TaxRate)`
   * **Active Availability**: `COALESCE(override.IsAvailable, true)`
   * **IsOverridden**: Boolean flag signaling whether overrides were applied.

---

## 4. SQS Queue Alerts & Low Stock Thresholds

1. When a stock movement decrement occurs (`quantity < 0`), GORM checks the new inventory balance.
2. If `newQuantity < ReorderLevel`, the service pulls the product name/SKU and triggers a background publisher.
3. **QueuePublisher Abstraction**:
   * Uses `github.com/aws/aws-sdk-go-v2/service/sqs` to configure SendMessage payloads.
   * **Graceful degradation**: If `SQS_ALERTS_QUEUE_URL` is empty (local developer environment), it defaults to a `mockQueuePublisher` which logs warning notices using the structured logger to prevent runtime crashes.
   * **Background dispatch**: Executed in a goroutine outside the database transaction, preventing AWS network latency from locking database pool connections.

---

## 5. Permissions & Seeder Additions

Seeded in `internal/auth/seeder.go`:
* **New Permissions**:
  * `product:read`: Read categories, products, and overrides.
  * `product:write`: Create/Modify categories, products, and overrides.
  * `inventory:read`: Read store stock levels and movements logs.
  * `inventory:write`: Adjust stock levels and set reorder alert thresholds.
* **Role mappings**:
  * **Company Admin**: Full access (gets all 4 permissions).
  * **Store Manager**: Gets `product:read`, `inventory:read`, and `inventory:write` (can adjust stock and thresholds at their branch, but cannot modify corporate catalog products).
  * **Cashier**: Gets `product:read` and `inventory:read` (operational POS sales access).

---

## 6. API Endpoints

### Catalog API (`/api/v1/categories` & `/api/v1/products`)
* `POST /categories`: Create category (requires `product:write`).
* `GET /categories`: List categories (requires `product:read`).
* `GET /categories/:id`: Get category (requires `product:read`).
* `PUT /categories/:id`: Update category (requires `product:write`).
* `DELETE /categories/:id`: Delete category (requires `product:write`).

* `POST /products`: Create product (requires `product:write`).
* `GET /products`: List products (requires `product:read`. Scopes overrides if `X-Store-ID` is present).
* `GET /products/:id`: Get product (requires `product:read`. Scopes override if `X-Store-ID` is present).
* `PUT /products/:id`: Update product (requires `product:write`).
* `DELETE /products/:id`: Delete product (requires `product:write`).

* `POST /products/:id/overrides`: Upsert pricing/tax override for a store (requires `inventory:write`).
* `DELETE /products/:id/overrides/:store_id`: Remove override back to base values (requires `inventory:write`).

### Inventory API (`/api/v1/inventory`)
* `GET /inventory`: List stock levels in current store context (requires `inventory:read`).
* `GET /inventory/:product_id`: Get stock level of a product (requires `inventory:read`).
* `PUT /inventory/reorder-levels`: Set reorder threshold (requires `inventory:write`).
* `POST /inventory/movements`: Log manual adjustments, receptions, returns, or damages (requires `inventory:write`).
* `GET /inventory/movements/logs`: Chronological log of movements (requires `inventory:read`).
