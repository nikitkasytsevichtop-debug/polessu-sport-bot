package cache

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"polessu-sport-bot/internal/schedule"
)

type Fetch func(context.Context, schedule.Facility) (schedule.Schedule, error)
type Store struct {
	dir      string
	fetch    Fetch
	mu       sync.RWMutex
	snapshot schedule.Snapshot
	running  chan struct{}
	last     time.Time
}

func Open(dir string, fetch Fetch) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	c := &Store{dir: dir, fetch: fetch}
	for i, f := range schedule.Facilities {
		var r schedule.Result
		raw, err := os.ReadFile(c.path(f))
		if err == nil && json.Unmarshal(raw, &r) == nil && !r.Updated.IsZero() {
			r.Stale = true
			c.snapshot[i] = r
		}
	}
	return c, nil
}
func (c *Store) path(f schedule.Facility) string { return filepath.Join(c.dir, f.ID+".json") }
func (c *Store) Snapshot() schedule.Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.snapshot
}

func (c *Store) save(f schedule.Facility, r schedule.Result) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	path := c.path(f)
	if err = os.WriteFile(path+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// Concurrent refreshes share one batch. Never hold the read lock during network I/O.
func (c *Store) Refresh(ctx context.Context) {
	c.mu.Lock()
	if done := c.running; done != nil {
		c.mu.Unlock()
		select {
		case <-done:
		case <-ctx.Done():
		}
		return
	}
	if time.Since(c.last) < 15*time.Second {
		c.mu.Unlock()
		return
	}
	c.running = make(chan struct{})
	c.mu.Unlock()
	var wg sync.WaitGroup
	for i, f := range schedule.Facilities {
		wg.Go(func() {
			data, err := c.fetch(ctx, f)
			if err != nil {
				slog.Warn("ошибка источника", "object", f.ID, "error", err)
				c.mu.Lock()
				c.snapshot[i].Stale = true
				c.mu.Unlock()
				return
			}
			r := schedule.Result{Data: data, Updated: time.Now().UTC()}
			if err := c.save(f, r); err != nil {
				slog.Error("ошибка записи кэша", "object", f.ID, "error", err)
			}
			c.mu.Lock()
			c.snapshot[i] = r
			c.mu.Unlock()
		})
	}
	wg.Wait()
	c.mu.Lock()
	c.last = time.Now()
	close(c.running)
	c.running = nil
	c.mu.Unlock()
}

func (c *Store) Run(ctx context.Context) {
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			c.Refresh(ctx)
		}
	}
}
