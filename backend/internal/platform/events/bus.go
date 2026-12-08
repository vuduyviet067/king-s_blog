// Package events provides a minimal synchronous in-process event bus.
//
// Modules publish domain events here instead of calling each other directly.
// Handlers run synchronously in registration order on the publisher's goroutine,
// so a handler error is returned to the publisher. If a module ever moves to a
// separate service, this is the seam to replace with a message broker.
package events

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Event is any domain event. Name must be stable, e.g. "blog.post_published".
type Event interface {
	EventName() string
}

// Handler reacts to an event.
type Handler func(ctx context.Context, e Event) error

// Bus dispatches events to subscribed handlers.
type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

// NewBus returns an empty bus.
func NewBus() *Bus {
	return &Bus{handlers: make(map[string][]Handler)}
}

// Subscribe registers h for events with the given name. Call during wiring only.
func (b *Bus) Subscribe(name string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[name] = append(b.handlers[name], h)
}

// Publish delivers e to every handler subscribed to its name. All handlers run;
// their errors are joined and returned.
func (b *Bus) Publish(ctx context.Context, e Event) error {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers[e.EventName()]...)
	b.mu.RUnlock()

	var errs []error
	for _, h := range hs {
		if err := h(ctx, e); err != nil {
			errs = append(errs, fmt.Errorf("handle %s: %w", e.EventName(), err))
		}
	}
	return errors.Join(errs...)
}
