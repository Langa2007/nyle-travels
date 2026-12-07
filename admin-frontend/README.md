# Nyle Travel Admin

Nuxt 4 / Vue admin application. Run it from this directory:

```bash
npm install
npm run dev
npm test
npm run build
```

The admin dev server defaults to port `3001` so the public Nuxt app can use
`3000`. Set `NUXT_PORT` (or `PORT`) to override it.

Set the server-only runtime variable `NUXT_GO_API_BASE` to the Go API base URL,
including `/api` (for example `http://localhost:5000/api`). Browser and SSR API
requests go through the same-origin `/api/proxy` route; the Go API origin is not
exposed to the browser. `.env.example` contains a local development example.
