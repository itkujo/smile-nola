package notify

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/itkujo/smile-nola/api/internal/catalog"
	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

const admin = "https://smile-nola.com/admin/"

// Mail is one message.
type Mail struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    string `json:"html"`
	ReplyTo string `json:"reply_to"`
}

// Mailer sends notifications through Resend. With no key or recipient it only logs.
type Mailer struct {
	APIKey, From, To string
	Endpoint         string // defaults to Resend's API
	HTTP             *http.Client
}

// Send delivers one message.
func (m *Mailer) Send(ctx context.Context, mail Mail) error {
	body, err := jsonx.Marshal(mail)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, firstOf(m.Endpoint, "https://api.resend.com/emails"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := m.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return fmt.Errorf("resend answered %d: %s", res.StatusCode, b)
	}
	return nil
}

func (m *Mailer) deliver(kind string, id int64, mail Mail) {
	if m.APIKey == "" || m.To == "" {
		slog.Info("email is not configured; saved without notifying", "kind", kind, "id", id)
		return
	}
	mail.From, mail.To = m.From, m.To
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := m.Send(ctx, mail); err != nil {
		slog.Error("notification email failed", "kind", kind, "id", id, "err", err)
		return
	}
	slog.Info("notification email sent", "kind", kind, "id", id)
}

// Inquiry notifies the studio of a new inquiry. It logs failures and never blocks a form.
func (m *Mailer) Inquiry(q *store.Inquiry) { m.deliver("inquiry", q.ID, InquiryMail(q)) }

// Submission notifies the studio of a package builder submission.
func (m *Mailer) Submission(s *store.Submission, r *catalog.Result, linked *store.Inquiry) {
	m.deliver("builder", s.ID, SubmissionMail(s, r, linked))
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

func esc(s string) string { return escaper.Replace(s) }

func number(n *int64) *string {
	if n == nil {
		return nil
	}
	s := strconv.FormatInt(*n, 10)
	return &s
}

// Every field is always present, with a dash when empty, so Zapier sees one shape.
func value(v *string) string { return firstOf(trimmed(v), "—") }

func line(label string, v *string) string { return fmt.Sprintf("%-20s%s", label, value(v)) }

func rawRow(label, v string) string {
	return `<tr><td style="padding:6px 18px 6px 0;color:#B8B2A5;font-size:12px;letter-spacing:.18em;text-transform:uppercase;vertical-align:top;white-space:nowrap">` +
		esc(label) + `</td><td style="padding:6px 0;color:#F8F4EA;font-size:15px">` + esc(v) + `</td></tr>`
}

func row(label string, v *string) string { return rawRow(label, value(v)) }

type field struct {
	label string
	value *string
}

func lines(fields ...field) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = line(f.label+":", f.value)
	}
	return out
}

func rows(indent string, fields ...field) string {
	out := make([]string, len(fields))
	for i, f := range fields {
		out[i] = indent + row(f.label, f.value)
	}
	return strings.Join(out, "\n")
}

const page = `<!doctype html>
<html><body style="margin:0;padding:32px;background:#050505;color:#F8F4EA;font-family:Poppins,system-ui,-apple-system,Segoe UI,Roboto,sans-serif">
`

const anchorStyle = `<pre style="margin:0 0 22px;padding:14px 16px;background:#050505;border:1px solid #D4AF3744;color:#F6E7C8;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:13px;line-height:1.55;white-space:pre-wrap;word-break:break-word">`

func when(show bool, s string) string {
	if show {
		return s
	}
	return ""
}

func filled(p *string) bool { return str(p) != "" }

// InquiryMail writes the notification for an inquiry.
func InquiryMail(q *store.Inquiry) Mail {
	name := schema.Trim(q.FirstName + " " + q.LastName)
	contact := []field{{"Email", &q.Email}, {"Phone", &q.Phone}, {"Preferred contact", q.PreferredContact}}
	event := []field{
		{"Event date", q.EventDate}, {"Event type", q.EventType}, {"Venue", q.Venue}, {"Guest count", number(q.GuestCount)},
		{"Event start", q.EventStart}, {"Event end", q.EventEnd}, {"Planner", q.Planner}, {"Budget", q.BudgetRange},
		{"Collections", q.CollectionsInterested},
	}
	booth := []field{
		{"Partner 1", q.Partner1Name}, {"Partner 2", q.Partner2Name}, {"Event setting", q.EventSetting}, {"POC relationship", q.POCRelationship},
	}
	internal := []field{
		{"External UUID", q.ExternalUUID}, {"Synced at", q.SyncedAt}, {"Source legacy id", number(q.SourceLegacyID)}, {"Referral", q.Referral},
	}

	t := []string{
		fmt.Sprintf("Project ID: %d\nProject Name: %s", q.ID, ProjectName(q)), "",
		"New lead — Smile NOLA", "Captured:            " + q.CreatedAt, "Source:              " + q.Source, "",
		"--- CONTACT ---", line("Name:", &name),
	}
	t = append(t, lines(contact...)...)
	t = append(t, "", "--- EVENT ---")
	t = append(t, lines(event...)...)
	t = append(t, "", "--- BOOTH FIELDS ---")
	t = append(t, lines(booth...)...)
	t = append(t, "", "--- INTERNAL ---")
	t = append(t, lines(internal...)...)
	if filled(q.Message) {
		t = append(t, "", "--- MESSAGE ---", *q.Message)
	}
	if filled(q.Notes) {
		t = append(t, "", "--- NOTES ---", *q.Notes)
	}
	t = append(t, "", fmt.Sprintf("View in admin: %sinquiries/%d", admin, q.ID))

	section := func(title, margin string, fields []field) string {
		return `    <div style="color:#B8B2A5;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin:0 0 6px">` + title + `</div>
    <table style="border-collapse:collapse;width:100%` + margin + `">
` + rows("      ", fields...) + `
    </table>

`
	}
	block := func(space, title string, v *string) string {
		return `<div style="margin-top:` + space + `;padding-top:` + space + `;border-top:1px solid #D4AF3733">
      <div style="color:#D4AF37;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:8px">` + title + `</div>
      <div style="color:#F6E7C8;line-height:1.6;white-space:pre-wrap">` + esc(str(v)) + `</div>
    </div>`
	}
	html := page + `  <div style="max-width:620px;margin:0 auto;background:#111111;border:1px solid #D4AF37;padding:32px">
    ` + anchorStyle + fmt.Sprintf("Project ID: %d\nProject Name: %s", q.ID, esc(ProjectName(q))) + `</pre>
    <div style="color:#D4AF37;font-size:11px;letter-spacing:.4em;text-transform:uppercase;margin-bottom:6px">— new lead —</div>
    <div style="color:#D4AF37;font-size:24px;line-height:1.1;margin-bottom:24px">` + esc(contactName(q.FirstName, q.LastName)) + `</div>

` + section("Contact", ";margin-bottom:18px", contact) +
		section("Event", ";margin-bottom:18px", event) +
		section("Booth fields", ";margin-bottom:18px", booth) +
		section("Internal", "", append([]field{{"Source", &q.Source}}, internal...)) +
		"    " + when(filled(q.Message), block("24px", "Message", q.Message)) + "\n" +
		"    " + when(filled(q.Notes), block("18px", "Notes", q.Notes)) + "\n\n" +
		footer("Inquiry", "inquiries", q.ID, q.CreatedAt)

	return Mail{
		Subject: fmt.Sprintf("-Lead- #%d · %s", q.ID, inquiryTitle(q)),
		Text:    strings.Join(t, "\n"), HTML: html, ReplyTo: q.Email,
	}
}

