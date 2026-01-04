# ADR-002: CQRS Implementation

## Status
Accepted

## Context
The Six Sigma domain involves complex queries and commands with different performance and consistency requirements:
- **Commands**: Write operations that modify state (create project, update CTQs, add measurements)
- **Queries**: Read operations that retrieve state (get project status, calculate indicators, generate reports)
- **Performance Requirements**: Reports may need optimization different from transactional writes
- **Data Models**: Domain models for writes may be complex; read models may be denormalized

## Decision
We will implement **CQRS (Command Query Responsibility Segregation)** pattern selectively where it brings value.

### Implementation Scope

CQRS will be applied to:

1. **Project Management**
   - Commands: Create, update, transition phases
   - Queries: List, filter, aggregate statistics

2. **Measurements and Data Collection**
   - Commands: Record measurements, validate data
   - Queries: Statistical analysis, trend analysis

3. **Indicators and Calculations**
   - Commands: Update parameters, recalculate
   - Queries: Retrieve with caching, pre-aggregation

4. **Reports**
   - Commands: Generate, schedule
   - Queries: Retrieve generated reports

### Architecture

```
┌─────────────────────────────────────────────────────────┐
│                   Presentation Layer                    │
│  ┌──────────────┐           ┌──────────────┐            │
│  │  Commands    │           │   Queries    │            │
│  └──────────────┘           └──────────────┘            │
└─────────────────────────────────────────────────────────┘
         ↓                           ↓
┌─────────────────────────────────────────────────────────┐
│                   Application Layer                     │
│  ┌──────────────┐           ┌──────────────┐            │
│  │Command Handlers│         │Query Handlers │            │
│  └──────────────┘           └──────────────┘            │
└─────────────────────────────────────────────────────────┘
         ↓                           ↓
┌─────────────────────────────────────────────────────────┐
│                     Domain Layer                        │
│  ┌──────────────┐           ┌──────────────┐            │
│  │ Aggregates   │           │   Services   │            │
│  │ (Write Model)│           │ (Read Model) │            │
│  └──────────────┘           └──────────────┘            │
└─────────────────────────────────────────────────────────┘
         ↓                           ↓
┌─────────────────────────────────────────────────────────┐
│                Infrastructure Layer                     │
│  ┌──────────────┐           ┌──────────────┐            │
│  │ Command Repos │           │ Query Repos  │            │
│  └──────────────┘           └──────────────┘            │
└─────────────────────────────────────────────────────────┘
```

### Command Side

**Characteristics:**
- Domain-driven, uses rich domain model
- Ensures business rules and invariants
- Emits domain events
- Transactional consistency

**Examples:**
```go
type CreateProjectCommand struct {
    Name string
    Problem string
    Goal string
    CTQs []CTQDefinition
}

type CommandHandler interface {
    CreateProject(ctx context.Context, cmd CreateProjectCommand) (*Project, error)
    UpdateCTQ(ctx context.Context, projectID ID, ctq CTQ) error
    TransitionPhase(ctx context.Context, projectID ID, newPhase Phase) error
}
```

### Query Side

**Characteristics:**
- Data-driven, optimized for reads
- May use denormalized models
- May use caching
- Eventually consistent where appropriate

**Examples:**
```go
type GetProjectQuery struct {
    ProjectID ID
    IncludeMeasurements bool
}

type ListProjectsQuery struct {
    Phase Phase
    Status Status
    Page Pagination
}

type QueryHandler interface {
    GetProject(ctx context.Context, query GetProjectQuery) (*ProjectView, error)
    ListProjects(ctx context.Context, query ListProjectsQuery) ([]*ProjectView, error)
    GetProcessCapability(ctx context.Context, projectID ID) (*CapabilityMetrics, error)
}
```

## Rationale

### Benefits

1. **Performance Optimization**
   - Read models can be optimized independently
   - Complex queries can use specialized data structures
   - Caching strategies can be query-specific

2. **Separation of Concerns**
   - Write logic focuses on business rules
   - Read logic focuses on data retrieval
   - Easier to understand and maintain

