package vsco

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/itkujo/smile-nola/api/internal/catalog"
	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

type object = map[string]any

func (c *Config) field(key string, value any) object {
	return object{"fieldId": c.CustomFields[key], "value": value}
}

var reservedPackages = map[string]string{
	"memory": "Memory Booth", "memory-booth": "Memory Booth",
	"mirror": "Mirror Me Experience", "mirror-me": "Mirror Me Experience",
	"mirror-all-night": "Mirror Me All Night", "mirror-me-all-night": "Mirror Me All Night",
}

func leadSource(source string) string {
	switch source {
	case "contact":
		return "website-contact"
	case "collection-smile", "collection-visionary", "collection-digital-atelier", "collection-aurora", "collection-resonance":
		return "website-" + source
	case store.BoothSource:
		return store.BoothSource
	}
	return "other"
}

func noEmail(q *store.Inquiry, suffix string) string {
	seed := text(q.ExternalUUID)
	if seed == "" {
		seed = fmt.Sprintf("inq-%d", q.ID)
	}
	return "no-email+" + seed + suffix + "@noemail.smilenola.com"
}

// jobWorksheet is the body that creates a job with its contacts and event.
func jobWorksheet(q *store.Inquiry, c *Config, siteBase, inviteURL string) object {
	adminURL := fmt.Sprintf("%s/admin/inquiries/%d", siteBase, q.ID)
	uuid := text(q.ExternalUUID)

	var interested []string
	if items, ok := jsonx.Array([]byte(text(q.CollectionsInterested))); ok {
		for _, it := range items {
			var s string
			if json.Unmarshal(it, &s) == nil {
				interested = append(interested, s)
			}
		}
	}

	fields := []object{}
	for _, id := range []string{"smile", "visionary", "digital-atelier", "aurora", "resonance"} {
		fields = append(fields, c.field("interested-"+id, fmt.Sprint(slices.Contains(interested, id))))
	}
	fields = append(fields, c.field("event-occasion", occasion(text(q.EventType))))
	if name := reservedPackages[strings.ToLower(selectedPackage(q))]; name != "" {
		fields = append(fields, c.field("reserved-package", name))
	}
	if s := text(q.EventSetting); s != "" {
		fields = append(fields, c.field("event-setting", s))
	}
	if inviteURL != "" {
		fields = append(fields, c.field("builder-submission-link", inviteURL))
	}

	external := []object{}
	if uuid != "" {
		external = append(external, object{"id": uuid, "url": adminURL})
	}
	events := []object{}
	if d := text(q.EventDate); d != "" {
		events = append(events, object{
			"name": "Main Event", "typeId": c.EventTypes["main-event"], "startDate": d,
			"startTime": orNil(timeOfDay(text(q.EventStart))), "endTime": orNil(timeOfDay(text(q.EventEnd))),
		})
	}
	// leadMaxBudget is in dollars, unlike every other VSCO amount.
	var budget any
	if cents, ok := budgetCents(text(q.BudgetRange)); ok {
		budget = (cents + 50) / 100
	}
	kind := jobType(interested)
	return object{
		"stage": "lead", "webLead": true,
		"jobTypeId": c.JobTypes[kind], "workflowId": c.Workflows[kind],
		"leadSourceId": c.LeadSources[leadSource(q.Source)], "leadStatusId": c.LeadStatuses["new"], "brandId": c.StudioBrandID,
		"eventDate": orNil(text(q.EventDate)), "guestCount": count(q.GuestCount), "inquiryDate": day(q.CreatedAt),
		"leadMaxBudget": budget, "leadNotes": leadNotes(q),
		"customFields": fields, "externalMappings": external, "contacts": contacts(q, c, adminURL), "events": events,
	}
}

func count(n *int64) any {
	if n == nil {
		return nil
	}
	return *n
}

func day(created string) string { return created[:min(10, len(created))] }

func selectedPackage(q *store.Inquiry) string {
	groups, _ := jsonx.Object([]byte(text(q.CollectionFieldsJSON)))
	for _, g := range groups {
		var f struct {
			Selected any `json:"selected_package"`
		}
		if g.Key == "smile" && json.Unmarshal(g.Value, &f) == nil {
			s, _ := f.Selected.(string)
			return s
		}
	}
	return ""
}

func contacts(q *store.Inquiry, c *Config, adminURL string) []object {
	roles := []string{c.JobRoles["primary-contact"]}
	relation := strings.ToLower(text(q.POCRelationship))
	switch {
	case strings.Contains(relation, "planner"):
		roles = append(roles, c.JobRoles["planner"])
	case strings.Contains(relation, "couple"):
		roles = append(roles, c.JobRoles["organizer-client"])
	case strings.Contains(relation, "family"):
		roles = append(roles, c.JobRoles["parent-a"])
	}
	poc := person{q.FirstName, q.LastName}
	extra := []object{}
	for _, p := range []struct {
		name *string
		role string
	}{{q.Partner1Name, "partner-a"}, {q.Partner2Name, "partner-b"}} {
		who := split(text(p.name))
		switch {
		case who.first == "":
		case who.same(poc): // one person: add the role instead of a second contact
			roles = append(roles, c.JobRoles[p.role])
		default:
			extra = append(extra, object{"client": true, "jobRoles": []string{c.JobRoles[p.role]}, "contact": object{
				"kind": "person", "firstName": who.first, "lastName": orNil(who.last), "email": noEmail(q, "-"+p.role),
			}})
		}
	}

	email := q.Email
	if email == "" {
		email = noEmail(q, "")
	}
	// VSCO refuses the whole job over one odd phone number, so leave those out.
	var phone any
	if e164 := phoneE164(q.Phone); e164 != "" {
		phone = object{"e164": e164}
	}
	main := object{
		"kind": "person", "firstName": orNil(q.FirstName), "lastName": orNil(q.LastName), "email": email,
		"cellPhone": phone, "contactPreference": contactPreference(text(q.PreferredContact)),
	}
	if uuid := text(q.ExternalUUID); uuid != "" {
		main["externalMappings"] = []object{{"id": uuid + "-poc", "url": adminURL}}
	}
	out := append([]object{{"client": true, "jobRoles": roles, "contact": main}}, extra...)

	if name := schema.Trim(text(q.Venue)); name != "" {
		venue := object{"kind": "location", "name": name}
		street, city, state := text(q.VenueStreetAddress), text(q.VenueCity), text(q.VenueState)
		postal, country := text(q.VenuePostalCode), text(q.VenueCountry)
		if street+city+state+postal+country != "" {
			venue["address"] = object{"streetAddress": orNil(street), "city": orNil(city), "state": orNil(state),
				"postalCode": orNil(postal), "country": orNil(country)}
		}
		out = append(out, object{"jobRoles": []string{c.JobRoles["venue"]}, "contact": venue})
	}
	return out
}

