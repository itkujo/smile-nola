// Package store is the site's data layer: one SQLite file, leads.db, which also
// holds everything captured before this service existed.
package store

import (
	"crypto/rand"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	_ "modernc.org/sqlite" // the database driver (pure Go, no C toolchain)
)

//go:embed schema.sql
var schemaSQL string

// Store is the open database.
type Store struct {
	db  *sql.DB
	Dir string
}

// Open opens (or creates) leads.db in dir and brings its tables up to date.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	q := url.Values{}
	for _, p := range []string{"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(ON)", "synchronous(NORMAL)"} {
		q.Add("_pragma", p)
	}
	path := (&url.URL{Path: filepath.Join(dir, "leads.db")}).EscapedPath()
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	// One connection: writes never race each other, and load is a few requests a day.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, Dir: dir}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("prepare database: %w", err)
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Ping checks that the database answers.
func (s *Store) Ping() error { return s.db.Ping() }

// Now is the timestamp format used for columns the application writes itself.
func Now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000Z") }

// NewUUID returns a random (v4) UUID.
func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

type querier interface {
	Query(string, ...any) (*sql.Rows, error)
	Exec(string, ...any) (sql.Result, error)
}

// selectAll reads rows into structs by their json tags; columns with no
// matching field are ignored, so older databases with extra columns still work.
func selectAll[T any](q querier, query string, args ...any) ([]T, error) {
	rows, err := q.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	t := reflect.TypeFor[T]()
	index := map[string]int{}
	for i := range t.NumField() {
		index[strings.Split(t.Field(i).Tag.Get("json"), ",")[0]] = i
	}
	out := []T{}
	for rows.Next() {
		var item T
		v := reflect.ValueOf(&item).Elem()
		dest := make([]any, len(cols))
		for i, c := range cols {
			if f, ok := index[c]; ok {
				dest[i] = v.Field(f).Addr().Interface()
			} else {
				dest[i] = new(any)
			}
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// selectOne returns the first row, or nil when there is none.
func selectOne[T any](q querier, query string, args ...any) (*T, error) {
	list, err := selectAll[T](q, query, args...)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

type col struct {
	name  string
	value any
}

func insert(q querier, table string, cols []col) (int64, error) {
	names, marks, args := []string{}, []string{}, []any{}
	for _, c := range cols {
		names = append(names, c.name)
		marks = append(marks, "?")
		args = append(args, c.value)
	}
	res, err := q.Exec(fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", table, strings.Join(names, ", "), strings.Join(marks, ", ")), args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func update(q querier, table string, id int64, cols []col) (bool, error) {
	sets, args := []string{}, []any{}
	for _, c := range cols {
		sets = append(sets, c.name+" = ?")
		args = append(args, c.value)
	}
	return changed(q.Exec(fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", table, strings.Join(sets, ", ")), append(args, id)...))
}

func changed(res sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) inTx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

/* ---- Migrations: every step checks first, so each start is safe. ---- */

func columns(q querier, table string) (map[string]bool, map[string]bool, error) {
	type info struct {
		Name    string `json:"name"`
		NotNull int64  `json:"notnull"`
	}
	list, err := selectAll[info](q, "PRAGMA table_info("+table+")")
	have, notNull := map[string]bool{}, map[string]bool{}
	for _, c := range list {
		have[c.Name] = true
		notNull[c.Name] = c.NotNull == 1
	}
	return have, notNull, err
}

func addColumns(q querier, table string, cols ...string) error {
	have, _, err := columns(q, table)
	if err != nil {
		return err
	}
	for _, c := range cols {
		if !have[strings.Fields(c)[0]] {
			if _, err := q.Exec("ALTER TABLE " + table + " ADD COLUMN " + c); err != nil {
				return err
			}
		}
	}
	return nil
}

func tableExists(q querier, name string) (bool, error) {
	type row struct {
		Name string `json:"name"`
	}
	r, err := selectOne[row](q, "SELECT name FROM sqlite_master WHERE type='table' AND name=?", name)
	return r != nil, err
}

var venueColumns = []string{
	"venue_street_address TEXT", "venue_city TEXT", "venue_state TEXT", "venue_postal_code TEXT",
	"venue_country TEXT", "venue_latitude REAL", "venue_longitude REAL",
}

func (s *Store) migrate() error {
	return s.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(schemaSQL); err != nil {
			return err
		}
		for _, step := range []func(*sql.Tx) error{
			migratePortfolio, migrateInquiryColumns, migrateLeads, backfillUUIDs,
		} {
			if err := step(tx); err != nil {
				return err
			}
		}
		return nil
	})
}

func migratePortfolio(tx *sql.Tx) error {
	have, notNull, err := columns(tx, "portfolio_items")
	if err != nil {
		return err
	}
	if !have["collections"] {
		if _, err := tx.Exec(`ALTER TABLE portfolio_items ADD COLUMN collections TEXT NOT NULL DEFAULT '[]'`); err != nil {
			return err
		}
	}
	if have["collection"] {
		if _, err := tx.Exec(`
			UPDATE portfolio_items SET collections = JSON_ARRAY(collection)
			 WHERE (collections IS NULL OR collections = '[]') AND collection IS NOT NULL AND collection != '';
			DROP INDEX IF EXISTS idx_pf_collection;
			ALTER TABLE portfolio_items DROP COLUMN collection;`); err != nil {
			return err
		}
	}
	if err := addColumns(tx, "portfolio_items", "gallery_url TEXT", "case_study_url TEXT"); err != nil {
		return err
	}
	if !notNull["url"] {
		return nil
	}
	// SQLite cannot relax NOT NULL in place, so rebuild the table.
	const cols = `id, created_at, collections, title, url, thumbnail_url, embed_id, provider, description, gallery_url, case_study_url, featured, display_order`
	_, err = tx.Exec(`
		CREATE TABLE portfolio_items_new (
		  id INTEGER PRIMARY KEY AUTOINCREMENT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		  collections TEXT NOT NULL DEFAULT '[]', title TEXT NOT NULL, url TEXT, thumbnail_url TEXT,
		  embed_id TEXT, provider TEXT, description TEXT, gallery_url TEXT, case_study_url TEXT,
		  featured INTEGER NOT NULL DEFAULT 0, display_order INTEGER NOT NULL DEFAULT 0);
		INSERT INTO portfolio_items_new (` + cols + `) SELECT ` + cols + ` FROM portfolio_items;
		DROP TABLE portfolio_items;
		ALTER TABLE portfolio_items_new RENAME TO portfolio_items;
		CREATE INDEX IF NOT EXISTS idx_pf_featured ON portfolio_items(featured);`)
	return err
}

func migrateInquiryColumns(tx *sql.Tx) error {
	cols := append([]string{
		"partner1_name TEXT", "partner2_name TEXT", "event_setting TEXT", "poc_relationship TEXT",
		"external_uuid TEXT", "synced_at TEXT", "source_legacy_id INTEGER", "deleted_at TEXT", "qualified_at TEXT",
	}, venueColumns...)
	if err := addColumns(tx, "inquiries", cols...); err != nil {
		return err
	}
	if err := addColumns(tx, "package_builder_submissions", venueColumns...); err != nil {
		return err
	}
	_, err := tx.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_inq_external_uuid ON inquiries(external_uuid) WHERE external_uuid IS NOT NULL;
		CREATE INDEX IF NOT EXISTS idx_inq_deleted_at ON inquiries(deleted_at);
		CREATE INDEX IF NOT EXISTS idx_inq_synced_at ON inquiries(synced_at);
		CREATE INDEX IF NOT EXISTS idx_inq_qualified_at ON inquiries(qualified_at);`)
	return err
}

// migrateLeads copies rows from the first booth app's `leads` table into
// inquiries, then renames that table to leads_archived (never dropped).
func migrateLeads(tx *sql.Tx) error {
	exists, err := tableExists(tx, "leads")
	if err != nil || !exists {
		return err
	}
	type lead struct {
		ID          int64   `json:"id"`
		CapturedAt  string  `json:"captured_at"`
		Name        string  `json:"poc_name"`
		Email       string  `json:"poc_email"`
		Phone       string  `json:"poc_phone"`
		Relation    *string `json:"poc_relationship"`
		Contact     *string `json:"preferred_contact"`
		Partner1    *string `json:"partner1_name"`
		Partner2    *string `json:"partner2_name"`
		EventDate   *string `json:"event_date"`
		Venue       *string `json:"venue_name"`
		Setting     *string `json:"setting"`
		Collections *string `json:"collections_interested"`
		Notes       *string `json:"notes"`
		DeletedAt   *string `json:"deleted_at"`
	}
	leads, err := selectAll[lead](tx, `SELECT * FROM leads WHERE id NOT IN (
		SELECT source_legacy_id FROM inquiries WHERE source_legacy_id IS NOT NULL AND source = 'booth-expo')`)
	if err != nil {
		return err
	}
	for _, l := range leads {
		first, last := SplitName(l.Name)
		if _, err := insert(tx, "inquiries", []col{
			{"created_at", l.CapturedAt}, {"source", BoothSource}, {"status", "new"},
			{"first_name", first}, {"last_name", last}, {"email", l.Email}, {"phone", l.Phone},
			{"preferred_contact", l.Contact}, {"event_date", l.EventDate}, {"event_type", "wedding"}, {"venue", l.Venue},
			{"collections_interested", l.Collections}, {"notes", l.Notes},
			{"partner1_name", l.Partner1}, {"partner2_name", l.Partner2},
			{"event_setting", l.Setting}, {"poc_relationship", l.Relation},
			{"external_uuid", NewUUID()}, {"source_legacy_id", l.ID}, {"deleted_at", l.DeletedAt},
		}); err != nil {
			return err
		}
	}
	if len(leads) > 0 {
		slog.Info("moved booth leads into inquiries", "rows", len(leads))
	}
	if archived, err := tableExists(tx, "leads_archived"); err != nil || archived {
		return err
	}
	_, err = tx.Exec("ALTER TABLE leads RENAME TO leads_archived")
	return err
}

func backfillUUIDs(tx *sql.Tx) error {
	type row struct {
		ID int64 `json:"id"`
	}
	rows, err := selectAll[row](tx, "SELECT id FROM inquiries WHERE external_uuid IS NULL")
	if err != nil {
		return err
	}
	for _, r := range rows {
		if _, err := tx.Exec("UPDATE inquiries SET external_uuid = ? WHERE id = ?", NewUUID(), r.ID); err != nil {
			return err
		}
	}
	return nil
}

// SplitName splits "First Rest Of Name" on the first space.
func SplitName(full string) (first, last string) {
	full = strings.TrimSpace(full)
	first, last, _ = strings.Cut(full, " ")
	if first == "" {
		first = "(unknown)"
	}
	return first, strings.TrimSpace(last)
}
