package store

import (
	"crypto/rand"
	"encoding/base64"
)

// Submission is one package builder submission, in column order.
type Submission struct {
	ID                 int64    `json:"id"`
	CreatedAt          string   `json:"created_at"`
	Status             string   `json:"status"`
	InvoiceSentAt      *string  `json:"invoice_sent_at"`
	Source             string   `json:"source"`
	FirstName          string   `json:"first_name"`
	LastName           string   `json:"last_name"`
	Email              string   `json:"email"`
	Phone              string   `json:"phone"`
	InquiryID          *int64   `json:"inquiry_id"`
	InviteToken        *string  `json:"invite_token"`
	EventDate          *string  `json:"event_date"`
	EventType          *string  `json:"event_type"`
	Venue              *string  `json:"venue"`
	GuestCount         *int64   `json:"guest_count"`
	ConsultationPref   *string  `json:"consultation_pref"`
	ClientNote         *string  `json:"client_note"`
	SelectionsJSON     string   `json:"selections_json"`
	FixedSubtotalCents int64    `json:"fixed_subtotal_cents"`
	CustomQuotedJSON   *string  `json:"custom_quoted_json"`
	WarningsJSON       *string  `json:"warnings_json"`
	Notes              *string  `json:"notes"`
	VenueStreetAddress *string  `json:"venue_street_address"`
	VenueCity          *string  `json:"venue_city"`
	VenueState         *string  `json:"venue_state"`
	VenuePostalCode    *string  `json:"venue_postal_code"`
	VenueCountry       *string  `json:"venue_country"`
	VenueLatitude      *float64 `json:"venue_latitude"`
	VenueLongitude     *float64 `json:"venue_longitude"`
}

// InsertSubmission saves a submission and returns the stored row.
func (s *Store) InsertSubmission(n Submission) (*Submission, error) {
	id, err := insert(s.db, "package_builder_submissions", append([]col{
		{"source", n.Source}, {"first_name", n.FirstName}, {"last_name", n.LastName}, {"email", n.Email}, {"phone", n.Phone},
		{"inquiry_id", n.InquiryID}, {"invite_token", n.InviteToken}, {"event_date", n.EventDate}, {"event_type", n.EventType},
		{"venue", n.Venue}, {"guest_count", n.GuestCount}, {"consultation_pref", n.ConsultationPref}, {"client_note", n.ClientNote},
		{"selections_json", n.SelectionsJSON}, {"fixed_subtotal_cents", n.FixedSubtotalCents},
		{"custom_quoted_json", n.CustomQuotedJSON}, {"warnings_json", n.WarningsJSON},
	}, Venue{n.VenueStreetAddress, n.VenueCity, n.VenueState, n.VenuePostalCode, n.VenueCountry, n.VenueLatitude, n.VenueLongitude}.cols()...))
	if err != nil {
		return nil, err
	}
	return s.Submission(id)
}

// Submission returns one submission, or nil.
func (s *Store) Submission(id int64) (*Submission, error) {
	return selectOne[Submission](s.db, "SELECT * FROM package_builder_submissions WHERE id = ?", id)
}

// Submissions lists submissions newest first.
func (s *Store) Submissions() ([]Submission, error) {
	return selectAll[Submission](s.db, "SELECT * FROM package_builder_submissions ORDER BY created_at DESC, id DESC")
}

// SetSubmissionStatus marks a submission invoice_sent (stamping when) or new.
func (s *Store) SetSubmissionStatus(id int64, status string) (bool, error) {
	return changed(s.db.Exec(`UPDATE package_builder_submissions
		SET status = ?, invoice_sent_at = CASE WHEN ? = 'invoice_sent' THEN CURRENT_TIMESTAMP END WHERE id = ?`, status, status, id))
}

// Invite is a link that opens the builder filled in from an inquiry.
type Invite struct {
	Token      string  `json:"token"`
	InquiryID  int64   `json:"inquiry_id"`
	ExpiresAt  *string `json:"expires_at"`
	ConsumedAt *string `json:"consumed_at"`
}

// Invite returns an invite, or nil.
func (s *Store) Invite(token string) (*Invite, error) {
	return selectOne[Invite](s.db, "SELECT * FROM builder_invites WHERE token = ?", token)
}