var (
	separators = regexp.MustCompile(`[_-]+`)
	camel      = regexp.MustCompile(`([a-z])([A-Z])`)
)

func label(key string) string {
	return schema.Trim(camel.ReplaceAllString(separators.ReplaceAllString(key, " "), "$1 $2"))
}

var collectionLabels = map[string]string{
	"smile": "Smile", "visionary": "Visionary", "digital-atelier": "Digital Atelier", "aurora": "Aurora", "resonance": "Resonance",
}

func leadNotes(q *store.Inquiry) string {
	parts := []string{}
	if m := text(q.Message); m != "" {
		parts = append(parts, schema.Trim(m))
	}
	for _, f := range []struct {
		label string
		value *string
	}{{"Referral", q.Referral}, {"Planner", q.Planner}, {"POC relationship", q.POCRelationship}, {"Preferred contact", q.PreferredContact}} {
		if v := text(f.value); v != "" {
			parts = append(parts, f.label+": "+v)
		}
	}
	times := slices.DeleteFunc([]string{text(q.EventStart), text(q.EventEnd)}, func(s string) bool { return s == "" })
	if len(times) > 0 {
		parts = append(parts, "Event time: "+strings.Join(times, " – "))
	}
	groups, _ := jsonx.Object([]byte(text(q.CollectionFieldsJSON)))
	for _, g := range groups {
		answers, _ := jsonx.Object(g.Value)
		name := collectionLabels[g.Key]
		if name == "" {
			name = label(g.Key)
		}
		lines := []string{name + ":"}
		for _, a := range answers {
			if a.Key != "selected_package" && !jsonx.Blank(a.Value) {
				lines = append(lines, "  "+label(a.Key)+": "+jsonx.Text(a.Value, ", "))
			}
		}
		if len(lines) > 1 {
			parts = append(parts, strings.Join(lines, "\n"))
		}
	}
	return strings.Join(parts, "\n\n")
}

// jobUpdate is what a builder submission changes on its job.
func jobUpdate(s *store.Submission, c *Config, siteBase string) object {
	fields := []object{c.field("builder-submission-review", fmt.Sprintf("%s/admin/package-builder/%d", siteBase, s.ID))}
	if p := text(s.ConsultationPref); p != "" {
		names := map[string]string{"video": "Video", "in_person": "In-Person", "none": "None"}
		if names[p] != "" {
			p = names[p]
		}
		fields = append(fields, c.field("consultation-preference", p))
	}
	if t := text(s.EventType); t != "" {
		fields = append(fields, c.field("event-occasion", occasion(t)))
	}
	return object{
		"eventDate": orNil(text(s.EventDate)), "guestCount": count(s.GuestCount),
		"leadStatusId": c.LeadStatuses["sent-quote"], "customFields": fields,
	}
}

// order is the quote for a submission. Every line is top level: VSCO leaves a
// line's price out of the total when it has children.
func order(s *store.Submission, recipientID string) object {
	sel := catalog.ParseSelections(s.SelectionsJSON)
	items := []object{}
	seen := []string{}
	for _, id := range sel.Collections {
		c := catalog.Find(id)
		if c == nil || slices.Contains(seen, id) {
			continue
		}
		seen = append(seen, id)
		for _, sp := range sel.Packages {
			p := c.Package(sp.PackageID)
			if sp.CollectionID != id || p == nil {
				continue
			}
			var description any
			if p.Description != "" {
				description = "<p>" + html.EscapeString(p.Description) + "</p>"
			}
			items = append(items, object{"name": priced(p.Name, p.PriceType), "descriptionHtml": description,
				"pricePerUnit": p.PriceCents, "units": 1, "taxable": true, "selectability": "required", "selected": true})
		}
		for _, sa := range sel.Addons {
			a := c.Addon(sa.AddonID)
			if sa.CollectionID != id || a == nil {
				continue
			}
			price := int64(0)
			if a.PriceType != "custom" && a.PriceCents != nil {
				price = *a.PriceCents
			}
			items = append(items, object{"name": priced(a.Name, a.PriceType), "pricePerUnit": price, "units": sa.Qty,
				"taxable": true, "selectability": "optional", "selected": true})
		}
	}
	var due any
	if t, err := time.Parse(time.DateOnly, day(s.CreatedAt)); err == nil {
		due = t.AddDate(0, 0, 14).Format(time.DateOnly)
	}
	return object{"name": nil, "recipientId": recipientID, "dueDate": due, "lineItems": items}
}

func priced(name, priceType string) string {
	switch priceType {
	case "custom":
		return name + " — quoted separately"
	case "starting":
		return name + " (starting price — final TBD)"
	}
	return name
}
