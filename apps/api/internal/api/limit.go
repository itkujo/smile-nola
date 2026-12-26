package api

import (
	"sync"
	"time"
)

// limiter counts calls per key in fixed windows, in memory.
type limiter struct {
	max    int
	window time.Duration

	mu    sync.Mutex
	seen  map[string]*window
	swept time.Time
}

type window struct {
	start time.Time
	count int
}

func newLimiter(max int, per time.Duration) *limiter {
	return &limiter{max: max, window: per, seen: map[string]*window{}}
}

// take counts one call. reset is the seconds until the window ends.
func (l *limiter) take(key string) (ok bool, remaining, reset int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if now.Sub(l.swept) >= l.window {
		l.swept = now
		for k, w := range l.seen {
			if now.Sub(w.start) >= l.window {
				delete(l.seen, k)
			}
		}
	}
	w := l.seen[key]
	if w == nil || now.Sub(w.start) >= l.window {
		w = &window{start: now}
		l.seen[key] = w
	}
	w.count++
	left := w.start.Add(l.window).Sub(now)
	return w.count <= l.max, max(0, l.max-w.count), max(1, int((left+time.Second-1)/time.Second))
}

func (l *limiter) forget(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.seen, key)
}
