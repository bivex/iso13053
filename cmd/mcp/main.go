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
