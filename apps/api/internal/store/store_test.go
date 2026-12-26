package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func open(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestOpenTwice(t *testing.T) {
	dir := t.TempDir()
	open(t, dir).Close()
	open(t, dir)
}

// The oldest production shape: single-collection portfolio and a leads table.
func TestMigratesOldDatabase(t *testing.T) {
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "leads.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		CREATE TABLE portfolio_items (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		  collection TEXT NOT NULL, title TEXT NOT NULL, url TEXT NOT NULL, thumbnail_url TEXT, embed_id TEXT, provider TEXT,
		  description TEXT, featured INTEGER NOT NULL DEFAULT 0, display_order INTEGER NOT NULL DEFAULT 0);
		INSERT INTO portfolio_items (collection, title, url) VALUES ('aurora', 'First', 'https://example.com');
		CREATE TABLE leads (id INTEGER PRIMARY KEY, captured_at TEXT, poc_name TEXT, poc_email TEXT, poc_phone TEXT,
		  poc_relationship TEXT, preferred_contact TEXT, partner1_name TEXT, partner2_name TEXT, event_date TEXT,
		  venue_name TEXT, setting TEXT, collections_interested TEXT, notes TEXT, deleted_at TEXT);
		INSERT INTO leads (id, captured_at, poc_name, poc_email, poc_phone) VALUES (7, '2026-01-02 03:04:05', 'Ada Van Lee', 'a@example.com', '5045550100');`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	for range 2 {
		s := open(t, dir)
		items, err := s.Portfolio("aurora")
		if err != nil || len(items) != 1 || items[0].Title != "First" {
			t.Fatalf("portfolio = %+v, %v", items, err)
		}
		if err := s.UpdatePortfolio(items[0].ID, Changes{"case_study_url": "/work/first"}); err != nil {
			t.Fatalf("case_study_url was not added: %v", err)
		}
		if _, err := s.InsertPortfolio(Changes{"title": "No link", "url": nil, "collections": []string{"smile"}}); err != nil {
			t.Fatalf("url should be optional: %v", err)
		}
		rows, err := s.BoothRows()
		if err != nil || len(rows) != 1 {
			t.Fatalf("booth rows = %+v, %v", rows, err)
		}
		if r := rows[0]; r.FirstName != "Ada" || r.LastName != "Van Lee" || *r.SourceLegacyID != 7 || r.ExternalUUID == nil {
			t.Fatalf("lead = %+v", r)
		}
		s.Close()
	}
}

func TestSyncIsIdempotent(t *testing.T) {
	s := open(t, t.TempDir())
	row := SyncRow{ExternalUUID: NewUUID(), CreatedAt: Now(), FirstName: "A", LastName: "B", Email: "a@example.com", Phone: "5045550100"}
	id, fresh, err := s.UpsertSynced(row)
	if err != nil || !fresh {
		t.Fatal(id, fresh, err)
	}
	again, fresh, err := s.UpsertSynced(row)
	if err != nil || fresh || again != id {
		t.Fatal(again, fresh, err)
	}
}
