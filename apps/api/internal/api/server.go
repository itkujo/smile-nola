// Package api serves /api/v1: one route per operation in the API contract.
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/itkujo/smile-nola/api/internal/booth"
	"github.com/itkujo/smile-nola/api/internal/config"
	"github.com/itkujo/smile-nola/api/internal/contract"
	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/media"
	"github.com/itkujo/smile-nola/api/internal/notify"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/showcase"
	"github.com/itkujo/smile-nola/api/internal/store"
	"github.com/itkujo/smile-nola/api/internal/vsco"
)

const (
	prefix  = "/api/v1"
	maxBody = 10 << 20
)

// Server holds what the operations need.
type Server struct {
	Config config.Config
	Store  *store.Store
	Mail   *notify.Mailer
	Vsco   *vsco.Pusher
	Booth  *booth.Syncer
	Thumbs media.Thumbs
	HTTP   *http.Client // for Google Places and Vimeo

	calls, logins, builds, leads *limiter
	ops                          map[string]operation
	background                   sync.WaitGroup
}

// call is one request, checked and ready for its operation.
type call struct {
	in     schema.Values
	raw    map[string]any             // everything sent, unchecked
	body   map[string]json.RawMessage // the JSON body as written
	file   *upload
	caller caller
	r      *http.Request
	addr   string
	header http.Header // extra answer headers
}

type upload struct {
	contentType string
	data        []byte
}

type operation struct {
	input schema.Schema // nil when the handler checks its own input
	run   func(*call) (any, error)
}

// Handler builds the HTTP handler. It panics if the contract and the code
// disagree about which operations exist.
func (s *Server) Handler() http.Handler {
	s.calls = newLimiter(120, time.Minute)
	s.logins = newLimiter(5, 5*time.Minute)
	s.builds = newLimiter(5, 10*time.Minute)
	s.leads = newLimiter(30, time.Minute)
	s.ops = map[string]operation{}
	for _, group := range []map[string]operation{
		s.accountOps(), s.inquiryOps(), s.builderOps(), s.contentOps(), s.boothOps(), s.placesOps(),
	} {
		maps.Copy(s.ops, group)
	}

	api := chi.NewRouter()
	for _, op := range contract.Ops {
		if s.ops[op.ID].run == nil {
			panic("no code for operation " + op.ID)
		}
		api.Method(op.Method, op.Path, s.serve(op))
	}
	if len(s.ops) != len(contract.Ops) {
		panic("an operation is missing from the API contract")
	}
	api.NotFound(s.refuse(func(r *http.Request, path string) error {
		return notFound("No endpoint at %s%s.", prefix, path)
	}))
	api.MethodNotAllowed(s.refuse(func(r *http.Request, path string) error {
		allow := []string{}
		for _, m := range []string{"DELETE", "GET", "PATCH", "POST", "PUT"} {
			if api.Match(chi.NewRouteContext(), m, path) {
				allow = append(allow, m)
			}
		}
		list := strings.Join(allow, ", ")
		e := fail("method_not_allowed", "%s is not allowed on %s%s. Allowed: %s.", r.Method, prefix, path, list)
		e.header = map[string]string{"Allow": list}
		return e
	}))

	root := chi.NewRouter()
	root.Get("/health", s.health)
	root.Get("/internal/content", s.publicContent)
	root.Get("/uploads/portfolio/{name}", s.thumbnail)
	saved := showcase.Handler()
	root.Method(http.MethodGet, showcase.Prefix+"/*", saved)
	root.Method(http.MethodHead, showcase.Prefix+"/*", saved)
	root.HandleFunc(prefix+"/mcp", s.mcp)
	root.Handle(prefix, trimSlash(api))
	root.Handle(prefix+"/*", trimSlash(api))
	return root
}

// trimSlash hands the rest of the path to the API, without a trailing slash.
func trimSlash(next http.Handler) http.Handler {
	trim := func(p string) string {
		if p = strings.TrimPrefix(p, prefix); len(p) > 1 {
			p = strings.TrimSuffix(p, "/")
		}
		if p == "" {
			return "/"
		}
		return p
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r2 := r.Clone(r.Context())
		r2.URL.Path = trim(r.URL.Path)
		if r.URL.RawPath != "" {
			r2.URL.RawPath = trim(r.URL.RawPath)
		}
		*r2 = *r2.WithContext(contextWithoutRoute(r2))
		next.ServeHTTP(w, r2)
	})
}

