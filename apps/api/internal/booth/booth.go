// Package booth sends inquiries captured on an expo laptop to the main site.
// Rows wait in the local database until the main site acknowledges them, so
// losing the network at a venue loses nothing.
package booth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/itkujo/smile-nola/api/internal/store"
)

const (
	batchSize  = 50
	maxBatches = 20
)

// Syncer pushes booth rows to the main site.
type Syncer struct {
	Store         *store.Store
	Booth         bool
	Target, Token string
	Interval      time.Duration
	HTTP          *http.Client

	running sync.Mutex // held during a drain
	mu      sync.Mutex // guards last
	last    *Run
}

// Run is the outcome of the last drain.
type Run struct {
	At      string `json:"at"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// Result is what one drain did.
type Result struct {
	OK         bool   `json:"ok"`
	Attempted  int    `json:"attempted"`
	Inserted   int    `json:"inserted"`
	Duplicates int    `json:"duplicates"`
	Pending    int64  `json:"pending"`
	Message    string `json:"message"`
}

// Status is the state of the queue.
type Status struct {
	Mode        string  `json:"mode"`
	Configured  bool    `json:"configured"`
	Target      *string `json:"target"`
	IntervalMS  int64   `json:"intervalMs"`
	LoopRunning bool    `json:"loopRunning"`
	store.BoothCounts
	LastRun *Run `json:"lastRun"`
}

func (s *Syncer) configured() bool { return s.Target != "" && s.Token != "" }

func (s *Syncer) looping() bool { return s.Booth && s.Interval > 0 }

// Status reports the queue.
func (s *Syncer) Status() (*Status, error) {
	n, err := s.Store.BoothCounts()
	if err != nil {
		return nil, err
	}
	out := &Status{Mode: "prod", Configured: s.configured(), IntervalMS: s.Interval.Milliseconds(), LoopRunning: s.looping(), BoothCounts: *n}
	if s.Booth {
		out.Mode = "booth"
	}
	if s.Target != "" {
		out.Target = &s.Target
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out.LastRun = s.last
	return out, nil
}

// Loop drains on a timer until ctx ends. Outside booth mode it does nothing.
func (s *Syncer) Loop(ctx context.Context) {
	if !s.looping() {
		return
	}
	slog.Info("booth sync started", "target", s.Target, "every", s.Interval)
	tick := time.NewTicker(s.Interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if _, err := s.Drain(ctx); err != nil {
				slog.Warn("booth sync failed", "err", err)
			}
		}
	}
}

// Drain pushes waiting rows until none are left or something fails. Only one
// drain runs at a time.
func (s *Syncer) Drain(ctx context.Context) (*Result, error) {
	r := &Result{}
	if !s.running.TryLock() {
		r.Message = "a drain is already running"
	} else {
		defer s.running.Unlock()
		if s.configured() {
			if err := s.drain(ctx, r); err != nil {
				return nil, err
			}
		} else {
			r.Message = "BOOTH_PROD_API_URL / BOOTH_PROD_API_TOKEN not set; sync is off"
		}
		s.mu.Lock()
		s.last = &Run{store.Now(), r.OK, r.Message}
		s.mu.Unlock()
		if !r.OK {
			slog.Warn("booth sync", "result", r.Message)
		}
	}
	n, err := s.Store.BoothCounts()
	if err != nil {
		return nil, err
	}
	r.Pending = n.Pending
	return r, nil
}

func (s *Syncer) drain(ctx context.Context, r *Result) error {
	for range maxBatches {
		rows, err := s.Store.PendingSync(batchSize)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			break
		}
		r.Attempted += len(rows)
		a := s.send(ctx, rows)
		if a.status == http.StatusBadRequest && len(rows) > 1 {
			// One bad row refuses the whole batch: send them singly so the rest get through.
			a = answer{}
			for i := range rows {
				one := s.send(ctx, rows[i:i+1])
				a.uuids = append(a.uuids, one.uuids...)
				a.inserted += one.inserted
				if one.problem != "" && one.status == 0 {
					a.problem = one.problem // the network went, not the row
					break
				}
			}
			if a.problem == "" && len(a.uuids) == 0 {
				a.problem = "prod rejected every row in the batch"
			}
		}
		if err := s.Store.MarkSynced(a.uuids); err != nil {
			return err
		}
		r.Inserted += a.inserted
		r.Duplicates += len(a.uuids) - a.inserted
		if a.problem == "" && len(a.uuids) == 0 {
			a.problem = "prod acknowledged no rows"
		}
		if a.problem != "" {
			r.Message = a.problem
			return nil
		}
	}
	r.OK = true
	r.Message = "nothing to sync"
	if r.Attempted > 0 {
		r.Message = fmt.Sprintf("pushed %d row(s); prod stored %d, already had %d", r.Attempted, r.Inserted, r.Duplicates)
	}
	return nil
}

type answer struct {
	uuids    []string
	inserted int
	status   int // set when prod refused
	problem  string
}

func (s *Syncer) send(ctx context.Context, rows []store.SyncRow) answer {
	body, err := json.Marshal(map[string]any{"inquiries": rows})
	if err != nil {
		return answer{problem: err.Error()}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.Target+"/api/v1/sync/inquiries", bytes.NewReader(body))
	if err != nil {
		return answer{problem: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.Token)
	res, err := s.HTTP.Do(req)
	if err != nil {
		return answer{problem: "network error: " + err.Error()}
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		return answer{status: res.StatusCode, problem: fmt.Sprintf("prod returned %d: %s", res.StatusCode, b)}
	}
	var got struct {
		Results []struct {
			UUID     string `json:"external_uuid"`
			Inserted bool   `json:"inserted"`
		} `json:"results"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		return answer{problem: "prod response not understood"}
	}
	a := answer{}
	for _, r := range got.Results {
		a.uuids = append(a.uuids, r.UUID)
		if r.Inserted {
			a.inserted++
		}
	}
	return a
}
