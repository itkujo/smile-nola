-- The site's tables. Safe to run on every start.
CREATE TABLE IF NOT EXISTS inquiries (
  id                     INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at             TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  source                 TEXT    NOT NULL,
  status                 TEXT    NOT NULL DEFAULT 'new',
  first_name             TEXT    NOT NULL,
  last_name              TEXT    NOT NULL,
  email                  TEXT    NOT NULL,
  phone                  TEXT    NOT NULL,
  preferred_contact      TEXT,
  event_date             TEXT,
  event_type             TEXT,
  venue                  TEXT,
  guest_count            INTEGER,
  event_start            TEXT,
  event_end              TEXT,
  planner                TEXT,
  budget_range           TEXT,
  message                TEXT,
  referral               TEXT,
  collections_interested TEXT,
  collection_fields_json TEXT,
  notes                  TEXT,
  -- Booth-expo origin columns (NULL for non-booth sources).
  -- Added so apps/intake can write directly to inquiries instead of
  -- maintaining a parallel leads table.
  partner1_name          TEXT,
  partner2_name          TEXT,
  event_setting          TEXT,    -- free-text from booth (e.g. "Indoor", "Outdoor — Covered")
  poc_relationship       TEXT,    -- free-text from booth (e.g. "One of the couple", "Planner")
  -- Replication scaffolding for booth->prod one-way sync (Phase 2).
  -- external_uuid is the canonical id across machines (booth assigns it
  -- on first insert; prod upserts by this UUID, never by autoincrement id).
  external_uuid          TEXT    UNIQUE,
  synced_at              TEXT,    -- NULL = pending push to prod
  source_legacy_id       INTEGER, -- old leads.id (booth migrations only)
  deleted_at             TEXT     -- soft-delete from booth admin
);

CREATE INDEX IF NOT EXISTS idx_inq_created_at ON inquiries(created_at);
CREATE INDEX IF NOT EXISTS idx_inq_status     ON inquiries(status);
CREATE INDEX IF NOT EXISTS idx_inq_source     ON inquiries(source);
-- Indexes that reference the new booth/sync columns are created in
-- migrateInquiriesAddBoothAndSyncColumns() below, AFTER it ALTERs the
-- columns into existing databases. Putting them here would fail on
-- older DBs because the columns don't exist yet at this point.

