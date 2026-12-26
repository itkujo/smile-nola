# Deploying Smile NOLA to Coolify

Two containers, both built from the repo-root `Dockerfile` and run by the
repo-root `docker-compose.yml`:

- `site` — the pages (`apps/web`). The only one the public reaches.
- `api` — the Go API (`apps/api`), with the SQLite database and the uploads.

Coolify is the deploy target — it builds from this GitHub repo, manages
environment variables, owns DNS + TLS via its built-in Traefik, and persists
the data between deploys.

This guide assumes you already have:

- A running Coolify server (4.x or newer)
- DNS pointed at that server (or about to be)
- GitHub access to `itkujo/smile-nola`

---

## 1. Create the application in Coolify

1. **Projects → New Resource → Public Repository** (or **Private Repository**
   if you've connected the Coolify GitHub App; private is preferred for this
   codebase).
2. Repository: `https://github.com/itkujo/smile-nola`
3. Branch: `main`
4. **Build Pack**: `Docker Compose`
5. **Docker Compose Location**: `/docker-compose.yml` (repo root, default)
6. **Base Directory**: `/` (repo root)

Coolify will read `docker-compose.yml`, see the `site` service with
`expose: 3000`, and offer to wire its proxy to that port.

---

## 2. Set the domain

In the application's **General** tab:

- **Domain**: `https://smile-nola.com`
- Optional: also add `https://www.smile-nola.com` and let Coolify handle the
  redirect (or set it up in DNS).
- **Generate Domain** is fine for staging if you don't want to point real DNS
  yet — Coolify will give you something like `smile-nola.example.coolify.app`.

Coolify auto-generates the Traefik labels for this domain on top of whatever
the compose file declares. **The compose file deliberately ships no
hostname-specific config** — Coolify owns it.

TLS: Coolify provisions a Let's Encrypt cert automatically once DNS
resolves. No manual cert config needed.

---

## 3. Set environment variables

In the application's **Environment Variables** tab. Two required, the rest
optional.

### Required

| Variable | Notes |
|---|---|
| `ADMIN_PASSWORD` | The single password gate for `/admin/*`. Pick something strong — there's no per-user auth, this is the master key. |
| `ADMIN_SESSION_SECRET` | At least 32 random bytes. Used to HMAC-sign the admin cookie. Generate with `openssl rand -hex 32` on any Unix box. |

### Optional

Without `RESEND_API_KEY` nobody is emailed; inquiries are still saved and show
in `/admin/inquiries`.

| Variable | Notes |
|---|---|
| `NOTIFY_EMAIL` | Where inquiry and submission alerts go. |
| `RESEND_API_KEY` | From https://resend.com/api-keys. |
| `RESEND_FROM` | `Smile NOLA <no-reply@mail.smile-nola.com>` |
| `SITE_PUBLIC_URL` | The site's address, for links in builder invites and VSCO. |
| `GOOGLE_PLACES_API_KEY` | Venue suggestions. Without it the venue is plain text. |
| `VSCO_ENABLED`, `VSCO_API_KEY` | See [`docs/vsco-workspace-integration.md`](docs/vsco-workspace-integration.md). Nothing is sent while `VSCO_ENABLED` is blank or `0`. |

Mark the passwords, secrets and keys as **Secret** in the Coolify UI so they're
masked.

---

### Moving from the Astro site

The volume, the database and the variable names are the same, and people who
are signed in stay signed in. Before the first deploy:

1. **Back up the database** (section 4). The new API opens the same file.
2. Check that the domain is on the `site` service in Coolify. The `api`
   service must not have one.
3. Deploy, then go through section 6.

To go back, redeploy the commit before the switch. It reads the same volume.

---

## 4. Persistent storage

The compose file uses a Docker **named volume** (not a host bind mount):

```yaml
volumes:
  - smile_nola_data:/data
```

Inside the `api` container, two things live under `/data`:

- `/data/leads.db` — SQLite (inquiries, portfolio items, testimonials, booth
  leads — shared schema, separate tables)
- `/data/uploads/portfolio/<id>.jpg` — admin-uploaded portfolio thumbnails
  (resized to 1280×720 on upload)

