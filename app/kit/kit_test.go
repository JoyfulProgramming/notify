package kit_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"notify/app/events"
	"notify/app/kit"
	"notify/app/kit/bustest"
)

func TestMemoryBus(t *testing.T) {
	bustest.Run(t, func(*testing.T) kit.Bus { return kit.NewMemoryBus() })
}

func count(n int, _ events.Event) int { return n + 1 }

func newReadModel(t *testing.T, bus kit.Bus, m *kit.Monitor, name string, applyEvent func(int, events.Event) int) *kit.ReadModel[int] {
	t.Helper()
	v, err := kit.NewReadModel(context.Background(), kit.Deps{Name: name, Bus: bus, Monitor: m}, 0, applyEvent, events.ProjectCreated{})
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestBrokenReadModelFailsAlone(t *testing.T) {
	bus, monitor := kit.NewMemoryBus(), &kit.Monitor{}
	good := newReadModel(t, bus, monitor, "good", count)
	bad := newReadModel(t, bus, monitor, "bad", func(int, events.Event) int { panic("boom") })

	if err := bus.Publish(t.Context(), bustest.Created(1)); err != nil {
		t.Fatal(err)
	}

	if _, err := bad.Current(); err == nil {
		t.Error("panicking read model reports no error")
	}
	if n, err := good.Current(); err != nil || n != 1 {
		t.Errorf("other read model: got %d, %v", n, err)
	}
	if p := monitor.Problems(); len(p) != 1 || p["bad"] == nil {
		t.Errorf("problems = %v", p)
	}
}

func TestUndecodableEventStopsTheReadModel(t *testing.T) {
	bus := kit.NewMemoryBus()
	v := newReadModel(t, bus, nil, "x", count)
	bus.PublishRaw(kit.Record{Type: "ProjectCreated", Data: []byte(`{"projectId":""}`)})
	if _, err := v.Current(); err == nil {
		t.Fatal("no error")
	}
}

func TestFixedReadModelIsReadyAtOnce(t *testing.T) {
	v := kit.NewFixedReadModel("reference data")

	if state, err := v.Current(); err != nil || state != "reference data" {
		t.Errorf("got %q, %v", state, err)
	}
}

func TestCheckPattern(t *testing.T) {
	for _, ok := range []string{"GET /projects", "DELETE /projects/{projectId}", "GET /schedules/{scheduleId}/time-slots"} {
		if err := kit.CheckPattern(ok); err != nil {
			t.Error(err)
		}
	}
	for _, bad := range []string{"/projects", "GET /Projects", "GET /create_project", "GET /{id}", "GET /projects/", "GET /healthz", "TRACE /projects"} {
		if kit.CheckPattern(bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestRouterNamesBothOwnersOfAClash(t *testing.T) {
	r := kit.NewRouter()
	r.For("one").Handle("GET /projects", http.NotFoundHandler())
	r.For("two").Handle("GET /projects", http.NotFoundHandler())
	err := r.Err()
	if err == nil || !strings.Contains(err.Error(), "one") || !strings.Contains(err.Error(), "two") {
		t.Fatalf("err = %v", err)
	}
}
