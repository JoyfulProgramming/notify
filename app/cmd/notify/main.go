// Command notify is the whole app: every slice and the event store.
//
//	notify                          serve
//	notify emit <EventType> <json>  publish an event to a running dev server
//
// Settings come from the environment:
//
//	NOTIFY_ADDR       web address (default 127.0.0.1:8080)
//	NOTIFY_DATA_DIR   where events are kept (default ./data)
//	NOTIFY_PASSWORD   required unless NOTIFY_ADDR is on this machine only
//	NOTIFY_NATS_ADDR  development only: a local port for "notify emit"
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notify/app/cmd/notify/internal/auth"
	"notify/app/cmd/notify/internal/natsbus"
	"notify/app/events"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch args := os.Args[1:]; {
	case len(args) == 0:
		err = serve(ctx)
	case len(args) == 3 && args[0] == "emit":
		err = emit(ctx, args[1], []byte(args[2]))
	default:
		err = errors.New("usage: notify [emit <EventType> <json>]")
	}
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func serve(ctx context.Context) error {
	addr := cmp.Or(os.Getenv("NOTIFY_ADDR"), "127.0.0.1:8080")
	password := os.Getenv("NOTIFY_PASSWORD")
	local, err := checkAccess(addr, password)
	if err != nil {
		return err
	}
	// Claim the port first, so a second copy stops before touching the data.
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	bus, err := natsbus.Start(ctx, natsbus.Config{
		Dir:    cmp.Or(os.Getenv("NOTIFY_DATA_DIR"), "data"),
		Listen: os.Getenv("NOTIFY_NATS_ADDR"),
	})
	if err != nil {
		return err
	}
	defer bus.Close()

	// requests is cancelled at shutdown, which ends the live streams.
	requests, endStreams := context.WithCancel(context.Background())
	defer endStreams()

	handler, err := newHandler(requests, bus, slog.Default())
	if err != nil {
		return err
	}
	if password != "" {
		handler = auth.New(password, !local).Wrap(handler)
	}

	server := &http.Server{
		// Other people's *.boxd.sh pages may count as the same site for
		// cookies, so writes from them are refused here.
		Handler:           http.NewCrossOriginProtection().Handler(handler),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return requests },
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	slog.Info("serving", "url", "http://"+listener.Addr().String())

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	endStreams()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}

func emit(ctx context.Context, eventType string, data []byte) error {
	event, err := events.Decode(eventType, data)
	if err != nil {
		return err
	}
	bus, err := natsbus.Dial(cmp.Or(os.Getenv("NOTIFY_NATS_ADDR"), "127.0.0.1:4222"))
	if err != nil {
		return err
	}
	defer bus.Close()
	if err := bus.Publish(ctx, event); err != nil {
		return err
	}
	fmt.Println("stored", eventType)
	return nil
}
