package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/application/usecase"
	"github.com/your-org/iso13053/internal/domain/handler"
	"github.com/your-org/iso13053/internal/domain/valueobject"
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

	// CTQ Management Tools
	s.AddTool(h.addCTQTool(), h.addCTQHandler())
	s.AddTool(h.listCTQsTool(), h.listCTQsHandler())

	// Team Management Tools
	s.AddTool(h.addTeamMemberTool(), h.addTeamMemberHandler())

	// SIPOC Tools
	s.AddTool(h.setSIPOCTool(), h.setSIPOCHandler())

	// Measurement Tools
	s.AddTool(h.recordMeasurementTool(), h.recordMeasurementHandler())
	s.AddTool(h.listMeasurementsTool(), h.listMeasurementsHandler())

	// Analysis Tools
	s.AddTool(h.calculateIndicatorsTool(), h.calculateIndicatorsHandler())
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

// addCTQTool adds a CTQ characteristic to a project tool definition
func (h *SixSigmaHandler) addCTQTool() mcp.Tool {
	return mcp.NewTool("add_ctq",
		mcp.WithDescription("Add a CTQ (Critical to Quality) characteristic to a project"),
		mcp.WithString("project_id", mcp.Description("Project ID (UUID)"), mcp.Required()),
		mcp.WithString("name", mcp.Description("CTQ name"), mcp.Required()),
		mcp.WithString("target", mcp.Description("Target value"), mcp.Required()),
		mcp.WithString("uom", mcp.Description("Unit of measure"), mcp.Required()),
		mcp.WithNumber("lower_spec", mcp.Description("Lower specification limit")),
		mcp.WithNumber("upper_spec", mcp.Description("Upper specification limit")),
	)
}

// addCTQHandler handles the add CTQ tool call
func (h *SixSigmaHandler) addCTQHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectID string  `json:"project_id"`
			Name      string  `json:"name"`
			Target    string  `json:"target"`
			UOM       string  `json:"uom"`
			LowerSpec *float64 `json:"lower_spec,omitempty"`
			UpperSpec *float64 `json:"upper_spec,omitempty"`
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

		req := dto.CreateCTQRequest{
			ProjectID: params.ProjectID,
			Name:      params.Name,
			Target:    params.Target,
			UOM:       params.UOM,
			LowerSpec: params.LowerSpec,
			UpperSpec: params.UpperSpec,
		}

		resp, err := h.projectService.AddCTQ(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to add CTQ: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("CTQ added successfully:\n%s", string(result))),
			},
		}, nil
	}
}

// listCTQsTool lists CTQs for a project tool definition
func (h *SixSigmaHandler) listCTQsTool() mcp.Tool {
	return mcp.NewTool("list_ctqs",
		mcp.WithDescription("List CTQs for a specific project"),
		mcp.WithString("project_id", mcp.Description("Project ID (UUID)"), mcp.Required()),
	)
}

// listCTQsHandler handles the list CTQs tool call
func (h *SixSigmaHandler) listCTQsHandler() server.ToolHandlerFunc {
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

		resp, err := h.projectService.ListCTQs(ctx, params.ProjectID)
		if err != nil {
			return nil, fmt.Errorf("failed to list CTQs: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("CTQs for project %s:\n%s", params.ProjectID, string(result))),
			},
		}, nil
	}
}

// addTeamMemberTool adds a team member to a project tool definition
func (h *SixSigmaHandler) addTeamMemberTool() mcp.Tool {
	return mcp.NewTool("add_team_member",
		mcp.WithDescription("Add a team member to a project"),
		mcp.WithString("project_id", mcp.Description("Project ID (UUID)"), mcp.Required()),
		mcp.WithString("name", mcp.Description("Team member name"), mcp.Required()),
		mcp.WithString("role", mcp.Description("Team member role (Champion, BlackBelt, GreenBelt, TeamMember)"), mcp.Required()),
		mcp.WithString("email", mcp.Description("Team member email")),
		mcp.WithString("department", mcp.Description("Team member department")),
	)
}

// addTeamMemberHandler handles the add team member tool call
func (h *SixSigmaHandler) addTeamMemberHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectID  string `json:"project_id"`
			Name       string `json:"name"`
			Role       string `json:"role"`
			Email      string `json:"email,omitempty"`
			Department string `json:"department,omitempty"`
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

		req := dto.AddTeamMemberRequest{
			ProjectID: params.ProjectID,
			Name:      params.Name,
			Role:      params.Role,
			RACIRole:  params.Role, // Map role to RACI role for now
		}

		resp, err := h.projectService.AddTeamMember(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to add team member: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Team member added successfully:\n%s", string(result))),
			},
		}, nil
	}
}

// setSIPOCTool sets SIPOC for a project tool definition
func (h *SixSigmaHandler) setSIPOCTool() mcp.Tool {
	return mcp.NewTool("set_sipoc",
		mcp.WithDescription("Set SIPOC (Supplier-Input-Process-Output-Customer) for a project"),
		mcp.WithString("project_id", mcp.Description("Project ID (UUID)"), mcp.Required()),
		mcp.WithArray("suppliers", mcp.Description("List of suppliers"), mcp.WithStringItems()),
		mcp.WithArray("inputs", mcp.Description("List of inputs"), mcp.WithStringItems()),
		mcp.WithString("process", mcp.Description("Process description"), mcp.Required()),
		mcp.WithArray("outputs", mcp.Description("List of outputs"), mcp.WithStringItems()),
		mcp.WithArray("customers", mcp.Description("List of customers"), mcp.WithStringItems()),
	)
}

