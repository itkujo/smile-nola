// Package vsco sends qualified inquiries and builder submissions to VSCO
// Workspace, the studio's booking system.
package vsco

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/itkujo/smile-nola/api/internal/jsonx"
)

// Client calls the VSCO Workspace API. Only rate-limited calls are retried:
// VSCO has no idempotency key, so repeating anything else could duplicate it.
type Client struct {
	Key, Base string
	HTTP      *http.Client
	Retries   int
	Backoff   time.Duration
}

// Error is an answer VSCO refused with.
type Error struct {
	Method, Path string
	Status       int
	Body         string // the JSON error body, or ""
}

func (e *Error) Error() string { return fmt.Sprintf("VSCO %s %s → %d", e.Method, e.Path, e.Status) }

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = jsonx.Marshal(in); err != nil {
			return err
		}
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.Base, "/")+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("X-API-KEY", c.Key)
		req.Header.Set("Accept", "application/json")
		if in != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := c.HTTP.Do(req)
		if err != nil {
			return err
		}
		answer, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
		res.Body.Close()
		if err != nil {
			return err
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < c.Retries {
			select {
			case <-time.After(retryAfter(res.Header.Get("Retry-After"), c.Backoff<<attempt)):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if res.StatusCode >= 300 {
			e := &Error{Method: method, Path: path, Status: res.StatusCode}
			var compact bytes.Buffer
			if json.Compact(&compact, answer) == nil {
				e.Body = compact.String()
			}
			return e
		}
		if out == nil || res.StatusCode == http.StatusNoContent {
			return nil
		}
		dec := json.NewDecoder(bytes.NewReader(answer))
		dec.UseNumber() // a job is read, changed and sent back: numbers must survive as they were
		return dec.Decode(out)
	}
}

var digits = regexp.MustCompile(`^\d+$`)

func retryAfter(header string, fallback time.Duration) time.Duration {
	header = strings.TrimSpace(header)
	if digits.MatchString(header) {
		if n, err := strconv.Atoi(header); err == nil {
			return time.Duration(n) * time.Second
		}
	}
	if at, err := http.ParseTime(header); err == nil {
		return max(0, time.Until(at))
	}
	return fallback
}
