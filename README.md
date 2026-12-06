# Nyle Travel & Tours — Go + Vue migration

This archive replaces the original Express backend with a Go HTTP API and replaces the public Next.js/React frontend with Vue 3 + Vite. **The `admin-frontend/` directory is preserved from the supplied archive without intentional changes** and remains a Next.js application.

## Stack

- Go 1.23+ and PostgreSQL (`pgx/v5`)
- Vue 3, Vue Router, Vite and JavaScript
- Existing PostgreSQL/Prisma schema retained under `database-prisma-reference/`
- Original SQL dump retained as `database-schema-reference.sql`
- Existing public static assets retained under `frontend/public/`

## Run locally

Requirements: Go 1.23+, Node.js 20+, npm, and PostgreSQL with the existing Nyle Travels schema loaded.

1. Copy `.env.example` to `.env` and set `DATABASE_URL` to your PostgreSQL connection string.
2. Start the Go API:

   ```bash
   cd backend
   go mod tidy
   go run ./cmd/api
   ```

   API: `http://localhost:5000`; health: `http://localhost:5000/health`.
3. In another terminal, configure and start Vue:

   ```bash
   cd frontend
   cp .env.example .env
   npm install
   npm run dev
   ```

   Vue: `http://localhost:5173`.
4. Admin remains the original Next.js app:

   ```bash
   cd admin-frontend
   npm install
   npm run dev
   ```

   Configure its existing backend URL/environment variables to point at the Go API (`http://localhost:5000`).

## Implemented Go API endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/health` | API and database health |
| GET | `/api/tours` | Active tours |
| GET | `/api/tours/featured` | Featured tours |
| GET | `/api/tours/{slug}` | Tour details |
| GET | `/api/destinations` | Active destinations |
| GET | `/api/destinations/featured` | Featured destinations |
| GET | `/api/destinations/{slug}` | Destination details |
| GET | `/api/hotels` | Active hotels |
| GET | `/api/hotels/featured` | Featured hotels (4+ stars) |
| GET | `/api/hotels/{slug}` | Hotel details |
| GET | `/api/settings` | Public settings |
| GET | `/api/settings/{section}` | One settings section |
| POST | `/api/contact` or `/api/contacts` | Submit an inquiry |
| POST | `/api/newsletter/subscribe` | Subscribe an email |

The Go service is a migration foundation, not a claim of complete feature parity with the supplied Express application. The original backend included authentication/JWT, admin CRUD, bookings, payments/Stripe, travel funds, reviews, reports, uploads/Cloudinary, email, and Google Maps integrations. Those workflows have **not** been silently stubbed or represented as complete in this first Go port. Admin pages are retained, but admin workflows that depend on those unported endpoints will need their corresponding Go handlers before production use. Do not switch production traffic until these features are ported and tested.

## Database

The Go API queries the existing tables (`tour_packages`, `destinations`, `hotels`, `app_settings`, `contacts`, `subscribers`). It does not recreate or reset your database. Apply the existing schema/migrations to the target PostgreSQL database before running it. Keep credentials in environment variables; never commit `.env`.

## Deployment

Deploy `backend/` as a Go service with `DATABASE_URL`, `PORT`, and `CORS_ORIGIN`. Deploy `frontend/` as a static Vite site and set `VITE_API_BASE_URL` to the public Go API URL ending in `/api`. Deploy `admin-frontend/` separately as its existing Next.js app and point its existing API configuration at the Go API. Configure CORS with the exact production origins.