// Wait returns once emails and VSCO pushes that already started have finished.
func (s *Server) Wait() { s.background.Wait() }

// later runs work the visitor should not wait for.
func (s *Server) later(work func()) {
	s.background.Go(func() {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("background work failed", "panic", p)
			}
		}()
		work()
	})
}

func (s *Server) serve(op contract.Op) http.HandlerFunc {
	code := s.ops[op.ID]
	return s.guard(func(w http.ResponseWriter, r *http.Request, who caller, authErr error) error {
		if authErr != nil {
			return authErr
		}
		if err := authorize(op, who, r); err != nil {
			return err
		}
		c := &call{caller: who, r: r, addr: address(r), header: w.Header(), raw: map[string]any{}}
		for k, v := range r.URL.Query() {
			c.raw[k] = v[len(v)-1]
		}
		if r.Method != http.MethodGet && r.Method != http.MethodDelete {
			if err := c.readBody(op.Multipart); err != nil {
				return err
			}
		}
		if err := c.readPath(); err != nil {
			return err
		}
		out, err := code.answer(c, "body")
		if err != nil {
			return err
		}
		if text, ok := out.(string); ok {
			w.Header().Set("Content-Type", op.ContentType)
			w.WriteHeader(op.Status)
			_, _ = io.WriteString(w, text)
			return nil
		}
		return write(w, op.Status, out)
	})
}

// answer checks the input, then runs the operation.
func (o operation) answer(c *call, fallback string) (any, error) {
	if o.input != nil {
		v, issue := o.input(c.raw)
		if issue != nil {
			return nil, badRequest("%s", issue.Message(fallback))
		}
		c.in = v.(schema.Values)
	}
	return o.run(c)
}

func (s *Server) refuse(reason func(r *http.Request, path string) error) http.HandlerFunc {
	return s.guard(func(_ http.ResponseWriter, r *http.Request, _ caller, _ error) error {
		return reason(r, r.URL.Path)
	})
}

// guard does what every API answer shares: a request id, the caller, the rate
// limit, and one shape for errors.
func (s *Server) guard(next func(http.ResponseWriter, *http.Request, caller, error) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := store.NewUUID()
		h := w.Header()
		h.Set("Content-Type", "application/json; charset=utf-8")
		h.Set("Cache-Control", "no-store")
		h.Set("X-Request-Id", id)
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		who, authErr := s.identify(r)
		key := "addr:" + address(r)
		if who.token != nil {
			key = "token:" + strconv.FormatInt(who.token.ID, 10)
		}
		err := s.count(h, key)
		if err == nil {
			err = next(w, r, who, authErr)
		}
		if err != nil {
			writeError(w, r, id, err)
		}
	}
}

func (s *Server) count(h http.Header, key string) error {
	ok, remaining, reset := s.calls.take(key)
	h.Set("RateLimit-Limit", strconv.Itoa(s.calls.max))
	h.Set("RateLimit-Remaining", strconv.Itoa(remaining))
	h.Set("RateLimit-Reset", strconv.Itoa(reset))
	if !ok {
		return tooMany(reset, "Too many requests. Wait %d seconds.")
	}
	return nil
}

func write(w http.ResponseWriter, status int, v any) error {
	b, err := jsonx.Marshal(v)
	if err != nil {
		return err
	}
	w.WriteHeader(status)
	_, _ = w.Write(b)
	return nil
}

func writeError(w http.ResponseWriter, r *http.Request, id string, err error) {
	var e *Error
	if !errors.As(err, &e) {
		slog.Error("request failed", "id", id, "method", r.Method, "path", r.URL.Path, "err", err)
		e = internal(id)
	} else {
		slog.Warn("request refused", "id", id, "method", r.Method, "path", r.URL.Path, "code", e.Code, "message", e.Message)
	}
	setAll(w.Header(), e.header)
	_ = write(w, e.status(), map[string]any{"error": map[string]string{"code": e.Code, "message": e.Message}})
}

func (c *call) readPath() error {
	params := chi.RouteContext(c.r.Context()).URLParams
	for i, k := range params.Keys {
		v := params.Values[i]
		if c.r.URL.RawPath != "" {
			var err error
			if v, err = url.PathUnescape(v); err != nil {
				return badRequest("%s: not a valid path segment", k)
			}
		}
		c.raw[k] = v
	}
	return nil
}

