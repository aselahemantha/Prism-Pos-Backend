# Prism POS — Phase 1 Sprint Plan (Base Module)

This document outlines the detailed execution plan for Phase 1 (Base Module) of the Prism POS.

---

## Sprint 1 — Foundation (Week 1)
- [x] **Initialize Go module**: Set up modular dependencies (`go mod init`).
- [x] **Project Scaffolding**: Standard layout folders (`cmd/`, `internal/`, `pkg/`).
- [x] **Docker Compose Configuration**: local setup mapping PostgreSQL 16 and Redis 7.
- [x] **Platform Structured Logger**: zerolog wrapper for JSON & console logging.
- [x] **Platform Config Loader**: env files loader via Viper.
- [x] **Platform DB Connection**: GORM connection pool for PostgreSQL with custom pooling.
- [x] **Platform Cache**: Redis client connector.
- [x] **Helper Packages**: Standard success and error JSON response formatting.
- [x] **Base Model**: Auto UUID v7 generation, StoreID multi-tenancy, soft delete, and sync version properties.
- [x] **Router Configuration**: API versioning, CORS, request tracing, and custom request logs.
- [x] **Makefile Automation**: make targets for local environment (`make dev`, `make test`, `make docker-up`).

---

## Sprint 2 — Auth + Multi-Store (Week 2)
- [x] **Companies CRUD**: Top-level company/organization structure.
- [x] **Stores CRUD**: Branch locations under a company.
- [x] **Terminals CRUD**: POS device metadata and sync check-pointing tracking.
- [x] **Authentication Services**: Registration, JWT login, stateless token rotation, and invalidation session logic.
- [x] **Store ID Context Middleware**: Extracts user store scope from active authentication token.
- [x] **RBAC (Role-Based Access Control)**: Custom Roles and Permissions structures matching store/company scopes.
- [x] **User Invites & Management**: Account allocation for branch staff.

---

## Sprint 3 — Product + Inventory (Week 3)
- [x] **Categories module**: Product category taxonomy.
- [x] **Products module**: Master catalog items at company level.
- [x] **Product Store Overrides**: Custom price setting, tax overrides, or product availability per individual branch store.
- [x] **Inventory module**: Track stock levels per store branch.
- [x] **Stock Movements**: Keep audit records of stock increments, decrements, and physical adjustments.
- [x] **Stock Alerts**: Send threshold notifications to SQS if stock levels drop below alert thresholds.

---

## Sprint 4 — Orders + Payments (Week 4)
- [x] **Orders Module**: Create, edit, void order entries, apply discounts.
- [x] **Order State Machine**: Flow control (DRAFT → ACTIVE → PARKED ⇄ ACTIVE → COMPLETED).
- [x] **Parked Orders Engine**: Multi-buyer support allowing cashier to suspend current session items and resume later.
- [x] **Cash Payment Processor**: Record cash payments, handle change calculations.
- [x] **Receipt Generator**: PDF template creation uploaded to S3 storage.
- [x] **Order Events**: Publish completion messages to SQS topics for processing.

---

## Sprint 5 — Sync Engine (Week 5)
- [x] **Sync Queue Tables**: Local queue tracking offline mutations on terminal.
- [x] **Sync Pull Endpoint**: Returns server changes for items updated since a terminal's last version.
- [x] **Sync Push Endpoint**: Batches batch operations to reconcile offline transactions idempotently.
- [x] **Conflict Resolution Engine**: Implement rule engines (Client wins for Orders; Server wins for Prices & Inventory).
- [x] **Device Sync Auditing**: Logging framework reporting terminal check-in latency and sync errors.

---

## Sprint 6 — Reports + Polish (Week 6)
- [ ] **Daily Sales Reports**: High-level aggregated statistics per branch.
- [ ] **Top Products Report**: Quantify popular items.
- [ ] **Inventory Valuation**: Financial stock calculation reporting.
- [ ] **CRM Module**: Manage customer profile and basic loyalty levels.
- [ ] **Store Settings Module**: Custom tax defaults and receipt template settings.
- [ ] **Swagger Documentation**: Complete API endpoint details mapping.
- [ ] **Unit & Integration Tests**: Verify GORM schemas, controllers, and database interfaces.
