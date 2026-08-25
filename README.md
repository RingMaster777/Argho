# Argho — Full-Stack Inventory Management System

A complete inventory management platform: **Go REST API** + **Next.js web dashboard**, sharing one repository (monorepo). Built to manage products, warehouses, and stock movements with a full audit trail — designed so a Flutter mobile client can plug into the same API later.

```
┌──────────────────┐      HTTP/JSON + JWT       ┌──────────────────┐
│   argho-web      │  ────────────────────────► │      Argho       │
│  Next.js 16 UI   │   http://localhost:8080    │  Go + Gin API    │
│  localhost:3000  │                            │  localhost:8080  │
└──────────────────┘                            └────────┬─────────┘
                                                         │ GORM
                                                         ▼
                                                 ┌──────────────────┐
                                                 │    PostgreSQL    │
                                                 │    localhost:5432│
                                                 └──────────────────┘
```

---

## Table of Contents

1. [Features](#features)
2. [Repository Layout](#repository-layout)
3. [Tech Stack](#tech-stack)
4. [Prerequisites](#prerequisites)
5. [Quick Start](#quick-start)
6. [Configuration](#configuration)
7. [API Reference](#api-reference)
8. [Data Model](#data-model)
9. [Development Guide](#development-guide)
10. [Production Deployment](#production-deployment)
11. [Troubleshooting](#troubleshooting)
12. [Known Limitations](#known-limitations)
13. [Detailed Documentation](#detailed-documentation)

---

## Features

**Backend (Argho/)**
- ✅ 25+ REST endpoints under `/api/v1`
- ✅ JWT authentication with role-based access (ADMIN / MANAGER / STAFF / VIEWER)
- ✅ Multi-warehouse product catalog (unique SKUs, min/max stock thresholds)
- ✅ Stock movement audit trail (IN / OUT / ADJUST / RETURN) — movements update product quantity automatically
- ✅ Soft deletes, pagination (max 100/page), database indexing
- ✅ Structured logging (slog), graceful shutdown, health & readiness probes
- ✅ Interactive Swagger UI at `/swagger`
- ✅ CORS enabled for browser clients, Docker-ready

**Frontend (argho-web/)**
- ✅ Login / registration flows with session persistence
- ✅ Dashboard: product count, warehouses, low-stock alerts, inventory value, recent movements
- ✅ Products: paginated table, search + warehouse filter, create/edit/delete modals
- ✅ Warehouses: card grid with full CRUD
- ✅ Stock movements: full history, per-product filtering, movement recording with live quantity context
- ✅ Typed API client, Zod form validation mirroring backend rules, toast notifications, responsive layout

---

## Repository Layout

```
argho-go/                          ← repository root (this README)
│
├── Argho/                         ← BACKEND — Go API server
│   ├── cmd/
│   │   ├── server/main.go         ←   entry point: DI wiring, routes, graceful shutdown
│   │   └── init-db/main.go        ←   utility: create DB + apply SQL migrations
│   ├── internal/
│   │   ├── domain/                ←   entities & DTOs (user, product, warehouse, stock_movement)
│   │   ├── handler/               ←   HTTP layer: parse requests → call use cases → JSON responses
│   │   ├── usecase/               ←   business logic: SKU uniqueness, stock math, JWT issuing
│   │   ├── repository/            ←   data access via GORM
│   │   ├── middleware/            ←   CORS, JWT auth, request logging, panic recovery
│   │   └── config/                ←   env/.env configuration loading
│   ├── pkg/                       ←   reusable packages: errors, logger, pagination
│   ├── migrations/                ←   SQL schema (001_init_schema.sql)
│   ├── api/openapi.yaml           ←   OpenAPI 3.0 spec (powers Swagger UI)
│   ├── tests/                     ←   integration tests
│   ├── Dockerfile                 ←   multi-stage build for the API
│   ├── docker-compose.yml         ←   postgres + app services
│   ├── Makefile                   ←   build/run/test/docker shortcuts
│   └── .env                       ←   local secrets (NOT committed)
│
└── argho-web/                     ← FRONTEND — Next.js dashboard
    ├── src/
    │   ├── app/                   ←   routes (App Router)
    │   │   ├── (auth)/            ←     public pages: /login, /register
    │   │   ├── (dashboard)/       ←     protected shell (sidebar + auth guard)
    │   │   │   ├── page.tsx       ←       /                dashboard
    │   │   │   ├── products/      ←       /products
    │   │   │   ├── warehouses/    ←       /warehouses
    │   │   │   └── stock-movements/ ←     /stock-movements
    │   │   ├── layout.tsx         ←     root layout (fonts, providers)
    │   │   └── providers.tsx      ←     QueryClient + Toast + Auth providers
    │   ├── features/              ←   domain modules (auth, products, warehouses, stock-movements)
    │   │   └── <name>/            ←     api.ts (HTTP calls) + hooks.ts (React Query) + components/
    │   ├── components/            ←   ui/ primitives, layout/ shell, shared/ helpers
    │   ├── lib/                   ←   api client, query client, utils
    │   └── types/                 ←   API types mirroring the Go DTOs
    ├── .env.local                 ←   NEXT_PUBLIC_API_URL (NOT committed)
    └── package.json
```

**Request flow**

- Backend: `request → middleware (CORS → logging → recovery → JWT auth) → handler → usecase → repository → PostgreSQL`
- Frontend: `page → feature hooks (TanStack Query cache) → feature api.ts → lib/api-client.ts (attaches Bearer token) → backend`

---

## Tech Stack

| Layer          | Technology                                  |
| -------------- | ------------------------------------------- |
| Backend        | Go 1.23, Gin v1.9, GORM v1.25               |
| Database       | PostgreSQL 13+ (postgres:16-alpine in Docker) |
| Auth           | JWT (golang-jwt/v5), 24h tokens by default  |
| Validation     | go-playground/validator (backend), Zod (frontend) |
| Frontend       | Next.js 16 (App Router), React 19, TypeScript |
| Server state   | TanStack Query v5                           |
| Styling        | Tailwind CSS v4, lucide-react icons         |
| Tooling        | Docker Compose, Air hot-reload, Make, ESLint |

---

## Prerequisites

| Tool                | Version | Needed for            |
| ------------------- | ------- | --------------------- |
| Go                  | 1.23+   | backend               |
| Node.js + npm       | 22+     | frontend              |
| PostgreSQL          | 13+     | database (or use Docker) |
| Docker (optional)   | any     | one-command database/backend |

---

## Quick Start

### 1. Get the database running

**Option A — Docker (recommended, easiest):**

```bash
cd Argho
docker compose up -d          # starts postgres:16 on :5432 with the schema auto-applied
```

**Option B — Local PostgreSQL:**

```bash
# create the database, then apply the schema
createdb argho
psql -d argho -f Argho/migrations/001_init_schema.sql
```

### 2. Configure & start the backend

```bash
cd Argho
cp .env.example .env          # edit DB_PASSWORD / JWT_SECRET if needed
go run ./cmd/server/main.go
```

The server auto-migrates the schema on startup (GORM AutoMigrate), so once the
`argho` database exists you're done. Verify:

```bash
curl http://localhost:8080/api/v1/health     # → {"status":"healthy"}
```

### 3. Start the frontend

```bash
cd ../argho-web
npm install
npm run dev
```

### 4. Use it

1. Open **http://localhost:3000**
2. Click **Create one** → register (password: 8+ characters)
3. Sign in → you land on the dashboard
4. Create a warehouse → add products → record stock movements

---

## Configuration

**Backend — `Argho/.env`** (see `.env.example`):

| Variable        | Default                  | Description                  |
| --------------- | ------------------------ | ---------------------------- |
| `DB_HOST`       | `localhost`              | PostgreSQL host              |
| `DB_PORT`       | `5432`                   | PostgreSQL port              |
| `DB_USER`       | `postgres`               | DB user                      |
| `DB_PASSWORD`   | `postgres`               | DB password (**change me**) |
| `DB_NAME`       | `argho`                  | Database name                |
| `DB_SSLMODE`    | `disable`                | Postgres SSL mode            |
| `SERVER_HOST`   | `0.0.0.0`                | Bind address                 |
| `SERVER_PORT`   | `8080`                   | API port                     |
| `JWT_SECRET`    | *(placeholder)*          | Signing key (**change me**)  |
| `JWT_TTL`       | `24`                     | Token lifetime (hours)       |
| `APP_ENV`       | `development`            | `development` = text logs, `production` = JSON logs |

**Frontend — `argho-web/.env.local`:**

| Variable             | Default                          | Description        |
| -------------------- | -------------------------------- | ------------------ |
| `NEXT_PUBLIC_API_URL`| `http://localhost:8080/api/v1`   | Backend base URL   |

---

## API Reference

Base URL: `http://localhost:8080/api/v1` · Interactive docs: `http://localhost:8080/swagger`

| Method   | Endpoint                              | Auth | Description                              |
| -------- | ------------------------------------- | ---- | ---------------------------------------- |
| `POST`   | `/auth/register`                      | —    | Create account (returns user)            |
| `POST`   | `/auth/login`                         | —    | Returns `{ token, user }`                |
| `GET`    | `/users`, `/users/:id`                | JWT  | List/get users (paginated)               |
| `POST`   | `/warehouses`                         | JWT  | Create warehouse                         |
| `GET`    | `/warehouses`                         | JWT  | List warehouses (**not paginated**)      |
| `GET`    | `/warehouses/:id`                     | JWT  | Get one warehouse                        |
| `PUT`    | `/warehouses/:id`                     | JWT  | Partial update                           |
| `DELETE` | `/warehouses/:id`                     | JWT  | Soft delete                              |
| `POST`   | `/products`                           | JWT  | Create product (unique SKU)              |
| `GET`    | `/products?page=&page_size=`          | JWT  | List products (paginated)                |
| `GET`    | `/products/:id`                       | JWT  | Get one product                          |
| `PUT`    | `/products/:id`                       | JWT  | Partial update                           |
| `DELETE` | `/products/:id`                       | JWT  | Soft delete                              |
| `POST`   | `/stock-movements`                    | JWT  | Record movement — **updates product quantity** |
| `GET`    | `/stock-movements?page=&page_size=`   | JWT  | All movements (paginated)                |
| `GET`    | `/stock-movements/:id`                | JWT  | Get one movement                         |
| `GET`    | `/stock-movements/product/:product_id`| JWT  | History for one product (paginated)      |
| `GET`    | `/health`, `/ready`                   | —    | Liveness / readiness probes              |

**Auth**: send `Authorization: Bearer <token>` on protected routes.
**Errors**: `{ "code": "NOT_FOUND", "message": "...", "details": "..." }` with proper HTTP status.
**Pagination**: `?page=1&page_size=10` (max 100) → responses include
`{ "data": [...], "pagination": { page, page_size, total, total_pages, has_next, has_prev } }`.

### Quick smoke test

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"YourPass123"}' | sed 's/.*"token":"\([^"]*\)".*/\1/')

curl -s http://localhost:8080/api/v1/warehouses -H "Authorization: Bearer $TOKEN"
```

---

## Data Model

| Table             | Purpose | Key fields / relations                          |
| ----------------- | ------- | ----------------------------------------------- |
| `users`           | Accounts| unique email, role, soft delete                 |
| `warehouses`      | Storage | unique `(name, location)`, active flag          |
| `products`        | Catalog | unique SKU, price/cost, `quantity`, min/max thresholds, → `warehouses` |
| `stock_movements` | Audit   | type IN/OUT/ADJUST/RETURN, quantity, reference, `created_by` → users, → products, → warehouses |

**Stock math on movement creation**: `IN`/`RETURN` add to product quantity,
`OUT` subtracts (rejected if it would go below zero), `ADJUST` sets it to an exact value.

---

## Development Guide

**Backend** (`cd Argho`, see `make help`):

```bash
make dev            # hot-reload dev server (installs air if missing)
make test           # run tests with race detector
make fmt            # go fmt
make lint           # golangci-lint
make build          # compile to bin/server
```

**Frontend** (`cd argho-web`):

```bash
npm run dev         # dev server with Turbopack
npm run build       # production build (type-checked)
npm run lint        # ESLint
```

**Conventional workflow for a new backend feature**: add domain entity →
repository → usecase → handler → register route in `cmd/server/main.go`.
Frontend follows the mirrored pattern: `features/<name>/api.ts` → `hooks.ts` →
page under `src/app/`.

---

## Production Deployment

**Everything in Docker** (database + API):

```bash
cd Argho
docker compose up -d --build     # postgres :5432 + API :8080
```

**Frontend**:

```bash
cd argho-web
npm run build && npm start       # serves on :3000; set NEXT_PUBLIC_API_URL to the public API URL
```

Remember to set strong `DB_PASSWORD` and `JWT_SECRET` in `.env` for any deployed environment.

---

## Troubleshooting

| Symptom | Cause & fix |
| ------- | ----------- |
| Browser console shows a **CORS error** on login/register | Preflight (`OPTIONS`) was rejected with 401. Fixed in `Argho/internal/middleware/cors.go` (uses `AbortWithStatus`). If it reappears, you're running an old binary — restart `go run ./cmd/server/main.go`. |
| Backend exits immediately with a DB error | PostgreSQL isn't running or `.env` credentials are wrong. `docker compose up -d`, check `DB_*` values. |
| Frontend shows "Failed to load data" | Backend unreachable — is `:8080` up? Does `NEXT_PUBLIC_API_URL` match? |
| 401 on every request | Token expired (24h default) — sign in again. The UI auto-redirects. |
| `insufficient stock` when recording OUT | Product quantity would go below zero — that's the backend correctly rejecting it. |

---

## Known Limitations

- **Passwords are hashed with SHA-256** (unsalted) — acceptable for a demo, but switch to bcrypt/argon2 before any real deployment.
- Test coverage is minimal (one integration test file on the backend).
- `GET /warehouses` is not paginated; dashboard statistics are computed client-side from the first 100 records (no aggregate endpoints yet).
- Product quantity is updated in two steps (movement insert + quantity update) without a transaction — a crash between them could desync stock.

---

## Detailed Documentation

- **API spec**: [Argho/api/openapi.yaml](Argho/api/openapi.yaml) — or live at `http://localhost:8080/swagger`
- **Database schema**: [Argho/migrations/001_init_schema.sql](Argho/migrations/001_init_schema.sql)

---

*Last updated: August 2026*
