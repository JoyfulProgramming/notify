package kit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"notify/app/events"
)

// ErrCatchingUp means a read model has not yet replayed the stored events.
var ErrCatchingUp = errors.New("read model is still catching up")

// ReadModel is a slice's state. One made from events lives in memory and is
// rebuilt from the bus at every start.
type ReadModel[T any] struct {
	ready <-chan struct{}

	mu       sync.RWMutex
	state    T
	err      error
	watchers map[chan struct{}]struct{}
}

// NewReadModel subscribes to the given event types and applies them, in order, to
// initial. applyEvent must not change the state it is given; it returns a new
// one, because readers may still hold the old value.
//
// If an event cannot be decoded, or applyEvent panics, the read model stops and
// reports the error from then on. Other slices are unaffected.
func NewReadModel[T any](ctx context.Context, d Deps, initial T, applyEvent func(T, events.Event) T, types ...events.Event) (*ReadModel[T], error) {
	v := &ReadModel[T]{state: initial, watchers: map[chan struct{}]struct{}{}}
	names := make([]string, len(types))
	for i, t := range types {
		names[i] = t.Type()
	}
	ready, err := d.Bus.Subscribe(ctx, names, func(r Record) {
		if err := v.apply(r, applyEvent); err != nil {
			d.logger().Error("read model stopped", "error", err)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("subscribing to %v: %w", names, err)
	}
	v.ready = ready
	d.Monitor.watch(d.Name, func() error {
		_, err := v.Current()
		return err
	})
	return v, nil
}

// NewFixedReadModel holds reference data that no event changes. It is ready at once.
func NewFixedReadModel[T any](state T) *ReadModel[T] {
	ready := make(chan struct{})
	close(ready)
	return &ReadModel[T]{ready: ready, state: state, watchers: map[chan struct{}]struct{}{}}
}

func (v *ReadModel[T]) apply(r Record, applyEvent func(T, events.Event) T) (failure error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.err != nil {
		return nil
	}
	defer func() {
		if p := recover(); p != nil {
			failure = fmt.Errorf("applying %s panicked: %v", r.Type, p)
			v.err = failure
		}
		v.notify()
	}()

	e, err := events.Decode(r.Type, r.Data)
	if err != nil {
		v.err = err
		return err
	}
	v.state = applyEvent(v.state, e)
	return nil
}

func (v *ReadModel[T]) notify() {
	for ch := range v.watchers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// Current returns the state, or why it cannot be trusted.
func (v *ReadModel[T]) Current() (T, error) {
	var zero T
	select {
	case <-v.ready:
	default:
		return zero, ErrCatchingUp
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	if v.err != nil {
		return zero, v.err
	}
	return v.state, nil
}

// Watch signals after the state changes. Call stop when finished.
func (v *ReadModel[T]) Watch() (changed <-chan struct{}, stop func()) {
	ch := make(chan struct{}, 1)
	v.mu.Lock()
	v.watchers[ch] = struct{}{}
	v.mu.Unlock()
	return ch, func() {
		v.mu.Lock()
		delete(v.watchers, ch)
		v.mu.Unlock()
	}
}

// Deps is what the app hands a slice when registering it.
type Deps struct {
	// Name is the slice's folder name.
	Name    string
	Bus     Bus
	Routes  Routes
	Log     *slog.Logger
	Monitor *Monitor
}

func (d Deps) logger() *slog.Logger {
	if d.Log != nil {
		return d.Log
	}
	return slog.Default()
}

// Monitor collects the health of every read model. A nil Monitor ignores them.
type Monitor struct {
	mu     sync.Mutex
	checks []check
}

type check struct {
	slice string
	err   func() error
}

func (m *Monitor) watch(slice string, err func() error) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checks = append(m.checks, check{slice, err})
}

// Problems returns the error of each unhealthy slice, by name.
func (m *Monitor) Problems() map[string]error {
	m.mu.Lock()
	checks := append([]check(nil), m.checks...)
	m.mu.Unlock()

	problems := map[string]error{}
	for _, c := range checks {
		if err := c.err(); err != nil {
			problems[c.slice] = err
		}
	}
	return problems
}
