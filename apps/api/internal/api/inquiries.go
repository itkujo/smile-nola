package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/notify"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

const thanks = "Thank you. We'll be in touch within 24 hours."

var (
	statusFilter = object(field("status", schema.Opt(schema.Enum([]string{"new", "contacted", "closed", "open", "all"}))))
	email        = schema.Str(schema.Trimmed, schema.Min(1, "Please share an email"), schema.Email("That email looks off"))
	latitude     = schema.Number{Coerce: true, Min: schema.F(-90), Max: schema.F(90)}
	longitude    = schema.Number{Coerce: true, Min: schema.F(-180), Max: schema.F(180)}
	guests       = schema.Number{Coerce: true, Int: true, Min: schema.F(0), Max: schema.F(100000)}

	venueFields = []schema.Field{
		field("venue_street_address", schema.OptText(200)), field("venue_city", schema.OptText(80)),
		field("venue_state", schema.OptText(40)), field("venue_postal_code", schema.OptText(20)),
		field("venue_country", schema.OptText(2)),
		field("venue_latitude", schema.Opt(schema.Num(latitude))), field("venue_longitude", schema.Opt(schema.Num(longitude))),
	}

	shortForm = object(append([]schema.Field{
		field("first_name", schema.Text(80, schema.Min(1, "Please share your first name"))),
		field("last_name", schema.Text(80, schema.Min(1, "Please share your last name"))),
		field("email", email),
		field("phone", schema.Text(40, schema.Min(7, "Please share a phone number"))),
		field("event_date", schema.OptDate(false, "Pick a valid date")),
		field("message", schema.OptText(4000)),
		field("collection", schema.Enum(store.CollectionIDs, "Unknown collection")),
		field("source", schema.Default(schema.Text(80), "contact")),
		field("selected_package", schema.OptText(60)),
	}, venueFields...)...)

	contactForm = object(append([]schema.Field{
		field("first_name", schema.Text(80, schema.Min(1, "Please share your first name"))),
		field("last_name", schema.Text(80, schema.Min(1, "Please share your last name"))),
		field("email", schema.Str(schema.Trimmed, schema.Min(1), schema.Email("That email looks off"))),
		field("phone", schema.Text(40, schema.Min(7))),
		field("preferred_contact", schema.Opt(schema.Enum([]string{"Email", "Phone", "Text"}))),
		field("event_date", schema.OptDate(false)),
		field("event_type", schema.OptText(80)), field("venue", schema.OptText(160)),
		field("guest_count", schema.Opt(schema.Num(guests))),
		field("event_start", schema.OptText(40)), field("event_end", schema.OptText(40)),
		field("planner", schema.OptText(120)), field("budget_range", schema.OptText(80)),
		field("message", schema.OptText(8000)), field("referral", schema.OptText(160)),
		field("collections_interested", schema.Opt(schema.Array(schema.Enum(append(append([]string{}, store.CollectionIDs...), "other")), 0, ""))),
		field("other_services", schema.OptText(2000)),
		field("collection_fields", schema.Opt(schema.Record)),
		field("source", schema.Default(schema.Text(80), "contact")),
	}, venueFields...)...)
)

var vscoKinds = []string{"order", "event-main", "contact-poc", "contact-partner-a", "contact-partner-b", "venue"}

func (s *Server) inquiryOps() map[string]operation {
	return map[string]operation{
		"inquiries_create":  {nil, s.form(shortForm, shortInquiry)},
		"inquiries_contact": {nil, s.form(contactForm, contactInquiry)},
		"inquiries_list": {statusFilter, func(c *call) (any, error) {
			rows, err := s.Store.Inquiries(c.in.Str("status"))
			return map[string]any{"items": rows}, err
		}},
		"inquiries_counts": {nothing, func(*call) (any, error) { return s.Store.InquiryCounts() }},
		"inquiries_export": {statusFilter, func(c *call) (any, error) {
			rows, err := s.Store.Inquiries(c.in.Str("status"))
			if err != nil {
				return nil, err
			}
			return download(c, "smile-nola-inquiries", rows), nil
		}},
		"inquiries_get": {byID, func(c *call) (any, error) { return s.inquiry(c) }},
		"inquiries_update": {object(
			field("id", schema.ID()),
			field("status", schema.Opt(schema.Enum([]string{"new", "contacted", "closed"}))),
			field("notes", schema.Opt(schema.Str(schema.Max(8000)))),
		), s.updateInquiry},
		"inquiries_qualify":    {byID, s.qualify},
		"inquiries_vsco_clear": {object(field("id", schema.ID()), field("kind", schema.Enum(vscoKinds))), s.vscoClear},
		"inquiries_vsco_debug": {byID, s.vscoDebug},
	}
}

// download sends rows as a CSV file.
func download(c *call, name string, rows []store.Inquiry) string {
	c.header.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.csv"`, name, time.Now().Format(time.DateOnly)))
	return notify.CSV(rows)
}

func (s *Server) inquiry(c *call) (*store.Inquiry, error) {
	q, err := s.Store.Inquiry(c.in.Int("id"))
	if err == nil && q == nil {
		return nil, notFound("Inquiry not found.")
	}
	return q, err
}