3. **Scalability**
   - Read and write can scale independently
   - Different database backends for reads/writes if needed
   - Query optimization doesn't affect writes

4. **Flexibility**
   - Easy to add new query types
   - Can evolve read models independently
   - Supports multiple read model representations

### When NOT to Apply CQRS

- Simple CRUD operations
- Low traffic scenarios
- When data consistency is critical and eventuality is unacceptable
- When the domain model is already simple

## Implementation Guidelines

### 1. Domain-Driven Commands

- Commands represent intent
- Use command objects for all write operations
- Validate commands before domain invocation
- Return domain errors, not technical errors

### 2. Optimized Query Models

- Create dedicated read models (DTOs, views)
- Use projection for complex queries
- Consider materialized views for reports
- Implement caching where appropriate

### 3. Synchronization

- Use domain events to update read models
- Implement eventual consistency pattern
- Provide freshness guarantees where needed
- Consider immediate sync for critical data

### 4. Versioning

- Commands and queries versioned independently
- Backward compatibility for APIs
- Support multiple query versions
- Migration strategies for read models

### 5. Error Handling

- Commands return domain errors
- Queries return not found or data errors
- Clear distinction between business and technical errors

## Code Structure

```
internal/
├── application/
│   ├── command/          # Command handlers
│   │   ├── create_project.go
│   │   ├── transition_phase.go
│   │   └── add_measurement.go
│   └── query/            # Query handlers
│       ├── get_project.go
│       ├── list_projects.go
│       └── calculate_capability.go
├── domain/
│   ├── model/           # Write model (aggregates)
│   │   ├── project.go
│   │   └── measurement.go
│   ├── view/            # Read model (DTOs)
│   │   ├── project_view.go
│   │   └── metrics_view.go
│   └── port/
│       ├── command_repository.go
│       └── query_repository.go
└── infrastructure/
    ├── persistence/
    │   ├── command/      # Write storage
    │   └── query/        # Read storage
    └── projection/       # Event handlers updating read models
```

## Performance Considerations

1. **Write Path**
   - Keep writes fast
   - Minimal persistence overhead
   - Asynchronous event handling

2. **Read Path**
   - Use indexes appropriately
   - Implement caching layers
   - Consider read replicas

3. **Sync Latency**
   - Measure and monitor sync times
   - Provide freshness metadata
   - Allow immediate read-after-write for critical paths

## Monitoring and Observability

1. **Metrics**
   - Command execution time
   - Query execution time
   - Sync lag between read/write models
   - Cache hit rates

2. **Logging**
   - Command execution with context
   - Query performance
   - Sync errors
   - Business event logs

3. **Tracing**
   - Distributed tracing across layers
   - Request correlation
   - Event propagation tracking

## Risks and Mitigations

### Risk 1: Eventual Consistency
- **Impact**: Users may see stale data
- **Mitigation**: Provide freshness indicators, immediate sync for critical operations

### Risk 2: Complexity
- **Impact**: More code and moving parts
- **Mitigation**: Start simple, apply CQRS only where beneficial, provide clear patterns

### Risk 3: Duplication
- **Impact**: Data in multiple places
- **Mitigation**: Use events as source of truth, clear ownership rules

### Risk 4: Debugging
- **Impact**: Harder to trace data flow
- **Mitigation**: Comprehensive logging, tracing, and observability

## Success Criteria

- Write operations maintain business rules
- Read operations meet performance targets
- Sync latency < 100ms for critical operations
- Test coverage > 90% for all handlers
- Clear separation maintained in code reviews

## References

- [CQRS by Martin Fowler](https://martinfowler.com/bliki/CQRS.html)
- [CQRS Pattern by Microsoft](https://docs.microsoft.com/en-us/azure/architecture/patterns/cqrs)
- [CQRS Journey by Microsoft Patterns & Practices](https://www.microsoft.com/en-us/download/details.aspx?id=35857)

## Related Decisions

- [ADR-001: Architecture Pattern Selection](001-architecture-pattern.md)
- [ADR-003: Event Sourcing](003-event-sourcing.md)
