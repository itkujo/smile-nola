package api

import (
	"fmt"
	"net/http"
	"strconv"
)

// Error is an answer that refuses a request. Its message is for a person.
type Error struct {
	Code, Message string
	header        map[string]string
}

func (e *Error) Error() string { return e.Message }

var statuses = map[string]int{
	"bad_request": 400, "unauthorized": 401, "token_expired": 401, "insufficient_scope": 403, "forbidden": 403,
	"not_found": 404, "method_not_allowed": 405, "conflict": 409, "unsupported_media_type": 415,
	"rate_limited": 429, "internal_error": 500, "unavailable": 503,
}

func (e *Error) status() int { return statuses[e.Code] }

func fail(code, format string, a ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, a...)}
}

func badRequest(format string, a ...any) *Error { return fail("bad_request", format, a...) }
func notFound(format string, a ...any) *Error   { return fail("not_found", format, a...) }

func tooMany(retry int, format string) *Error {
	e := fail("rate_limited", format, retry)
	e.header = map[string]string{"Retry-After": strconv.Itoa(retry)}
	return e
}

func internal(requestID string) *Error {
	return fail("internal_error", "Something failed on our side. Quote request id %s when reporting it.", requestID)
}

func setAll(h http.Header, values map[string]string) {
	for k, v := range values {
		h.Set(k, v)
	}
}
