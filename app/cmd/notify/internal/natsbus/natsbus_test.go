package natsbus_test

import (
	"testing"
	"time"

	"notify/app/cmd/notify/internal/natsbus"
	"notify/app/kit"
	"notify/app/kit/bustest"
)

func start(t *testing.T, dir string) *natsbus.Bus {
	t.Helper()
	b, err := natsbus.Start(t.Context(), natsbus.Config{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBus(t *testing.T) {
	bustest.Run(t, func(t *testing.T) kit.Bus {
		b := start(t, t.TempDir())
		t.Cleanup(b.Close)
		return b
	})
}

func TestEventsSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	first := start(t, dir)
	for n := 1; n <= 3; n++ {
		if err := first.Publish(t.Context(), bustest.Created(n)); err != nil {
			t.Fatal(err)
		}
	}
	first.Close()

	second := start(t, dir)
	defer second.Close()
	got := make(chan string, 10)
	ready, err := second.Subscribe(t.Context(), []string{"ProjectCreated"}, func(r kit.Record) { got <- r.Type })
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("never ready")
	}
	if len(got) != 3 {
		t.Fatalf("replayed %d events, want 3", len(got))
	}
}

func TestRefusesANetworkAddress(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:4222", ":4222", "10.0.0.1:4222"} {
		if b, err := natsbus.Start(t.Context(), natsbus.Config{Dir: t.TempDir(), Listen: addr}); err == nil {
			b.Close()
			t.Errorf("listened on %s", addr)
		}
	}
}
