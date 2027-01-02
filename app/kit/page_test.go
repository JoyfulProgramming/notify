package kit_test

import (
	"bufio"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"notify/app/kit"
	"notify/app/kit/bustest"
)

func TestLivePageStreamsEachChange(t *testing.T) {
	bus := kit.NewMemoryBus()
	readModel := newReadModel(t, bus, nil, "counter", count)
	server := httptest.NewServer(kit.LivePage(readModel, "Count", template.Must(template.New("").Parse(`count={{.}}`))))
	defer server.Close()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/counts", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Datastar-Request", "true")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if got := res.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("content type %q", got)
	}

	lines := make(chan string)
	go func() {
		for scanner := bufio.NewScanner(res.Body); scanner.Scan(); {
			lines <- scanner.Text()
		}
	}()
	await := func(want string) {
		t.Helper()
		timeout := time.After(5 * time.Second)
		for {
			select {
			case line := <-lines:
				if strings.Contains(line, want) {
					return
				}
			case <-timeout:
				t.Fatalf("stream never sent %q", want)
			}
		}
	}

	await(`<div id="view">count=0</div>`)
	if err := bus.Publish(t.Context(), bustest.Created(1)); err != nil {
		t.Fatal(err)
	}
	await(`<div id="view">count=1</div>`)
}
