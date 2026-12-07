# Nyle Travel & Tours

The Go HTTP API lives in `backend/`. Both active web applications use Nuxt 4 and Vue: the public site is in `frontend-vue/`, and the admin site is in `admin-frontend/`. The former Next.js public app in `frontend/` is retained as a migration reference, not the current public app.

## Stack

- Go 1.23+ and PostgreSQL (`pgx/v5`)
- Nuxt 4 and Vue public and admin frontends
- SQL dump at `database/schema/nyle_dump.sql`
- Existing public static assets retained under `frontend/public/`

## Run locally

Requirements: Go 1.23+, Node.js 20+, npm, and PostgreSQL with the existing Nyle Travels schema loaded.

1. Copy `.env.example` to `.env` and set `DATABASE_URL` to your PostgreSQL connection string.
2. Start the Go API:

   ```bash
   cd backend && go run ./cmd/api
   ```

   API: `http://localhost:5000`; health: `http://localhost:5000/health`.
3. In another terminal, configure and start the public Nuxt app:

   ```bash
   cd frontend-vue
   cp .env.example .env
   npm ci
   npm run dev
   ```

   Public site: `http://localhost:3000`. Set `NUXT_GO_API_BASE` in `.env` to the Go API URL ending in `/api`; browser and server requests use Nuxt's same-origin `/api/proxy` route.
4. Start the Nuxt admin app against the same Go API:

   ```bash
   cd admin-frontend
   cp .env.example .env
   npm ci
   npm run dev
   ```

   Admin: `http://localhost:3001`. Both frontends must use the same `NUXT_GO_API_BASE` so public and admin catalog data share the Go API and its Neon database.

## Go API coverage

The Go API contains the route groups for authentication (including Google ID-token sign-in), tours, destinations, hotels, bookings, payments, travel funds, reviews, reports, contacts, newsletter subscriptions, settings, and administration. Admin catalog operations include itinerary, availability, room-type, media upload, and report-export handlers. It also serves local assets from `/uploads/` (configurable with `UPLOADS_DIR`) and sends HTML and text email variants through Resend. The Nuxt frontends proxy API calls through their server-side `/api/proxy` route to the configured Go API.

Go tests cover route registration and selected handler behavior, but a successful build does not verify a live PostgreSQL migration or external provider behavior. Before production cutover, validate the database setup/migration against a disposable database and exercise configured email, payment, Cloudinary, and Maps integrations. Do not point production traffic at the Go API until those environment-specific checks pass.

## Database

Set `DATABASE_URL` on the Go API service to the Neon PostgreSQL connection string. For compatibility, the Go API also accepts `DATABASE_URL_NEON`, then `DATABASE_URL_LOCAL`, then `DATABASE_URL`, and requires TLS by default. Configure `RESEND_API_KEY` and `EMAIL_FROM` for outbound email. Set `NUXT_GO_API_BASE` in both Nuxt deployments to the same Go API URL ending in `/api`; the apps use same-origin proxy routes, keeping the Go origin server-side. Tour, destination, and hotel records use the Go API's database tables. The admin hotels and destinations catalog editors also save their catalogs as `hotels_catalog` and `destinations_catalog` in `app_settings`, which the public frontend reads through the same API.

The Go database CLI provides setup, seed, check, restore, maintenance, admin-create, and sync commands. From the repository root, run `npm run db:tool -- help` to list them; the npm scripts are convenience launchers for Go and have no Node backend dependencies.

## Deployment

Deploy `backend/` as a Go service with Neon `DATABASE_URL`, `PORT`, and `CORS_ORIGIN`. Deploy both Nuxt apps as Node/Nitro services. Production builds default `NUXT_GO_API_BASE` to `https://nyle-travels.onrender.com/api`; set that server-only variable in each hosting platform to override it if the Go API URL changes. Local development continues to use each app's `.env` value. Set `NUXT_PUBLIC_GOOGLE_CLIENT_ID` in the public app to the Google Identity client ID that matches `GOOGLE_CLIENT_ID` on the Go service. Configure `CORS_ORIGIN` on the Go service with the exact public and admin frontend origins.
