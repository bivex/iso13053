package main

import (
	"fmt"
	"os"

	"github.com/your-org/iso13053/internal/presentation/cli"
)

func main() {
	// Create CLI application
	app := cli.NewCLI()

	// Execute CLI
	if err := app.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
