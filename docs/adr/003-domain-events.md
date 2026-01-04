# ADR-003: Domain Events and Event Sourcing

## Status
Proposed

## Context
The Six Sigma methodology involves tracking process improvements over time:
- Projects progress through DMAIC phases
- Measurements are collected and analyzed
- Decisions are made based on data
- Changes need to be audited and reversible
- Reports need historical data and trend analysis

## Current Challenges

1. **Audit Trail**: Need complete history of all changes
2. **Replayability**: Ability to reconstruct state at any point
3. **Debugging**: Trace root cause of issues
4. **Reporting**: Generate reports based on historical data
5. **Integration**: Notify external systems of changes

## Decision
We will implement **Domain Events** throughout the domain and consider **Event Sourcing** for specific aggregates where it provides significant value.

### Domain Events Implementation

**All domain events will:**

1. Represent something that happened in the domain
2. Be immutable once created
3. Contain all relevant data
4. Have clear business meaning
5. Follow naming convention: `PastTense + Noun`

**Event Examples:**

```go
// Project lifecycle events
type ProjectCreatedEvent struct {
    ProjectID       ID
    Name            string
    Problem         string
    Goal            string
    Team            []TeamMember
    CreatedAt       time.Time
}

type CTQDefinedEvent struct {
    ProjectID       ID
    CTQID           ID
    Name            string
    Target          string
    UOM             string
    DefinedAt       time.Time
}

type PhaseTransitionedEvent struct {
    ProjectID       ID
    FromPhase       Phase
    ToPhase         Phase
    TransitionedBy  ID
    TransitionedAt   time.Time
}

// Measurement events
type MeasurementRecordedEvent struct {
    ProjectID       ID
    MeasurementID   ID
    Characteristic  string
    Value           float64
    RecordedAt      time.Time
}

type MeasurementValidatedEvent struct {
    ProjectID       ID
    MeasurementID   ID
    ValidationStatus ValidationStatus
    ValidatedAt     time.Time
}
```

### Event Sourcing Implementation

**We will apply Event Sourcing to:**

1. **Project Aggregate**
   - All state changes stored as events
   - Enables reconstruction at any point
   - Supports temporal queries

2. **Measurement Collection**
   - Track all measurements over time
   - Enable analysis of trends
   - Support data quality audits

**Structure:**

```go
// Event store interface
type EventStore interface {
    Save(ctx context.Context, aggregateID ID, events []DomainEvent, expectedVersion int) error
    Load(ctx context.Context, aggregateID ID, fromVersion int) ([]DomainEvent, error)
}

// Event-sourced aggregate
type EventSourcedAggregate interface {
    ID() ID
    Version() int
    LoadFromHistory(events []DomainEvent) error
    PullUncommittedEvents() []DomainEvent
    MarkEventsAsCommitted()
}
```

### Event Handling Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Domain Layer                          │
│  ┌─────────────────────────────────────────────────┐   │
│  │              Aggregates                          │   │
│  │  (emit events when state changes)               │   │
│  └─────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
                       ↓ emit
┌─────────────────────────────────────────────────────────┐
│              Event Bus (In-Memory)                      │
└─────────────────────────────────────────────────────────┘
                       ↓ dispatch
┌─────────────────────────────────────────────────────────┐
│              Event Handlers                            │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │Read Model    │  │External Sys  │  │Notifications │ │
│  │Sync          │  │Integration   │  │              │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
└─────────────────────────────────────────────────────────┘
                       ↓ persist
┌─────────────────────────────────────────────────────────┐
│              Event Store                               │
│  (persistent event log)                                │
└─────────────────────────────────────────────────────────┘
```

## Rationale

### Benefits of Domain Events

1. **Decoupling**
   - Components communicate via events
   - New handlers can be added without modifying producers
   - Loose coupling between aggregates

2. **Audit Trail**
   - Complete history of all changes
   - When, what, who, why for every change
   - Compliance and regulatory support

3. **Integration**
   - Easy to notify external systems
   - Asynchronous processing
   - Scalable communication

4. **Testing**
   - Events as first-class test artifacts
   - Easy to verify behavior
   - Replay scenarios

### Benefits of Event Sourcing

1. **Temporal Queries**
   - Query state at any point in time
   - Analyze trends and changes
   - Debug historical issues

2. **Replayability**
   - Rebuild state from events
   - Migrate data by replaying
   - Test with historical data

3. **Auditability**
   - Immutable event log
   - Complete change history
   - Non-repudiation

### When NOT to Use Event Sourcing

- Simple, stable aggregates
- Where snapshots are sufficient
- High write throughput requirements
- Complex event schemas evolve frequently

## Implementation Strategy

### Phase 1: Domain Events (Immediate)

1. Define all domain events
2. Implement event emission from aggregates
3. Create in-memory event bus
4. Implement initial handlers (read model sync, logging)

### Phase 2: Event Store (Near-term)

1. Implement event persistence
2. Add event replay capability
3. Implement concurrency control
4. Add event versioning

### Phase 3: Event Sourcing (Selectively)

1. Apply to Project aggregate
2. Apply to Measurement aggregate
3. Implement snapshots for performance
4. Add temporal query support

### Phase 4: Advanced Features (Future)

1. Event migration and evolution
2. Causal consistency
3. Distributed event sourcing
4. Event replay to other aggregates

## Code Structure

```
internal/
├── domain/
│   ├── event/
│   │   ├── event.go              # Base event interface
│   │   ├── event_bus.go          # Event bus interface
│   │   ├── project_events.go     # Project-related events
│   │   ├── measurement_events.go # Measurement-related events
│   │   └── analysis_events.go    # Analysis-related events
│   ├── aggregate/
│   │   ├── event_sourced.go      # Base event-sourced aggregate
│   │   ├── project.go            # Event-sourced project
│   │   └── measurement.go         # Event-sourced measurement
│   └── handler/
│       ├── handler.go            # Handler interface
│       ├── sync_handler.go       # Read model sync
│       ├── audit_handler.go      # Audit logging
│       └── notification_handler.go # Notifications
└── infrastructure/
    ├── eventstore/
    │   ├── event_store.go        # Event store interface
    │   ├── memory_store.go       # In-memory implementation
    │   ├── postgres_store.go     # PostgreSQL implementation
    │   └── snapshot_store.go     # Snapshot storage
    └── eventbus/
        ├── dispatcher.go          # Event dispatcher
        └── middleware.go          # Event handling middleware
