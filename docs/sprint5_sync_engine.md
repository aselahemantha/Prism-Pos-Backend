# Sprint 5 - Sync Engine Detail Documentation

This document describes in detail the design, architecture, mechanics, conflict resolution engines, and client-side integrations implemented in **Sprint 5 — Sync Engine**.

---

## 1. Directory Structure Additions

We structured the Sync Engine into a modular backend package and integrated it into the frontend React client:

### Backend Architecture (`internal/sync/`)
- **`model.go`**: Defines the GORM schema for `DeviceSyncAudit` to log synchronization performance, latency, record counts, and errors.
- **`repository.go`**: Encapsulates unscoped database operations to fetch modified or soft-deleted records since a terminal's last version across all multi-tenant entities.
- **`service.go`**: Contains pull/push synchronization rules, idempotent inventory adjustments, conflict resolution engines, and auditing log persistence.
- **`handler.go`**: HTTP controller parsing requests, validating `X-Terminal-ID` headers, and formatting responses.
- **`routes.go`**: Maps pull and push endpoints with RBAC checks (`sync:pull` and `sync:push`).

### Frontend Integration (`src/App.tsx`)
- Added offline simulation states, local storage cache layers, custom checkout handlers, and the synchronization loop triggers.

---

## 2. Database Models & Schema Additions

### DeviceSyncAudit (`internal/sync/model.go`)
Tracks synchronization check-ins and performance history.
- `ID`: Primary key, auto-generated UUID.
- `StoreID`: Scopes the audit log to a store branch.
- `TerminalID`: Identifies which POS register device checked in.
- `SyncType`: Sync mode (`pull` or `push`).
- `LastSyncVersion`: The sync version the terminal started with.
- `NewSyncVersion`: The sync version the terminal updated to (for pulls).
- `RecordsPulled`: Total records fetched from server.
- `RecordsPushed`: Total offline records processed by server.
- `Status`: Synchronization status (`success` or `error`).
- `ErrorMessage`: Details of the exception if status is `error`.
- `LatencyMs`: Processing time of the sync request on the server.
- `CreatedAt`: Timestamp of the synchronization check-in.

---

## 3. Sync Engine Mechanics

### Sync Pull Flow (`GET /api/v1/sync/pull`)
1. The terminal makes a pull request passing its `last_sync_version` (default: 0) and terminal ID in the headers.
2. The server queries the database using unscoped queries to retrieve all entities updated or soft-deleted since that version:
   - Categories and Products (scoped by `CompanyID` of authenticated user).
   - ProductStoreOverrides, Inventory records, and Orders (scoped by active `StoreID`).
3. The server computes the maximum `SyncVersion` among all returned entities.
4. Returns the data package along with the new `last_sync_version`.
5. Logs a successful check-in in the audit table.

### Sync Push Flow (`POST /api/v1/sync/push`)
1. The terminal packages a list of completed offline orders and submits them.
2. The server wraps the processing of the batch in a database transaction.
3. For each order:
   - Fetches the existing order by ID (unscoped).
   - Applies the **Conflict Resolution Engine** rules.
   - Adjusts inventory levels idempotently.
   - Saves the updated order metadata, replaces order items and payments.
4. Logs the batch push results (processed records count, latency) in the audit logs.

---

## 4. Conflict Resolution Engine

We implement specific rule engines to resolve data sync conflicts idempotently:

### A. Client Wins for Orders
Orders created or modified on the client terminal are considered the source of truth:
- If an order exists on the server, we replace the server's version with the client's version.
- Prices charged to the customer offline (unit prices, taxes, discount values) are kept exactly as pushed.

### B. Server Wins for Prices & Inventory
Terminals cannot alter master prices or catalog properties directly:
- Direct inventory overrides or catalog edits pushed by terminals are rejected/ignored.
- Master catalog changes on the server propagate to the client during the next pull.

---

## 5. Idempotent Inventory Adjustments

To prevent double-deducting stock levels upon network retries:
1. **Transition to COMPLETED**:
   - If an order does not exist, or exists as `DRAFT`/`ACTIVE` on the server, and is pushed as `COMPLETED`, we decrement store inventory for the items sold and record a `StockMovement`.
2. **Already COMPLETED**:
   - If the order was already completed on the server, we skip inventory decrement. We only update order metadata.
3. **Reversal on VOIDED**:
   - If a previously completed order is pushed as `VOIDED` by the terminal, we reverse the inventory deduction (increment stock) and log a return stock movement.

---

## 6. Frontend Offline Integration

### Offline simulation
The frontend POS contains an interactive navbar toggle (`🟢 Online` / `🔴 Offline Sim`).
When switched to Offline:
- **No Network Calls**: Blocks API updates to prevent cart errors.
- **Local Storage Checkout**: Complete sales locally. Orders are saved into a local completed order queue (`prism_offline_orders`).
- **Immediate UI Updates**: Decrements inventory stock levels locally in state and caches the updated state in `localStorage` so cashiers see real-time updates while offline.
- **Offline Caching**: Replaces fetch endpoints with local storage cache lookups on boot/reload.
- **Unsynced Badge**: Displays a spinning badge of unsynced transactions (e.g. `🔄 Sync (3)`).
- **Auto-Sync**: Automatically triggers synchronization when toggling online.
