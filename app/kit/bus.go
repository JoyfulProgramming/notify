// Package kit is everything a slice may use besides the events: the bus, live
// views, routes and the page layout.
package kit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"notify/app/events"
)

// Record is one stored event as the bus holds it.
type Record struct {
	Type string
	Data []byte
}

// Bus is the only way slices talk to each other.
type Bus interface {
	// Publish stores a valid event. It returns once the event is durable.
	Publish(ctx context.Context, e events.Event) error

	// Subscribe calls handle for every stored event of the given types, oldest
	// first, and then for new ones, one at a time. The returned channel closes
	// once everything stored before the call has been handled. Delivery stops
	// when ctx is done.
	Subscribe(ctx context.Context, types []string, handle func(Record)) (<-chan struct{}, error)
}

// Encode validates an event and returns the subject and JSON to store.
func Encode(e events.Event) (subject string, data []byte, err error) {
	if err := e.Validate(); err != nil {
		return "", nil, err
	}
	data, err = json.Marshal(e)
	if err != nil {
		return "", nil, fmt.Errorf("encoding %s: %w", e.EventType(), err)
	}
	return "events." + e.Stream() + "." + e.EventType(), data, nil
}

// MemoryBus is an in-process Bus for slice tests. It delivers during Publish,
// so a test can assert straight afterwards.
type MemoryBus struct {
	mu         sync.Mutex
	log        []Record
	subs       []*memorySub
	delivering bool
}

type memorySub struct {
	ctx    context.Context
	types  map[string]bool
	handle func(Record)
	next   int
}

// NewMemoryBus returns an empty MemoryBus.
func NewMemoryBus() *MemoryBus { return &MemoryBus{} }

// Publish implements Bus.
func (b *MemoryBus) Publish(_ context.Context, e events.Event) error {
	_, data, err := Encode(e)
	if err != nil {
		return err
	}
	b.PublishRaw(Record{Type: e.EventType(), Data: data})
	return nil
}

// PublishRaw stores a record without checking it, to test bad data.
func (b *MemoryBus) PublishRaw(r Record) {
	b.mu.Lock()
	b.log = append(b.log, r)
	b.mu.Unlock()
	b.deliver()
}

// Subscribe implements Bus.
func (b *MemoryBus) Subscribe(ctx context.Context, types []string, handle func(Record)) (<-chan struct{}, error) {
	if len(types) == 0 {
		return nil, errors.New("subscribe: no event types")
	}
	s := &memorySub{ctx: ctx, types: map[string]bool{}, handle: handle}
	for _, t := range types {
		s.types[t] = true
	}
	b.mu.Lock()
	b.subs = append(b.subs, s)
	b.mu.Unlock()
	b.deliver()

	ready := make(chan struct{})
	close(ready)
	return ready, nil
}

// deliver hands out pending records. A handler that publishes does not
// recurse: the outer call picks the new record up.
func (b *MemoryBus) deliver() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.delivering {
		return
	}
	b.delivering = true
	defer func() { b.delivering = false }()

	for progressed := true; progressed; {
		progressed = false
		for _, s := range b.subs {
			if s.next >= len(b.log) || s.ctx.Err() != nil {
				continue
			}
			r := b.log[s.next]
			s.next++
			progressed = true
			if s.types[r.Type] {
				b.mu.Unlock()
				s.handle(r)
				b.mu.Lock()
			}
		}
	}
}
