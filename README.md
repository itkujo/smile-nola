# Smile NOLA

Luxury event experience brand — websites, forms, and digital touchpoints.

## Apps

- **`apps/api`** — The Go API and the owner of the data: SQLite, admin sign-in,
  email (Resend), VSCO Workspace, venue lookup, uploads, booth sync, and the
  `/api/v1` operations with their OpenAPI document and MCP server.
- **`apps/web`** — The site: marketing pages, package builder, admin and the
  expo booth kiosk (TanStack Start, React 19, Tailwind 4). It renders on a Node
  server, keeps no data, and passes `/api/*` and `/uploads/*` on to the API.
  - `/booth` is the iPad kiosk for events (Welcome, POC, Celebration, Dream,
    Thank-you).
  - `/admin/booth` lists booth captures, exports CSV, and shows sync status.
  - `/developers` describes the API.
- **`apps/site`** — The Astro site these two replace. Kept for reference until
  they are live; nothing deploys it.

The package builder's prices are in `apps/api/internal/catalog/catalog.json`,
which both apps read.

There is no separate booth app. The booth is **the same site and API in one
image, in booth mode**: on a laptop it has its own `leads.db` and a sync loop
that pushes booth inquiries to the production site's
`/api/v1/sync/inquiries` with a `write:sync` API token. Details:
[`docs/BOOTH_SETUP.md`](docs/BOOTH_SETUP.md).

## Quick start

You need Go 1.26 and Node 24. In one terminal, the API on port 8080:

```sh
cd apps/api
ADMIN_PASSWORD=dev ADMIN_SESSION_SECRET=$(openssl rand -hex 32) go run ./cmd/server
```

In another, the site:

```sh
cd apps/web
npm install
npm run dev       # http://localhost:3000
```

Admin is at `/admin`, the kiosk at `/booth`. The database is created in
`data/` at the root of the repository. Every setting is listed in
[`.env.example`](.env.example).

Checks: `go vet ./... && go test ./...` in `apps/api`; `npm run typecheck`,
`npm run lint` and `npm test` in `apps/web`.

## Quick start — booth kiosk

To run a real booth (laptop or Pi, Docker, own database, sync to prod):

```sh
cp apps/site/.env.booth.example apps/site/.env.booth   # fill in
./scripts/booth-start.sh          # or: docker compose -f docker-compose.booth.yml up -d
```

See [`docs/BOOTH_SETUP.md`](docs/BOOTH_SETUP.md) for the sync token, iPad kiosk
setup and troubleshooting.

## Deployment

The site deploys to a Coolify server via the root `docker-compose.yml`.
Full walkthrough: [**`DEPLOY.md`**](DEPLOY.md). Booth machines run
`ghcr.io/itkujo/smile-nola/booth`, built by
`.github/workflows/booth-release.yml` whenever either app changes on main.

## Brand

Brand brief and design tokens live under [`docs/`](docs/).