// form saves a public inquiry form, then notifies the studio.
func (s *Server) form(check schema.Schema, build func(*call) store.NewInquiry) func(*call) (any, error) {
	return func(c *call) (any, error) {
		// People never see the company field; bots fill it. Answer as if it worked.
		if trap, _ := c.raw["company"].(string); schema.Trim(trap) != "" {
			return map[string]any{"ok": true, "id": 0, "message": thanks}, nil
		}
		if _, err := (operation{check, func(*call) (any, error) { return nil, nil }}).answer(c, "body"); err != nil {
			return nil, err
		}
		q, err := s.Store.InsertInquiry(build(c))
		if err != nil {
			slog.Error("could not save an inquiry", "err", err)
			return nil, fail("internal_error", "Could not save your inquiry. Please email us directly.")
		}
		s.later(func() { s.Mail.Inquiry(q) })
		return map[string]any{"ok": true, "id": q.ID, "createdAt": q.CreatedAt, "message": thanks}, nil
	}
}

func venue(v schema.Values, prefix string) store.Venue {
	return store.Venue{
		Street: v.StrPtr(prefix + "street_address"), City: v.StrPtr(prefix + "city"), State: v.StrPtr(prefix + "state"),
		Postal: v.StrPtr(prefix + "postal_code"), Country: v.StrPtr(prefix + "country"),
		Lat: v.FloatPtr(prefix + "latitude"), Lng: v.FloatPtr(prefix + "longitude"),
	}
}

func shortInquiry(c *call) store.NewInquiry {
	v := c.in
	collection := v.Str("collection")
	n := store.NewInquiry{
		Source: v.Str("source"), FirstName: v.Str("first_name"), LastName: v.Str("last_name"), Email: v.Str("email"), Phone: v.Str("phone"),
		EventDate: v.StrPtr("event_date"), Message: v.StrPtr("message"), Collections: []string{collection}, Venue: venue(v, "venue_"),
	}
	if n.Source == "" {
		n.Source = "collection-" + collection
	}
	if p := v.Str("selected_package"); p != "" {
		n.CollectionFields, _ = json.Marshal(map[string]any{collection: map[string]string{"selected_package": p}})
	}
	return n
}

func contactInquiry(c *call) store.NewInquiry {
	v := c.in
	n := store.NewInquiry{
		Source: v.Str("source"), FirstName: v.Str("first_name"), LastName: v.Str("last_name"), Email: v.Str("email"), Phone: v.Str("phone"),
		PreferredContact: v.StrPtr("preferred_contact"), EventDate: v.StrPtr("event_date"), EventType: v.StrPtr("event_type"),
		VenueName: v.StrPtr("venue"), GuestCount: v.IntPtr("guest_count"), EventStart: v.StrPtr("event_start"), EventEnd: v.StrPtr("event_end"),
		Planner: v.StrPtr("planner"), BudgetRange: v.StrPtr("budget_range"), Message: v.StrPtr("message"), Referral: v.StrPtr("referral"),
		Collections: v.Strings("collections_interested"), Venue: venue(v, "venue_"),
	}
	if n.Source == "" {
		n.Source = "contact"
	}
	if other := v.Str("other_services"); other != "" {
		m := str(n.Message) + "\n\n— Custom services request —\n" + other
		n.Message = &m
	}
	if m, _ := v["collection_fields"].(map[string]any); len(m) > 0 {
		// Kept in the order sent, which shows in the CSV and VSCO notes.
		n.CollectionFields, _ = jsonx.Rewrite(c.body["collection_fields"])
	}
	return n
}

func (s *Server) updateInquiry(c *call) (any, error) {
	if _, err := s.inquiry(c); err != nil {
		return nil, err
	}
	status, notes := c.in.StrPtr("status"), c.in.StrPtr("notes")
	if status == nil && notes == nil {
		return nil, badRequest("body: Nothing to update")
	}
	if err := s.Store.UpdateInquiry(c.in.Int("id"), status, notes); err != nil {
		return nil, err
	}
	q, err := s.inquiry(c)
	return map[string]any{"ok": true, "inquiry": q}, err
}

func (s *Server) qualify(c *call) (any, error) {
	if _, err := s.inquiry(c); err != nil {
		return nil, err
	}
	q, err := s.Store.QualifyInquiry(c.in.Int("id"))
	if err != nil {
		return nil, err
	}
	s.later(func() { s.Vsco.Inquiry(q, "qualify") })
	return map[string]any{"ok": true, "qualified_at": q.QualifiedAt}, nil
}

func (s *Server) vscoClear(c *call) (any, error) {
	q, err := s.inquiry(c)
	if err != nil {
		return nil, err
	}
	if str(q.ExternalUUID) == "" {
		return nil, badRequest("id: Inquiry has no external_uuid")
	}
	kind := c.in.Str("kind")
	n, err := s.Store.ClearEntity(*q.ExternalUUID, kind)
	return map[string]any{"ok": true, "deletedCount": n, "external_uuid": q.ExternalUUID, "kind": kind}, err
}

func (s *Server) vscoDebug(c *call) (any, error) {
	q, err := s.inquiry(c)
	if err != nil {
		return nil, err
	}
	entities, err := s.Store.Entities(str(q.ExternalUUID))
	if err != nil {
		return nil, err
	}
	pushes, err := s.Store.InquiryPushes(q.ID)
	return map[string]any{
		"inquiry":  map[string]any{"id": q.ID, "external_uuid": q.ExternalUUID, "qualified_at": q.QualifiedAt},
		"entities": entities, "pushes": pushes,
	}, err
}
