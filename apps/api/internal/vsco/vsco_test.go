package vsco

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/itkujo/smile-nola/api/internal/store"
)

type legacy struct {
	Inquiries   []store.Inquiry    `json:"inquiries"`
	Submissions []store.Submission `json:"submissions"`
	Worksheets  []any              `json:"worksheets"`
	JobUpdates  []any              `json:"jobUpdates"`
	Orders      []any              `json:"orders"`
	Times       [][2]*string       `json:"times"`
	Phones      [][2]*string       `json:"phones"`
	Occasions   [][2]*string       `json:"occasions"`
	Budgets     [][2]any           `json:"budgets"`
}

func load(t *testing.T) (l legacy) {
	t.Helper()
	b, err := os.ReadFile("../testdata/legacy.json")
	if err == nil {
		err = json.Unmarshal(b, &l)
	}
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func config(t *testing.T) *Config {
	t.Helper()
	c, err := LoadConfig("")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func same(t *testing.T, what string, got, want any) {
	t.Helper()
	b, _ := json.Marshal(got)
	var g any
	_ = json.Unmarshal(b, &g)
	if !reflect.DeepEqual(g, want) {
		w, _ := json.Marshal(want)
		t.Errorf("%s\n got: %s\nwant: %s", what, b, w)
	}
}

func TestBodiesMatchLegacy(t *testing.T) {
	l, c := load(t), config(t)
	for i := range l.Inquiries {
		invite := ""
		if i%2 == 1 {
			invite = "https://smilenola.com/build?invite=abc"
		}
		same(t, "worksheet", jobWorksheet(&l.Inquiries[i], c, "https://smilenola.com", invite), l.Worksheets[i])
	}
	for i := range l.Submissions {
		// The original linked to /admin/builder-submissions, a page that never existed.
		b, _ := json.Marshal(l.JobUpdates[i])
		var want any
		_ = json.Unmarshal([]byte(strings.ReplaceAll(string(b), "/admin/builder-submissions/", "/admin/package-builder/")), &want)
		same(t, "job update", jobUpdate(&l.Submissions[i], c, "https://smilenola.com"), want)
		same(t, "order", order(&l.Submissions[i], "R"), l.Orders[i])
	}
}

func TestNormalizersMatchLegacy(t *testing.T) {
	l := load(t)
	check := func(name string, cases [][2]*string, fn func(string) string) {
		for _, c := range cases {
			if got := fn(*c[0]); got != text(c[1]) {
				t.Errorf("%s(%q) = %q, want %q", name, *c[0], got, text(c[1]))
			}
		}
	}
	check("timeOfDay", l.Times, timeOfDay)
	check("phoneE164", l.Phones, phoneE164)
	check("occasion", l.Occasions, occasion)
	for _, c := range l.Budgets {
		got, ok := budgetCents(c[0].(string))
		if want, known := c[1].(float64); ok != known || float64(got) != want {
			t.Errorf("budgetCents(%q) = %d, %v; want %v", c[0], got, ok, c[1])
		}
	}
}

// One inquiry, start to finish, against a stand-in for VSCO.
func TestPushFlow(t *testing.T) {
	c := config(t)
	role := c.JobRoles
	var calls []string
	limited := false
	var put object
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		switch r.Method + " " + r.URL.Path {
		case "POST /job/-/worksheet":
			if !limited {
				limited = true
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(429)
				return
			}
			// Venue first: VSCO does not keep our order.
			_ = json.NewEncoder(w).Encode(object{"id": "J1", "events": []object{{"id": "E1"}}, "contacts": []object{
				{"id": "link1", "jobRoles": []string{role["venue"]}, "contact": object{"id": "V1", "kind": "location"}},
				{"id": "link2", "client": true, "jobRoles": []string{role["primary-contact"]}, "contact": object{"id": "C1", "kind": "person"}},
			}})
		case "GET /job/J1":
			_, _ = w.Write([]byte(`{"id":"J1","big":12345678901234567890,"customFields":[{"fieldId":"theirs","value":"keep"}]}`))
		case "PUT /job/J1":
			if !strings.Contains(string(body), "12345678901234567890") {
				t.Error("a number changed on its way back")
			}
			_ = json.Unmarshal(body, &put)
			_, _ = w.Write([]byte(`{}`))
		case "GET /job-contact":
			_, _ = w.Write([]byte(`{"items":[{"contactId":"C2","client":true,"jobRoles":[]}]}`))
		case "POST /job/J1/order":
			_, _ = w.Write([]byte(`{"id":"O1"}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	s, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p := &Pusher{Enabled: true, SiteBase: "https://example.com", Store: s, Config: c,
		Client: &Client{Base: srv.URL, HTTP: srv.Client(), Retries: 2}}

	venue := "Barn"
	q, err := s.InsertInquiry(store.NewInquiry{Source: "contact", FirstName: "A", LastName: "B", Email: "a@example.com", Phone: "5045550100", VenueName: &venue})
	if err != nil {
		t.Fatal(err)
	}
	last := func(want string) {
		t.Helper()
		log, err := s.InquiryPushes(q.ID)
		if err != nil || len(log) == 0 {
			t.Fatal(log, err)
		}
		if got := log[0].Verdict + ": " + text(log[0].Notes); got != want {
			t.Fatalf("last push = %q, want %q", got, want)
		}
	}
	p.Inquiry(q, "qualify")
	last("skipped: inquiry not yet qualified")
	if q, err = s.QualifyInquiry(q.ID); err != nil {
		t.Fatal(err)
	}
	p.Inquiry(q, "qualify")
	last("ok: created job J1")
	for kind, want := range map[string]string{"job": "J1", "venue": "V1", "contact-poc": "C1", "event-main": "E1"} {
		if id, _ := s.EntityID(*q.ExternalUUID, kind); text(id) != want {
			t.Errorf("%s = %q, want %q", kind, text(id), want)
		}
	}
	p.Inquiry(q, "manual")
	last("ok: updated job J1")
	if id, _ := s.EntityID(*q.ExternalUUID, "contact-poc"); text(id) != "C2" {
		t.Errorf("contact was not refreshed: %q", text(id))
	}
	if f := put["customFields"].([]any)[0].(object); f["value"] != "keep" {
		t.Errorf("lost a field set in VSCO: %v", f)
	}

	sub, err := s.InsertSubmission(store.Submission{Source: "invited-builder", FirstName: "A", LastName: "B", Email: "a@example.com",
		Phone: "5045550100", InquiryID: &q.ID, SelectionsJSON: `{"collections":[],"packages":[],"addons":[]}`})
	if err != nil {
		t.Fatal(err)
	}
	p.Submission(sub, "builder-create")
	last("ok: order O1")
	p.Submission(sub, "manual")
	last("skipped: order O1 already exists")
	if n := strings.Count(strings.Join(calls, "\n"), "/order"); n != 1 {
		t.Errorf("%d orders created, want 1", n)
	}
}
