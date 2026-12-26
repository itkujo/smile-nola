package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/itkujo/smile-nola/api/internal/contract"
	"github.com/itkujo/smile-nola/api/internal/store"
)

const (
	cookieName  = "sn_admin"
	sessionLife = 24 * time.Hour
	tokenPrefix = "sn_"
	minSecret   = 16
)

// caller is who is asking: a token, the signed-in admin, or nobody.
type caller struct {
	token   *store.Token
	session bool
}

func (c caller) scopes() []string {
	if c.token != nil {
		return c.token.Scopes
	}
	if c.session {
		return contract.Scopes
	}
	return []string{}
}

// can reports whether the caller holds a scope. write:x includes read:x.
func (c caller) can(scope string) bool {
	switch {
	case scope == "" || c.session:
		return true
	case c.token == nil:
		return false
	case scope == "any" || slices.Contains(c.token.Scopes, scope):
		return true
	}
	resource, read := strings.CutPrefix(scope, "read:")
	return read && slices.Contains(c.token.Scopes, "write:"+resource)
}

func lacks(scope string) *Error {
	return fail("insufficient_scope", "This token lacks the %s scope.", scope)
}

var bearer = regexp.MustCompile(`(?i)^Bearer\s+(\S+)\s*$`)

// identify finds the caller. A bad token is an error even where none is
// needed: whoever sends a credential should learn it does not work.
func (s *Server) identify(r *http.Request) (caller, error) {
	header, sent := r.Header["Authorization"]
	if !sent {
		c, err := r.Cookie(cookieName)
		return caller{session: err == nil && s.validSession(c.Value)}, nil
	}
	m := bearer.FindStringSubmatch(header[0])
	if m == nil {
		return caller{}, fail("unauthorized", "The Authorization header must be: Bearer <token>.")
	}
	t, err := s.Store.TokenByHash(hashToken(m[1]))
	if err != nil {
		return caller{}, err
	}
	if t == nil || t.RevokedAt != nil {
		return caller{}, fail("unauthorized", "This token is not valid. It may have been revoked.")
	}
	if t.ExpiresAt != nil {
		if at, err := time.Parse(time.RFC3339, *t.ExpiresAt); err != nil || !at.After(time.Now()) {
			return caller{}, fail("token_expired", "This token is past its expiry. Make a new one.")
		}
	}
	return caller{token: t}, s.Store.TouchToken(t.ID)
}

func authorize(op contract.Op, c caller, r *http.Request) error {
	switch {
	case op.Scope == "":
		return nil
	case c.token == nil && !c.session:
		return fail("unauthorized", "Send Authorization: Bearer <token>, or sign in.")
	case c.session && r.Method != http.MethodGet:
		// The cookie travels by itself, so a change must come from this site's pages.
		if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
			return fail("forbidden", "A signed-in request that changes something must come from this site.")
		}
	}
	if !c.can(op.Scope) {
		return lacks(op.Scope)
	}
	return nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return tokenPrefix + base64.RawURLEncoding.EncodeToString(b)
}

func samePassword(got, want string) bool {
	a, b := sha256.Sum256([]byte(got)), sha256.Sum256([]byte(want))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

/* ---- The session cookie: base64url(payload).base64url(HMAC) ---- */

func (s *Server) sign(payload string) []byte {
	m := hmac.New(sha256.New, []byte(s.Config.SessionSecret))
	m.Write([]byte(payload))
	return m.Sum(nil)
}

func (s *Server) session(expires time.Time) (string, error) {
	if len(s.Config.SessionSecret) < minSecret {
		return "", errors.New("ADMIN_SESSION_SECRET is missing or shorter than 16 characters (openssl rand -hex 32)")
	}
	payload := base64.RawURLEncoding.EncodeToString(fmt.Appendf(nil, `{"exp":%d,"v":1}`, expires.Unix()))
	return payload + "." + base64.RawURLEncoding.EncodeToString(s.sign(payload)), nil
}

func (s *Server) validSession(value string) bool {
	payload, sig, ok := strings.Cut(value, ".")
	if !ok || len(s.Config.SessionSecret) < minSecret {
		return false
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, s.sign(payload)) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return false
	}
	var p struct {
		Exp int64 `json:"exp"`
	}
	return json.Unmarshal(raw, &p) == nil && p.Exp > time.Now().Unix()
}

func (s *Server) cookie(r *http.Request, value string, maxAge int) string {
	c := &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: maxAge}
	c.Secure = s.Config.SecureCookies || strings.HasPrefix(origin(r), "https:")
	return c.String()
}

/* ---- Behind the proxy ---- */

func forwarded(r *http.Request, header string) string {
	first, _, _ := strings.Cut(r.Header.Get(header), ",")
	return strings.TrimSpace(first)
}

// address is the visitor's address, for rate limits.
func address(r *http.Request) string {
	for _, h := range []string{"X-Forwarded-For", "X-Real-Ip"} {
		if a := forwarded(r, h); a != "" {
			return a
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	return host
}

// origin is the address the browser used, such as https://smile-nola.com.
func origin(r *http.Request) string {
	proto, host := forwarded(r, "X-Forwarded-Proto"), forwarded(r, "X-Forwarded-Host")
	if proto == "" {
		proto = "http"
		if r.TLS != nil {
			proto = "https"
		}
	}
	if host == "" {
		host = r.Host
	}
	return proto + "://" + host
}
