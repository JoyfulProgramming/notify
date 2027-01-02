// Package kittest runs one slice on an in-memory bus for its tests.
package kittest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"notify/app/events"
	"notify/app/kit"
)

// Slice is a registered slice under test.
type Slice struct {
	t       *testing.T
	Bus     *kit.MemoryBus
	Router  *kit.Router
	Monitor *kit.Monitor
}

// Start registers a slice, failing the test on any error or bad route.
func Start(t *testing.T, register func(context.Context, kit.Deps) error) *Slice {
	t.Helper()
	s := &Slice{t: t, Bus: kit.NewMemoryBus(), Router: kit.NewRouter(), Monitor: &kit.Monitor{}}
	deps := kit.Deps{Name: "under-test", Bus: s.Bus, Routes: s.Router.For("under-test"), Monitor: s.Monitor}
	if err := register(t.Context(), deps); err != nil {
		t.Fatal(err)
	}
	if err := s.Router.Err(); err != nil {
		t.Fatal(err)
	}
	return s
}

// Given publishes events, as the history before a request.
func (s *Slice) Given(history ...events.Event) {
	s.t.Helper()
	for _, e := range history {
		if err := s.Bus.Publish(s.t.Context(), e); err != nil {
			s.t.Fatal(err)
		}
	}
}

// Get requests a page as a browser would.
func (s *Slice) Get(path string) (status int, body string) {
	w := httptest.NewRecorder()
	s.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w.Code, w.Body.String()
}
