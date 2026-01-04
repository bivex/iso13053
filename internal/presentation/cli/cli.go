/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:26:50
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/application/usecase"
	"github.com/your-org/iso13053/internal/domain/handler"
	"github.com/your-org/iso13053/internal/infrastructure/eventbus"
	"github.com/your-org/iso13053/internal/infrastructure/persistence"
)

// CLI represents the command-line interface
type CLI struct {
	rootCmd        *cobra.Command
	projectService *usecase.ProjectService
	eventBus       *eventbus.InMemoryEventBus
}

// NewCLI creates a new CLI instance
func NewCLI() *CLI {
	// Create dependencies
	projectRepo := persistence.NewInMemoryProjectRepository()
	queryRepo := persistence.NewInMemoryProjectQueryRepository()
	eventBus := eventbus.NewInMemoryEventBus()

	// Create event handlers
	logger := handler.NewConsoleLogger()
	loggingHandler := handler.NewLoggingEventHandler(logger)
	readModelHandler := handler.NewReadModelSyncHandler(logger)
	notificationHandler := handler.NewNotificationEventHandler(logger)

	// Register handlers
	eventBus.Subscribe("*", loggingHandler)
	eventBus.Subscribe("*", readModelHandler)
	eventBus.Subscribe("*", notificationHandler)

	// Create application service
	projectService := usecase.NewProjectService(projectRepo, queryRepo, eventBus)

	cli := &CLI{
		projectService: projectService,
		eventBus:       eventBus,
	}

	// Create root command
	cli.rootCmd = &cobra.Command{
		Use:   "iso13053",
		Short: "ISO 13053-2 Six Sigma SDK CLI",
		Long:  `Command-line interface for the ISO 13053-2 Six Sigma SDK. Provides tools for process improvement using the DMAIC methodology.`,
	}

	// Add subcommands
	cli.addProjectCommands()

	return cli
}

// addProjectCommands adds project-related commands
func (c *CLI) addProjectCommands() {
	// Project create command
	createCmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new Six Sigma project",
		Long:  `Create a new Six Sigma improvement project with DMAIC methodology.`,
		Run:   c.createProject,
	}
	createCmd.Flags().StringP("name", "n", "", "Project name")
	createCmd.Flags().StringP("problem", "p", "", "Problem statement")
	createCmd.Flags().StringP("goal", "g", "", "Project goal")
	createCmd.MarkFlagRequired("name")
	createCmd.MarkFlagRequired("problem")
	createCmd.MarkFlagRequired("goal")

	// Project list command
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all projects",
		Long:  `List all Six Sigma projects with optional filtering.`,
		Run:   c.listProjects,
	}
	listCmd.Flags().StringP("phase", "P", "", "Filter by DMAIC phase")

	// Project get command
	getCmd := &cobra.Command{
		Use:   "get [project-id]",
		Short: "Get a project by ID",
		Long:  `Retrieve detailed information about a specific project.`,
		Args:  cobra.ExactArgs(1),
		Run:   c.getProject,
	}

	// Project team command
	teamCmd := &cobra.Command{
		Use:   "team [project-id]",
		Short: "Manage project team",
		Long:  `Add team members to a project with RACI roles.`,
		Args:  cobra.ExactArgs(1),
		Run:   c.addTeamMember,
	}
	teamCmd.Flags().StringP("name", "n", "", "Team member name")
	teamCmd.Flags().StringP("role", "r", "", "Role (e.g., Black Belt, Green Belt)")
	teamCmd.Flags().StringP("raci", "R", "", "RACI role (RESPONSIBLE, ACCOUNTABLE, CONSULTED, INFORMED)")
	teamCmd.MarkFlagRequired("name")
	teamCmd.MarkFlagRequired("role")
	teamCmd.MarkFlagRequired("raci")

	// Project CTQ command
	ctqCmd := &cobra.Command{
		Use:   "ctq [project-id]",
		Short: "Manage CTQ characteristics",
		Long:  `Add Critical-to-Quality characteristics to a project.`,
		Args:  cobra.ExactArgs(1),
		Run:   c.addCTQ,
	}
	ctqCmd.Flags().StringP("name", "n", "", "CTQ name")
	ctqCmd.Flags().StringP("target", "t", "", "Target value")
	ctqCmd.Flags().StringP("uom", "u", "", "Unit of measure")
	ctqCmd.Flags().Float64P("lower", "l", 0, "Lower specification limit (optional)")
	ctqCmd.Flags().Float64P("upper", "U", 0, "Upper specification limit (optional)")
	ctqCmd.MarkFlagRequired("name")
	ctqCmd.MarkFlagRequired("target")
	ctqCmd.MarkFlagRequired("uom")

	// Project SIPOC command
	sipocCmd := &cobra.Command{
		Use:   "sipoc [project-id]",
		Short: "Set SIPOC diagram",
		Long:  `Define the SIPOC (Suppliers-Inputs-Process-Outputs-Customers) for a project.`,
		Args:  cobra.ExactArgs(1),
		Run:   c.setSIPOC,
	}
	sipocCmd.Flags().StringSliceP("suppliers", "s", []string{}, "Suppliers")
	sipocCmd.Flags().StringSliceP("inputs", "i", []string{}, "Inputs")
	sipocCmd.Flags().StringP("process", "p", "", "Process description")
	sipocCmd.Flags().StringSliceP("outputs", "o", []string{}, "Outputs")
	sipocCmd.Flags().StringSliceP("customers", "c", []string{}, "Customers")
	sipocCmd.MarkFlagRequired("process")

	// Project command (parent)
	projectCmd := &cobra.Command{
		Use:   "project",
		Short: "Manage Six Sigma projects",
		Long:  `Commands for managing Six Sigma improvement projects.`,
	}
	projectCmd.AddCommand(createCmd, listCmd, getCmd, teamCmd, ctqCmd, sipocCmd)

	c.rootCmd.AddCommand(projectCmd)
}

