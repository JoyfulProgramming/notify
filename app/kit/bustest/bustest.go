// Package bustest checks that a kit.Bus behaves as slices expect. Every
// implementation runs it.
package bustest

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	"notify/app/events"
	"notify/app/kit"
)

// Created returns a valid ProjectCreated numbered n.
func Created(n int) events.ProjectCreated {
	code := strconv.Itoa(n) + "P"
	return events.ProjectCreated{
		ProjectID: code, Number: n, Shorthand: code, Name: "Project " + code,
		Colour: "Blue", ScheduleID: "evenings", CreatedAt: time.Date(2026, 8, 30, 9, 0, 0, 0, time.UTC),
	}
}

type recorder struct {
	mu    sync.Mutex
	types []string
}

func (r *recorder) handle(rec kit.Record) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.types = append(r.types, rec.Type)
}

func (r *recorder) seen() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.types...)
}

// Run exercises a bus. open must return an empty one.
func Run(t *testing.T, open func(t *testing.T) kit.Bus) {
	t.Run("replays stored events before ready, then delivers new ones", func(t *testing.T) {
		bus, ctx := open(t), t.Context()
		publish(t, ctx, bus, Created(1))
		publish(t, ctx, bus, events.ProjectDeleted{ProjectID: "1P", Shorthand: "1P", Name: "x", DeletedAt: time.Now()})
		publish(t, ctx, bus, Created(2))

		var r recorder
		ready, err := bus.Subscribe(ctx, []string{"ProjectCreated", "ProjectDeleted"}, r.handle)
		if err != nil {
			t.Fatal(err)
		}
		await(t, ready)
		expect(t, r.seen, "ProjectCreated", "ProjectDeleted", "ProjectCreated")

		publish(t, ctx, bus, Created(3))
		expect(t, r.seen, "ProjectCreated", "ProjectDeleted", "ProjectCreated", "ProjectCreated")
	})

	t.Run("delivers only the asked-for types", func(t *testing.T) {
		bus, ctx := open(t), t.Context()
		publish(t, ctx, bus, Created(1))
		var r recorder
		ready, err := bus.Subscribe(ctx, []string{"ProjectDeleted"}, r.handle)
		if err != nil {
			t.Fatal(err)
		}
		await(t, ready)
		publish(t, ctx, bus, events.ProjectDeleted{ProjectID: "1P", Shorthand: "1P", Name: "x", DeletedAt: time.Now()})
		expect(t, r.seen, "ProjectDeleted")
	})

	t.Run("is ready at once when there is nothing stored", func(t *testing.T) {
		var r recorder
		ready, err := open(t).Subscribe(t.Context(), []string{"ProjectCreated"}, r.handle)
		if err != nil {
			t.Fatal(err)
		}
		await(t, ready)
	})

	t.Run("refuses an invalid event", func(t *testing.T) {
		if err := open(t).Publish(t.Context(), events.ProjectCreated{}); err == nil {
			t.Fatal("published an empty ProjectCreated")
		}
	})
}

func publish(t *testing.T, ctx context.Context, bus kit.Bus, e events.Event) {
	t.Helper()
	if err := bus.Publish(ctx, e); err != nil {
		t.Fatal(err)
	}
}

func await(t *testing.T, ready <-chan struct{}) {
	t.Helper()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("subscription never became ready")
	}
}

func expect(t *testing.T, got func() []string, want ...string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		g := got()
		if equal(g, want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("delivered %v, want %v", g, want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