func footer(noun, path string, id int64, created string) string {
	return fmt.Sprintf(`    <div style="margin-top:28px;padding-top:20px;border-top:1px solid #D4AF3733;color:#B8B2A5;font-size:12px">
      %s #%d · %s<br>
      <a href="%s%s/%d" style="color:#D4AF37">View in admin →</a>
    </div>
  </div>
</body></html>`, noun, id, esc(created), admin, path, id)
}

// SubmissionMail writes the notification for a package builder submission.
func SubmissionMail(s *store.Submission, r *catalog.Result, linked *store.Inquiry) Mail {
	title := builderTitle(s, linked)
	project := fmt.Sprintf("%s #%d", title, s.ID)
	total := catalog.Dollars(r.SubtotalCents)

	text := []string{fmt.Sprintf("Project ID: %d\nProject Name: %s", s.ID, project), "Starting investment: " + total, summaryText(s, r)}
	linkedHTML := ""
	if linked != nil {
		text = append(text, linkedText(linked))
		linkedHTML = linkedBlock(linked)
	}
	html := page + `  <div style="max-width:680px;margin:0 auto;background:#111111;border:1px solid #D4AF37;padding:32px">
    ` + anchorStyle + fmt.Sprintf("Project ID: %d\nProject Name: %s", s.ID, esc(project)) + `</pre>
    <div style="color:#D4AF37;font-size:11px;letter-spacing:.4em;text-transform:uppercase;margin-bottom:6px">— builder submission · ` + total + ` starting —</div>
    <div style="font-size:14px;color:#F6E7C8;margin-bottom:18px">
      ` + summaryHTML(s, r) + `
    </div>
    ` + linkedHTML + "\n" + footer("Submission", "package-builder", s.ID, s.CreatedAt)

	return Mail{
		Subject: fmt.Sprintf("-Builder- #%d · %s", s.ID, title),
		Text:    strings.Join(text, "\n"), HTML: html, ReplyTo: s.Email,
	}
}

func linkedFields(q *store.Inquiry) []field {
	return []field{
		{"Captured", &q.CreatedAt}, {"Source", &q.Source}, {"Partner 1", q.Partner1Name}, {"Partner 2", q.Partner2Name},
		{"Event setting", q.EventSetting}, {"POC relationship", q.POCRelationship}, {"Preferred contact", q.PreferredContact},
		{"Referral", q.Referral}, {"External UUID", q.ExternalUUID},
	}
}

func linkedText(q *store.Inquiry) string {
	t := append([]string{"", fmt.Sprintf("--- LINKED INQUIRY (#%d) ---", q.ID)}, lines(linkedFields(q)...)...)
	if filled(q.Message) {
		t = append(t, "", "Inquiry message:", *q.Message)
	}
	if filled(q.Notes) {
		t = append(t, "", "Inquiry notes:", *q.Notes)
	}
	return strings.Join(t, "\n")
}

func linkedBlock(q *store.Inquiry) string {
	block := func(title string, v *string) string {
		return `<div style="margin-top:12px"><div style="color:#B8B2A5;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:4px">` + title +
			`</div><div style="color:#F6E7C8;line-height:1.6;white-space:pre-wrap">` + esc(str(v)) + `</div></div>`
	}
	return fmt.Sprintf(`<div style="margin-top:24px;padding-top:24px;border-top:1px solid #D4AF3733">
    <div style="color:#D4AF37;font-size:11px;letter-spacing:.3em;text-transform:uppercase;margin-bottom:8px">Linked inquiry #%d</div>
    <table style="border-collapse:collapse;width:100%%">
%s
    </table>
    %s
    %s
  </div>`, q.ID, rows("      ", linkedFields(q)...),
		when(filled(q.Message), block("Inquiry message", q.Message)), when(filled(q.Notes), block("Inquiry notes", q.Notes)))
}
