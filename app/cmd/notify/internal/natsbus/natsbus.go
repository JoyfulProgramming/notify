// Package natsbus is the kit.Bus backed by a NATS JetStream server running
// inside this process. It is the only code that knows about NATS.
package natsbus

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"notify/app/events"
	"notify/app/kit"
)

const (
	stream  = "EVENTS"
	timeout = 10 * time.Second
)

// Config says where events are kept.
type Config struct {
	// Dir holds the event files. Losing it loses every event.
	Dir string
	// Listen is an optional host:port for tools on this machine. Empty means
	// no network port at all.
	Listen string
}

// Bus stores events in one file-backed stream with no expiry.
type Bus struct {
	server *server.Server // nil for a client of another process
	conn   *nats.Conn
	js     jetstream.JetStream
}

var _ kit.Bus = (*Bus)(nil)

// Start runs the embedded server and connects to it in memory.
func Start(ctx context.Context, cfg Config) (*Bus, error) {
	opts := &server.Options{
		JetStream: true,
		StoreDir:  cfg.Dir,
		// Flush every event to disk before acknowledging it.
		SyncAlways: true,
		DontListen: cfg.Listen == "",
		NoSigs:     true,
	}
	if cfg.Listen != "" {
		if err := setListen(opts, cfg.Listen); err != nil {
			return nil, err
		}
	}
	ns, err := server.NewServer(opts)
	if err != nil {
		return nil, fmt.Errorf("configuring nats: %w", err)
	}
	ns.Start()
	if !ns.ReadyForConnections(timeout) {
		ns.Shutdown()
		return nil, errors.New("nats server did not start (is the port or data directory in use?)")
	}

	b, err := connect("", nats.InProcessServer(ns))
	if err != nil {
		ns.Shutdown()
		return nil, err
	}
	b.server = ns
	_, err = b.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     stream,
		Subjects: []string{"events.>"},
		Storage:  jetstream.FileStorage,
	})
	if err != nil {
		b.Close()
		return nil, fmt.Errorf("creating the event stream: %w", err)
	}
	return b, nil
}

// Dial connects to a running app, to publish from a development tool.
func Dial(addr string) (*Bus, error) { return connect("nats://" + addr) }

func setListen(opts *server.Options, addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("nats address %q: %w", addr, err)
	}
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("nats address %q: only this machine may connect, as there is no password", addr)
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		return fmt.Errorf("nats address %q: %w", addr, err)
	}
	opts.Host, opts.Port = host, n
	return nil
}

func connect(url string, options ...nats.Option) (*Bus, error) {
	conn, err := nats.Connect(url, options...)
	if err != nil {
		return nil, fmt.Errorf("connecting to nats: %w", err)
	}
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &Bus{conn: conn, js: js}, nil
}

// Publish implements kit.Bus.
func (b *Bus) Publish(ctx context.Context, e events.Event) error {
	subject, data, err := kit.Encode(e)
	if err != nil {
		return err
	}
	if _, err := b.js.Publish(ctx, subject, data); err != nil {
		return fmt.Errorf("storing %s: %w", e.EventType(), err)
	}
	return nil
}

// Subscribe implements kit.Bus with an ordered consumer, which replays from
// the start of the stream and recreates itself if delivery is interrupted.
func (b *Bus) Subscribe(ctx context.Context, types []string, handle func(kit.Record)) (<-chan struct{}, error) {
	if len(types) == 0 {
		return nil, errors.New("subscribe: no event types")
	}
	subjects := make([]string, len(types))
	for i, t := range types {
		subjects[i] = "events.*." + t
	}
	consumer, err := b.js.OrderedConsumer(ctx, stream, jetstream.OrderedConsumerConfig{FilterSubjects: subjects})
	if err != nil {
		return nil, fmt.Errorf("subscribing: %w", err)
	}
	info, err := consumer.Info(ctx)
	if err != nil {
		return nil, fmt.Errorf("subscribing: %w", err)
	}

	ready := make(chan struct{})
	markReady := sync.OnceFunc(func() { close(ready) })
	if info.NumPending == 0 {
		markReady()
	}

	consuming, err := consumer.Consume(func(msg jetstream.Msg) {
		meta, err := msg.Metadata()
		if err != nil {
			return // not a JetStream message, so not an event
		}
		subject := msg.Subject()
		handle(kit.Record{Type: subject[strings.LastIndexByte(subject, '.')+1:], Data: msg.Data()})
		if meta.NumPending == 0 {
			markReady()
		}
	})
	if err != nil {
		return nil, fmt.Errorf("subscribing: %w", err)
	}
	context.AfterFunc(ctx, consuming.Stop)
	return ready, nil
}

// Close disconnects and, if this process runs the server, stops it cleanly.
func (b *Bus) Close() {
	b.conn.Close()
	if b.server != nil {
		b.server.Shutdown()
		b.server.WaitForShutdown()
	}
}
