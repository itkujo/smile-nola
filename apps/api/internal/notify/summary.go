package notify

import (
	"fmt"
	"slices"
	"strings"

	"github.com/itkujo/smile-nola/api/internal/catalog"
	"github.com/itkujo/smile-nola/api/internal/store"
)

type item struct{ label, detail string }

type group struct {
	name  string
	items []item
}

// groups lists what was picked, by collection, with prices from the catalog.
func groups(sel catalog.Selections) []group {
	out := []group{}
	for i := range catalog.Collections {
		c := &catalog.Collections[i]
		if !slices.Contains(sel.Collections, c.ID) {
			continue
		}
		g := group{name: c.DisplayName}
		for _, sp := range sel.Packages {
			if p := c.Package(sp.PackageID); sp.CollectionID == c.ID && p != nil {
				g.items = append(g.items, item{p.Name, when(p.PriceType == "starting", "starts at ") + catalog.Dollars(p.PriceCents)})
			}
		}
		for _, sa := range sel.Addons {
			if a := c.Addon(sa.AddonID); sa.CollectionID == c.ID && a != nil {
				g.items = append(g.items, item{a.Name, addonDetail(a, sa.Qty)})
			}
		}
		if len(g.items) > 0 {
			out = append(out, g)
		}
	}
	return out
}

func addonDetail(a *catalog.Addon, qty int64) string {
	many := when(qty > 1, fmt.Sprintf(" (qty %d)", qty))
	switch {
	case a.PriceType == "fixed" && a.PriceCents != nil && qty > 1:
		return fmt.Sprintf("qty %d × %s = %s", qty, catalog.Dollars(*a.PriceCents), catalog.Dollars(*a.PriceCents*qty))
	case a.PriceType == "fixed" && a.PriceCents != nil:
		return catalog.Dollars(*a.PriceCents)
	case a.PriceType == "starting" && a.PriceCents != nil:
		return "starts at " + catalog.Dollars(*a.PriceCents) + many
	}
	return "custom quoted" + many
}

func quotedDetail(q catalog.Quoted) string {
	if q.StartingPriceCents == nil {
		return "custom quoted"
	}
	return "starts at " + catalog.Dollars(*q.StartingPriceCents)
}

func consultation(pref *string) string {
	switch str(pref) {
	case "video":
		return "Quick video call — we'll send a Google Meet link."
	case "in_person":
		return "In-person walkthrough — for complex production setups."
	case "none":
		return "No call needed — details above are enough."
	}
	return "Not specified."
}

func summaryText(s *store.Submission, r *catalog.Result) string {
	t := []string{
		"New package builder submission — Smile NOLA", "Captured: " + s.CreatedAt, "Source:   " + s.Source, "",
		"Name:        " + s.FirstName + " " + s.LastName, "Email:       " + s.Email, "Phone:       " + s.Phone,
	}
	if s.InquiryID != nil {
		t = append(t, fmt.Sprintf("Linked to:   inquiry #%d", *s.InquiryID))
	}
	t = append(t, "", "-- Event --")
	add := func(label string, v *string) {
		if filled(v) {
			t = append(t, label+*v)
		}
	}
	add("Event date:  ", s.EventDate)
	add("Event type:  ", s.EventType)
	add("Venue:       ", s.Venue)
	if s.GuestCount != nil && *s.GuestCount != 0 {
		add("Guest count: ", number(s.GuestCount))
	}
	t = append(t, "Consultation: "+consultation(s.ConsultationPref), "", "-- Selected experience --")
	picked := groups(catalog.ParseSelections(s.SelectionsJSON))
	if len(picked) == 0 {
		t = append(t, "(no selections)")
	}
	for _, g := range picked {
		t = append(t, "", "["+g.name+"]")
		for _, it := range g.items {
			t = append(t, "  · "+it.label+" — "+it.detail)
		}
	}
	t = append(t, "", "Starting investment: "+catalog.Dollars(r.SubtotalCents))
	if len(r.Quoted) > 0 {
		t = append(t, "", "-- Quoted separately --")
		for _, q := range r.Quoted {
			t = append(t, "  · "+q.Label+" — "+quotedDetail(q))
		}
	}
	if len(r.Warnings) > 0 {
		t = append(t, "", "-- Warnings --")
		for _, w := range r.Warnings {
			t = append(t, "  · "+w.Message)
		}
	}
	if filled(s.ClientNote) {
		t = append(t, "", "-- Note from client --", *s.ClientNote)
	}
	t = append(t, "", fmt.Sprintf("Submission #%d. View at: %spackage-builder/%d", s.ID, admin, s.ID))
	return strings.Join(t, "\n")
}

