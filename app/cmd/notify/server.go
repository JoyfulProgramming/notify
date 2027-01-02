package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"slices"
	"strings"

	"notify/app/kit"
)

type slice struct {
	name     string
	register func(context.Context, kit.Deps) error
}

// home is where "/" leads until a slice claims something better.
const home = "/projects"

const minPassword = 16

// newHandler registers every slice and returns the app's routes, without
// authentication.
func newHandler(ctx context.Context, bus kit.Bus, log *slog.Logger) (http.Handler, error) {
	router, monitor := kit.NewRouter(), &kit.Monitor{}
	for _, s := range registeredSlices {
		deps := kit.Deps{
			Name: s.name, Bus: bus, Routes: router.For(s.name),
			Log: log.With("slice", s.name), Monitor: monitor,
		}
		if err := s.register(ctx, deps); err != nil {
			return nil, fmt.Errorf("registering %s: %w", s.name, err)
		}
	}
	if err := router.Err(); err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("/", router)
	mux.Handle("GET /{$}", http.RedirectHandler(home, http.StatusSeeOther))
	mux.Handle("GET /assets/", kit.Assets())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		problems := monitor.Problems()
		if len(problems) == 0 {
			fmt.Fprintln(w, "ok")
			return
		}
		// Name the slices only: the errors may quote event data.
		http.Error(w, "unhealthy: "+strings.Join(slices.Sorted(maps.Keys(problems)), ", "), http.StatusServiceUnavailable)
	})
	return mux, nil
}

// checkAccess decides whether the app may serve on addr with this password.
// Without one it may only serve this machine.
func checkAccess(addr, password string) (local bool, err error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false, fmt.Errorf("address %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	local = host == "localhost" || (ip != nil && ip.IsLoopback())
	if !local && len(password) < minPassword {
		return false, errors.New("NOTIFY_PASSWORD of at least 16 characters is required unless the app listens only on this machine")
	}
	return local, nil
}
