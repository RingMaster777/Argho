# Argho - Comprehensive Project Documentation

**Modern Inventory Management System for Flutter Mobile Apps**

---

## Table of Contents

1. [Overview](#overview)
2. [Architecture](#architecture)
3. [Project Structure](#project-structure)
4. [Database Schema](#database-schema)
5. [API Endpoints](#api-endpoints)
6. [Component Details](#component-details)
7. [Setup & Installation](#setup--installation)
8. [Development Guide](#development-guide)

---

## Overview

**Argho** is a production-ready, cloud-native inventory management system built with Go, Echo, and PostgreSQL. Designed as a backend for Flutter mobile applications, it provides comprehensive inventory tracking with warehouse management, product catalog, and stock movement auditing.

### Key Features

- ✅ RESTful API with 25+ endpoints
- ✅ JWT-based authentication & role-based access control
- ✅ Multi-warehouse inventory management
- ✅ Stock movement tracking with audit trail
- ✅ Complete input validation (field-level, business logic)
- ✅ Structured logging with slog
- ✅ PostgreSQL with GORM ORM
- ✅ Docker-ready deployment
- ✅ Interactive Swagger documentation
- ✅ Comprehensive error handling
- ✅ Graceful shutdown support

---

## Architecture

### 5-Layer Clean Architecture

```
┌─────────────────────────────────────────┐
│         HTTP Handlers Layer             │ (HTTP endpoints, request/response)
├─────────────────────────────────────────┤
│         Use Case Layer                  │ (Business logic, validation)
├─────────────────────────────────────────┤
│         Repository Layer                │ (Data access, GORM)
├─────────────────────────────────────────┤
│         Domain Layer                    │ (Entities, DTOs, interfaces)
├─────────────────────────────────────────┤
│      Infrastructure Layer               │ (DB, Config, Logger)
└─────────────────────────────────────────┘
```

### Design Patterns Used

| Pattern                  | Purpose                     | Location               |
| ------------------------ | --------------------------- | ---------------------- |
| **Repository Pattern**   | Abstract data access layer  | `/internal/repository` |
| **Dependency Injection** | Loose coupling, testability | `cmd/server/main.go`   |
| **Factory Pattern**      | Domain entity creation      | Domain models          |
| **Strategy Pattern**     | Different movement types    | Stock movements        |
| **Middleware Chain**     | Cross-cutting concerns      | `/internal/middleware` |
| **Error Wrapping**       | Rich error context          | `pkg/errors`           |

### Data Flow Example: Create Product

```
HTTP Request
    ↓
ProductHandler.CreateProduct()
    ↓
Validate Input (validator)
    ↓
ProductUsecase.CreateProduct()
    ├─ Validate warehouse exists
    ├─ Check SKU uniqueness
    └─ Call repository
        ↓
ProductRepository.Create()
    ↓
GORM → PostgreSQL
    ↓
HTTP Response (201 Created)
```

---

## Project Structure

```
argho/
├── cmd/
│   ├── server/
│   │   └── main.go              # Server entry point, route registration
│   └── init-db/
│       └── main.go              # Database initialization utility
│
├── internal/
│   ├── config/
│   │   └── config.go            # Environment config loading
│   │
│   ├── domain/
│   │   ├── product.go           # Product entity & DTOs
│   │   ├── warehouse.go         # Warehouse entity & DTOs
│   │   ├── user.go              # User entity & auth DTOs
│   │   ├── stock_movement.go    # Stock movement entity & DTOs
│   │   └── interfaces.go        # Repository interfaces
│   │
│   ├── repository/
│   │   ├── product_repository.go         # Product CRUD operations
│   │   ├── warehouse_repository.go       # Warehouse CRUD operations
│   │   ├── user_repository.go            # User CRUD operations
│   │   └── stock_movement_repository.go  # Stock movement CRUD operations
│   │
│   ├── usecase/
│   │   ├── product_usecase.go          # Product business logic
│   │   ├── warehouse_usecase.go        # Warehouse business logic
│   │   ├── user_usecase.go             # Authentication & user logic
│   │   └── stock_movement_usecase.go   # Stock tracking logic
│   │
│   ├── handler/
│   │   ├── product_handler.go          # Product HTTP endpoints
│   │   ├── warehouse_handler.go        # Warehouse HTTP endpoints
│   │   ├── user_handler.go             # Auth HTTP endpoints
│   │   ├── stock_movement_handler.go   # Stock movement HTTP endpoints
│   │   └── health_handler.go           # Health check endpoints
│   │
│   └── middleware/
│       ├── auth.go              # JWT validation
│       ├── logging.go           # Request/response logging
│       └── cors.go              # CORS headers
│
├── pkg/
│   ├── errors/
│   │   └── errors.go            # Custom error types & responses
│   ├── logger/
│   │   └── logger.go            # Structured logging wrapper
│   └── pagination/
│       └── pagination.go        # Pagination helpers
│
├── migrations/
│   └── 001_init_schema.sql      # Database schema
│
├── api/
│   └── openapi.yaml             # OpenAPI 3.0 specification
│
├── Dockerfile                   # Multi-stage Docker build
├── docker-compose.yml           # Local development setup
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── Makefile                     # Build & dev commands
└── .env.example                 # Configuration template
```

### Key Directories Explained

- **cmd/** - Executable applications (server, utilities)
- **internal/** - Private application code (not importable by others)
- **pkg/** - Reusable packages (could be extracted to libraries)
- **migrations/** - Database schema versioning
- **api/** - API documentation and specifications

---

## Database Schema

### Users Table

```sql
CREATE TABLE users (
  id UUID PRIMARY KEY,
  email VARCHAR(255) UNIQUE NOT NULL,
  password VARCHAR(255) NOT NULL,          -- SHA-256 hashed
  first_name VARCHAR(100) NOT NULL,
  last_name VARCHAR(100) NOT NULL,
  role VARCHAR(50) DEFAULT 'STAFF',        -- ADMIN, MANAGER, STAFF, VIEWER
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP NULL,               -- Soft delete
  INDEX idx_email (email),
  INDEX idx_role (role),
  INDEX idx_deleted_at (deleted_at)
);
```

**What it represents:** User accounts with authentication credentials. Role field enables role-based access control (RBAC). Soft delete allows data archival.

---

### Warehouses Table

```sql
CREATE TABLE warehouses (
  id UUID PRIMARY KEY,
  name VARCHAR(100) NOT NULL,
  location VARCHAR(100) NOT NULL,
  address VARCHAR(250) NOT NULL,
  city VARCHAR(100) NOT NULL,
  country VARCHAR(100) NOT NULL,
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP NULL,
  UNIQUE(name, location),                  -- Prevent duplicates
  INDEX idx_location (location),
  INDEX idx_deleted_at (deleted_at)
);
```

**What it represents:** Physical warehouse locations. Unique constraint on (name, location) prevents creating identical warehouses. `is_active` enables/disables warehouses.

---

### Products Table

```sql
CREATE TABLE products (
  id UUID PRIMARY KEY,
  sku VARCHAR(50) UNIQUE NOT NULL,         -- Stock Keeping Unit
  name VARCHAR(255) NOT NULL,
  description TEXT,
  category VARCHAR(100) NOT NULL,
  price NUMERIC(10,2) NOT NULL,            -- Selling price
  cost_price NUMERIC(10,2) NOT NULL,       -- Purchase cost
  quantity INTEGER DEFAULT 0,              -- Current stock
  min_quantity INTEGER DEFAULT 0,          -- Reorder point
  max_quantity INTEGER DEFAULT 0,          -- Maximum stock
  warehouse_id UUID NOT NULL REFERENCES warehouses(id),
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW(),
  deleted_at TIMESTAMP NULL,
  INDEX idx_sku (sku),
  INDEX idx_name (name),
  INDEX idx_category (category),
  INDEX idx_warehouse_id (warehouse_id),
  INDEX idx_deleted_at (deleted_at)
);
```

**What it represents:** Inventory items with pricing and stock levels. SKU uniqueness prevents duplicates. Min/Max quantities trigger alerts. Quantity tracks real-time stock.

---

### Stock Movements Table

```sql
CREATE TABLE stock_movements (
  id UUID PRIMARY KEY,
  product_id UUID NOT NULL REFERENCES products(id),
  warehouse_id UUID NOT NULL REFERENCES warehouses(id),
  type VARCHAR(20) NOT NULL,               -- IN, OUT, ADJUST, RETURN
  quantity INTEGER NOT NULL,               -- Amount of movement
  reference VARCHAR(100),                  -- PO#, Order#, etc.
  notes VARCHAR(500),                      -- Reason/details
  created_by UUID NOT NULL REFERENCES users(id),  -- Audit trail
  created_at TIMESTAMP DEFAULT NOW(),
  INDEX idx_product_id (product_id),
  INDEX idx_warehouse_id (warehouse_id),
  INDEX idx_type (type),
  INDEX idx_created_at (created_at DESC)   -- Fast chronological queries
);
```

**What it represents:** Complete audit trail of inventory changes. Type enum (IN/OUT/ADJUST/RETURN) categorizes movements. `created_by` tracks who made the change. Ordered by `created_at DESC` for most-recent-first retrieval.

---

## API Endpoints

Base URL: `http://localhost:8080/api/v1`

### Authentication Endpoints

#### Register User

```http
POST /auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123",
  "first_name": "John",
  "last_name": "Doe"
}

Response 201:
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "role": "STAFF",
  "is_active": true,
  "created_at": "2026-02-18T10:00:00Z"
}
```

#### Login

```http
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123"
}

Response 200:
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "role": "STAFF",
    ...
  }
}
```

### Warehouse Endpoints

#### List Warehouses

```http
GET /warehouses
Authorization: Bearer {token}

Response 200:
{
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "name": "Main Warehouse",
      "location": "New York",
      "address": "123 Industrial Ave",
      "city": "New York",
      "country": "USA",
      "is_active": true,
      "created_at": "2026-02-18T10:00:00Z"
    }
  ]
}
```

#### Create Warehouse

```http
POST /warehouses
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "Regional Hub",
  "location": "Los Angeles",
  "address": "456 Commerce St",
  "city": "Los Angeles",
  "country": "USA"
}

Response 201: (warehouse object)
```

#### Get Warehouse

```http
GET /warehouses/{id}
Authorization: Bearer {token}
Response 200: (warehouse object)
```

#### Update Warehouse

```http
PUT /warehouses/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "name": "Updated Name"
}

Response 200: (updated warehouse)
```

#### Delete Warehouse

```http
DELETE /warehouses/{id}
Authorization: Bearer {token}
Response 204: No Content
```

### Product Endpoints

#### List Products (with Pagination)

```http
GET /products?page=1&page_size=10
Authorization: Bearer {token}

Response 200:
{
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440002",
      "sku": "PROD-001",
      "name": "Widget A",
      "category": "Electronics",
      "price": 99.99,
      "cost_price": 50.00,
      "quantity": 150,
      "min_quantity": 50,
      "max_quantity": 500,
      "warehouse_id": "550e8400-e29b-41d4-a716-446655440001",
      "is_active": true,
      "created_at": "2026-02-18T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total": 45,
    "total_pages": 5,
    "has_next": true,
    "has_prev": false
  }
}
```

#### Create Product

```http
POST /products
Authorization: Bearer {token}
Content-Type: application/json

{
  "sku": "PROD-002",
  "name": "Widget B",
  "description": "High-quality widget",
  "category": "Electronics",
  "price": 129.99,
  "cost_price": 60.00,
  "min_quantity": 30,
  "max_quantity": 400,
  "warehouse_id": "550e8400-e29b-41d4-a716-446655440001"
}

Response 201: (product object)
```

#### Get Product

```http
GET /products/{id}
Authorization: Bearer {token}
Response 200: (product object)
```

#### Update Product

```http
PUT /products/{id}
Authorization: Bearer {token}
Content-Type: application/json

{
  "price": 119.99,
  "quantity": 200
}

Response 200: (updated product)
```

#### Delete Product

```http
DELETE /products/{id}
Authorization: Bearer {token}
Response 204: No Content
```

#### Products by Warehouse

```http
GET /warehouses/{warehouse_id}/products?page=1&page_size=10
Authorization: Bearer {token}
Response 200: (paginated products)
```

### Stock Movement Endpoints

#### Record Stock Movement

```http
POST /stock-movements
Authorization: Bearer {token}
Content-Type: application/json

{
  "product_id": "550e8400-e29b-41d4-a716-446655440002",
  "warehouse_id": "550e8400-e29b-41d4-a716-446655440001",
  "type": "IN",
  "quantity": 50,
  "reference": "PO-12345",
  "notes": "Received from supplier"
}

Response 201:
{
  "id": "550e8400-e29b-41d4-a716-446655440099",
  "product_id": "550e8400-e29b-41d4-a716-446655440002",
  "type": "IN",
  "quantity": 50,
  "reference": "PO-12345",
  "notes": "Received from supplier",
  "created_by": "550e8400-e29b-41d4-a716-446655440000",
  "created_at": "2026-02-18T10:05:00Z"
}
```

**Movement Types:**

- `IN` - Stock received/inbound
- `OUT` - Stock issued/outbound
- `ADJUST` - Manual quantity adjustment
- `RETURN` - Returned/defective items

#### List Stock Movements

```http
GET /stock-movements?page=1&page_size=10
Authorization: Bearer {token}
Response 200: (paginated movements)
```

#### Get Movement History for Product

```http
GET /products/{product_id}/movements?page=1
Authorization: Bearer {token}
Response 200: (movements with pagination)
```

### Health Endpoints

#### Health Check

```http
GET /health
Response 200:
{
  "status": "ok",
  "timestamp": "2026-02-18T10:00:00Z"
}
```

#### Readiness Check

```http
GET /ready
Response 200:
{
  "status": "ready",
  "database": "connected"
}
```

### Swagger UI

```
GET /swagger
```

Interactive API documentation with all endpoints and schemas.

---

## Component Details

### Domain Layer (`internal/domain/`)

**Purpose:** Define business entities and data transfer objects (DTOs). Contains no business logic or database access.

#### Product Model

- Represents inventory items
- Fields: SKU (unique), name, category, pricing, quantity tracking
- Validation: SKU 3-50 chars, price/cost > 0, warehouse required
- Factory: `NewProduct()` creates with UUID

#### User Model

- Represents system users
- Fields: email (unique), hashed password, role-based access
- Roles: ADMIN, MANAGER, STAFF, VIEWER
- Validation: valid email, password 8+ chars

#### Warehouse Model

- Represents storage locations
- Fields: name, location, address, city, country
- Constraint: unique (name, location) pair
- Validation: all fields required, reasonable lengths

#### StockMovement Model

- Represents inventory transactions
- Fields: product_id, warehouse_id, type (IN/OUT/ADJUST/RETURN), quantity
- Includes: reference (PO#), notes, audit trail (created_by)
- Validation: only 4 types allowed, quantity > 0

---

### Repository Layer (`internal/repository/`)

**Purpose:** Encapsulate data access using GORM. All database operations happen here.

#### ProductRepository

```go
type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    GetByID(ctx context.Context, id string) (*Product, error)
    GetBySKU(ctx context.Context, sku string) (*Product, error)
    GetAll(ctx context.Context, limit, offset int) ([]*Product, int64, error)
    GetByWarehouse(ctx context.Context, warehouseID string, limit, offset int) ([]*Product, int64, error)
    Update(ctx context.Context, product *Product) error
    Delete(ctx context.Context, id string) error
}
```

#### UserRepository

```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    GetByID(ctx context.Context, id string) (*User, error)
    GetByEmail(ctx context.Context, email string) (*User, error)
    GetAll(ctx context.Context, limit, offset int) ([]*User, int64, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id string) error
}
```

Similar interfaces exist for Warehouse and StockMovement.

---

### Use Case Layer (`internal/usecase/`)

**Purpose:** Implement business logic. Orchestrate repositories, validate business rules, handle errors.

#### ProductUsecase Logic

**CreateProduct:**

1. Validate input (field validation in handler)
2. Check warehouse exists
3. Check SKU not already used
4. Call repository.Create()
5. Return product or error

**UpdateProduct:**

1. Get product from repository
2. Apply updates (partial update with pointers)
3. Save to repository
4. Return updated product

**GetProductsByWarehouse:**

1. Pagination from query params
2. Query repository with limit/offset
3. Calculate pagination metadata
4. Return with pagination info

---

### Handler Layer (`internal/handler/`)

**Purpose:** Handle HTTP requests/responses. Parse input, call use cases, format responses.

#### ProductHandler Pattern

```go
func (h *ProductHandler) CreateProduct(c echo.Context) error {
    // 1. Parse JSON
    var req domain.CreateProductRequest
    if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
        return c.JSON(http.StatusBadRequest, errorResponse)
    }

    // 2. Validate
    if err := h.validator.Struct(req); err != nil {
        return c.JSON(http.StatusBadRequest, validationError)
    }

    // 3. Call use case
    product, err := h.usecase.CreateProduct(c.Request().Context(), req)
    if err != nil {
        appErr := err.(*apperrors.AppError)
        return c.JSON(appErr.Status, appErr.ToErrorResponse())
    }

    // 4. Return response
    return c.JSON(http.StatusCreated, product)
}
```

---

### Middleware Layer (`internal/middleware/`)

#### AuthMiddleware

- Validates JWT token from `Authorization: Bearer {token}` header
- Whitelisted public routes: `/auth/register`, `/auth/login`, `/health`, `/ready`, `/swagger`, `/api/openapi.yaml`
- Stores user info in context: `user_id`, `email`, `role`

#### LoggingMiddleware

- Logs all requests: method, path, remote IP, query params
- Logs responses: status code, response time
- Uses structured logging with slog

#### CORSMiddleware

- Allows all origins (\*)
- Handles preflight OPTIONS requests
- Enables credentials

---

### Error Handling (`pkg/errors/`)

**Custom Error Types:**

```go
type AppError struct {
    Code    string // Machine-readable error code
    Message string // User-friendly message
    Details string // Technical details
    Status  int    // HTTP status code
    Err     error  // Wrapped error
}
```

**Error Codes:**

- `VALIDATION_ERROR` → 400 Bad Request
- `UNAUTHORIZED` → 401 Unauthorized
- `FORBIDDEN` → 403 Forbidden
- `NOT_FOUND` → 404 Not Found
- `CONFLICT` → 409 Conflict (e.g., duplicate SKU)
- `INTERNAL_ERROR` → 500 Internal Server Error

---

### Logging (`pkg/logger/`)

Uses Go's native `log/slog` (structured logging):

```go
log.InfoRequest("User registered",
    slog.String("email", user.Email),
    slog.String("user_id", user.ID),
)
```

Output (development - text):

```
time=2026-02-18T10:00:00.000+06:00 level=INFO msg="User registered" email=user@example.com user_id=550e8400...
```

Output (production - JSON):

```json
{
  "time": "2026-02-18T10:00:00Z",
  "level": "INFO",
  "msg": "User registered",
  "email": "user@example.com",
  "user_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

### Pagination (`pkg/pagination/`)

```go
type Pagination struct {
    Page       int   `json:"page"`
    PageSize   int   `json:"page_size"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
    HasNext    bool  `json:"has_next"`
    HasPrev    bool  `json:"has_prev"`
}

// Usage
pag := pagination.NewPagination(page, pageSize, totalCount)
// {
//   "page": 1,
//   "page_size": 10,
//   "total": 45,
//   "total_pages": 5,
//   "has_next": true,
//   "has_prev": false
// }
```

---

## Setup & Installation

### Prerequisites

- Go 1.23+
- PostgreSQL (local installation)
- Docker (optional, for containerization)

### Configuration

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Edit `.env` with your PostgreSQL credentials:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=admin        # Your PostgreSQL password
DB_NAME=argho
DB_SSLMODE=disable

SERVER_HOST=0.0.0.0
SERVER_PORT=8080

JWT_SECRET=your-secret-key-here
JWT_TTL=24               # Hours
```

### Initialize Database

```bash
go run ./cmd/init-db/main.go
```

This creates the `argho` database and applies schema from migrations.

### Start Server

```bash
go run ./cmd/server/main.go
```

Server runs on: http://localhost:8080

Access Swagger UI: http://localhost:8080/swagger

### Using Docker

```bash
docker-compose up -d     # Start PostgreSQL + create schema
go run ./cmd/server/main.go
```

---

## Development Guide

### Project Commands

Available in `Makefile`:

```bash
make build              # Build executable
make run                # Run server
make dev                # Run with hot reload (requires air)
make test               # Run tests
make fmt                # Format code
make lint               # Run linter
make docker-up          # Start Docker Compose
make docker-down        # Stop Docker Compose
make clean              # Clean build artifacts
```

### Adding a New Feature

**Example: Add "Supplier" entity**

1. **Create Domain Model** (`internal/domain/supplier.go`)

```go
type Supplier struct {
    ID       string
    Name     string
    Email    string
    Phone    string
    Address  string
    CreatedAt time.Time
}

type CreateSupplierRequest struct {
    Name    string `validate:"required,min=2,max=100"`
    Email   string `validate:"required,email"`
    Phone   string `validate:"required"`
    Address string `validate:"required,min=10"`
}
```

2. **Create Repository** (`internal/repository/supplier_repository.go`)

```go
type SupplierRepository struct {
    db *gorm.DB
}

func (r *SupplierRepository) Create(ctx context.Context, supplier *Supplier) error {
    return r.db.WithContext(ctx).Create(supplier).Error
}
// ... other CRUD methods
```

3. **Create Use Case** (`internal/usecase/supplier_usecase.go`)

```go
type SupplierUsecase struct {
    repo *repository.SupplierRepository
}

func (u *SupplierUsecase) CreateSupplier(ctx context.Context, req domain.CreateSupplierRequest) (*domain.SupplierResponse, error) {
    // Validate business rules
    // Call repository
    // Return response
}
```

4. **Create Handler** (`internal/handler/supplier_handler.go`)

```go
func (h *SupplierHandler) CreateSupplier(c echo.Context) error {
    var req domain.CreateSupplierRequest
    // Parse, validate, call usecase, return response
}
```

5. **Register Routes** (`cmd/server/main.go`)

```go
suppliers := v1.Group("/suppliers")
suppliers.POST("", sh.CreateSupplier)
suppliers.GET("", sh.GetAllSuppliers)
suppliers.GET("/:id", sh.GetSupplier)
```

6. **Run Migrations** (add to `migrations/001_init_schema.sql`)

```sql
CREATE TABLE suppliers (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    phone VARCHAR(20),
    address TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);
```

---

### Testing Endpoints

**Using cURL:**

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "TestPass123",
    "first_name": "Test",
    "last_name": "User"
  }'

# Login
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "TestPass123"
  }' | jq -r '.token')

# Create warehouse
curl -X POST http://localhost:8080/api/v1/warehouses \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Main Storage",
    "location": "New York",
    "address": "123 Main St",
    "city": "New York",
    "country": "USA"
  }'
```

---

### Technology Stack

| Component      | Technology  | Version | Purpose                   |
| -------------- | ----------- | ------- | ------------------------- |
| Language       | Go          | 1.23+   | Backend language          |
| Web Framework  | Echo        | v4.11   | HTTP routing & middleware |
| Database       | PostgreSQL  | 13+     | Data persistence          |
| ORM            | GORM        | v1.25   | Database abstraction      |
| Authentication | JWT         | v5.2    | Token-based auth          |
| Validation     | Validator   | v10.19  | Input validation          |
| UUID           | google/uuid | v1.6    | ID generation             |
| Logging        | slog        | native  | Structured logging        |
| Config         | godotenv    | v1.5    | Environment variables     |
| Container      | Docker      | 28.3+   | Containerization          |

---

### Performance Considerations

1. **Database Indexes**
   - SKU is unique (prevents duplicates)
   - Foreign key indexes on product_id, warehouse_id
   - Soft delete indexes for filtering
   - Created timestamps indexed for chronological queries

2. **Connection Pooling**
   - Min connections: 5
   - Max connections: 25
   - Configurable via .env

3. **Pagination**
   - Default 10 items per page
   - Max 100 items per page
   - Prevents fetching entire tables

4. **Logging**
   - Production: JSON output (structured, machine-readable)
   - Development: Text output (human-readable)

---

### Security Features

1. **Authentication**
   - JWT tokens with 24-hour TTL
   - Token includes user_id, email, role, expiration
   - Secret key configurable via environment

2. **Password Security**
   - Hashed with SHA-256
   - Minimum 8 characters in validation
   - Never returned in API responses

3. **Authorization**
   - Role-based access control (RBAC)
   - Public routes whitelisted
   - Protected endpoints require valid JWT

4. **Input Validation**
   - Field-level: type, length, format (email, UUID)
   - Business logic: warehouse exists, SKU unique, quantity > 0
   - Returns detailed validation errors (400 Bad Request)

5. **SQL Injection Prevention**
   - GORM parameterizes all queries
   - No string concatenation in SQL
   - Safe from SQL injection attacks

6. **CORS**
   - Allows all origins (configurable)
   - Handles preflight requests
   - Supports credentials

---

### Monitoring & Logs

Logs include:

- Request method, path, remote IP, query params
- Response status, response time
- Authentication failures
- Database errors
- Business logic errors

**Example Log Entry:**

```
time=2026-02-18T10:05:23.123+06:00 level=INFO msg="HTTP request" method=POST path=/api/v1/products remote_addr=127.0.0.1 query_params=
time=2026-02-18T10:05:23.234+06:00 level=INFO msg="Product created" product_id=550e8400-e29b-41d4-a716-446655440098 sku=PROD-001
time=2026-02-18T10:05:23.456+06:00 level=INFO msg="HTTP response" method=POST path=/api/v1/products status=201 duration_ms=333
```

---

## Summary

Argho is a complete, production-ready inventory management system. It follows clean architecture principles, provides comprehensive data validation, includes detailed logging, and supports role-based access control. The modular structure makes it easy to add new features while maintaining code quality and separation of concerns.

For Flutter mobile integration, use the Swagger UI (http://localhost:8080/swagger) to explore all endpoints and generate client code.

---

**Last Updated:** February 18, 2026  
**Version:** 1.0.0
