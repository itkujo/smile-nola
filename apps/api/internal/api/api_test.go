package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/itkujo/smile-nola/api/internal/booth"
	"github.com/itkujo/smile-nola/api/internal/config"
	"github.com/itkujo/smile-nola/api/internal/contract"
	"github.com/itkujo/smile-nola/api/internal/media"
	"github.com/itkujo/smile-nola/api/internal/notify"
	"github.com/itkujo/smile-nola/api/internal/store"
	"github.com/itkujo/smile-nola/api/internal/vsco"
)

type site struct {
	*testing.T
	srv *Server
	url string
}

func start(t *testing.T, cfg config.Config) site {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AdminPassword, cfg.SessionSecret = "test-password", "test-secret-at-least-16-chars"
	client := &http.Client{Timeout: 5 * time.Second}
	s := &Server{Config: cfg, Store: db, HTTP: client, Mail: &notify.Mailer{HTTP: client}, Vsco: &vsco.Pusher{Store: db},
		Thumbs: media.Thumbs{Dir: filepath.Join(dir, "uploads")},
		Booth:  &booth.Syncer{Store: db, Booth: cfg.Booth, Target: cfg.BoothTarget, Token: cfg.BoothToken, HTTP: client}}
	web := httptest.NewServer(s.Handler()) // panics if an operation has no code
	t.Cleanup(func() { web.Close(); s.Wait(); db.Close() })
	return site{t, s, web.URL}
}

func (s site) token(scopes ...string) map[string]string {
	s.Helper()
	token := newToken()
	if _, err := s.srv.Store.InsertToken("test", hashToken(token), scopes, nil); err != nil {
		s.Fatal(err)
	}
	return map[string]string{"Authorization": "Bearer " + token}
}

func (s site) do(method, path string, body any, header map[string]string) (int, http.Header, map[string]any) {
	s.Helper()
	var in io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			s.Fatal(err)
		}
		in = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, s.url+prefix+path, in)
	if err != nil {
		s.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, res.Header, out
}

func (s site) want(status int, method, path string, body any, header map[string]string) map[string]any {
	s.Helper()
	got, _, out := s.do(method, path, body, header)
	if got != status {
		s.Fatalf("%s %s: status %d, want %d: %v", method, path, got, status, out)
	}
	return out
}

func message(out map[string]any) string {
	e, _ := out["error"].(map[string]any)
	m, _ := e["message"].(string)
	return m
}

var lead = map[string]any{"first_name": "Ann", "last_name": "Lee", "email": "ann@example.com", "phone": "5045551234", "collection": "smile"}

// Every operation that documents a scope must refuse strangers and tokens without it.
func TestScopesAreEnforced(t *testing.T) {
	s := start(t, config.Config{})
	weak := s.token("read:sync")
	for _, op := range contract.Ops {
		if op.Scope == "" || op.Scope == "any" {
			continue
		}
		path := strings.NewReplacer("{id}", "1", "{token}", "x").Replace(op.Path)
		s.want(401, op.Method, path, nil, map[string]string{"X-Forwarded-For": op.ID})
		if got := message(s.want(403, op.Method, path, nil, weak)); got != "This token lacks the "+op.Scope+" scope." {
			t.Errorf("%s: %q", op.ID, got)
		}
	}
}

func TestWriteIncludesRead(t *testing.T) {
	s := start(t, config.Config{})
	s.want(200, "GET", "/inquiries", nil, s.token("write:inquiries"))
	s.want(403, "PATCH", "/inquiries/1", lead, s.token("read:inquiries"))
}

