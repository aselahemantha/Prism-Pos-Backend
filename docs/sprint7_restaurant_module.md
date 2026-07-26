# Sprint 7 — Restaurant Module Integration & Modular Monolith Architecture

This document describes the architectural design, database schemas, middleware mechanisms, API endpoints, and UI integration for the **Restaurant POS & Kitchen Display System (KDS)** module integrated into Prism POS.

---

## 1. Modular Monolith Architecture

The Restaurant integration uses a **Modular Monolith** pattern. Rather than building a separate standalone microservice, the Restaurant module lives in an isolated package (`internal/restaurant/`) within the same core Go codebase.

### Core Principles
1. **Dynamic Module Activation**: Stores can selectively enable or disable individual capabilities (`retail`, `restaurant`) via Store Module settings.
2. **Polymorphic Transactions**: Standard retail sales and restaurant dining checkouts share the core `Order` ledger (`internal/order`), avoiding financial reporting fragmentation.
3. **Route & Feature Isolation**: API endpoints for restaurant operations are guarded by a dedicated `RequireActiveModule("restaurant")` middleware. If a store deactivates the module, all `/api/v1/restaurant/*` routes return `403 Forbidden`.

---

## 2. Architecture & File Structure

```
GolandProjects/Prism POS/
├── internal/
│   ├── platform/
│   │   ├── middleware/
│   │   │   ├── module.go        # RequireActiveModule middleware
│   │   │   └── module_test.go   # Middleware unit tests
│   │   └── router/
│   │       └── router.go        # Route group setup with module guard
│   ├── store/
│   │   ├── model.go             # StoreModule model & UUID v7 hooks
│   │   ├── repository.go        # ListModules & UpsertModule GORM queries
│   │   ├── service.go           # Module business logic
│   │   ├── handler.go           # GET/PUT /stores/modules HTTP handlers
│   │   └── routes.go            # Module management endpoints
│   ├── order/
│   │   └── model.go             # Order struct extended with restaurant fields
│   └── restaurant/              # Isolated Restaurant Package
│       ├── model.go             # FloorPlan, Table, KitchenTicket, KitchenTicketItem
│       ├── repository.go        # GORM database queries with Preload
│       ├── service.go           # Table status machine & KOT ticket workflows
│       ├── handler.go           # REST controllers for FOH & KDS
│       ├── routes.go            # Route registrations (/api/v1/restaurant)
│       └── restaurant_test.go   # Unit and integration tests
```

---

## 3. Database Schemas

### `StoreModule` (`internal/store/model.go`)
Tracks active feature flags per store location.
- `id` (UUID v7, Primary Key)
- `store_id` (UUID, Foreign Key)
- `module_key` (String, e.g. `"retail"`, `"restaurant"`)
- `is_active` (Boolean, default `true`)

### `FloorPlan` (`internal/restaurant/model.go`)
Represents dining areas or sections (e.g. Main Dining, Terrace, Bar).
- `id` (UUID v7, Primary Key)
- `store_id` (UUID, Foreign Key)
- `name` (String, e.g., `"Main Hall"`)
- `tables` (Has-Many relationship to `Table`)

### `Table` (`internal/restaurant/model.go`)
Represents individual dining tables in a floor plan.
- `id` (UUID v7, Primary Key)
- `store_id` (UUID, Foreign Key)
- `floor_plan_id` (UUID, Foreign Key to FloorPlan)
- `name` (String, e.g., `"Table 04"`)
- `capacity` (Integer, default `4`)
- `status` (Enum: `"EMPTY"`, `"OCCUPIED"`, `"RESERVED"`)

### `KitchenTicket` & `KitchenTicketItem` (KOT) (`internal/restaurant/model.go`)
Represents orders dispatched to kitchen prep staff.
- `KitchenTicket`:
  - `id` (UUID v7, Primary Key)
  - `store_id` (UUID, Foreign Key)
  - `order_id` (UUID, Foreign Key to Order)
  - `ticket_number` (String, e.g., `"KOT-T04-10:45"`)
  - `status` (Enum: `"PENDING"`, `"COOKING"`, `"READY"`, `"SERVED"`)
  - `items` (Has-Many relationship to `KitchenTicketItem`)
- `KitchenTicketItem`:
  - `id` (UUID v7, Primary Key)
  - `kitchen_ticket_id` (UUID, Foreign Key)
  - `product_id` (UUID, Foreign Key)
  - `product_name` (String)
  - `quantity` (Numeric)
  - `notes` (Text, e.g., `"No onions, medium rare"`)
  - `status` (Enum: `"PENDING"`, `"COOKING"`, `"READY"`, `"SERVED"`)

