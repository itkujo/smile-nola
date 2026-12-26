package notify

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/itkujo/smile-nola/api/internal/catalog"
	"github.com/itkujo/smile-nola/api/internal/store"
)

// testdata/legacy.json holds what the original site produced for these rows.
// Zapier and HoneyBook parse this output, so it must match exactly.
type legacy struct {
	Inquiries     []store.Inquiry    `json:"inquiries"`
	Submissions   []store.Submission `json:"submissions"`
	InquiryEmails []legacyMail       `json:"inquiryEmails"`
	BuilderEmails []legacyMail       `json:"builderEmails"`
	CSV           string             `json:"csv"`
	Computed      []struct {
		OK           bool              `json:"ok"`
		Subtotal     int64             `json:"fixedSubtotalCents"`
		CustomQuoted []catalog.Quoted  `json:"customQuoted"`
		Warnings     []catalog.Warning `json:"warnings"`
		Error        string            `json:"error"`
		Details      string            `json:"details"`
	} `json:"computed"`
}

type legacyMail struct{ Subject, Text, HTML, ReplyTo string }

func load(t *testing.T) legacy {
	t.Helper()
	b, err := os.ReadFile("../testdata/legacy.json")
	if err != nil {
		t.Fatal(err)
	}
	var l legacy
	if err := json.Unmarshal(b, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	from := max(0, i-60)
	t.Errorf("%s differs at byte %d\n got: %q\nwant: %q", what, i, got[from:min(len(got), i+120)], want[from:min(len(want), i+120)])
}

func sameMail(t *testing.T, got Mail, want legacyMail) {
	t.Helper()
	same(t, "subject", got.Subject, want.Subject)
	same(t, "text", got.Text, want.Text)
	same(t, "html", got.HTML, want.HTML)
	same(t, "reply-to", got.ReplyTo, want.ReplyTo)
}

func TestInquiryMailMatchesLegacy(t *testing.T) {
	l := load(t)
	for i := range l.Inquiries {
		sameMail(t, InquiryMail(&l.Inquiries[i]), l.InquiryEmails[i])
	}
}

func TestBuilderMailAndPricesMatchLegacy(t *testing.T) {
	l := load(t)
	for i := range l.Submissions {
		s, want := &l.Submissions[i], l.Computed[i]
		r, bad := catalog.Compute(catalog.ParseSelections(s.SelectionsJSON))
		if bad != nil {
			if want.OK || bad.Code != want.Error || bad.Details != want.Details {
				t.Errorf("%d: got %+v, want %+v", i, bad, want)
			}
			continue
		}
		got, _ := json.Marshal([]any{r.SubtotalCents, append([]catalog.Quoted{}, r.Quoted...), append([]catalog.Warning{}, r.Warnings...)})
		exp, _ := json.Marshal([]any{want.Subtotal, want.CustomQuoted, want.Warnings})
		same(t, "price", string(got), string(exp))
		var linked *store.Inquiry
		if i%2 == 1 {
			linked = &l.Inquiries[1+i%3]
		}
		sameMail(t, SubmissionMail(s, r, linked), l.BuilderEmails[i])
	}
}

func TestCSVMatchesLegacy(t *testing.T) {
	l := load(t)
	same(t, "csv", CSV(l.Inquiries), l.CSV)
}
