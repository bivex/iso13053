/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:26:50
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package eventbus

import (
	"context"
	"fmt"
	"sync"

	"github.com/your-org/iso13053/internal/domain/event"
)

// InMemoryEventBus is an in-memory implementation of EventBus
type InMemoryEventBus struct {
	mu       sync.RWMutex
	registry map[string][]event.EventHandler
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		registry: make(map[string][]event.EventHandler),
	}
}

// Publish publishes a domain event to all subscribed handlers
func (b *InMemoryEventBus) Publish(ctx context.Context, domainEvent event.DomainEvent) error {
	b.mu.RLock()
	handlers, ok := b.registry[domainEvent.EventType()]
	// Also check for wildcard handlers ("*")
	wildcardHandlers := b.registry["*"]
	b.mu.RUnlock()

	if !ok && len(wildcardHandlers) == 0 {
		return nil // No handlers, but that's okay
	}

	// Collect all handlers
	allHandlers := make([]event.EventHandler, 0, len(handlers)+len(wildcardHandlers))
	allHandlers = append(allHandlers, handlers...)
	allHandlers = append(allHandlers, wildcardHandlers...)

	// Execute handlers concurrently or sequentially?
	// For now, execute sequentially to maintain order
	for _, handler := range allHandlers {
		if err := handler.Handle(ctx, domainEvent); err != nil {
			// Log error but continue with other handlers
			fmt.Printf("Handler error for event %s: %v\n",
				domainEvent.EventType(), err)
		}
	}

	return nil
}

// PublishBatch publishes multiple events in order
func (b *InMemoryEventBus) PublishBatch(ctx context.Context, events []event.DomainEvent) error {
	for _, evt := range events {
		if err := b.Publish(ctx, evt); err != nil {
			return fmt.Errorf("error publishing event %s: %w", evt.EventID(), err)
		}
	}
	return nil
}

// Subscribe subscribes a handler to an event type
func (b *InMemoryEventBus) Subscribe(eventType string, handler event.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.registry[eventType] = append(b.registry[eventType], handler)
	return nil
}

// Unsubscribe removes a handler subscription
func (b *InMemoryEventBus) Unsubscribe(eventType string, handler event.EventHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers, ok := b.registry[eventType]
	if !ok {
		return fmt.Errorf("no handlers registered for event type: %s", eventType)
	}

	// Remove the handler
	for i, h := range handlers {
		if h == handler {
			b.registry[eventType] = append(handlers[:i], handlers[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("handler not found for event type: %s", eventType)
}

// Clear removes all subscriptions (useful for testing)
func (b *InMemoryEventBus) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.registry = make(map[string][]event.EventHandler)
}
