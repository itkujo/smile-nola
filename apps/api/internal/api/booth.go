package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"

	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

const maxSync = 200 // roughly one expo

var leadForm = object(
	field("pocName", schema.Text(100, schema.Min(1, "Please share your name"))),
	field("pocEmail", email),
	field("pocPhone", schema.Text(40, schema.Min(7, "Please share a phone number"))),
	field("pocRelationship", schema.Enum([]string{"One of the couple", "Planner", "Family", "Other"}, "Pick what fits you best")),
	field("preferredContact", schema.Enum([]string{"Email", "Phone", "Text"}, "Pick a preferred contact method")),
	field("partner1Name", schema.Text(100, schema.Min(1, "Please share Partner 1's name"))),
	field("partner2Name", schema.NullText(100)),
	field("eventDate", schema.Str(schema.Trimmed, schema.Min(1, "Pick a date"), schema.DateRule("Pick a valid date"))),
	field("venueName", schema.NullText(160)),
	field("venueStreetAddress", schema.NullText(200)), field("venueCity", schema.NullText(80)), field("venueState", schema.NullText(40)),
	field("venuePostalCode", schema.NullText(20)), field("venueCountry", schema.NullText(2)),
	field("venueLatitude", schema.Nullish(schema.Num(schema.Number{Min: schema.F(-90), Max: schema.F(90)}))),
	field("venueLongitude", schema.Nullish(schema.Num(schema.Number{Min: schema.F(-180), Max: schema.F(180)}))),
	field("setting", schema.Enum([]string{"Indoor", "Outdoor — Covered", "Outdoor — Uncovered", "Not sure yet"}, "Pick the setting")),
	field("collectionsInterested", schema.Array(schema.Enum(store.CollectionIDs), 1, "Pick at least one experience")),
	field("notes", schema.NullText(2000)),
)

// boothInquiry is a booth row as the API shows it.
type boothInquiry struct {
	ID                 int64    `json:"id"`
	ExternalUUID       *string  `json:"externalUuid"`
	CreatedAt          string   `json:"createdAt"`
	FirstName          string   `json:"firstName"`
	LastName           string   `json:"lastName"`
	Email              string   `json:"email"`
	Phone              string   `json:"phone"`
	Relationship       *string  `json:"relationship"`
	PreferredContact   *string  `json:"preferredContact"`
	Partner1Name       *string  `json:"partner1Name"`
	Partner2Name       *string  `json:"partner2Name"`
	EventDate          *string  `json:"eventDate"`
	Venue              *string  `json:"venue"`
	VenueStreetAddress *string  `json:"venueStreetAddress"`
	VenueCity          *string  `json:"venueCity"`
	VenueState         *string  `json:"venueState"`
	VenuePostalCode    *string  `json:"venuePostalCode"`
	VenueCountry       *string  `json:"venueCountry"`
	VenueLatitude      *float64 `json:"venueLatitude"`
	VenueLongitude     *float64 `json:"venueLongitude"`
	Setting            *string  `json:"setting"`
	Collections        []string `json:"collections"`
	Notes              *string  `json:"notes"`
	SyncedAt           *string  `json:"syncedAt"`
	DeletedAt          *string  `json:"deletedAt"`
}

func boothShape(q store.Inquiry) boothInquiry {
	collections := []string{}
	if q.CollectionsInterested != nil {
		if json.Unmarshal([]byte(*q.CollectionsInterested), &collections) != nil || collections == nil {
			collections = []string{}
		}
	}
	return boothInquiry{q.ID, q.ExternalUUID, q.CreatedAt, q.FirstName, q.LastName, q.Email, q.Phone, q.POCRelationship, q.PreferredContact,
		q.Partner1Name, q.Partner2Name, q.EventDate, q.Venue, q.VenueStreetAddress, q.VenueCity, q.VenueState, q.VenuePostalCode, q.VenueCountry,
		q.VenueLatitude, q.VenueLongitude, q.EventSetting, collections, q.Notes, q.SyncedAt, q.DeletedAt}
}

func (s *Server) boothOps() map[string]operation {
	return map[string]operation{
		"booth_inquiries_submit": {leadForm, s.submitLead},
		"booth_inquiries_list": {object(paging...), func(c *call) (any, error) {
			return paged(c, s.Store.BoothPage, func(q store.Inquiry) int64 { return q.ID }, boothShape)
		}},
		"booth_inquiries_delete": {object(field("id", wholeID)), func(c *call) (any, error) {
			q, err := s.Store.DeleteBoothInquiry(c.in.Int("id"))
			if err != nil {
				return nil, err
			}
			if q == nil {
				return nil, notFound("No booth inquiry with id %d.", c.in.Int("id"))
			}
			return boothShape(*q), nil
		}},
		"booth_export_csv": {nothing, func(c *call) (any, error) {
			rows, err := s.Store.BoothRows()
			if err != nil {
				return nil, err
			}
			return download(c, "smile-nola-booth", rows), nil
		}},
		"booth_sync_status": {nothing, func(*call) (any, error) { return s.Booth.Status() }},
		"booth_sync_drain": {nothing, func(c *call) (any, error) {
			if !s.Config.Booth {
				return nil, fail("conflict", "This server is not in booth mode (SMILE_NOLA_MODE=booth), so it has nothing to drain.")
			}
			return s.Booth.Drain(c.r.Context())
		}},
		"sync_inquiries": {object(field("inquiries", func(v any) (any, *schema.Issue) {
			if schema.IsUndefined(v) {
				return nil, &schema.Issue{Msg: "expected `inquiries: BoothSyncPayload[]`"}
			}
			if list, _ := v.([]any); len(list) > maxSync {
				return nil, &schema.Issue{Msg: fmt.Sprintf("batch too large (max %d)", maxSync)}
			}
			return schema.Array(schema.Any, 0, "")(v)
		})), s.sync},
	}
}