// createProject creates a new project
func (c *CLI) createProject(cmd *cobra.Command, args []string) {
	name, _ := cmd.Flags().GetString("name")
	problem, _ := cmd.Flags().GetString("problem")
	goal, _ := cmd.Flags().GetString("goal")

	req := dto.CreateProjectRequest{
		Name:    name,
		Problem: problem,
		Goal:    goal,
	}

	ctx := context.Background()
	project, err := c.projectService.CreateProject(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating project: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Project created successfully!\n")
	fmt.Printf("  ID:      %s\n", project.ID)
	fmt.Printf("  Name:    %s\n", project.Name)
	fmt.Printf("  Problem: %s\n", project.Problem)
	fmt.Printf("  Goal:    %s\n", project.Goal)
	fmt.Printf("  Phase:   %s\n", project.Phase)
}

// listProjects lists all projects
func (c *CLI) listProjects(cmd *cobra.Command, args []string) {
	phase, _ := cmd.Flags().GetString("phase")

	var phasePtr *string
	if phase != "" {
		phasePtr = &phase
	}

	req := dto.ListProjectsRequest{
		Phase:    phasePtr,
		Page:     1,
		PageSize: 100,
	}

	ctx := context.Background()
	response, err := c.projectService.ListProjects(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing projects: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Found %d project(s):\n\n", response.Total)
	for _, project := range response.Projects {
		fmt.Printf("  • %s\n", project.ID)
		fmt.Printf("    Name:  %s\n", project.Name)
		fmt.Printf("    Phase: %s\n", project.Phase)
		fmt.Printf("    Goal:  %s\n\n", project.Goal)
	}
}

// getProject retrieves a project by ID
func (c *CLI) getProject(cmd *cobra.Command, args []string) {
	projectID := args[0]

	ctx := context.Background()
	project, err := c.projectService.GetProject(ctx, projectID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting project: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Project Details:\n")
	fmt.Printf("  ID:      %s\n", project.ID)
	fmt.Printf("  Name:    %s\n", project.Name)
	fmt.Printf("  Problem: %s\n", project.Problem)
	fmt.Printf("  Goal:    %s\n", project.Goal)
	fmt.Printf("  Phase:   %s\n", project.Phase)
	fmt.Printf("  Version: %d\n", project.Version)
	fmt.Printf("  Created: %s\n", project.CreatedAt.Format("2006-01-02 15:04:05"))
}

// addTeamMember adds a team member to a project
func (c *CLI) addTeamMember(cmd *cobra.Command, args []string) {
	projectID := args[0]
	name, _ := cmd.Flags().GetString("name")
	role, _ := cmd.Flags().GetString("role")
	raci, _ := cmd.Flags().GetString("raci")

	req := dto.AddTeamMemberRequest{
		ProjectID: projectID,
		Name:      name,
		Role:      role,
		RACIRole:  raci,
	}

	ctx := context.Background()
	member, err := c.projectService.AddTeamMember(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error adding team member: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Team member added successfully!\n")
	fmt.Printf("  ID:       %s\n", member.ID)
	fmt.Printf("  Name:     %s\n", member.Name)
	fmt.Printf("  Role:     %s\n", member.Role)
	fmt.Printf("  RACI Role: %s\n", member.RACIRole)
}

// addCTQ adds a CTQ characteristic to a project
func (c *CLI) addCTQ(cmd *cobra.Command, args []string) {
	projectID := args[0]
	name, _ := cmd.Flags().GetString("name")
	target, _ := cmd.Flags().GetString("target")
	uom, _ := cmd.Flags().GetString("uom")
	lower, _ := cmd.Flags().GetFloat64("lower")
	upper, _ := cmd.Flags().GetFloat64("upper")

	var lowerPtr, upperPtr *float64
	if lower != 0 || upper != 0 {
		lowerPtr = &lower
		upperPtr = &upper
	}

	req := dto.CreateCTQRequest{
		ProjectID: projectID,
		Name:      name,
		Target:    target,
		UOM:       uom,
		LowerSpec: lowerPtr,
		UpperSpec: upperPtr,
	}

	ctx := context.Background()
	ctq, err := c.projectService.AddCTQ(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error adding CTQ: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ CTQ added successfully!\n")
	fmt.Printf("  ID:        %s\n", ctq.ID)
	fmt.Printf("  Name:      %s\n", ctq.Name)
	fmt.Printf("  Target:    %s %s\n", ctq.Target, ctq.UOM)
	if ctq.LowerSpec != nil && ctq.UpperSpec != nil {
		fmt.Printf("  Specs:     %.2f - %.2f\n", *ctq.LowerSpec, *ctq.UpperSpec)
	}
}

// setSIPOC sets the SIPOC diagram for a project
func (c *CLI) setSIPOC(cmd *cobra.Command, args []string) {
	projectID := args[0]
	suppliers, _ := cmd.Flags().GetStringSlice("suppliers")
	inputs, _ := cmd.Flags().GetStringSlice("inputs")
	process, _ := cmd.Flags().GetString("process")
	outputs, _ := cmd.Flags().GetStringSlice("outputs")
	customers, _ := cmd.Flags().GetStringSlice("customers")

	req := dto.CreateSIPOCRequest{
		ProjectID: projectID,
		Suppliers: suppliers,
		Inputs:    inputs,
		Process:   process,
		Outputs:   outputs,
		Customers: customers,
	}

	ctx := context.Background()
	sipoc, err := c.projectService.SetSIPOC(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error setting SIPOC: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ SIPOC defined successfully!\n")
	fmt.Printf("  Suppliers: %v\n", sipoc.Suppliers)
	fmt.Printf("  Inputs:    %v\n", sipoc.Inputs)
	fmt.Printf("  Process:   %s\n", sipoc.Process)
	fmt.Printf("  Outputs:   %v\n", sipoc.Outputs)
	fmt.Printf("  Customers: %v\n", sipoc.Customers)
}

// Execute runs the CLI
func (c *CLI) Execute() error {
	return c.rootCmd.Execute()
}
