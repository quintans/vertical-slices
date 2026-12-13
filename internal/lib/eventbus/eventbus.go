package eventbus

import (
	"context"
	"uuid"
)

type Listener[T Event] func(context.Context, T) error
type EventListener func(context.Context, Event) error

type Event interface {
	Kind() string
	AggregateID() uuid.UUID
}

type Bus struct {
	listeners    map[string][]Listener[Event]
	evtListeners []EventListener
}

func New() *Bus {
	return &Bus{
		listeners:    make(map[string][]Listener[Event]),
		evtListeners: []EventListener{},
	}
}

// Listen registers an event listener for a specific event type
func (b *Bus) Listen[T Event](listener func(context.Context, T) error) {
	var zero T
	kind := zero.Kind()

	listeners := b.listeners[kind]
	if listeners == nil {
		listeners = []Listener[Event]{}
	}

	listeners = append(listeners, func(ctx context.Context, m Event) error {
		return listener(ctx, m.(T))
	})

	b.listeners[kind] = listeners
}

// ListenAll registers an event listener for all events
//
// For example, using the outbox pattern and serialize all events into a table
func (b *Bus) ListenAll(listener func(context.Context, Event) error) {
	b.evtListeners = append(b.evtListeners, listener)
}

func (b *Bus) Publish(ctx context.Context, msgs ...Event) error {
	for k := range msgs {
		for _, h := range b.evtListeners {
			if err := h(ctx, msgs[k]); err != nil {
				return err
			}
		}

		listeners := b.listeners[msgs[k].Kind()]

		for _, listener := range listeners {
			if err := listener(ctx, msgs[k]); err != nil {
				return err
			}
		}
	}

	return nil
}
