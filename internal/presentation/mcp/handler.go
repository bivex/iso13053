package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/application/usecase"
	"github.com/your-org/iso13053/internal/domain/handler"
	"github.com/your-org/iso13053/internal/infrastructure/eventbus"
	"github.com/your-org/iso13053/internal/infrastructure/persistence"
)

// SixSigmaHandler handles MCP requests for the Six Sigma SDK
type SixSigmaHandler struct {
	projectService *usecase.ProjectService
	eventBus       *eventbus.InMemoryEventBus
}

// NewSixSigmaHandler creates a new MCP handler for Six Sigma operations
func NewSixSigmaHandler() *SixSigmaHandler {
	// Create dependencies (same as CLI)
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

	return &SixSigmaHandler{
		projectService: projectService,
		eventBus:       eventBus,
	}
}

// RegisterTools registers all Six Sigma tools with the MCP server
func (h *SixSigmaHandler) RegisterTools(s *server.MCPServer) {
	// Project Management Tools
	s.AddTool(h.createProjectTool(), h.createProjectHandler())
	s.AddTool(h.getProjectTool(), h.getProjectHandler())
	s.AddTool(h.listProjectsTool(), h.listProjectsHandler())
}

// createProjectTool creates a new Six Sigma project tool definition
func (h *SixSigmaHandler) createProjectTool() mcp.Tool {
	return mcp.NewTool("create_project",
		mcp.WithDescription("Create a new Six Sigma project"),
		mcp.WithString("name", mcp.Description("Project name"), mcp.Required()),
		mcp.WithString("description", mcp.Description("Project description")),
		mcp.WithString("problem", mcp.Description("Problem statement"), mcp.Required()),
		mcp.WithString("goal", mcp.Description("Goal statement"), mcp.Required()),
		mcp.WithString("champion", mcp.Description("Project champion name")),
		mcp.WithString("black_belt", mcp.Description("Black belt name")),
		mcp.WithString("green_belt", mcp.Description("Green belt name")),
		mcp.WithNumber("budget", mcp.Description("Project budget")),
	)
}

// createProjectHandler handles the create project tool call
func (h *SixSigmaHandler) createProjectHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			Name    string `json:"name"`
			Problem string `json:"problem"`
			Goal    string `json:"goal"`
		}

		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid arguments type")
		}

		argsBytes, err := json.Marshal(args)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal arguments: %w", err)
		}

		if err := json.Unmarshal(argsBytes, &params); err != nil {
			return nil, fmt.Errorf("invalid parameters: %w", err)
		}

		req := dto.CreateProjectRequest{
			Name:    params.Name,
			Problem: params.Problem,
			Goal:    params.Goal,
		}

		resp, err := h.projectService.CreateProject(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to create project: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Project created successfully:\n%s", string(result))),
			},
		}, nil
	}
}

// getProjectTool gets details of a specific project tool definition
func (h *SixSigmaHandler) getProjectTool() mcp.Tool {
	return mcp.NewTool("get_project",
		mcp.WithDescription("Get details of a specific project"),
		mcp.WithString("project_id", mcp.Description("Project ID (UUID)"), mcp.Required()),
	)
}

// getProjectHandler handles the get project tool call
func (h *SixSigmaHandler) getProjectHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectID string `json:"project_id"`
		}

		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid arguments type")
		}

		argsBytes, err := json.Marshal(args)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal arguments: %w", err)
		}

		if err := json.Unmarshal(argsBytes, &params); err != nil {
			return nil, fmt.Errorf("invalid parameters: %w", err)
		}

		resp, err := h.projectService.GetProject(ctx, params.ProjectID)
		if err != nil {
			return nil, fmt.Errorf("failed to get project: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Project details:\n%s", string(result))),
			},
		}, nil
	}
}

// listProjectsTool lists all projects with pagination tool definition
func (h *SixSigmaHandler) listProjectsTool() mcp.Tool {
	return mcp.NewTool("list_projects",
		mcp.WithDescription("List all projects with pagination"),
		mcp.WithNumber("limit", mcp.Description("Maximum number of projects to return (default: 10)")),
		mcp.WithNumber("offset", mcp.Description("Number of projects to skip (default: 0)")),
	)
}

// listProjectsHandler handles the list projects tool call
func (h *SixSigmaHandler) listProjectsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			Limit  float64 `json:"limit,omitempty"`
			Offset float64 `json:"offset,omitempty"`
		}

		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid arguments type")
		}

		argsBytes, err := json.Marshal(args)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal arguments: %w", err)
		}

		if err := json.Unmarshal(argsBytes, &params); err != nil {
			return nil, fmt.Errorf("invalid parameters: %w", err)
		}

		pageSize := 10
		if params.Limit > 0 {
			pageSize = int(params.Limit)
		}

		page := 1
		if params.Offset > 0 {
			page = int(params.Offset)/pageSize + 1
		}

		req := dto.ListProjectsRequest{
			Page:     page,
			PageSize: pageSize,
		}

		resp, err := h.projectService.ListProjects(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to list projects: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Projects list:\n%s", string(result))),
			},
		}, nil
	}
}

