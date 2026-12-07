# Nyle Travel & Tours — Go backend

The Go HTTP API lives in `backend/`; the legacy Express backend remains in the repository during migration and cutover validation. The repository contains a Next.js public frontend (`frontend/`), a Vue 3 + Vite frontend (`frontend-vue/`), and a Next.js admin frontend (`admin-frontend/`).

## Stack

- Go 1.23+ and PostgreSQL (`pgx/v5`)
- Next.js public and admin frontends
- Vue 3, Vue Router, Vite and JavaScript alternative frontend
- Prisma schema at `prisma/schema.prisma`
- SQL dump at `database/schema/nyle_dump.sql`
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
3. In another terminal, start the public Next.js frontend with its API proxy pointed at the Go API:

   ```bash
   cd frontend
   npm install
   API_PROXY_TARGET=http://localhost:5000/api npm run dev
   ```

   Public site: `http://localhost:3000`.
4. Start the admin frontend against the same Go API:

   ```bash
   cd admin-frontend
   npm install
   API_PROXY_TARGET=http://localhost:5000/api \
   NEXT_PUBLIC_API_ORIGIN=http://localhost:5000/api \
   npm run dev
   ```

   Admin: `http://localhost:3001`. `NEXT_PUBLIC_API_ORIGIN` lets large media uploads reach the Go API directly instead of passing through the frontend proxy.
5. To run the Vue frontend instead, set `VITE_API_BASE_URL=http://localhost:5000/api` in `frontend-vue/.env` and run `npm run dev` from `frontend-vue/`.

## Go API coverage

The Go API now contains the controller and route groups for authentication, tours, destinations, hotels, bookings, payments, travel funds, reviews, reports, contacts, newsletter subscriptions, settings, and administration. Admin catalog operations include itinerary, availability, room-type, media upload, and report-export handlers. The legacy Express `controllers/` and `routes/` directories remain in use by `index.js` and are retained during cutover validation; the Go service entrypoint is `backend/cmd/api`.

Go tests cover route registration and selected handler behavior, but a successful build does not verify a live PostgreSQL migration or external provider behavior. Before production cutover, validate the database setup/migration against a disposable database and exercise configured email, payment, Cloudinary, and Maps integrations. Do not point production traffic at the Go API until those environment-specific checks pass.

## Database

Set `DATABASE_URL` on the Go API service to the Neon PostgreSQL connection string. Catalog/admin requests from both Next.js frontends go through the Go API; the frontends should not point at separate catalog databases. Tour, destination, and hotel records use the Go API's database tables. The admin hotels and destinations catalog editors also save their catalogs as `hotels_catalog` and `destinations_catalog` in `app_settings`, which the public frontend reads through the same API.

## Deployment

Deploy `backend/` as a Go service with Neon `DATABASE_URL`, `PORT`, and `CORS_ORIGIN`. In **both** Next.js deployments, set `API_PROXY_TARGET` to the same Go API URL ending in `/api` (for example, `https://your-go-api.example.com/api`). For the admin deployment, also set `NEXT_PUBLIC_API_ORIGIN` to that same URL so large image/video uploads bypass the Next.js proxy. Set `VITE_API_BASE_URL` to the same URL if deploying `frontend-vue/`. Configure `CORS_ORIGIN` on the Go service with the exact public and admin frontend origins.
