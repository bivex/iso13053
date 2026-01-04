# ISO 13053 MCP Server

This MCP (Model Context Protocol) server provides AI assistants with access to Six Sigma project management functionality based on the ISO 13053-2 standard.

## Overview

The MCP server exposes tools for managing Six Sigma projects, including:

- **Project Management**: Create, retrieve, and list Six Sigma projects
- **CTQ Management**: Add and manage Critical-to-Quality characteristics
- **Team Management**: Add team members with RACI roles
- **SIPOC**: Set Supplier-Input-Process-Output-Customer diagrams
- **Measurements**: Record and retrieve measurement data
- **Analysis**: Perform statistical analysis and capability studies

## Building

```bash
make build-mcp
```

This creates `./bin/iso13053-mcp`.

## Running

```bash
make run-mcp
# or
./bin/iso13053-mcp
```

The server communicates via stdio using the MCP protocol.

## Available Tools

### Project Management

#### `create_project`
Creates a new Six Sigma project.

**Parameters:**
- `name` (string, required): Project name
- `problem` (string, required): Problem statement
- `goal` (string, required): Goal statement

#### `get_project`
Retrieves details of a specific project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)

#### `list_projects`
Lists projects with pagination.

**Parameters:**
- `limit` (number, optional): Maximum projects to return (default: 10)
- `offset` (number, optional): Number of projects to skip (default: 0)

## Integration with AI Assistants

This MCP server can be integrated with any MCP-compatible AI assistant, such as:

- Claude Desktop
- VS Code extensions
- Custom MCP clients

## Architecture

The MCP server is built on top of the existing ISO 13053 SDK with clean architecture:

- **Domain Layer**: Core business logic and entities
- **Application Layer**: Use cases and DTOs
- **Infrastructure Layer**: Persistence and external services
- **Presentation Layer**: MCP server implementation

## Data Storage

Currently uses in-memory storage. For production use, configure database persistence in the infrastructure layer.

## Development

The MCP server follows the same development practices as the main SDK:

```bash
# Run tests
make test

# Format code
make fmt

# Lint code
make lint

# Check everything
make check
```