func (s *Server) submitLead(c *call) (any, error) {
	if allowed, _, retry := s.leads.take(c.addr); !allowed {
		return nil, tooMany(retry, "Too many submissions. Wait %d seconds.")
	}
	v := c.in
	first, last := store.SplitName(v.Str("pocName"))
	picked, err := json.Marshal(v.Strings("collectionsInterested"))
	if err != nil {
		return nil, err
	}
	collections := string(picked)
	row := store.SyncRow{
		ExternalUUID: store.NewUUID(), CreatedAt: store.Now(), FirstName: first, LastName: last, Email: v.Str("pocEmail"), Phone: v.Str("pocPhone"),
		PreferredContact: v.StrPtr("preferredContact"), EventDate: v.StrPtr("eventDate"), Venue: v.StrPtr("venueName"),
		CollectionsInterested: &collections, Notes: v.StrPtr("notes"), Partner1Name: v.StrPtr("partner1Name"), Partner2Name: v.StrPtr("partner2Name"),
		EventSetting: v.StrPtr("setting"), POCRelationship: v.StrPtr("pocRelationship"),
		VenueStreetAddress: v.StrPtr("venueStreetAddress"), VenueCity: v.StrPtr("venueCity"), VenueState: v.StrPtr("venueState"),
		VenuePostalCode: v.StrPtr("venuePostalCode"), VenueCountry: v.StrPtr("venueCountry"),
		VenueLatitude: v.FloatPtr("venueLatitude"), VenueLongitude: v.FloatPtr("venueLongitude"),
	}
	id, err := s.Store.InsertBoothLead(row)
	return map[string]any{"id": id, "externalUuid": row.ExternalUUID, "createdAt": row.CreatedAt}, err
}

var (
	timestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}`)
	uuid      = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// syncRow checks one pushed row. The messages name fields because a booth operator reads them.
func syncRow(item any) (row store.SyncRow, err error) {
	bad := func(format string, a ...any) error { return badRequest("inquiries: "+format, a...) }
	o, isObject := item.(map[string]any)
	if !isObject {
		return row, bad("row is not an object")
	}
	for _, k := range []string{"external_uuid", "created_at", "first_name", "email", "phone"} {
		if v, _ := o[k].(string); v == "" {
			return row, bad("field %s must be a non-empty string", k)
		}
	}
	if _, isString := o["last_name"].(string); !isString {
		return row, bad("field last_name must be a string")
	}
	for _, k := range []string{"preferred_contact", "event_date", "venue", "collections_interested", "notes",
		"partner1_name", "partner2_name", "event_setting", "poc_relationship"} {
		v, sent := o[k]
		if _, isString := v.(string); !sent || v != nil && !isString {
			return row, bad("field %s must be a string or null", k)
		}
	}
	for _, k := range []string{"venue_street_address", "venue_city", "venue_state", "venue_postal_code", "venue_country"} {
		if _, isString := o[k].(string); o[k] != nil && !isString {
			return row, bad("field %s must be a string, null, or absent", k)
		}
	}
	for _, k := range []string{"venue_latitude", "venue_longitude"} {
		if _, isNumber := o[k].(float64); o[k] != nil && !isNumber {
			return row, bad("field %s must be a number, null, or absent", k)
		}
	}
	if at := o["created_at"].(string); !timestamp.MatchString(at) {
		r := []rune(at)
		return row, bad("created_at must look like an ISO timestamp (got %s)", string(r[:min(32, len(r))]))
	}
	if !uuid.MatchString(o["external_uuid"].(string)) {
		return row, bad("external_uuid must be a UUID v4")
	}
	b, err := json.Marshal(o)
	if err != nil {
		return row, err
	}
	return row, json.Unmarshal(b, &row)
}

// sync stores rows a booth pushed. All are checked before any is written, and
// a row already here is acknowledged again without a second email.
func (s *Server) sync(c *call) (any, error) {
	rows := []store.SyncRow{}
	for _, item := range c.in.List("inquiries") {
		row, err := syncRow(item)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	type result struct {
		UUID     string `json:"external_uuid"`
		Inserted bool   `json:"inserted"`
		ID       int64  `json:"id"`
	}
	results := []result{}
	for _, row := range rows {
		id, fresh, err := s.Store.UpsertSynced(row)
		if err != nil {
			slog.Error("could not store a booth row", "err", err)
			return nil, fail("internal_error", "database write failed")
		}
		results = append(results, result{row.ExternalUUID, fresh, id})
		if fresh {
			q, err := s.Store.Inquiry(id)
			if err != nil || q == nil {
				slog.Error("stored a booth row but could not notify", "id", id, "err", err)
				continue
			}
			s.later(func() { s.Mail.Inquiry(q) })
		}
	}
	return map[string]any{"ok": true, "results": results}, nil
}