```

## Event Schema Design

### Base Event Interface

```go
type DomainEvent interface {
    AggregateID() ID
    EventType() string
    OccurredAt() time.Time
    Version() int
    Data() interface{}
}
```

### Event Metadata

All events include:
- Event ID (unique)
- Aggregate ID
- Aggregate type
- Event type
- Occurred at timestamp
- Event version (for schema evolution)
- Correlation ID (for tracing)
- Causation ID (for event causality)

## Versioning and Migration

### Event Versioning

1. Each event type has a version
2. Events are immutable
3. New versions handled by upcasters
4. Backward compatibility maintained

### Migration Strategy

```go
type EventUpcaster interface {
    Upcast(event DomainEvent) (DomainEvent, error)
    Supports(eventType string, version int) bool
}

// Example: Upcast v1 to v2
type CTQDefinedV1ToV2Upcaster struct{}

func (u *CTQDefinedV1ToV2Upcaster) Upcast(event DomainEvent) (DomainEvent, error) {
    v1 := event.Data().(*CTQDefinedEventV1)
    v2 := &CTQDefinedEventV2{
        ProjectID:    v1.ProjectID,
        CTQID:        v1.CTQID,
        Name:         v1.Name,
        Target:       v1.Target,
        UOM:          v1.UOM,
        LowerSpec:    v1.LowerSpec, // New field
        UpperSpec:    v1.UpperSpec, // New field
        DefinedAt:    v1.DefinedAt,
    }
    return v2, nil
}
```

## Performance Considerations

### Snapshots

For aggregates with many events:
- Take snapshots at regular intervals (every 100 events)
- Store aggregate state at version N
- Load snapshot + events from N+1 to current
- Reduces replay time

### Caching

- Cache current aggregate state
- Cache recent events
- Cache projections
- TTL-based invalidation

### Event Store Optimization

- Batch writes for multiple events
- Index by aggregate ID and timestamp
- Partition by aggregate type or time
- Consider append-only storage (append-only logs)

## Error Handling

### Event Store Errors

1. **Concurrency Conflicts**
   - Use optimistic concurrency control
   - Return explicit conflict error
   - Allow client retry with correct version

2. **Event Serialization**
   - Use robust serialization (JSON, Protocol Buffers)
   - Validate events on deserialization
   - Log and alert on serialization errors

3. **Handler Failures**
   - One handler failure shouldn't stop others
   - Implement retry policies
   - Dead letter queue for failed events
   - Circuit breakers for failing handlers

## Security and Compliance

### Event Security

1. **Immutable Events**
   - Events cannot be modified
   - Event store append-only
   - Audit event access

2. **Access Control**
   - Event-level authorization
   - Event filtering based on permissions
   - Audit event consumption

3. **Data Privacy**
   - Sensitive data in events encrypted
   - GDPR compliance (right to be forgotten)
   - Event retention policies

## Monitoring and Observability

### Metrics

- Event production rate per type
- Event processing latency
- Handler success/failure rates
- Event store size and growth
- Replay duration

### Logging

- Event emission logs
- Handler execution logs
- Error and retry logs
- Event store access logs

### Tracing

- Distributed tracing across handlers
- Event correlation through workflow
- Causality tracking
- Performance profiling

## Testing Strategy

### Unit Tests

- Test event emission
- Test event handling logic
- Test event serialization
- Test upcasters

### Integration Tests

- Test event store operations
- Test event bus dispatch
- Test handler chains
- Test error scenarios

### Replay Tests

- Replay events to validate state
- Test with historical data
- Validate temporal queries
- Performance test with large event logs

## Rollback and Recovery

### Event Rollback

- Events are immutable; cannot be "rolled back"
- Create compensating events to undo changes
- Document compensating events in domain

### Disaster Recovery

- Regular event store backups
- Event store replication
- Point-in-time recovery
- Event store validation

## Success Criteria

- All state changes emit events
- Event store operations < 50ms p95
- Handler processing < 100ms p95
- 100% audit trail coverage
- 0% event loss in production
- Test coverage > 95%

## References

- [Domain Events by Martin Fowler](https://martinfowler.com/eaaDev/DomainEvent.html)
- [Event Sourcing by Martin Fowler](https://martinfowler.com/eaaDev/EventSourcing.html)
- [CQRS and Event Sourcing by Greg Young](https://www.youtube.com/watch?v=8JKjvY4etTY)
- [Event Sourcing Pattern by Microsoft](https://docs.microsoft.com/en-us/azure/architecture/patterns/event-sourcing)

## Related Decisions

- [ADR-001: Architecture Pattern Selection](001-architecture-pattern.md)
- [ADR-002: CQRS Implementation](002-cqrs-implementation.md)
