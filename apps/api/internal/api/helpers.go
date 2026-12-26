package api

import (
	"context"
	"encoding/base64"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/itkujo/smile-nola/api/internal/schema"
)

// contextWithoutRoute lets the API router match the path afresh.
func contextWithoutRoute(r *http.Request) context.Context {
	return context.WithValue(r.Context(), chi.RouteCtxKey, nil)
}

func encodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(id, 10)))
}

func decodeCursor(s string) int64 {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return 0
	}
	n, err := strconv.ParseInt(string(b), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func object(fields ...schema.Field) schema.Schema { return schema.Object(fields...) }

func field(key string, s schema.Schema) schema.Field { return schema.Field{Key: key, Schema: s} }

var (
	nothing = object()
	byID    = object(field("id", schema.ID()))
)

type ok struct {
	OK bool `json:"ok"`
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
