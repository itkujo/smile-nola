package store

import (
	"encoding/json"
	"slices"
)

// CollectionIDs are the five collections, in display order for tags.
var CollectionIDs = []string{"aurora", "resonance", "visionary", "digital-atelier", "smile"}

/* ---- Portfolio ---- */

// Collections is a list of collection ids stored as JSON text.
type Collections []string

// Scan reads the JSON column, keeping only known collections.
func (c *Collections) Scan(v any) error {
	*c = Collections{}
	var raw []any
	switch t := v.(type) {
	case string:
		_ = json.Unmarshal([]byte(t), &raw)
	case []byte:
		_ = json.Unmarshal(t, &raw)
	}
	for _, it := range raw {
		if s, ok := it.(string); ok && slices.Contains(CollectionIDs, s) {
			*c = append(*c, s)
		}
	}
	return nil
}

func normalise(in []string) string {
	out := []string{}
	for _, id := range CollectionIDs {
		if slices.Contains(in, id) {
			out = append(out, id)
		}
	}
	return jsonText(out)
}

// PortfolioItem is one film or gallery.
type PortfolioItem struct {
	ID           int64       `json:"id"`
	CreatedAt    string      `json:"created_at"`
	Collections  Collections `json:"collections"`
	Title        string      `json:"title"`
	URL          *string     `json:"url"`
	ThumbnailURL *string     `json:"thumbnail_url"`
	EmbedID      *string     `json:"embed_id"`
	Provider     *string     `json:"provider"`
	Description  *string     `json:"description"`
	GalleryURL   *string     `json:"gallery_url"`
	CaseStudyURL *string     `json:"case_study_url"`
	Featured     int64       `json:"featured"`
	DisplayOrder int64       `json:"display_order"`
}

// Changes is a set of columns to write. Nil values are written as NULL.
type Changes map[string]any

func (c Changes) cols() []col {
	names := make([]string, 0, len(c))
	for k := range c {
		names = append(names, k)
	}
	slices.Sort(names)
	out := []col{}
	for _, n := range names {
		v := c[n]
		if list, ok := v.([]string); ok {
			v = normalise(list)
		}
		out = append(out, col{n, v})
	}
	return out
}

// Portfolio lists items featured first; collection "" means every one.
func (s *Store) Portfolio(collection string) ([]PortfolioItem, error) {
	return selectAll[PortfolioItem](s.db, `SELECT * FROM portfolio_items
		WHERE ? = '' OR EXISTS (SELECT 1 FROM json_each(collections) WHERE value = ?)
		ORDER BY featured DESC, display_order ASC, created_at DESC, id DESC`, collection, collection)
}

// PortfolioItem returns one item, or nil.
func (s *Store) PortfolioItem(id int64) (*PortfolioItem, error) {
	return selectOne[PortfolioItem](s.db, "SELECT * FROM portfolio_items WHERE id = ?", id)
}

// InsertPortfolio adds an item.
func (s *Store) InsertPortfolio(c Changes) (int64, error) {
	return insert(s.db, "portfolio_items", c.cols())
}

// UpdatePortfolio writes the given columns.
func (s *Store) UpdatePortfolio(id int64, c Changes) error {
	_, err := update(s.db, "portfolio_items", id, c.cols())
	return err
}

// DeletePortfolio removes an item.
func (s *Store) DeletePortfolio(id int64) (bool, error) {
	return changed(s.db.Exec("DELETE FROM portfolio_items WHERE id = ?", id))
}

/* ---- Testimonials ---- */

// Testimonial is one client quote.
type Testimonial struct {
	ID           int64  `json:"id"`
	CreatedAt    string `json:"created_at"`
	Quote        string `json:"quote"`
	Attribution  string `json:"attribution"`
	Featured     int64  `json:"featured"`
	DisplayOrder int64  `json:"display_order"`
}

// Testimonials lists quotes featured first; limit 0 means no limit.
func (s *Store) Testimonials(onlyFeatured bool, limit int64) ([]Testimonial, error) {
	if limit == 0 {
		limit = -1
	}
	return selectAll[Testimonial](s.db, `SELECT * FROM testimonials WHERE featured = 1 OR NOT ?
		ORDER BY featured DESC, display_order ASC, created_at DESC, id DESC LIMIT ?`, onlyFeatured, limit)
}

