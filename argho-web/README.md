# Argho Web

Next.js frontend for the [Argho](../Argho) inventory management API (Go + Gin + PostgreSQL).

## Stack

| Concern        | Technology                                  |
| -------------- | ------------------------------------------- |
| Framework      | Next.js 16 (App Router, TypeScript)         |
| Server state   | TanStack Query v5                           |
| Validation     | Zod (client-side form validation)           |
| Styling        | Tailwind CSS v4                             |
| Icons          | lucide-react                                |
| Auth           | JWT (localStorage) with route guards        |

## Project structure

```
src/
├── app/                      # Routes (App Router)
│   ├── (auth)/               #   Public: login & register
│   ├── (dashboard)/          #   Protected shell: sidebar + guard
│   │   ├── page.tsx          #     Dashboard (stats, low stock, recent movements)
│   │   ├── products/         #     Product catalog CRUD
│   │   ├── warehouses/       #     Warehouse CRUD
│   │   └── stock-movements/  #     Movement audit trail + recording
│   ├── layout.tsx            # Root layout + providers
│   └── providers.tsx         # QueryClient + Toast + Auth providers
├── components/
│   ├── ui/                   # Primitives (button, input, modal, badge, …)
│   ├── layout/               # Sidebar & topbar
│   └── shared/               # Pagination, error/empty states, page header
├── features/                 # Feature modules (api + hooks + components)
│   ├── auth/
│   ├── products/
│   ├── warehouses/
│   └── stock-movements/
├── lib/                      # API client, query client, utils
└── types/                    # Shared API types mirroring the backend DTOs
```

Each feature follows the same pattern:

- `api.ts` — typed fetch functions for that domain
- `hooks.ts` — TanStack Query wrappers (queries + mutations + cache keys)
- `components/` — feature-specific UI (form modals)

## Getting started

1. Start the Go backend (see `../Argho/README.md`):

   ```bash
   cd ../Argho
   go run ./cmd/server/main.go    # serves http://localhost:8080
   ```

2. Install and run the frontend:

   ```bash
   npm install
   npm run dev                    # serves http://localhost:3000
   ```

3. Open http://localhost:3000, create an account, and sign in.

### Configuration

Copy `.env.example` to `.env.local` if you need to point at a different API:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

## How auth works

- `POST /auth/login` returns a JWT that is stored in `localStorage`
  (`argho_token` + `argho_user`).
- Every request attaches it as `Authorization: Bearer <token>`.
- A 401 from the API clears the session and redirects to `/login`.
- The `(dashboard)` route group guard redirects signed-out visitors.

## Notes

- The backend has no aggregate/stats endpoint, so dashboard figures are
  computed client-side from the first 100 records of each collection.
- Recording a stock movement updates the product quantity server-side
  (IN/RETURN add, OUT subtracts, ADJUST sets); the UI refreshes both caches.
- The warehouse list endpoint is not paginated; products and movements are
  (`page` / `page_size`, max 100).