// ActiveInvite returns the inquiry's unused invite, making one if needed.
func (s *Store) ActiveInvite(inquiryID int64) (*Invite, error) {
	have, err := selectOne[Invite](s.db, `SELECT * FROM builder_invites WHERE inquiry_id = ? AND consumed_at IS NULL
		ORDER BY created_at DESC, token ASC LIMIT 1`, inquiryID)
	if err != nil || have != nil {
		return have, err
	}
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	if _, err := insert(s.db, "builder_invites", []col{{"token", token}, {"inquiry_id", inquiryID}, {"created_by", "admin"}}); err != nil {
		return nil, err
	}
	return s.Invite(token)
}

// ConsumeInvite stamps the first use of an invite.
func (s *Store) ConsumeInvite(token string) error {
	_, err := s.db.Exec("UPDATE builder_invites SET consumed_at = CURRENT_TIMESTAMP WHERE token = ? AND consumed_at IS NULL", token)
	return err
}

/* ---- VSCO records ---- */

// Entity links one of our inquiries to something created in VSCO.
type Entity struct {
	ExternalUUID string `json:"external_uuid"`
	Kind         string `json:"kind"`
	VscoID       string `json:"vsco_id"`
	CreatedAt    string `json:"created_at"`
}

// Push is one attempt to send something to VSCO.
type Push struct {
	ID           int64   `json:"id"`
	CreatedAt    string  `json:"created_at"`
	ExternalUUID *string `json:"external_uuid"`
	InquiryID    *int64  `json:"inquiry_id"`
	BuilderID    *int64  `json:"builder_id"`
	Trigger      string  `json:"trigger"`
	Verdict      string  `json:"verdict"`
	HTTPStatus   *int64  `json:"http_status"`
	ErrorBody    *string `json:"error_body"`
	DurationMS   *int64  `json:"duration_ms"`
	Notes        *string `json:"notes"`
}

// RecordPush appends to the push log.
func (s *Store) RecordPush(p Push) error {
	_, err := insert(s.db, "vsco_pushes", []col{
		{"external_uuid", p.ExternalUUID}, {"inquiry_id", p.InquiryID}, {"builder_id", p.BuilderID}, {"trigger", p.Trigger},
		{"verdict", p.Verdict}, {"http_status", p.HTTPStatus}, {"error_body", p.ErrorBody}, {"duration_ms", p.DurationMS}, {"notes", p.Notes},
	})
	return err
}

// InquiryPushes lists an inquiry's push log, newest first.
func (s *Store) InquiryPushes(id int64) ([]Push, error) {
	return selectAll[Push](s.db, "SELECT * FROM vsco_pushes WHERE inquiry_id = ? ORDER BY created_at DESC, id DESC", id)
}

// BuilderPushes lists a submission's push log, newest first.
func (s *Store) BuilderPushes(id int64) ([]Push, error) {
	return selectAll[Push](s.db, "SELECT * FROM vsco_pushes WHERE builder_id = ? ORDER BY created_at DESC, id DESC", id)
}

// Entities lists what VSCO holds for an inquiry.
func (s *Store) Entities(uuid string) ([]Entity, error) {
	return selectAll[Entity](s.db, "SELECT * FROM vsco_entities WHERE external_uuid = ?", uuid)
}

// EntityID returns the VSCO id of one kind for an inquiry, or nil.
func (s *Store) EntityID(uuid, kind string) (*string, error) {
	e, err := selectOne[Entity](s.db, "SELECT * FROM vsco_entities WHERE external_uuid = ? AND kind = ?", uuid, kind)
	if e == nil {
		return nil, err
	}
	return &e.VscoID, nil
}

// SetEntity records a VSCO id, replacing any earlier one of that kind.
func (s *Store) SetEntity(uuid, kind, vscoID string) error {
	_, err := s.db.Exec("INSERT OR REPLACE INTO vsco_entities (external_uuid, kind, vsco_id) VALUES (?, ?, ?)", uuid, kind, vscoID)
	return err
}

// ClearEntity forgets a VSCO id and returns how many rows went.
func (s *Store) ClearEntity(uuid, kind string) (int64, error) {
	res, err := s.db.Exec("DELETE FROM vsco_entities WHERE external_uuid = ? AND kind = ?", uuid, kind)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
