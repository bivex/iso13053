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

package event

import (
	"context"
	"time"

	"github.com/your-org/iso13053/internal/domain/valueobject"
)

// DomainEvent represents an event that occurred in the domain
type DomainEvent interface {
	// EventID returns the unique identifier for this event instance
	EventID() string

	// AggregateID returns the ID of the aggregate that emitted this event
	AggregateID() valueobject.ID

	// AggregateType returns the type of the aggregate
	AggregateType() string

	// EventType returns the type of this event
	EventType() string

	// OccurredAt returns when this event occurred
	OccurredAt() time.Time

	// Version returns the version of the aggregate after this event
	Version() int

	// Data returns the event payload data
	Data() interface{}
}

// BaseEvent provides common event functionality
type BaseEvent struct {
	eventID       string
	aggregateID   valueobject.ID
	aggregateType string
	eventType     string
	occurredAt    time.Time
	version       int
	data          interface{}
}

// NewBaseEvent creates a new base event
func NewBaseEvent(eventID, aggregateID, aggregateType, eventType string,
	version int, data interface{}, occurredAt time.Time) BaseEvent {

	if eventID == "" {
		eventID = valueobject.NewID().String()
	}
	if occurredAt.IsZero() {
		occurredAt = time.Now()
	}

	return BaseEvent{
		eventID:       eventID,
		aggregateID:   valueobject.IDFromValue(aggregateID),
		aggregateType: aggregateType,
		eventType:     eventType,
		occurredAt:    occurredAt,
		version:       version,
		data:          data,
	}
}

// EventID returns the event ID
func (e BaseEvent) EventID() string {
	return e.eventID
}

// AggregateID returns the aggregate ID
func (e BaseEvent) AggregateID() valueobject.ID {
	return e.aggregateID
}

// AggregateType returns the aggregate type
func (e BaseEvent) AggregateType() string {
	return e.aggregateType
}

// EventType returns the event type
func (e BaseEvent) EventType() string {
	return e.eventType
}

// OccurredAt returns when the event occurred
func (e BaseEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// Version returns the aggregate version
func (e BaseEvent) Version() int {
	return e.version
}

// Data returns the event data
func (e BaseEvent) Data() interface{} {
	return e.data
}

// EventHandler defines the interface for handling domain events
type EventHandler interface {
	// Handle processes the domain event
	Handle(ctx context.Context, event DomainEvent) error

	// EventType returns the event type this handler can process
	EventType() string
}

// EventBus defines the interface for publishing and subscribing to events
type EventBus interface {
	// Publish publishes a domain event
	Publish(ctx context.Context, event DomainEvent) error

	// PublishBatch publishes multiple events
	PublishBatch(ctx context.Context, events []DomainEvent) error

	// Subscribe subscribes a handler to an event type
	Subscribe(eventType string, handler EventHandler) error

	// Unsubscribe removes a handler subscription
	Unsubscribe(eventType string, handler EventHandler) error
}

// EventStore defines the interface for persisting domain events
type EventStore interface {
	// Save stores events for an aggregate
	Save(ctx context.Context, aggregateID valueobject.ID,
		events []DomainEvent, expectedVersion int) error

	// Load retrieves events for an aggregate
	Load(ctx context.Context, aggregateID valueobject.ID,
		fromVersion int) ([]DomainEvent, error)

	// LoadLatest retrieves the latest events
	LoadLatest(ctx context.Context, aggregateID valueobject.ID) ([]DomainEvent, error)

	// LoadAll retrieves all events with optional filtering
	LoadAll(ctx context.Context, filter *EventFilter) ([]DomainEvent, error)
}

// EventFilter defines filtering options for event queries
type EventFilter struct {
	AggregateID   *valueobject.ID
	AggregateType *string
	EventType     *string
	From          time.Time
	To            time.Time
	Limit         int
}

// EventSourcedAggregate defines the interface for event-sourced aggregates
type EventSourcedAggregate interface {
	// ID returns the aggregate ID
	ID() valueobject.ID

	// Version returns the current aggregate version
	Version() int

	// LoadFromHistory reconstructs the aggregate from events
	LoadFromHistory(events []DomainEvent) error

	// PullUncommittedEvents returns new events that haven't been committed yet
	PullUncommittedEvents() []DomainEvent

	// MarkEventsAsCommitted marks events as committed
	MarkEventsAsCommitted()
}
