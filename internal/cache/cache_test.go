package cache

import (
	"context"
	"errors"
	"polessu-sport-bot/internal/schedule"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRefreshAndRestore(t *testing.T) {
	dir := t.TempDir()
	var calls atomic.Int32
	c, err := Open(dir, func(context.Context, schedule.Facility) (schedule.Schedule, error) {
		calls.Add(1)
		return schedule.Schedule{Closure: "Закрыто"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	ctx := t.Context()
	for range 100 {
		wg.Go(func() { c.Refresh(ctx); c.Snapshot() })
	}
	wg.Wait()
	if calls.Load() != 4 {
		t.Fatal(calls.Load())
	}
	restored, err := Open(dir, func(_ context.Context, f schedule.Facility) (schedule.Schedule, error) {
		if f.ID == "pool" {
			return schedule.Schedule{}, errors.New("timeout")
		}
		return schedule.Schedule{Closure: "Ремонт"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	restored.Refresh(ctx)
	got := restored.Snapshot()
	if !got[1].Stale || got[1].Data.Closure != "Закрыто" || got[0].Stale || got[0].Data.Closure != "Ремонт" {
		t.Fatal(got)
	}
}