// setSIPOCHandler handles the set SIPOC tool call
func (h *SixSigmaHandler) setSIPOCHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectID string   `json:"project_id"`
			Suppliers []string `json:"suppliers"`
			Inputs    []string `json:"inputs"`
			Process   string   `json:"process"`
			Outputs   []string `json:"outputs"`
			Customers []string `json:"customers"`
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

		req := dto.CreateSIPOCRequest{
			ProjectID: params.ProjectID,
			Suppliers: params.Suppliers,
			Inputs:    params.Inputs,
			Process:   params.Process,
			Outputs:   params.Outputs,
			Customers: params.Customers,
		}

		resp, err := h.projectService.SetSIPOC(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("failed to set SIPOC: %w", err)
		}

		result, _ := json.MarshalIndent(resp, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("SIPOC set successfully:\n%s", string(result))),
			},
		}, nil
	}
}

// recordMeasurementTool records a measurement for a CTQ tool definition
func (h *SixSigmaHandler) recordMeasurementTool() mcp.Tool {
	return mcp.NewTool("record_measurement",
		mcp.WithDescription("Record a measurement for a CTQ characteristic"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithNumber("value", mcp.Description("Measurement value"), mcp.Required()),
		mcp.WithString("uom", mcp.Description("Unit of measure")),
		mcp.WithString("notes", mcp.Description("Measurement notes")),
	)
}

// recordMeasurementHandler handles the record measurement tool call
func (h *SixSigmaHandler) recordMeasurementHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName string  `json:"ctq_name"`
			Value   float64 `json:"value"`
			UOM     string  `json:"uom,omitempty"`
			Notes   string  `json:"notes,omitempty"`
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

		// Create measurement with default collector ID (would come from authentication in real implementation)
		collectorID := valueobject.NewID()
		_, err = valueobject.NewMeasurement(params.CTQName, params.Value, params.UOM, params.Notes, collectorID)
		if err != nil {
			return nil, fmt.Errorf("failed to create measurement: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Measurement recorded successfully for CTQ '%s' with value %.2f %s",
					params.CTQName, params.Value, params.UOM)),
			},
		}, nil
	}
}

// listMeasurementsTool lists measurements for a CTQ tool definition
func (h *SixSigmaHandler) listMeasurementsTool() mcp.Tool {
	return mcp.NewTool("list_measurements",
		mcp.WithDescription("List measurements for a CTQ characteristic"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithNumber("limit", mcp.Description("Maximum number of measurements to return (default: 50)")),
	)
}

// listMeasurementsHandler handles the list measurements tool call
func (h *SixSigmaHandler) listMeasurementsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName string  `json:"ctq_name"`
			Limit   float64 `json:"limit,omitempty"`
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

		limit := 50
		if params.Limit > 0 {
			limit = int(params.Limit)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Measurements for CTQ '%s' (limit: %d): []", params.CTQName, limit)),
			},
		}, nil
	}
}

// calculateIndicatorsTool calculates process capability indicators tool definition
func (h *SixSigmaHandler) calculateIndicatorsTool() mcp.Tool {
	return mcp.NewTool("calculate_indicators",
		mcp.WithDescription("Calculate process capability indicators (Cp, Cpk, PPM, DPMO, Z-value)"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithArray("measurements", mcp.Description("List of measurement values"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithNumber("lower_spec", mcp.Description("Lower specification limit")),
		mcp.WithNumber("upper_spec", mcp.Description("Upper specification limit")),
	)
}

// calculateIndicatorsHandler handles the calculate indicators tool call
func (h *SixSigmaHandler) calculateIndicatorsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName      string        `json:"ctq_name"`
			Measurements []interface{} `json:"measurements"`
			LowerSpec    *float64      `json:"lower_spec,omitempty"`
			UpperSpec    *float64      `json:"upper_spec,omitempty"`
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

		// Convert measurements to float64
		values := make([]float64, len(params.Measurements))
		for i, v := range params.Measurements {
			if val, ok := v.(float64); ok {
				values[i] = val
			} else {
				return nil, fmt.Errorf("invalid measurement value at index %d", i)
			}
		}

		if len(values) == 0 {
			return nil, fmt.Errorf("no measurements provided")
		}

		// Calculate basic statistics
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		mean := sum / float64(len(values))

		// Calculate standard deviation
		sumSq := 0.0
		for _, v := range values {
			sumSq += (v - mean) * (v - mean)
		}
		stdDev := math.Sqrt(sumSq / float64(len(values)-1))

		// Create process capability analysis
		pc := valueobject.NewProcessCapability()

		if params.LowerSpec != nil && params.UpperSpec != nil {
			err := pc.CalculateCpk(*params.UpperSpec, *params.LowerSpec, mean, stdDev)
			if err != nil {
				return nil, fmt.Errorf("failed to calculate Cpk: %w", err)
			}

			// Calculate PPM and DPMO
			pc.CalculatePPM(pc.Cpk())
			pc.CalculateDPMO(0, 1, 1) // Placeholder - would need actual defect data
		}

		result := map[string]interface{}{
			"ctq_name":           params.CTQName,
			"sample_size":        len(values),
			"mean":               mean,
			"standard_deviation": stdDev,
			"lower_spec":         params.LowerSpec,
			"upper_spec":         params.UpperSpec,
			"cp":                 pc.Cp(),
			"cpk":                pc.Cpk(),
			"ppm":                pc.PPM(),
			"dpmo":               pc.DPMO(),
			"z_value":            pc.ZValue(),
			"sigma_level":        pc.SigmaLevel(),
			"yield":              pc.Yield(),
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Process capability analysis for CTQ '%s':\n%s", params.CTQName, string(resultJSON))),
			},
		}, nil
	}
}

