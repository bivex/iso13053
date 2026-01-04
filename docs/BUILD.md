# Build and Development Guide

This guide explains how to build, test, and develop the ISO 13053-2 SDK.

## Prerequisites

- Go 1.21 or later
- Make (for build automation)

## Directory Structure

```
iso13053/
├── cmd/                         # Application entry points
│   └── cli/
│       └── main.go          # CLI application
├── internal/
│   ├── application/              # Application layer
│   │   ├── dto/             # Data Transfer Objects
│   │   └── usecase/          # Use cases
│   ├── domain/                # Domain layer
│   │   ├── entity/           # Domain entities
│   │   ├── error/            # Domain errors
│   │   ├── event/            # Domain events
│   │   ├── handler/          # Event handlers
│   │   ├── port/             # Repository interfaces
│   │   └── valueobject/      # Value objects
│   ├── infrastructure/          # Infrastructure layer
│   │   ├── eventbus/         # Event bus implementation
│   │   ├── persistence/       # Data persistence
│   │   ├── logger/           # Logging
│   │   └── metrics/          # Metrics collection
│   └── presentation/           # Presentation layer
│       ├── http/             # HTTP API handlers
│       └── cli/              # CLI interface
├── docs/
│   ├── adr/                 # Architecture Decision Records
│   └── examples/            # Usage examples
├── pkg/                         # Public API (to be created)
├── go.mod
├── go.sum
└── README.md
```

## Building the Project

### Build CLI Application

```bash
# Build all binaries
make build

# Build specific component
make build-cli

# Build with version info
make build VERSION=1.0.0
```

### Build Output

Binaries are created in `./bin/` directory:
- `iso13053` - CLI application

## Running the Application

### CLI

```bash
# Run CLI
./bin/iso13053 --help

# Create a project
./bin/iso13053 project create \
  --name "My Project" \
  --problem "High defect rate" \
  --goal "Reduce defects by 50%"

# List projects
./bin/iso13053 project list

# Get project details
./bin/iso13053 project get <project-id>
```

## Development

### Installing Dependencies

```bash
# Download and install all dependencies
go mod download

# Tidy dependencies
go mod tidy

# Verify dependencies
go mod verify
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/domain/...

# Run tests with verbose output
go test -v ./...

# Run tests with race detection
go test -race ./...
```

### Linting

```bash
# Run gofmt
go fmt ./...

# Run golint
golint ./...

# Run staticcheck
staticcheck ./...

# Run vet
go vet ./...
```

## Architecture Overview

### Hexagonal (Ports and Adapters) Pattern

```
┌─────────────────────────────────────────┐
│         Presentation Layer          │
│    (HTTP API, CLI, gRPC)        │
└─────────────────────────────────────────┘
                  ↓ depends on
┌─────────────────────────────────────────┐
│        Application Layer           │
│  (Use Cases, DTOs, Services)     │
└─────────────────────────────────────────┘
                  ↓ depends on
┌─────────────────────────────────────────┐
│          Domain Layer              │
│  (Entities, VOs, Events, Ports)  │
└─────────────────────────────────────────┘
                  ↓ implements
┌─────────────────────────────────────────┐
│       Infrastructure Layer         │
│  (Repos, Adapters, Logging, etc.) │
└─────────────────────────────────────────┘
```

### Key Design Principles

1. **Dependency Inversion**: High-level code depends on abstractions (ports)
2. **Single Responsibility**: Each component has one clear purpose
3. **Open/Closed Principle**: Extend via new implementations
4. **Interface Segregation**: Small, focused interfaces
5. **Domain-Driven Design**: Business logic drives the design

### Layer Dependencies

- **Presentation** → Application
- **Application** → Domain, Infrastructure interfaces
- **Domain** → No dependencies (pure business logic)
- **Infrastructure** → Domain ports (implements interfaces)

## Adding New Features

### 1. Add Domain Logic

Create domain entities/value objects in `internal/domain/entity/` or `internal/domain/valueobject/`:

