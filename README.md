# Nyle Travel & Tours — Go + Vue migration

The Go HTTP API lives in `backend/`; the legacy Express backend remains in the repository during migration and cutover validation. The repository also contains the Vue 3 + Vite frontend and the existing Next.js admin application.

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

## Go API coverage

The Go API now contains the controller and route groups for authentication, tours, destinations, hotels, bookings, payments, travel funds, reviews, reports, contacts, newsletter subscriptions, settings, and administration. Admin catalog operations include itinerary, availability, room-type, media upload, and report-export handlers. The legacy Express `controllers/` and `routes/` directories remain in use by `index.js` and are retained during cutover validation; the Go service entrypoint is `backend/cmd/api`.

Go tests cover route registration and selected handler behavior, but a successful build does not verify a live PostgreSQL migration or external provider behavior. Before production cutover, validate the database setup/migration against a disposable database and exercise configured email, payment, Cloudinary, and Maps integrations. Do not point production traffic at the Go API until those environment-specific checks pass.

## Database

The Go API queries the existing tables (`tour_packages`, `destinations`, `hotels`, `app_settings`, `contacts`, `subscribers`). It does not recreate or reset your database. Apply the existing schema/migrations to the target PostgreSQL database before running it. Keep credentials in environment variables; never commit `.env`.

## Deployment

Deploy `backend/` as a Go service with `DATABASE_URL`, `PORT`, and `CORS_ORIGIN`. Deploy `frontend/` as a static Vite site and set `VITE_API_BASE_URL` to the public Go API URL ending in `/api`. Deploy `admin-frontend/` separately as its existing Next.js app and point its existing API configuration at the Go API. Configure CORS with the exact production origins.
