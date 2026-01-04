# ADR-001: Architecture Pattern Selection

## Status
Accepted

## Context
We need to select an architecture pattern for the ISO 13053-2 Six Sigma SDK that:
- Supports complex business domain modeling (Six Sigma methodology)
- Separates business logic from infrastructure concerns
- Enables testability and maintainability
- Allows for multiple presentation interfaces (CLI, HTTP, gRPC)
- Supports future evolution and extension

## Decision
We will use the **Hexagonal Architecture (Ports and Adapters)** pattern combined with **Domain-Driven Design** principles.

### Key Architectural Elements

1. **Domain Layer** (Innermost)
   - Pure business logic
   - No external dependencies
   - Contains entities, value objects, aggregates, domain services
   - Defines repository interfaces (ports)

2. **Application Layer**
   - Orchestrates domain use cases
   - Coordinates domain services
   - Defines DTOs for external communication
   - Implements application services

3. **Infrastructure Layer** (Outermost)
   - Implements repository interfaces
   - Handles external services (databases, APIs)
   - Manages configuration, logging, metrics
   - Provides technical adapters

4. **Presentation Layer**
   - CLI interface
   - HTTP API handlers
   - Event handlers
   - Depends only on application layer

### Layer Dependency Rules

```
┌─────────────────────────────────────────────────────────┐
│                   Presentation Layer                    │  ← No dependencies from inner layers
└─────────────────────────────────────────────────────────┘
                          ↓ depends on
┌─────────────────────────────────────────────────────────┐
│                   Application Layer                     │
└─────────────────────────────────────────────────────────┘
                          ↓ depends on
┌─────────────────────────────────────────────────────────┐
│                     Domain Layer                        │  ← No dependencies
└─────────────────────────────────────────────────────────┘
                          ↓ implements
┌─────────────────────────────────────────────────────────┐
│                Infrastructure Layer                     │
└─────────────────────────────────────────────────────────┘
```

## Rationale

### Benefits

1. **Testability**
   - Domain layer can be tested in isolation
   - Easy to mock infrastructure dependencies
   - Fast unit tests without external systems

2. **Maintainability**
   - Clear separation of concerns
   - Business logic isolated from technical changes
   - Changes to infrastructure don't affect domain

3. **Flexibility**
   - Easy to add new presentation layers
   - Can swap infrastructure implementations
   - Supports multiple storage backends

4. **Domain-Centric**
   - Aligns with DDD principles
   - Business logic drives design
   - Ubiquitous language throughout

5. **Evolutionary**
   - Can start monolithic and split services later
   - Each layer evolves independently
   - Supports incremental refactoring

### Alternatives Considered

1. **Clean Architecture (Onion)**
   - Similar benefits but more complex layering
   - Hexagonal is more pragmatic for Go

2. **Traditional Layered Architecture**
   - Risk of anemic domain model
   - Tighter coupling between layers
   - Harder to test business logic

3. **Microservices from Start**
   - Overkill for initial SDK
   - Premature complexity
   - Can evolve from hexagonal monolith

4. **Event-Driven Architecture**
   - Good for some use cases but adds complexity
   - Can be added as infrastructure concern later

## Consequences

### Positive

- High test coverage possible
- Business logic remains pure and focused
- Easy to add new interfaces
- Infrastructure can be swapped without domain changes
- Clear dependency direction

### Negative

- More boilerplate initially
- Learning curve for team unfamiliar with pattern
- More files and directories
- Requires discipline to maintain layer separation

### Mitigations

- Use code generators for repetitive patterns
- Provide templates and examples
- Implement linters/checkers for layer violations
- Comprehensive documentation

## Implementation Notes

- Use Go interfaces for all ports
- Use dependency injection via constructors
- No cyclic dependencies between layers
- Use internal packages for layer enforcement
- Provide factory functions for common assemblies

## References

- [Hexagonal Architecture by Alistair Cockburn](https://alistair.cockburn.us/hexagonal-architecture/)
- [Domain-Driven Design by Eric Evans](https://domainlanguage.com/ddd/)
- [Go Clean Architecture by Dave Cheney](https://medium.com/@matryer/clean-architecture-in-go-a4b3b5c4d2e7)
- [Pragmatic Go Architecture](https://github.com/ardanlabs/gotraining/blob/master/topics/go/project/docs/02_project_layout.md)

## Related Decisions

- [ADR-002: CQRS Implementation](002-cqrs-implementation.md)
- [ADR-003: Event Sourcing](003-event-sourcing.md)
