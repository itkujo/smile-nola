package api

import (
	"encoding/json"
	"log/slog"
	"net/url"
	"time"

	"github.com/itkujo/smile-nola/api/internal/catalog"
	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

func (s *Server) builderOps() map[string]operation {
	key := func(max int) schema.Schema { return schema.Text(max, schema.Min(1)) }
	return map[string]operation{
		"builder_submit": {object(
			field("invite", schema.OptText(120)),
			field("client", object(
				field("firstName", schema.Text(80, schema.Min(1, "Please share your first name"))),
				field("lastName", schema.Text(80, schema.Min(1, "Please share your last name"))),
				field("email", email),
				field("phone", schema.Text(40, schema.Min(7, "Please share a phone number"))),
			)),
			field("event", object(
				field("date", schema.OptDate(true, "Pick a valid date")),
				field("type", schema.NullText(80)), field("venue", schema.NullText(160)),
				field("venue_street_address", schema.NullText(200)), field("venue_city", schema.NullText(80)),
				field("venue_state", schema.NullText(40)), field("venue_postal_code", schema.NullText(20)),
				field("venue_country", schema.NullText(2)),
				field("venue_latitude", schema.Nullish(schema.Num(latitude))), field("venue_longitude", schema.Nullish(schema.Num(longitude))),
				field("guestCount", schema.Nullish(schema.Num(guests))), field("note", schema.NullText(4000)),
			)),
			field("consultationPref", schema.Enum([]string{"video", "in_person", "none"})),
			field("selections", object(
				field("collections", schema.Array(key(40), 0, "")),
				field("packages", schema.Array(object(field("collectionId", key(40)), field("packageId", key(80))), 0, "")),
				field("addons", schema.Array(object(field("collectionId", key(40)), field("addonId", key(80)),
					field("qty", schema.Num(schema.Number{Coerce: true, Int: true, Min: schema.F(1), MinMsg: "Quantity must be at least 1"}))), 0, "")),
			)),
		), s.submit},
		"builder_invite_get":    {object(field("token", schema.Str(schema.Trimmed, schema.Min(1)))), s.invite},
		"builder_invite_create": {object(field("inquiryId", schema.ID())), s.createInvite},
		"builder_submissions_list": {nothing, func(*call) (any, error) {
			rows, err := s.Store.Submissions()
			return map[string]any{"items": rows}, err
		}},
		"builder_submission_get": {byID, s.submissionDetail},
		"builder_submission_update": {object(field("id", schema.ID()), field("status", schema.Enum([]string{"new", "invoice_sent"}))),
			func(c *call) (any, error) {
				if _, err := s.submission(c); err != nil {
					return nil, err
				}
				if _, err := s.Store.SetSubmissionStatus(c.in.Int("id"), c.in.Str("status")); err != nil {
					return nil, err
				}
				sub, err := s.submission(c)
				return map[string]any{"ok": true, "submission": sub}, err
			}},
		"builder_push_vsco": {byID, func(c *call) (any, error) {
			sub, err := s.submission(c)
			if err != nil {
				return nil, err
			}
			s.later(func() { s.Vsco.Submission(sub, "manual") })
			return ok{true}, nil
		}},
	}
}

func (s *Server) submission(c *call) (*store.Submission, error) {
	sub, err := s.Store.Submission(c.in.Int("id"))
	if err == nil && sub == nil {
		return nil, notFound("Submission not found.")
	}
	return sub, err
}

func expired(i *store.Invite) bool {
	if i.ExpiresAt == nil {
		return false
	}
	at, err := time.Parse(time.DateTime, *i.ExpiresAt)
	return err == nil && at.Before(time.Now())
}

func (s *Server) submit(c *call) (any, error) {
	if allowed, _, retry := s.builds.take(c.addr); !allowed {
		return nil, tooMany(retry, "Too many submissions. Wait %d seconds.")
	}
	raw, err := json.Marshal(c.in.Obj("selections"))
	if err != nil {
		return nil, err
	}
	sel := catalog.ParseSelections(string(raw))
	price, bad := catalog.Compute(sel)
	if bad != nil {
		return nil, badRequest("unknown_selection: %s", bad.Details)
	}

	client, event := c.in.Obj("client"), c.in.Obj("event")
	address := venue(event, "venue_")
	n := store.Submission{
		Source: "cold-builder", FirstName: client.Str("firstName"), LastName: client.Str("lastName"), Email: client.Str("email"), Phone: client.Str("phone"),
		EventDate: event.StrPtr("date"), EventType: event.StrPtr("type"), Venue: event.StrPtr("venue"), GuestCount: event.IntPtr("guestCount"),
		ConsultationPref: c.in.StrPtr("consultationPref"), ClientNote: event.StrPtr("note"), FixedSubtotalCents: price.SubtotalCents,
		VenueStreetAddress: address.Street, VenueCity: address.City, VenueState: address.State, VenuePostalCode: address.Postal,
		VenueCountry: address.Country, VenueLatitude: address.Lat, VenueLongitude: address.Lng,
	}
	text := func(v any) *string {
		b, _ := jsonx.Marshal(v)
		t := string(b)
		return &t
	}
	n.SelectionsJSON = *text(sel)
	if len(price.Quoted) > 0 {
		n.CustomQuotedJSON = text(price.Quoted)
	}
	if len(price.Warnings) > 0 {
		n.WarningsJSON = text(price.Warnings)
	}

	if token := c.in.Str("invite"); token != "" {
		i, err := s.Store.Invite(token)
		if err != nil {
			return nil, err
		}
		if i == nil || expired(i) {
			return nil, badRequest("invalid_invite: unknown or expired invite")
		}
		n.Source, n.InquiryID, n.InviteToken = "invited-builder", &i.InquiryID, &i.Token
	} else if n.InquiryID, err = s.Store.InquiryIDByEmail(n.Email); err != nil {
		return nil, err
	}
	saved, err := s.Store.InsertSubmission(n)
	if err != nil {
		slog.Error("could not save a builder submission", "err", err)
		return nil, fail("internal_error", "Could not save your submission.")
	}
	if n.InviteToken != nil {
		if err := s.Store.ConsumeInvite(*n.InviteToken); err != nil {
			slog.Error("could not mark an invite used", "err", err)
		}
	}
	s.later(func() {
		var linked *store.Inquiry
		if saved.InquiryID != nil {
			if linked, err = s.Store.Inquiry(*saved.InquiryID); err != nil {
				slog.Error("could not read the linked inquiry", "err", err)
			}
		}
		s.Mail.Submission(saved, price, linked)
	})
	s.later(func() { s.Vsco.Submission(saved, "builder-create") })
	return map[string]any{"ok": true, "id": saved.ID, "createdAt": saved.CreatedAt}, nil
}

func (s *Server) invite(c *call) (any, error) {
	i, err := s.Store.Invite(c.in.Str("token"))
	if err != nil {
		return nil, err
	}
	if i == nil {
		return nil, notFound("Invite not found.")
	}
	if expired(i) {
		return nil, fail("conflict", "invite expired")
	}
	q, err := s.Store.Inquiry(i.InquiryID)
	if err != nil {
		return nil, err
	}
	if q == nil {
		return nil, notFound("Invite not found.")
	}
	return map[string]any{"ok": true, "inquiryId": q.ID, "prefill": map[string]any{
		"firstName": q.FirstName, "lastName": q.LastName, "email": q.Email, "phone": q.Phone,
		"event": map[string]any{"date": q.EventDate, "type": q.EventType, "venue": q.Venue, "guestCount": q.GuestCount},
	}}, nil
}

func (s *Server) createInvite(c *call) (any, error) {
	id := c.in.Int("inquiryId")
	q, err := s.Store.Inquiry(id)
	if err != nil {
		return nil, err
	}
	if q == nil {
		return nil, notFound("Inquiry not found.")
	}
	i, err := s.Store.ActiveInvite(id)
	if err != nil {
		return nil, err
	}
	base := s.Config.SitePublicURL
	if base == "" || forwarded(c.r, "X-Forwarded-Host") != "" {
		base = origin(c.r)
	}
	return map[string]any{"ok": true, "url": base + "/build?invite=" + url.QueryEscape(i.Token), "token": i.Token, "expiresAt": i.ExpiresAt}, nil
}

func (s *Server) submissionDetail(c *call) (any, error) {
	sub, err := s.submission(c)
	if err != nil {
		return nil, err
	}
	out := struct {
		Submission *store.Submission `json:"submission"`
		Linked     *store.Inquiry    `json:"linkedInquiry"`
		Pushes     []store.Push      `json:"vscoPushes"`
		Job        *string           `json:"linkedJobId"`
		Order      *string           `json:"linkedOrderId"`
	}{Submission: sub}
	if out.Pushes, err = s.Store.BuilderPushes(sub.ID); err != nil {
		return nil, err
	}
	if sub.InquiryID != nil {
		if out.Linked, err = s.Store.Inquiry(*sub.InquiryID); err != nil {
			return nil, err
		}
	}
	if out.Linked != nil && out.Linked.ExternalUUID != nil {
		if out.Job, err = s.Store.EntityID(*out.Linked.ExternalUUID, "job"); err != nil {
			return nil, err
		}
		if out.Order, err = s.Store.EntityID(*out.Linked.ExternalUUID, "order"); err != nil {
			return nil, err
		}
	}
	return out, nil
}