Docker named volumes survive container rebuilds and redeploys. Coolify will
NOT delete them on a normal redeploy. To inspect or back up:

```sh
# On the Coolify server, find the volume (Coolify prefixes it with the
# project uuid):
ssh coolify-server
docker volume ls | grep smile_nola_data
# e.g.  local   <coolify-project-uuid>_smile_nola_data
```

The volume's contents live at `/var/lib/docker/volumes/<volume-name>/_data/`.

To **back up** the database (recommended weekly, especially after onboarding
real client data) — run on the Coolify server with the container running:

```sh
# Find the actual container name (Coolify generates one per deploy)
CONTAINER=$(docker ps --filter "label=com.docker.compose.service=api" --format '{{.Names}} {{.Image}}' | grep smile-nola | cut -d' ' -f1)

# Back up to a host path
docker exec "$CONTAINER" sqlite3 /data/leads.db ".backup /tmp/leads-$(date +%F).db"
docker cp "$CONTAINER:/tmp/leads-$(date +%F).db" ~/backups/
```

WAL files (`leads.db-wal`, `leads.db-shm`) live in the same directory and
back up alongside the main DB file.

**Why not a bind mount?** A `./data:/data` bind mount overlays the image's
`/data` directory (which belongs to the unprivileged `app` user) with the host filesystem's ownership (root). The container then
can't write to `/data` and SQLite fails to open the DB. Named volumes auto-
populate from the image on first mount with ownership intact.

---

## 5. Deploy

Click **Deploy** in the Coolify UI. `site` starts once `api` is healthy. If one
of them doesn't become healthy, look at its log in the **Logs** tab:

- `api`: usually the volume isn't mounted, or `/data` is read-only.
- `site`: its check goes through to the API, so look at `api` first.

---

## 6. First-deploy verification

In order, hitting each from a browser:

1. `https://smile-nola.com/` — homepage loads, hero cycler animates,
   collection cards render with real images.
2. `https://smile-nola.com/portfolio` — empty state on a fresh DB (no
   portfolio items yet) OR the Dyason wedding card if you migrated the dev
   SQLite over.
3. `https://smile-nola.com/about` — Daniel's portrait renders.
4. `https://smile-nola.com/contact` — form renders 7-field fast path + the
   "Want to share more?" disclosure.
5. `https://smile-nola.com/admin/login` — login with `ADMIN_PASSWORD`.
6. In admin, add a test portfolio item with a YouTube URL + PicTime URL +
   an uploaded thumbnail. Verify all three render on `/portfolio`.
7. Submit a test inquiry via `/contact`. Check `/admin/inquiries` — the
   row should be there. If Resend is configured, the email arrives at
   `NOTIFY_EMAIL`.

---

## 7. Future deploys

Push to `main`. Coolify auto-deploys if you've enabled the GitHub webhook
(default for connected repos). Otherwise click **Deploy** in the UI.

---

## What's NOT in this guide (yet)

- WordPress migration: if `smile-nola.com` is currently pointed at the old
  WordPress site, plan a DNS cutover window. There's no scheduled-cutover
  pattern here — point DNS, wait for propagation, done. Old WordPress can
  be left running in parallel until you confirm the new site is healthy.
- The expo booth, which runs on a laptop: see
  [`docs/BOOTH_SETUP.md`](docs/BOOTH_SETUP.md).
- Sitemap submission to Google Search Console, social card preview testing,
  and analytics wiring are post-launch tasks. The site already ships
  structured data (LocalBusiness JSON-LD) so it'll be discoverable
  automatically.

---

## Troubleshooting

**Nobody can sign in.** Check that `ADMIN_PASSWORD` and
`ADMIN_SESSION_SECRET` are set on the `api` service.

**"Item must keep either a video URL or a thumbnail" errors in admin
portfolio.** That's correct behaviour — the cross-field rule for the
photo-only items feature. Either provide a video URL OR upload a thumbnail
when adding/editing portfolio items.

**SQLite "database is locked".** Shouldn't happen — the API uses WAL mode. If it does, restart the container; WAL files in `/data` will
replay cleanly.
