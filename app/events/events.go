// Package events is the shared language of the app: one struct per event on
// the board, with the board's JSON field names. Slices are coupled to these and
// to nothing else of each other.
//
// To add an event, add a struct in a file for its stream and register it there.
package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Event is a fact that has happened. Implementations are plain values.
type Event interface {
	// EventType is the board's event name, such as "ProjectCreated".
	EventType() string
	// Stream groups related events, such as "project".
	Stream() string
	// Validate reports whether the event carries everything the board says it must.
	Validate() error
}

var decoders = map[string]func([]byte) (Event, error){}

func register[E Event]() {
	var zero E
	decoders[zero.EventType()] = func(data []byte) (Event, error) {
		var e E
		if err := json.Unmarshal(data, &e); err != nil {
			return nil, fmt.Errorf("%s: %w", zero.EventType(), err)
		}
		if err := e.Validate(); err != nil {
			return nil, err
		}
		return e, nil
	}
}

// Decode turns stored JSON back into a valid event.
func Decode(eventType string, data []byte) (Event, error) {
	decode, ok := decoders[eventType]
	if !ok {
		return nil, fmt.Errorf("unknown event type %q", eventType)
	}
	return decode(data)
}

type field struct {
	name    string
	missing bool
}

func required(eventType string, fields ...field) error {
	var missing []string
	for _, f := range fields {
		if f.missing {
			missing = append(missing, f.name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return errors.New(eventType + ": missing " + strings.Join(missing, ", "))
}