// Testimonial returns one quote, or nil.
func (s *Store) Testimonial(id int64) (*Testimonial, error) {
	return selectOne[Testimonial](s.db, "SELECT * FROM testimonials WHERE id = ?", id)
}

// InsertTestimonial adds a quote.
func (s *Store) InsertTestimonial(c Changes) (int64, error) {
	return insert(s.db, "testimonials", c.cols())
}

// UpdateTestimonial writes the given columns.
func (s *Store) UpdateTestimonial(id int64, c Changes) error {
	_, err := update(s.db, "testimonials", id, c.cols())
	return err
}

// DeleteTestimonial removes a quote.
func (s *Store) DeleteTestimonial(id int64) (bool, error) {
	return changed(s.db.Exec("DELETE FROM testimonials WHERE id = ?", id))
}

/* ---- Settings ---- */

// Setting returns the stored JSON for a key, or "".
func (s *Store) Setting(key string) (string, error) {
	type row struct {
		Value string `json:"value"`
	}
	r, err := selectOne[row](s.db, "SELECT value FROM site_settings WHERE key = ?", key)
	if r == nil {
		return "", err
	}
	return r.Value, nil
}

// SetSetting stores the JSON for a key.
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO site_settings (key, value, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`, key, value)
	return err
}

/* ---- API tokens ---- */

// Token is an access token's record. The token itself is never stored.
type Token struct {
	ID         int64    `json:"id"`
	Label      string   `json:"label"`
	Scopes     []string `json:"scopes"`
	ExpiresAt  *string  `json:"expiresAt"`
	CreatedAt  string   `json:"createdAt"`
	LastUsedAt *string  `json:"lastUsedAt"`
	RevokedAt  *string  `json:"revokedAt"`
}

type tokenRow struct {
	ID         int64   `json:"id"`
	Label      string  `json:"label"`
	Scopes     string  `json:"scopes"`
	ExpiresAt  *string `json:"expires_at"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
	RevokedAt  *string `json:"revoked_at"`
}

func (r tokenRow) token() Token {
	scopes := []string{}
	_ = json.Unmarshal([]byte(r.Scopes), &scopes)
	return Token{r.ID, r.Label, scopes, r.ExpiresAt, r.CreatedAt, r.LastUsedAt, r.RevokedAt}
}

func (s *Store) tokenWhere(where string, arg any) (*Token, error) {
	r, err := selectOne[tokenRow](s.db, "SELECT * FROM api_tokens WHERE "+where, arg)
	if r == nil {
		return nil, err
	}
	t := r.token()
	return &t, nil
}

// Token returns a token's record, or nil.
func (s *Store) Token(id int64) (*Token, error) { return s.tokenWhere("id = ?", id) }

// TokenByHash finds a token by the hash of its value, or nil.
func (s *Store) TokenByHash(hash string) (*Token, error) { return s.tokenWhere("token_hash = ?", hash) }

// InsertToken records a new token.
func (s *Store) InsertToken(label, hash string, scopes []string, expiresAt *string) (*Token, error) {
	id, err := insert(s.db, "api_tokens", []col{
		{"label", label}, {"token_hash", hash}, {"scopes", jsonText(scopes)}, {"expires_at", expiresAt}, {"created_at", Now()},
	})
	if err != nil {
		return nil, err
	}
	return s.Token(id)
}

// Tokens lists tokens newest first, before beforeID when it is set.
func (s *Store) Tokens(beforeID *int64, take int64) ([]Token, error) {
	rows, err := selectAll[tokenRow](s.db, "SELECT * FROM api_tokens WHERE (? IS NULL OR id < ?) ORDER BY id DESC LIMIT ?", beforeID, beforeID, take)
	out := []Token{}
	for _, r := range rows {
		out = append(out, r.token())
	}
	return out, err
}

// RevokeToken stops a token working.
func (s *Store) RevokeToken(id int64) error {
	_, err := s.db.Exec("UPDATE api_tokens SET revoked_at = ? WHERE id = ?", Now(), id)
	return err
}

// TouchToken records that a token was used.
func (s *Store) TouchToken(id int64) error {
	_, err := s.db.Exec("UPDATE api_tokens SET last_used_at = ? WHERE id = ?", Now(), id)
	return err
}
