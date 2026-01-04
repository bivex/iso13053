# Contributing to ISO 13053 Six Sigma SDK

Thank you for your interest in contributing to the ISO 13053 Six Sigma SDK!

## Development Setup

1. **Prerequisites**
   - Go 1.21 or later
   - Make (for build system)
   - Git

2. **Clone and Setup**
   ```bash
   git clone <repository-url>
   cd iso13053
   make deps
   ```

3. **Build**
   ```bash
   make build        # Build all binaries
   make build-cli    # Build CLI only
   make build-mcp    # Build MCP server only
   ```

4. **Test**
   ```bash
   make test              # Run all tests
   make test-coverage     # Run tests with coverage
   ```

5. **Code Quality**
   ```bash
   make fmt      # Format code
   make lint     # Run linters
   make vet      # Run go vet
   make check    # Run all checks
   ```

## Architecture

This project follows Clean Architecture principles:

```
┌─────────────────────────────────────────────────────────┐
│                   Presentation Layer                    │
│              (HTTP API, CLI, MCP Server)               │
└─────────────────────────────────────────────────────────┘
                          ↓ depends on
┌─────────────────────────────────────────────────────────┐
│                   Application Layer                     │
│            (Use Cases, DTOs, Services)                │
└─────────────────────────────────────────────────────────┘
                          ↓ depends on
┌─────────────────────────────────────────────────────────┐
│                     Domain Layer                        │
│        (Entities, VOs, Events, Services, Ports)       │
└─────────────────────────────────────────────────────────┘
                          ↓ implements
┌─────────────────────────────────────────────────────────┐
│                Infrastructure Layer                     │
│         (Repos, Adapters, Logging, Metrics, etc.)        │
└─────────────────────────────────────────────────────────┘
```

## Coding Standards

- Follow Go naming conventions
- Use meaningful variable and function names
- Add documentation comments for exported functions
- Write tests for new functionality
- Follow the existing code style

## Pull Request Process

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Commit Messages

Use clear, descriptive commit messages:

```
type(scope): description

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Code style changes
- `refactor`: Code refactoring
- `test`: Testing
- `chore`: Maintenance

## Testing

- Add unit tests for new functions
- Add integration tests for new features
- Ensure all tests pass before submitting PR
- Aim for good test coverage

## Documentation

- Update README.md for new features
- Add examples in `docs/examples/`
- Update GLOSSARY.md for new terms
- Document API changes

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
