# Nyle Travel & Tours — Go backend

The Go HTTP API lives in `backend/`; the former Express backend has been removed. The repository contains a Next.js public frontend (`frontend/`), a Vue 3 + Vite frontend (`frontend-vue/`), and a Next.js admin frontend (`admin-frontend/`).

## Stack

- Go 1.23+ and PostgreSQL (`pgx/v5`)
- Next.js public and admin frontends
- Vue 3, Vue Router, Vite and JavaScript alternative frontend
- SQL dump at `database/schema/nyle_dump.sql`
- Existing public static assets retained under `frontend/public/`

## Run locally

Requirements: Go 1.23+ and PostgreSQL with the existing Nyle Travels schema loaded. Node.js 20+ and npm are needed only to run the frontend projects.

1. Copy `.env.example` to `.env` and set `DATABASE_URL` to your PostgreSQL connection string.
2. Start the Go API:

   ```bash
   cd backend && go run ./cmd/api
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

The Go API contains the route groups for authentication (including Google ID-token sign-in), tours, destinations, hotels, bookings, payments, travel funds, reviews, reports, contacts, newsletter subscriptions, settings, and administration. Admin catalog operations include itinerary, availability, room-type, media upload, and report-export handlers. It also serves local assets from `/uploads/` (configurable with `UPLOADS_DIR`) and sends HTML and text email variants through Resend.

Go tests cover route registration and selected handler behavior, but a successful build does not verify a live PostgreSQL migration or external provider behavior. Before production cutover, validate the database setup/migration against a disposable database and exercise configured email, payment, Cloudinary, and Maps integrations. Do not point production traffic at the Go API until those environment-specific checks pass.

## Database

Set `DATABASE_URL` on the Go API service to the Neon PostgreSQL connection string. For compatibility, the Go API also accepts `DATABASE_URL_NEON`, then `DATABASE_URL_LOCAL`, then `DATABASE_URL`, and requires TLS by default. Configure `RESEND_API_KEY` and `EMAIL_FROM` for outbound email. Catalog/admin requests from both Next.js frontends go through the Go API; the frontends should not point at separate catalog databases. Tour, destination, and hotel records use the Go API's database tables. The admin hotels and destinations catalog editors also save their catalogs as `hotels_catalog` and `destinations_catalog` in `app_settings`, which the public frontend reads through the same API.

The Go database CLI provides setup, seed, check, restore, maintenance, admin-create, and sync commands. From the repository root, run `npm run db:tool -- help` to list them; the npm scripts are convenience launchers for Go and have no Node backend dependencies.

## Deployment

Deploy `backend/` as a Go service with Neon `DATABASE_URL`, `PORT`, and `CORS_ORIGIN`. In **both** Next.js deployments, set `API_PROXY_TARGET` to the same Go API URL ending in `/api` (for example, `https://your-go-api.example.com/api`). For the admin deployment, also set `NEXT_PUBLIC_API_ORIGIN` to that same URL so large image/video uploads bypass the Next.js proxy. Set `VITE_API_BASE_URL` to the same URL if deploying `frontend-vue/`. Configure `CORS_ORIGIN` on the Go service with the exact public and admin frontend origins.