func TestSignIn(t *testing.T) {
	s := start(t, config.Config{SecureCookies: true})
	for _, left := range []string{"4 attempts", "3 attempts", "2 attempts", "1 attempt", "0 attempts"} {
		if got := message(s.want(401, "POST", "/auth/login", map[string]string{"password": "no"}, nil)); got != "Incorrect password. "+left+" left." {
			t.Error(got)
		}
	}
	s.want(429, "POST", "/auth/login", map[string]string{"password": "test-password"}, nil)
	_, h, _ := s.do("POST", "/auth/login", map[string]string{"password": "test-password"}, map[string]string{"X-Forwarded-For": "2.2.2.2"})
	set := h.Get("Set-Cookie")
	if !strings.Contains(set, "HttpOnly") || !strings.Contains(set, "Secure") || !strings.Contains(set, "SameSite=Lax") {
		t.Fatal("weak cookie:", strings.SplitN(set, ";", 2)[1])
	}
	cookie := strings.SplitN(set, ";", 2)[0]
	s.want(200, "GET", "/inquiries", nil, map[string]string{"Cookie": cookie})
	s.want(401, "GET", "/inquiries", nil, map[string]string{"Cookie": cookie + "x"})
	s.want(403, "POST", "/me/tokens", nil, map[string]string{"Cookie": cookie, "Sec-Fetch-Site": "cross-site"})
	old, _ := s.srv.session(time.Now().Add(-time.Second))
	if s.srv.validSession(old) {
		t.Error("an expired session still works")
	}
}

func TestInquiryForms(t *testing.T) {
	s := start(t, config.Config{})
	admin := s.token(contract.Scopes...)
	out := s.want(201, "POST", "/inquiries", lead, nil)
	if out["message"] != thanks || out["id"] != 1.0 {
		t.Error(out)
	}
	bot := map[string]any{"company": "spam"}
	if out := s.want(201, "POST", "/inquiries", bot, nil); out["id"] != 0.0 {
		t.Error("the bot trap saved a row")
	}
	if got := message(s.want(400, "POST", "/inquiries", map[string]any{"first_name": " "}, nil)); !strings.Contains(got, "Please share your first name") {
		t.Error(got)
	}
	form := json.RawMessage(`{"first_name":"A","last_name":"B","email":"a@b.co","phone":"5045551234","collection_fields":{"z":{"b":"\u00e9"},"a":{}}}`)
	s.want(201, "POST", "/inquiries/contact", form, nil)
	if got := s.want(200, "GET", "/inquiries/2", nil, admin)["collection_fields_json"]; got != `{"z":{"b":"é"},"a":{}}` {
		t.Error("the answers lost their order:", got)
	}
}

func TestPortfolioCaseStudy(t *testing.T) {
	s := start(t, config.Config{})
	id, err := s.srv.Store.InsertPortfolio(store.Changes{"title": "Film", "thumbnail_url": "/t.jpg", "collections": []string{"smile"}})
	if err != nil {
		t.Fatal(err)
	}
	admin := s.token("write:portfolio")
	item := func() map[string]any { return s.want(200, "GET", "/portfolio/1", nil, admin) }
	if v, sent := item()["case_study_url"]; id != 1 || !sent || v != nil {
		t.Error("an item without one should say null:", item())
	}
	const page = "/work/lindsey-daniel-wedding-site"
	s.want(200, "PATCH", "/portfolio/1", map[string]any{"case_study_url": " " + page + " "}, admin)
	s.want(200, "PATCH", "/portfolio/1", map[string]any{"title": "Renamed"}, admin)
	if got := item(); got["case_study_url"] != page || got["gallery_url"] != nil {
		t.Error(got)
	}
	s.want(400, "PATCH", "/portfolio/1", map[string]any{"case_study_url": strings.Repeat("x", 501)}, admin)
	list := s.want(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "portfolio_list"}}, admin)
	if b, _ := json.Marshal(list); !bytes.Contains(b, []byte(page)) {
		t.Error("agents do not see it:", list)
	}
	s.want(200, "PATCH", "/portfolio/1", map[string]any{"case_study_url": ""}, admin)
	if got := item()["case_study_url"]; got != nil {
		t.Error("a blank should clear it:", got)
	}
}

func TestShowcaseIsServed(t *testing.T) {
	s := start(t, config.Config{})
	for method, want := range map[string]int{"GET": 200, "HEAD": 200, "POST": 405} {
		req, err := http.NewRequest(method, s.url+"/showcase/lindsey-daniel/", nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("%s: status %d, want %d", method, res.StatusCode, want)
		}
	}
}

func TestRoutingErrors(t *testing.T) {
	s := start(t, config.Config{})
	if got := message(s.want(404, "GET", "/nope", nil, nil)); got != "No endpoint at /api/v1/nope." {
		t.Error(got)
	}
	status, h, out := s.do("PUT", "/portfolio/1", nil, nil)
	if status != 405 || h.Get("Allow") != "DELETE, GET, PATCH" {
		t.Error(status, h.Get("Allow"), out)
	}
	s.want(200, "GET", "/public/brand/", nil, nil)
}

