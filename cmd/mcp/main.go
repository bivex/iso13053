/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:27:17
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/your-org/iso13053/internal/presentation/mcp"
)

func main() {
	// Create MCP server
	s := server.NewMCPServer(
		"iso13053-server",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithLogging(),
	)

	// Create Six Sigma MCP handler
	handler := mcp.NewSixSigmaHandler()

	// Register tools
	handler.RegisterTools(s)

	// Start the server
	fmt.Fprintf(os.Stderr, "Starting ISO 13053 MCP Server...\n")
	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
