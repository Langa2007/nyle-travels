# Admin frontend

This application uses Nuxt 4 and Vue. Keep API calls on the same-origin
`/api/proxy` endpoint and configure its server-side target with
`NUXT_GO_API_BASE` (a Go API URL ending in `/api`). The dev server defaults to
port 3001; `NUXT_PORT` or `PORT` overrides it.
