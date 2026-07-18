# Sprint 2 - Auth & Multi-Store Detail Documentation

This document describes in detail the authentication, multi-store tenancy, role-based access control (RBAC), and staff invitation system implemented in **Sprint 2 — Auth + Multi-Store**.

---

## 1. Tenancy Hierarchy

Prism POS implements a strict hierarchy to support multi-tenancy SaaS models:
1. **Company**: Top-level corporate entity/organization (e.g., *Prism Corp*).
2. **Store**: Individual branches or warehouse locations belonging to a company (e.g., *Prism Store Colombo*).
3. **Terminal**: Physical register device checkpoints registered under a specific store location.
4. **User**: Staff accounts assigned to roles, scoped to a company and optionally scoped to a single store.

---

## 2. Directory Structure Additions

We structured the Sprint 2 additions in a clean, package-by-feature layout under `internal/`:
* **`internal/auth/`**: Domain models, JWT generation, Redis-based session store, repo/service layers, HTTP handlers, RBAC middlewares, and default seeder.
* **`internal/company/`**: CRUD operations, GORM queries, and handlers for organizations.
* **`internal/store/`**: CRUD operations, GORM queries, and handlers for store branches.
* **`internal/terminal/`**: CRUD operations, GORM queries, and handlers for device registers.

---

## 3. Database Models & Schema Relationships

The following GORM structures were integrated into the auto-migration sequence on server startup:

### Company (`internal/company/model.go`)
Represents the organizational boundaries. Does not have a `StoreID` since it sits above the store scope.
* `ID`: Primary key, auto-generated UUIDv7.
* `Name`: Organization name.
* `Status`: active/inactive status block.

### Store (`internal/store/model.go`)
Represents branch scopes.
* `ID`: Primary key, auto-generated UUIDv7.
* `CompanyID`: Foreign key to parent Company.

### Terminal (`internal/terminal/model.go`)
Represents point-of-sale hardware units.
* Embeds `common.BaseModel` (inherits `StoreID`, `SyncVersion`, and `ClientID`).
* `DeviceCode`: Unique code/serial number used by registers for connection handshake.
* `LastSyncAt` / `LastSyncVersion`: Tracks pull sync markers for the terminal check-ins.

### Users & RBAC (`internal/auth/model.go`)
* **`User`**: Account holders. Includes hashed passwords (using `bcrypt`) and references a `RoleID`. `StoreID` is nullable: if null, the user is a `Company Admin` with cross-store administrative rights.
* **`Role`**: Grouping of access privileges. Can have a null `CompanyID` for system-wide standard roles, or a specific `CompanyID` for custom roles. Contains a many-to-many relationship with `Permission` via the `role_permissions` join table.
* **`Permission`**: Granular access action tokens (e.g., `store:write`, `terminal:read`).
* **`UserInvite`**: Recipient details (`Email`), role target, secure hash `Token`, expiration date, and state (`pending`, `accepted`, `expired`).

---

## 4. Authentication, Token Rotation & Session Logic

To deliver secure, scalable, and stateless API consumption:
1. **Access Token**: Short-lived JWT (default 15 minutes) carrying the user's signature validation context (`user_id`, `company_id`, `store_id`, `role`, and `permissions`). Checked statelessly by the backend.
2. **Refresh Token**: Long-lived JWT (default 7 days) carrying a unique `jti` (JWT ID).
3. **Redis Session Tracker**:
   * When a user logs in, the `jti` is stored in Redis under the key `auth:refresh:<jti>` mapped to the user ID.
   * **Token Rotation**: On `/auth/refresh`, the handler verifies the token, checks the JTI in Redis, deletes the old JTI, generates new Access and Refresh tokens with a *new* JTI, and registers it in Redis. If a JTI is reused or missing, access is immediately revoked.
   * **Logout**: On `/auth/logout`, the refresh token JTI is deleted from Redis, invalidating any future rotation attempts.

---

## 5. Security & Tenant Context Middlewares

Configured in `internal/auth/middleware.go`:

### `AuthMiddleware(cfg)`
Parses the `Authorization: Bearer <token>` header, verifies the signature using `JWTSecret`, extracts payload fields, and sets them in the Gin context.

### `StoreIDMiddleware(db)`
Scopes database requests by extracting the active store:
1. If the user's active token is already scoped to a store (e.g. Cashiers/Store Managers), it enforces that `store_id`.
2. If the user's active token is unscoped (Company Admins), they can pass an `X-Store-ID` header or query parameter. The middleware checks that the requested store belongs to their company before granting access.

### `RequirePermissions(perms ...string)`
Verifies that the authenticated user's permission slice contains all required action permission strings before allowing execution of the handler.

---

## 6. Default Data Seeder

Implemented in `internal/auth/seeder.go` and executed on startup:
* **Permissions seeded**: `company:read`, `company:write`, `store:read`, `store:write`, `terminal:read`, `terminal:write`, `invite:create`.
* **Standard roles populated**:
  * **Company Admin**: Grants all permissions.
  * **Store Manager**: Grants `store:read`, `terminal:read`, `terminal:write`, `invite:create`.
  * **Cashier**: Grants `store:read`, `terminal:read`.

---

## 7. API Endpoints

### Auth API (`/api/v1/auth`)
* `POST /register`: Registers a new company, its first store, and a company admin user.
* `POST /login`: Authenticates password and returns access/refresh tokens.
* `POST /refresh`: Rotates credentials using the refresh token.
* `POST /logout`: Revokes active refresh session in Redis.
* `POST /invites`: Creates a pending invitation token (requires `invite:create`).
* `POST /accept-invite`: Completes user registration from invite tokens.

### Company CRUD (`/api/v1/companies`)
* `POST /`: Create company.
* `GET /:id`: Get company details (tenant-isolated).
* `PUT /:id`: Update company details.
* `DELETE /:id`: Soft delete company.
* `GET /`: Lists user's company.

### Store CRUD (`/api/v1/stores`)
* `POST /`: Create store.
* `GET /:id`: Get store details.
* `PUT /:id`: Update store details.
* `DELETE /:id`: Soft delete store.
* `GET /`: Lists stores under user's company.

### Terminal CRUD (`/api/v1/terminals`)
* `POST /`: Create terminal.
* `GET /:id`: Get terminal details.
* `PUT /:id`: Update terminal details.
* `DELETE /:id`: Soft delete terminal.
* `GET /`: Lists terminals under the scoped store.
