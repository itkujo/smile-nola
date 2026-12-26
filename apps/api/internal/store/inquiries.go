package store

import (
	"encoding/json"
)

// BoothSource marks rows captured at the expo booth.
const BoothSource = "booth-expo"

// Venue is an address picked from the venue search; free-text venues have none.
type Venue struct {
	Street, City, State, Postal, Country *string
	Lat, Lng                             *float64
}

func (v Venue) cols() []col {
	return []col{
		{"venue_street_address", v.Street}, {"venue_city", v.City}, {"venue_state", v.State},
		{"venue_postal_code", v.Postal}, {"venue_country", v.Country},
		{"venue_latitude", v.Lat}, {"venue_longitude", v.Lng},
	}
}

// Inquiry is one row of inquiries, in column order.
type Inquiry struct {
	ID                    int64    `json:"id"`
	CreatedAt             string   `json:"created_at"`
	Source                string   `json:"source"`
	Status                string   `json:"status"`
	FirstName             string   `json:"first_name"`
	LastName              string   `json:"last_name"`
	Email                 string   `json:"email"`
	Phone                 string   `json:"phone"`
	PreferredContact      *string  `json:"preferred_contact"`
	EventDate             *string  `json:"event_date"`
	EventType             *string  `json:"event_type"`
	Venue                 *string  `json:"venue"`
	GuestCount            *int64   `json:"guest_count"`
	EventStart            *string  `json:"event_start"`
	EventEnd              *string  `json:"event_end"`
	Planner               *string  `json:"planner"`
	BudgetRange           *string  `json:"budget_range"`
	Message               *string  `json:"message"`
	Referral              *string  `json:"referral"`
	CollectionsInterested *string  `json:"collections_interested"`
	CollectionFieldsJSON  *string  `json:"collection_fields_json"`
	Notes                 *string  `json:"notes"`
	Partner1Name          *string  `json:"partner1_name"`
	Partner2Name          *string  `json:"partner2_name"`
	EventSetting          *string  `json:"event_setting"`
	POCRelationship       *string  `json:"poc_relationship"`
	ExternalUUID          *string  `json:"external_uuid"`
	SyncedAt              *string  `json:"synced_at"`
	SourceLegacyID        *int64   `json:"source_legacy_id"`
	DeletedAt             *string  `json:"deleted_at"`
	QualifiedAt           *string  `json:"qualified_at"`
	VenueStreetAddress    *string  `json:"venue_street_address"`
	VenueCity             *string  `json:"venue_city"`
	VenueState            *string  `json:"venue_state"`
	VenuePostalCode       *string  `json:"venue_postal_code"`
	VenueCountry          *string  `json:"venue_country"`
	VenueLatitude         *float64 `json:"venue_latitude"`
	VenueLongitude        *float64 `json:"venue_longitude"`
}

// NewInquiry is what the public forms save.
type NewInquiry struct {
	Source, FirstName, LastName, Email, Phone                     string
	PreferredContact, EventDate, EventType, VenueName             *string
	EventStart, EventEnd, Planner, BudgetRange, Message, Referral *string
	GuestCount                                                    *int64
	Collections                                                   []string
	CollectionFields                                              json.RawMessage
	Venue                                                         Venue
}