### Core `Order` Extension (`internal/order/model.go`)
Added optional dining fields to core `Order`:
- `table_id` (`*UUID`, Nullable foreign key)
- `service_charge` (Numeric, e.g. 10.00%)
- `tips_amount` (Numeric)
- `guest_count` (Integer, covers)

---

## 4. How It Works (End-to-End Workflow)

```mermaid
sequenceDiagram
    autonumber
    actor Waiter
    actor Chef
    participant FOH as Restaurant POS UI
    participant Middleware as RequireActiveModule
    participant API as Backend (Gin REST)
    participant KDS as Kitchen Display UI

    Note over Waiter, Middleware: 1. Module Guard Check
    FOH->>API: GET /api/v1/restaurant/tables
    API->>Middleware: Validate Store Has "restaurant" Module
    Middleware-->>API: Active (Proceed)
    API-->>FOH: Return Floor Plan & Tables Status

    Note over Waiter, API: 2. Table Seating & Order Creation
    Waiter->>FOH: Select Table 4 (Occupied) -> Add Items
    FOH->>API: POST /api/v1/orders (with table_id & guest_count)
    API-->>FOH: Order Created (ID: ord_123)
    FOH->>API: PUT /api/v1/restaurant/tables/tbl_4/status (Status: OCCUPIED)

    Note over Waiter, KDS: 3. KOT Kitchen Dispatch
    FOH->>API: POST /api/v1/restaurant/kitchen-tickets
    API-->>KDS: New KOT Ticket Arrives (Status: PENDING)

    Note over Chef, KDS: 4. Kitchen Prep
    Chef->>KDS: Click "Start Cooking" -> "Mark Ready"
    KDS->>API: PUT /api/v1/restaurant/kitchen-tickets/kot_1/status

    Note over Waiter, API: 5. Bill Settlement & Split Billing
    Waiter->>FOH: Open Checkout / Split Bill (Equal or By Item)
    FOH->>API: POST /api/v1/orders/ord_123/payments (Settle Total)
    FOH->>API: PUT /api/v1/restaurant/tables/tbl_4/status (Status: EMPTY)
```

### Module Enforcement Middleware (`RequireActiveModule`)
1. Reads `store_id` set by `StoreIDMiddleware` in Gin Context.
2. Queries the `store_modules` table for `store_id`, `module_key`, and `is_active = true`.
3. Backward Compatibility Fallback: If a store has **no** module records, `"retail"` is allowed by default.
4. Returns `403 Forbidden` (`MODULE_INACTIVE`) if requested module is turned off.

---

## 5. API Endpoints Reference

### Store Modules Management
- `GET /api/v1/stores/modules`: List active/inactive feature modules for store.
- `PUT /api/v1/stores/modules`: Toggle module status (`{ "module_key": "restaurant", "is_active": true }`).

### Dining Floor Plans
- `POST /api/v1/restaurant/floor-plans`: Create a new dining section (requires `settings:write`).
- `GET /api/v1/restaurant/floor-plans`: List store floor plans with nested tables (requires `settings:read`).
- `GET /api/v1/restaurant/floor-plans/:id`: Get floor plan details (requires `settings:read`).
- `DELETE /api/v1/restaurant/floor-plans/:id`: Delete a floor plan (requires `settings:write`).

### Tables
- `POST /api/v1/restaurant/tables`: Create a table within a floor plan (requires `settings:write`).
- `GET /api/v1/restaurant/tables`: List all tables with live statuses (requires `order:read`).
- `PUT /api/v1/restaurant/tables/:id/status`: Update table occupancy (`EMPTY`, `OCCUPIED`, `RESERVED`) (requires `order:write`).
- `DELETE /api/v1/restaurant/tables/:id`: Delete a table (requires `settings:write`).

### Kitchen Tickets (KOT) & KDS
- `POST /api/v1/restaurant/kitchen-tickets`: Dispatch KOT to kitchen (requires `order:write`).
- `GET /api/v1/restaurant/kitchen-tickets`: List active tickets with optional `status` filter (requires `order:read`).
- `PUT /api/v1/restaurant/kitchen-tickets/:id/status`: Advance ticket state (`PENDING` → `COOKING` → `READY` → `SERVED`) (requires `order:write`).

---

## 6. Frontend Integrations

- **`RestaurantPOS.tsx`**: Dynamic dining room floor map, table occupancy colors, course/modifier input, and order staging.
- **`KitchenDisplay.tsx`**: Real-time KDS interface for kitchen staff with elapsed tick timers and stage action buttons.
- **`SplitBillModal.tsx`**: Reusable modal offering **Equal Split** and **Split by Item** (per seat item assignment) options with real-time per-person totals calculation.
- **`App.tsx`**: Tab state switcher rendering `RestaurantPOS` when the `restaurant` module is enabled and adding a dedicated Kitchen Display tab to the sidebar navigation.