func TestRateLimit(t *testing.T) {
	s := start(t, config.Config{})
	for range 120 {
		s.want(200, "GET", "/public/brand", nil, nil)
	}
	status, h, _ := s.do("GET", "/public/brand", nil, nil)
	if status != 429 || h.Get("Retry-After") == "" {
		t.Error(status, h)
	}
	s.want(200, "GET", "/public/brand", nil, map[string]string{"X-Forwarded-For": "9.9.9.9"})
}

// A booth laptop captures leads and pushes them to a second, real server.
func TestBoothSync(t *testing.T) {
	prod := start(t, config.Config{})
	key := strings.TrimPrefix(prod.token("write:sync")["Authorization"], "Bearer ")
	laptop := start(t, config.Config{Booth: true, BoothTarget: prod.url, BoothToken: key})
	admin := laptop.token("write:booth")
	guest := map[string]any{"pocName": "Ann B Lee", "pocEmail": "a@example.com", "pocPhone": "5045551234", "pocRelationship": "Planner",
		"preferredContact": "Text", "partner1Name": "Sam", "eventDate": "2027-06-01", "setting": "Indoor", "collectionsInterested": []string{"smile"}}
	laptop.want(201, "POST", "/booth/inquiries", guest, nil)
	laptop.want(201, "POST", "/booth/inquiries", guest, nil)
	out := laptop.want(200, "POST", "/booth/sync/drain", nil, admin)
	if out["ok"] != true || out["inserted"] != 2.0 || out["pending"] != 0.0 {
		t.Error(out)
	}
	if out := laptop.want(200, "POST", "/booth/sync/drain", nil, admin); out["message"] != "nothing to sync" {
		t.Error(out)
	}
	if list := prod.want(200, "GET", "/inquiries", nil, prod.token("read:inquiries"))["items"].([]any); len(list) != 2 {
		t.Error("the main site has", len(list))
	}
	prod.want(409, "POST", "/booth/sync/drain", nil, prod.token("write:booth"))
}

func TestBoothKeepsRowsWhenOffline(t *testing.T) {
	laptop := start(t, config.Config{Booth: true, BoothTarget: "http://127.0.0.1:1", BoothToken: "x"})
	if _, err := laptop.srv.Store.InsertBoothLead(store.SyncRow{ExternalUUID: store.NewUUID(), CreatedAt: store.Now(), FirstName: "A", Email: "a@b.co", Phone: "1"}); err != nil {
		t.Fatal(err)
	}
	r, err := laptop.srv.Booth.Drain(t.Context())
	if err != nil || r.OK || r.Pending != 1 {
		t.Error(r, err)
	}
}

func TestMCP(t *testing.T) {
	s := start(t, config.Config{})
	call := func(status int, header map[string]string, method string, params any) map[string]any {
		t.Helper()
		return s.want(status, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params}, header)
	}
	reader := s.token("read:inquiries")
	list := call(200, reader, "tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	for _, tool := range list {
		if name := tool.(map[string]any)["name"]; name == "inquiries_update" || name == "portfolio_list" {
			t.Error("offered without the scope:", name)
		}
	}
	out := call(200, reader, "tools/call", map[string]any{"name": "inquiries_update", "arguments": map[string]any{"id": 1}})
	if out["error"].(map[string]any)["code"] != float64(rpcMissingScope) {
		t.Error(out)
	}
	out = call(200, s.token("admin"), "tools/call", map[string]any{"name": "tokens_create"})
	if out["error"].(map[string]any)["code"] != float64(rpcBadParams) {
		t.Error("an operation not meant for agents was reachable:", out)
	}
	reader["Origin"] = "https://evil.example"
	call(403, reader, "ping", nil)
	call(401, nil, "ping", nil)
}

func TestTools(t *testing.T) {
	agents := 0
	for _, op := range contract.Ops {
		if op.Agent {
			agents++
		}
	}
	if agents != len(contract.Tools) {
		t.Errorf("%d agent operations but %d tools", agents, len(contract.Tools))
	}
	if !bytes.Contains(contract.OpenAPI("https://x.example/api/v1"), []byte(`"https://x.example/api/v1"`)) {
		t.Error("the document does not name the server")
	}
}