```go
package entity

type NewFeature struct {
	id    ID
	name   string
	config Config
}

func NewNewFeature(name string, config Config) (*NewFeature, error) {
	// Validation logic
	if name == "" {
		return nil, errors.New("name is required")
	}
	return &NewFeature{
		id:     NewID(),
		name:   name,
		config: config,
	}, nil
}
```

### 2. Define Repository Port

Add interface in `internal/domain/port/repository.go`:

```go
type NewFeatureRepository interface {
	Save(ctx context.Context, feature *NewFeature) error
	FindByID(ctx context.Context, id ID) (*NewFeature, error)
	List(ctx context.Context) ([]*NewFeature, error)
}
```

### 3. Create Use Case

Add use case in `internal/application/usecase/`:

```go
type NewFeatureService struct {
	repo NewFeatureRepository
}

func NewNewFeatureService(repo NewFeatureRepository) *NewFeatureService {
	return &NewFeatureService{repo: repo}
}

func (s *NewFeatureService) CreateFeature(ctx context.Context, req CreateFeatureRequest) (*FeatureResponse, error) {
	// Business logic
	feature := entity.NewNewFeature(req.Name, req.Config)

	// Persist
	if err := s.repo.Save(ctx, feature); err != nil {
		return nil, err
	}

	return &FeatureResponse{ID: feature.ID()}, nil
}
```

### 4. Implement Repository

Create implementation in `internal/infrastructure/persistence/`:

```go
type InMemoryNewFeatureRepository struct {
	mu       sync.RWMutex
	features map[ID]*NewFeature
}

func NewInMemoryNewFeatureRepository() *InMemoryNewFeatureRepository {
	return &InMemoryNewFeatureRepository{
		features: make(map[ID]*NewFeature),
	}
}

func (r *InMemoryNewFeatureRepository) Save(ctx context.Context, feature *NewFeature) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.features[feature.ID] = feature
	return nil
}
```

### 5. Add Presentation Layer

Add HTTP handler or CLI command in `internal/presentation/`:

```go
func (h *HTTPHandler) CreateFeature(w http.ResponseWriter, r *http.Request) {
	var req CreateFeatureRequest
	json.NewDecoder(r.Body).Decode(&req)

	feature, err := h.featureService.CreateFeature(r.Context(), req)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.sendJSON(w, http.StatusCreated, feature)
}
```

## Testing

### Unit Tests

Test domain logic in isolation:

```go
func TestNewFeature_ValidationError(t *testing.T) {
	_, err := entity.NewNewFeature("", Config{})
	assert.Error(t, err)
}
```

### Integration Tests

Test use cases with in-memory repositories:

```go
func TestFeatureService_Create(t *testing.T) {
	repo := NewInMemoryNewFeatureRepository()
	service := NewNewFeatureService(repo)

	req := CreateFeatureRequest{Name: "Test"}
	feature, err := service.CreateFeature(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, feature)
}
```

## Configuration

The SDK uses environment variables for configuration:

- `LOG_LEVEL`: Debug, Info, Warn, Error (default: Info)
- `METRICS_ENABLED`: true/false (default: true)
- `STORAGE_BACKEND`: memory, postgresql (default: memory)

## Troubleshooting

### Common Issues

**Import errors**: Run `go mod tidy` to fix import paths

**Test failures**: Check that all dependencies are installed with `go mod download`

**Build errors**: Ensure Go version is 1.21 or later

### Debug Mode

Enable debug logging:

```bash
export LOG_LEVEL=DEBUG
./bin/iso13053 project create ...
```

## Contributing

1. Create feature branch
2. Add tests for new functionality
3. Ensure all tests pass
4. Update documentation
5. Submit pull request

## References

- [README.md](../README.md) - Main project documentation
- [GLOSSARY.md](../GLOSSARY.md) - Domain terminology
- [ADR Directory](./adr/) - Architecture decisions
- [Examples](./examples/) - Usage examples
