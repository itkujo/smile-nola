package api

import (
	"slices"
	"time"

	"github.com/itkujo/smile-nola/api/internal/contract"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"

	"log/slog"
)

const isoMillis = "2006-01-02T15:04:05.000Z"

func (s *Server) accountOps() map[string]operation {
	return map[string]operation{
		"auth_login":  {object(field("password", schema.Str())), s.login},
		"auth_logout": {nothing, s.logout},
		"me_get":      {nothing, me},
		"openapi_get": {nothing, func(c *call) (any, error) { return contract.OpenAPI(origin(c.r) + prefix), nil }},
		"public_brand_get": {nothing, func(*call) (any, error) {
			return map[string]string{"name": "Smile NOLA", "tagline": "cinematic event production · new orleans"}, nil
		}},
		"tokens_list": {object(paging...), func(c *call) (any, error) {
			return paged(c, s.Store.Tokens, func(t store.Token) int64 { return t.ID }, func(t store.Token) store.Token { return t })
		}},
		"tokens_create": {object(
			field("label", schema.Str(schema.Trimmed, schema.Min(1, "is required"), schema.Max(80, "must be 80 characters or fewer"))),
			field("scopes", schema.Array(schema.Str(schema.Check(
				func(v string) bool { return contains(contract.Scopes, v) },
				func(v string) string { return `unknown scope "` + v + `"` })), 1, "pick at least one scope")),
			field("expiresAt", schema.Nullish(schema.Str(schema.Check(
				func(v string) bool { _, err := time.Parse(time.RFC3339, v); return err == nil },
				func(string) string { return "must be an ISO 8601 date-time" })))),
		), s.createToken},
		"tokens_revoke": {object(field("id", wholeID)), s.revokeToken},
	}
}

var wholeID = schema.Num(schema.Number{Coerce: true, Int: true, Positive: true, IntMsg: "must be a whole number", MinMsg: "must be positive"})

func (s *Server) login(c *call) (any, error) {
	allowed, left, retry := s.logins.take(c.addr)
	if !allowed { // counted before the password is looked at
		return nil, tooMany(retry, "Too many attempts. Try again in %ds.")
	}
	if s.Config.AdminPassword == "" {
		slog.Error("ADMIN_PASSWORD is not set; refusing every sign-in")
		return nil, fail("internal_error", "Admin auth is not configured on the server.")
	}
	if !samePassword(c.in.Str("password"), s.Config.AdminPassword) {
		plural := "s"
		if left == 1 {
			plural = ""
		}
		return nil, fail("unauthorized", "Incorrect password. %d attempt%s left.", left, plural)
	}
	expires := time.Now().Add(sessionLife).Truncate(time.Second)
	value, err := s.session(expires)
	if err != nil {
		return nil, err
	}
	s.logins.forget(c.addr)
	c.header.Set("Set-Cookie", s.cookie(c.r, value, int(sessionLife.Seconds())))
	return map[string]any{"ok": true, "expiresAt": expires.UTC().Format(isoMillis)}, nil
}

func (s *Server) logout(c *call) (any, error) {
	c.header.Set("Set-Cookie", s.cookie(c.r, "", -1))
	return ok{true}, nil
}

func me(c *call) (any, error) {
	out := map[string]any{"via": "session", "scopes": c.caller.scopes(), "token": nil}
	if t := c.caller.token; t != nil {
		out["via"] = "token"
		out["token"] = map[string]any{"id": t.ID, "label": t.Label, "expiresAt": t.ExpiresAt, "createdAt": t.CreatedAt}
	}
	return out, nil
}

func (s *Server) createToken(c *call) (any, error) {
	var expires *string
	if v := c.in.StrPtr("expiresAt"); v != nil {
		at, _ := time.Parse(time.RFC3339, *v)
		if !at.After(time.Now()) {
			return nil, badRequest("expiresAt: must be in the future")
		}
		iso := at.UTC().Format(isoMillis)
		expires = &iso
	}
	scopes := []string{}
	for _, v := range c.in.Strings("scopes") {
		if !slices.Contains(scopes, v) {
			scopes = append(scopes, v)
		}
	}
	token := newToken()
	t, err := s.Store.InsertToken(c.in.Str("label"), hashToken(token), scopes, expires)
	if err != nil {
		return nil, err
	}
	return struct {
		*store.Token
		Value string `json:"token"`
	}{t, token}, nil
}

func (s *Server) revokeToken(c *call) (any, error) {
	id := c.in.Int("id")
	t, err := s.Store.Token(id)
	switch {
	case err != nil:
		return nil, err
	case t == nil:
		return nil, notFound("No token with id %d.", id)
	case t.RevokedAt != nil:
		return nil, fail("conflict", "Token %d is already revoked.", id)
	}
	if err := s.Store.RevokeToken(id); err != nil {
		return nil, err
	}
	return s.Store.Token(id)
}
