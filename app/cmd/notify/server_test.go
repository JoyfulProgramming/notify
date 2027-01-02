package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"notify/app/cmd/notify/internal/auth"
	"notify/app/events"
	"notify/app/kit"
	"notify/app/kit/bustest"
)

const password = "correct horse battery"

// app is the real set of slices, behind the password, on an in-memory bus.
func app(t *testing.T) http.Handler {
	t.Helper()
	h, err := newHandler(t.Context(), kit.NewMemoryBus(), slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err) // includes route clashes and badly named routes
	}
	return auth.New(password, false).Wrap(h)
}

func do(h http.Handler, r *http.Request) *http.Response {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Result()
}

func get(h http.Handler, path string, cookies ...*http.Cookie) *http.Response {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	return do(h, r)
}

func signIn(h http.Handler, attempt string) *http.Response {
	r := httptest.NewRequest(http.MethodPost, "/sessions", strings.NewReader(url.Values{"password": {attempt}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return do(h, r)
}

func TestPagesNeedAPassword(t *testing.T) {
	h := app(t)

	if res := get(h, "/projects"); res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/sessions/new" {
		t.Errorf("anonymous: %d %q", res.StatusCode, res.Header.Get("Location"))
	}
	for _, path := range []string{"/healthz", "/assets/app.css", "/assets/pico.min.css", "/assets/datastar.js", "/sessions/new"} {
		if res := get(h, path); res.StatusCode != http.StatusOK {
			t.Errorf("%s: %d", path, res.StatusCode)
		}
	}
	if res := signIn(h, "wrong"); res.StatusCode != http.StatusUnauthorized || len(res.Cookies()) != 0 {
		t.Errorf("wrong password: %d, %v", res.StatusCode, res.Cookies())
	}
	forged := &http.Cookie{Name: "notify_session", Value: "9999999999.00"}
	if res := get(h, "/projects", forged); res.StatusCode != http.StatusSeeOther {
		t.Errorf("forged cookie: %d", res.StatusCode)
	}

	res := signIn(h, password)
	if res.StatusCode != http.StatusSeeOther || len(res.Cookies()) != 1 {
		t.Fatalf("sign in: %d, %v", res.StatusCode, res.Cookies())
	}
	page := get(h, "/projects", res.Cookies()...)
	body, _ := io.ReadAll(page.Body)
	if page.StatusCode != http.StatusOK || !strings.Contains(string(body), `data-testid="no-projects"`) {
		t.Errorf("signed in: %d %s", page.StatusCode, body)
	}
}

func TestCheckAccess(t *testing.T) {
	for _, c := range []struct {
		addr, password string
		allowed        bool
	}{
		{"127.0.0.1:8080", "", true},
		{"localhost:8080", "", true},
		{":8080", "", false},
		{"0.0.0.0:8080", "short", false},
		{"0.0.0.0:8080", password, true},
	} {
		if _, err := checkAccess(c.addr, c.password); (err == nil) != c.allowed {
			t.Errorf("checkAccess(%q, %q) = %v", c.addr, c.password, err)
		}
	}
}

func TestOneBrokenSliceLeavesTheRestServing(t *testing.T) {
	real := registeredSlices
	t.Cleanup(func() { registeredSlices = real })
	registeredSlices = append(real[:len(real):len(real)], slice{"broken", func(ctx context.Context, d kit.Deps) error {
		_, err := kit.NewReadModel(ctx, d, 0, func(int, events.Event) int { panic("boom") }, events.ProjectCreated{})
		return err
	}})

	bus := kit.NewMemoryBus()
	h, err := newHandler(t.Context(), bus, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Publish(t.Context(), bustest.Created(1)); err != nil {
		t.Fatal(err)
	}

	health := get(h, "/healthz")
	body, _ := io.ReadAll(health.Body)
	if health.StatusCode != http.StatusServiceUnavailable || strings.TrimSpace(string(body)) != "unhealthy: broken" {
		t.Errorf("health: %d %q", health.StatusCode, body)
	}
	if res := get(h, "/projects"); res.StatusCode != http.StatusOK {
		t.Errorf("projects: %d", res.StatusCode)
	}
}
