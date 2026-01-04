# ISO 13053 MCP Server

This MCP (Model Context Protocol) server provides AI assistants with access to Six Sigma project management functionality based on the ISO 13053-2 standard.

## Overview

The MCP server exposes comprehensive Six Sigma tools based on ISO 13053-2, including:

- **Project Management**: Create, retrieve, and list Six Sigma projects
- **CTQ Management**: Add and manage Critical-to-Quality characteristics
- **Team Management**: Add team members with RACI roles
- **SIPOC**: Set Supplier-Input-Process-Output-Customer diagrams
- **Measurement Tools**: Record and retrieve measurement data
- **Statistical Analysis**: Calculate process capability indicators (Cp, Cpk, PPM, DPMO, Z-value)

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

### CTQ Management

#### `add_ctq`
Adds a CTQ (Critical to Quality) characteristic to a project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)
- `name` (string, required): CTQ name
- `target` (string, required): Target value
- `uom` (string, required): Unit of measure
- `lower_spec` (number, optional): Lower specification limit
- `upper_spec` (number, optional): Upper specification limit

#### `list_ctqs`
Lists CTQs for a specific project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)

### Team Management

#### `add_team_member`
Adds a team member to a project with RACI roles.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)
- `name` (string, required): Team member name
- `role` (string, required): Team member role (Champion, BlackBelt, GreenBelt, TeamMember)
- `email` (string, optional): Team member email
- `department` (string, optional): Team member department

### SIPOC Management

#### `set_sipoc`
Sets SIPOC (Supplier-Input-Process-Output-Customer) for a project.

**Parameters:**
- `project_id` (string, required): Project ID (UUID)
- `suppliers` (array of strings, required): List of suppliers
- `inputs` (array of strings, required): List of inputs
- `process` (string, required): Process description
- `outputs` (array of strings, required): List of outputs
- `customers` (array of strings, required): List of customers

### Measurement Tools

#### `record_measurement`
Records a measurement for a CTQ characteristic.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `value` (number, required): Measurement value
- `uom` (string, optional): Unit of measure
- `notes` (string, optional): Measurement notes

#### `list_measurements`
Lists measurements for a CTQ characteristic.

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `limit` (number, optional): Maximum number of measurements to return (default: 50)

### Statistical Analysis

#### `calculate_indicators`
Calculates process capability indicators (Cp, Cpk, PPM, DPMO, Z-value).

**Parameters:**
- `ctq_name` (string, required): CTQ characteristic name
- `measurements` (array of numbers, required): List of measurement values
- `lower_spec` (number, optional): Lower specification limit
- `upper_spec` (number, optional): Upper specification limit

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