func summaryHTML(s *store.Submission, r *catalog.Result) string {
	optional := func(label string, v *string) string {
		if !filled(v) {
			return ""
		}
		return rawRow(label, *v)
	}
	linked := ""
	if s.InquiryID != nil {
		linked = rawRow("Linked inquiry", fmt.Sprintf("#%d", *s.InquiryID))
	}

	var body strings.Builder
	picked := groups(catalog.ParseSelections(s.SelectionsJSON))
	if len(picked) == 0 {
		body.WriteString(`<div style="margin-top:18px;color:#B8B2A5;font-size:14px">(no selections)</div>`)
	}
	for _, g := range picked {
		body.WriteString(`<div style="margin-top:18px">
  <div style="color:#D4AF37;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:6px">` + esc(g.name) + `</div>
  <ul style="list-style:none;margin:0;padding:0">`)
		for _, it := range g.items {
			body.WriteString(`<li style="padding:4px 0;color:#F8F4EA;font-size:14px"><span>` + esc(it.label) + `</span> <span style="color:#9C8A6A">— ` + esc(it.detail) + `</span></li>`)
		}
		body.WriteString("</ul>\n</div>")
	}

	quoted := ""
	if len(r.Quoted) > 0 {
		quoted = `<div style="margin-top:20px">
          <div style="color:#9C8A6A;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:6px">Quoted separately</div>
          <ul style="list-style:none;margin:0;padding:0">`
		for _, q := range r.Quoted {
			quoted += `<li style="padding:4px 0;color:#F8F4EA;font-size:14px">` + esc(q.Label) + ` <span style="color:#9C8A6A">— ` + esc(quotedDetail(q)) + `</span></li>`
		}
		quoted += "</ul>\n        </div>"
	}
	warnings := ""
	if len(r.Warnings) > 0 {
		warnings = `<div style="margin-top:20px;padding:14px 16px;border-left:3px solid #E07A6B;background:#1a0e0c;color:#F6E7C8;font-size:13px;line-height:1.5">`
		for _, w := range r.Warnings {
			warnings += "<div>" + esc(w.Message) + "</div>"
		}
		warnings += "</div>"
	}
	note := ""
	if filled(s.ClientNote) {
		note = `<div style="margin-top:24px;padding-top:24px;border-top:1px solid #D4AF3733">
        <div style="color:#D4AF37;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:8px">Note from client</div>
        <div style="color:#F6E7C8;line-height:1.6;white-space:pre-wrap">` + esc(*s.ClientNote) + `</div>
      </div>`
	}

	meta := strings.Join([]string{
		optional("Email", &s.Email), optional("Phone", &s.Phone), optional("Source", &s.Source), linked,
		optional("Event date", s.EventDate), optional("Event type", s.EventType), optional("Venue", s.Venue),
		optional("Guest count", number(s.GuestCount)), rawRow("Consultation", consultation(s.ConsultationPref)),
	}, "\n      ")
	return page + `  <div style="max-width:620px;margin:0 auto;background:#111111;border:1px solid #D4AF37;padding:32px">
    <div style="color:#D4AF37;font-size:11px;letter-spacing:.4em;text-transform:uppercase;margin-bottom:6px">— new package builder submission —</div>
    <div style="color:#D4AF37;font-size:24px;line-height:1.1;margin-bottom:24px">` + esc(s.FirstName+" "+s.LastName) + `</div>
    <table style="border-collapse:collapse;width:100%">
      ` + meta + `
    </table>
    ` + body.String() + `
    <div style="margin-top:24px;padding-top:20px;border-top:1px solid #D4AF3733">
        <div style="color:#D4AF37;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:6px">Starting investment</div>
        <div style="color:#D4AF37;font-size:22px">` + catalog.Dollars(r.SubtotalCents) + `</div>
      </div>
    ` + quoted + "\n    " + warnings + "\n    " + note + "\n" + footer("Submission", "package-builder", s.ID, s.CreatedAt)
}