func (c *call) readBody(multipart bool) error {
	kind, _, _ := mime.ParseMediaType(c.r.Header.Get("Content-Type"))
	if multipart && kind == "multipart/form-data" {
		return c.readForm()
	}
	b, err := io.ReadAll(c.r.Body)
	if err != nil {
		return badRequest("body: too large or cut short")
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return nil
	}
	if kind != "application/json" && !(strings.HasPrefix(kind, "application/") && strings.HasSuffix(kind, "+json")) {
		return fail("unsupported_media_type", "Request bodies must be JSON (Content-Type: application/json).")
	}
	if !json.Valid(b) {
		return badRequest("body: not valid JSON")
	}
	if bytes.TrimSpace(b)[0] != '{' {
		return badRequest("body: must be a JSON object")
	}
	body := map[string]any{}
	if err := errors.Join(json.Unmarshal(b, &body), json.Unmarshal(b, &c.body)); err != nil {
		return badRequest("body: not valid JSON")
	}
	maps.Copy(c.raw, body)
	return nil
}

func (c *call) readForm() error {
	if err := c.r.ParseMultipartForm(maxBody); err != nil {
		return badRequest("body: not valid multipart form data")
	}
	defer c.r.MultipartForm.RemoveAll()
	for k, values := range c.r.MultipartForm.Value {
		if len(values) == 1 {
			c.raw[k] = values[0]
			continue
		}
		list := make([]any, len(values))
		for i, v := range values {
			list[i] = v
		}
		c.raw[k] = list
	}
	// A file input left empty arrives as a file of no bytes.
	if files := c.r.MultipartForm.File["thumbnail"]; len(files) == 1 && files[0].Size > 0 {
		f, err := files[0].Open()
		if err != nil {
			return err
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			return err
		}
		c.file = &upload{files[0].Header.Get("Content-Type"), data}
	}
	return nil
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	status, body := http.StatusOK, map[string]string{"status": "ok"}
	if err := s.Store.Ping(); err != nil {
		slog.Error("database is not answering", "err", err)
		status, body = http.StatusServiceUnavailable, map[string]string{"status": "database unavailable"}
	}
	_ = write(w, status, body)
}

func (s *Server) thumbnail(w http.ResponseWriter, r *http.Request) {
	path := s.Thumbs.Path(chi.URLParam(r, "name"))
	if path == "" {
		http.NotFound(w, r)
		return
	}
	if _, err := os.Stat(path); err != nil {
		http.NotFound(w, r)
		return
	}
	// The ?v= in the address changes with each upload, so this never goes stale.
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, path)
}

// publicContent is what the website's pages show. Everything in it is public.
func (s *Server) publicContent(w http.ResponseWriter, r *http.Request) {
	portfolio, err1 := s.Store.Portfolio("")
	quotes, err2 := s.Store.Testimonials(false, 0)
	if err := errors.Join(err1, err2); err != nil {
		writeError(w, r, store.NewUUID(), err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = write(w, http.StatusOK, map[string]any{"banner": s.banner(), "portfolio": portfolio, "testimonials": quotes})
}

type page struct {
	Data       any     `json:"data"`
	NextCursor *string `json:"nextCursor"`
}

var paging = []schema.Field{
	{Key: "limit", Schema: schema.Default(schema.Num(schema.Number{Coerce: true, Int: true, Min: schema.F(1), Max: schema.F(100),
		MinMsg: "must be between 1 and 100", MaxMsg: "must be between 1 and 100"}), int64(25))},
	{Key: "cursor", Schema: schema.Opt(schema.Str(schema.Min(1)))},
}

// paged answers one page of a list sorted by id, newest first.
func paged[T, O any](c *call, fetch func(before *int64, take int64) ([]T, error), id func(T) int64, shape func(T) O) (any, error) {
	var before *int64
	if cursor := c.in.Str("cursor"); cursor != "" {
		n := decodeCursor(cursor)
		if n <= 0 {
			return nil, badRequest("cursor: not a cursor this API gave out")
		}
		before = &n
	}
	limit := c.in.Int("limit")
	rows, err := fetch(before, limit+1) // one extra says whether there is more
	if err != nil {
		return nil, err
	}
	out := page{}
	if int64(len(rows)) > limit {
		rows = rows[:limit]
		next := encodeCursor(id(rows[limit-1]))
		out.NextCursor = &next
	}
	data := make([]O, len(rows))
	for i, row := range rows {
		data[i] = shape(row)
	}
	out.Data = data
	return out, nil
}

func contains(list []string, s string) bool { return slices.Contains(list, s) }