CREATE TABLE IF NOT EXISTS portfolio_items (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at     TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  collections    TEXT    NOT NULL DEFAULT '[]', -- JSON array of slugs, e.g. '["smile","visionary"]'
  title          TEXT    NOT NULL,
  url            TEXT,                          -- nullable: photo-only items have no video
  thumbnail_url  TEXT,
  embed_id       TEXT,
  provider       TEXT,
  description    TEXT,
  gallery_url    TEXT,                          -- optional link to the full client gallery
  case_study_url TEXT,                          -- optional link to a page about the work
  featured       INTEGER NOT NULL DEFAULT 0,
  display_order  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_pf_featured ON portfolio_items(featured);

CREATE TABLE IF NOT EXISTS testimonials (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at     TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  quote          TEXT    NOT NULL,
  attribution    TEXT    NOT NULL,
  featured       INTEGER NOT NULL DEFAULT 0,
  display_order  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_ts_featured ON testimonials(featured);

CREATE TABLE IF NOT EXISTS package_builder_submissions (
  id                   INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at           TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  status               TEXT    NOT NULL DEFAULT 'new',
  invoice_sent_at      TEXT,
  source               TEXT    NOT NULL,

  first_name           TEXT    NOT NULL,
  last_name            TEXT    NOT NULL,
  email                TEXT    NOT NULL,
  phone                TEXT    NOT NULL,

  inquiry_id           INTEGER REFERENCES inquiries(id),
  invite_token         TEXT,

  event_date           TEXT,
  event_type           TEXT,
  venue                TEXT,
  guest_count          INTEGER,
  consultation_pref    TEXT,
  client_note          TEXT,

  selections_json      TEXT    NOT NULL,
  fixed_subtotal_cents INTEGER NOT NULL,
  custom_quoted_json   TEXT,
  warnings_json        TEXT,

  notes                TEXT
);

CREATE INDEX IF NOT EXISTS idx_pbs_created_at ON package_builder_submissions(created_at);
CREATE INDEX IF NOT EXISTS idx_pbs_status     ON package_builder_submissions(status);
CREATE INDEX IF NOT EXISTS idx_pbs_email      ON package_builder_submissions(email);
CREATE INDEX IF NOT EXISTS idx_pbs_inquiry    ON package_builder_submissions(inquiry_id);

CREATE TABLE IF NOT EXISTS builder_invites (
  token        TEXT    PRIMARY KEY,
  inquiry_id   INTEGER NOT NULL REFERENCES inquiries(id),
  created_at   TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at   TEXT,
  consumed_at  TEXT,
  created_by   TEXT
);

CREATE INDEX IF NOT EXISTS idx_bi_inquiry ON builder_invites(inquiry_id);

-- Site-wide key/value store for small admin-managed configuration.
-- Currently holds the announcement banner state (single row keyed
-- "banner") but the table is intentionally generic so future single-flag
-- toggles (maintenance mode, intake pause, etc.) can ride the same
-- schema without another migration.
--
-- value is opaque JSON, parsed and validated by the consumer; updated_at
-- gets refreshed on every write so the admin UI can show "last updated"
-- without us tracking per-field timestamps.
CREATE TABLE IF NOT EXISTS site_settings (
  key        TEXT    PRIMARY KEY,
  value      TEXT    NOT NULL,
  updated_at TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Scoped bearer tokens for /api/v1 (src/api/registry/tokens.ts).
-- Only the sha256 of the token is stored; the token itself ("sn_...")
-- is shown once on creation. scopes is a JSON array of scope names.
CREATE TABLE IF NOT EXISTS api_tokens (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  label        TEXT    NOT NULL,
  token_hash   TEXT    NOT NULL UNIQUE,
  scopes       TEXT    NOT NULL DEFAULT '[]',
  expires_at   TEXT,
  created_at   TEXT    NOT NULL,
  last_used_at TEXT,
  revoked_at   TEXT
);

CREATE TABLE IF NOT EXISTS vsco_entities (
  external_uuid TEXT    NOT NULL,
  kind          TEXT    NOT NULL,
  vsco_id       TEXT    NOT NULL,
  created_at    TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (external_uuid, kind)
);
CREATE INDEX IF NOT EXISTS idx_vsco_ent_uuid ON vsco_entities(external_uuid);

CREATE TABLE IF NOT EXISTS vsco_pushes (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  created_at     TEXT    NOT NULL DEFAULT CURRENT_TIMESTAMP,
  external_uuid  TEXT,                -- usually inquiry.external_uuid; nullable for builder-only pushes
  inquiry_id     INTEGER,             -- our inquiries.id when applicable
  builder_id     INTEGER,             -- our package_builder_submissions.id when applicable
  trigger        TEXT    NOT NULL,    -- 'inquiry-create' | 'inquiry-update' | 'builder-create' | 'qualify' | 'manual'
  verdict        TEXT    NOT NULL,    -- 'ok' | 'failed' | 'skipped'
  http_status    INTEGER,             -- VSCO HTTP status (when applicable)
  error_body     TEXT,                -- JSON-stringified VSCO error body
  duration_ms    INTEGER,             -- wall-clock duration of the push
  notes          TEXT                 -- free-form, e.g. "VSCO_ENABLED=0 — skipped"
);
CREATE INDEX IF NOT EXISTS idx_vsco_pushes_uuid    ON vsco_pushes(external_uuid);
CREATE INDEX IF NOT EXISTS idx_vsco_pushes_inquiry ON vsco_pushes(inquiry_id);
CREATE INDEX IF NOT EXISTS idx_vsco_pushes_builder ON vsco_pushes(builder_id);
CREATE INDEX IF NOT EXISTS idx_vsco_pushes_at      ON vsco_pushes(created_at);