func jsonText(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// InsertInquiry saves a website inquiry and returns the stored row.
func (s *Store) InsertInquiry(in NewInquiry) (*Inquiry, error) {
	var cols, fields any
	if len(in.Collections) > 0 {
		cols = jsonText(in.Collections)
	}
	if len(in.CollectionFields) > 0 {
		fields = string(in.CollectionFields)
	}
	id, err := insert(s.db, "inquiries", append([]col{
		{"source", in.Source}, {"first_name", in.FirstName}, {"last_name", in.LastName},
		{"email", in.Email}, {"phone", in.Phone}, {"preferred_contact", in.PreferredContact},
		{"event_date", in.EventDate}, {"event_type", in.EventType}, {"venue", in.VenueName},
		{"guest_count", in.GuestCount}, {"event_start", in.EventStart}, {"event_end", in.EventEnd},
		{"planner", in.Planner}, {"budget_range", in.BudgetRange}, {"message", in.Message},
		{"referral", in.Referral}, {"collections_interested", cols}, {"collection_fields_json", fields},
		{"external_uuid", NewUUID()},
	}, in.Venue.cols()...))
	if err != nil {
		return nil, err
	}
	return s.Inquiry(id)
}

// Inquiry returns one inquiry, or nil.
func (s *Store) Inquiry(id int64) (*Inquiry, error) {
	return selectOne[Inquiry](s.db, "SELECT * FROM inquiries WHERE id = ?", id)
}

// Inquiries lists inquiries newest first. status is new, contacted, closed,
// open (not closed), or anything else for all.
func (s *Store) Inquiries(status string) ([]Inquiry, error) {
	where, args := "", []any{}
	switch status {
	case "new", "contacted", "closed":
		where, args = " WHERE status = ?", []any{status}
	case "open":
		where = " WHERE status != 'closed'"
	}
	return selectAll[Inquiry](s.db, "SELECT * FROM inquiries"+where+" ORDER BY created_at DESC, id DESC", args...)
}

// Counts is how many inquiries are in each status.
type Counts struct {
	New       int64 `json:"new"`
	Contacted int64 `json:"contacted"`
	Closed    int64 `json:"closed"`
	Total     int64 `json:"total"`
}

// InquiryCounts counts inquiries by status.
func (s *Store) InquiryCounts() (*Counts, error) {
	return selectOne[Counts](s.db, `SELECT
		COALESCE(SUM(status='new'),0) AS new, COALESCE(SUM(status='contacted'),0) AS contacted,
		COALESCE(SUM(status='closed'),0) AS closed, COUNT(*) AS total FROM inquiries`)
}

// UpdateInquiry changes the status and/or notes; nil leaves a field alone.
func (s *Store) UpdateInquiry(id int64, status, notes *string) error {
	cols := []col{}
	if status != nil {
		cols = append(cols, col{"status", *status})
	}
	if notes != nil {
		cols = append(cols, col{"notes", *notes})
	}
	_, err := update(s.db, "inquiries", id, cols)
	return err
}

// QualifyInquiry stamps qualified_at once; later calls keep the first time.
func (s *Store) QualifyInquiry(id int64) (*Inquiry, error) {
	if _, err := s.db.Exec("UPDATE inquiries SET qualified_at = CURRENT_TIMESTAMP WHERE id = ? AND qualified_at IS NULL", id); err != nil {
		return nil, err
	}
	return s.Inquiry(id)
}

// InquiryIDByEmail finds the newest inquiry from an address, or nil.
func (s *Store) InquiryIDByEmail(email string) (*int64, error) {
	r, err := selectOne[Inquiry](s.db, "SELECT * FROM inquiries WHERE email = ? ORDER BY created_at DESC, id DESC LIMIT 1", email)
	if r == nil {
		return nil, err
	}
	return &r.ID, nil
}

/* ---- Booth ---- */

// SyncRow is one booth capture as it travels from a booth to production.
type SyncRow struct {
	ExternalUUID          string   `json:"external_uuid"`
	CreatedAt             string   `json:"created_at"`
	FirstName             string   `json:"first_name"`
	LastName              string   `json:"last_name"`
	Email                 string   `json:"email"`
	Phone                 string   `json:"phone"`
	PreferredContact      *string  `json:"preferred_contact"`
	EventDate             *string  `json:"event_date"`
	Venue                 *string  `json:"venue"`
	CollectionsInterested *string  `json:"collections_interested"`
	Notes                 *string  `json:"notes"`
	Partner1Name          *string  `json:"partner1_name"`
	Partner2Name          *string  `json:"partner2_name"`
	EventSetting          *string  `json:"event_setting"`
	POCRelationship       *string  `json:"poc_relationship"`
	VenueStreetAddress    *string  `json:"venue_street_address"`
	VenueCity             *string  `json:"venue_city"`
	VenueState            *string  `json:"venue_state"`
	VenuePostalCode       *string  `json:"venue_postal_code"`
	VenueCountry          *string  `json:"venue_country"`
	VenueLatitude         *float64 `json:"venue_latitude"`
	VenueLongitude        *float64 `json:"venue_longitude"`
}

func (r SyncRow) cols() []col {
	return append([]col{
		{"created_at", r.CreatedAt}, {"source", BoothSource}, {"status", "new"}, {"event_type", "wedding"},
		{"first_name", r.FirstName}, {"last_name", r.LastName}, {"email", r.Email}, {"phone", r.Phone},
		{"preferred_contact", r.PreferredContact}, {"event_date", r.EventDate}, {"venue", r.Venue},
		{"collections_interested", r.CollectionsInterested}, {"notes", r.Notes},
		{"partner1_name", r.Partner1Name}, {"partner2_name", r.Partner2Name},
		{"event_setting", r.EventSetting}, {"poc_relationship", r.POCRelationship},
		{"external_uuid", r.ExternalUUID},
	}, Venue{r.VenueStreetAddress, r.VenueCity, r.VenueState, r.VenuePostalCode, r.VenueCountry, r.VenueLatitude, r.VenueLongitude}.cols()...)
}

// UpsertSynced stores a row a booth pushed. A row already here is left alone.
func (s *Store) UpsertSynced(r SyncRow) (id int64, inserted bool, err error) {
	have, err := selectOne[Inquiry](s.db, "SELECT * FROM inquiries WHERE external_uuid = ?", r.ExternalUUID)
	if err != nil {
		return 0, false, err
	}
	if have != nil {
		return have.ID, false, nil
	}
	id, err = insert(s.db, "inquiries", r.cols())
	if err == nil {
		_, err = s.db.Exec("UPDATE inquiries SET synced_at = CURRENT_TIMESTAMP WHERE id = ?", id)
	}
	return id, true, err
}

// InsertBoothLead saves a kiosk capture, waiting to be synced.
func (s *Store) InsertBoothLead(r SyncRow) (int64, error) { return insert(s.db, "inquiries", r.cols()) }

const liveBooth = "source = '" + BoothSource + "' AND deleted_at IS NULL"

// BoothPage lists live booth rows newest first, before beforeID when it is set.
func (s *Store) BoothPage(beforeID *int64, take int64) ([]Inquiry, error) {
	return selectAll[Inquiry](s.db, "SELECT * FROM inquiries WHERE "+liveBooth+" AND (? IS NULL OR id < ?) ORDER BY id DESC LIMIT ?", beforeID, beforeID, take)
}

// BoothRows lists every live booth row, oldest first.
func (s *Store) BoothRows() ([]Inquiry, error) {
	return selectAll[Inquiry](s.db, "SELECT * FROM inquiries WHERE "+liveBooth+" ORDER BY created_at ASC, id ASC")
}

// DeleteBoothInquiry soft-deletes a live booth row and returns it, or nil.
func (s *Store) DeleteBoothInquiry(id int64) (*Inquiry, error) {
	ok, err := changed(s.db.Exec("UPDATE inquiries SET deleted_at = ? WHERE id = ? AND "+liveBooth, Now(), id))
	if err != nil || !ok {
		return nil, err
	}
	return s.Inquiry(id)
}

// BoothCounts is the state of the booth queue.
type BoothCounts struct {
	Total   int64 `json:"total"`
	Pending int64 `json:"pending"`
	Synced  int64 `json:"synced"`
}

// BoothCounts counts live booth rows.
func (s *Store) BoothCounts() (*BoothCounts, error) {
	return selectOne[BoothCounts](s.db, `SELECT COUNT(*) AS total,
		COALESCE(SUM(synced_at IS NULL),0) AS pending, COALESCE(SUM(synced_at IS NOT NULL),0) AS synced
		FROM inquiries WHERE `+liveBooth)
}

// PendingSync lists booth rows production has not acknowledged, oldest first.
func (s *Store) PendingSync(limit int) ([]SyncRow, error) {
	return selectAll[SyncRow](s.db, "SELECT * FROM inquiries WHERE "+liveBooth+
		" AND external_uuid IS NOT NULL AND synced_at IS NULL ORDER BY created_at ASC, id ASC LIMIT ?", limit)
}

// MarkSynced stamps rows production acknowledged.
func (s *Store) MarkSynced(uuids []string) error {
	at := Now()
	for _, u := range uuids {
		if _, err := s.db.Exec("UPDATE inquiries SET synced_at = ? WHERE external_uuid = ? AND synced_at IS NULL", at, u); err != nil {
			return err
		}
	}
	return nil
}
