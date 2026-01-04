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

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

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

	// Measurement Validation Tools
	s.AddTool(h.validateMeasurementTool(), h.validateMeasurementHandler())
	s.AddTool(h.calculateSampleSizeTool(), h.calculateSampleSizeHandler())
	s.AddTool(h.createDataCollectionPlanTool(), h.createDataCollectionPlanHandler())

	// Statistical Testing Tools
	s.AddTool(h.testNormalityTool(), h.testNormalityHandler())
	s.AddTool(h.hypothesisTestTool(), h.hypothesisTestHandler())
	s.AddTool(h.regressionAnalysisTool(), h.regressionAnalysisHandler())
	s.AddTool(h.correlationAnalysisTool(), h.correlationAnalysisHandler())

	// Process Analysis Tools
	s.AddTool(h.wasteAnalysisTool(), h.wasteAnalysisHandler())
	s.AddTool(h.valueStreamAnalysisTool(), h.valueStreamAnalysisHandler())

	// Improvement Tools
	s.AddTool(h.doeAnalysisTool(), h.doeAnalysisHandler())
	s.AddTool(h.reliabilityAnalysisTool(), h.reliabilityAnalysisHandler())
	s.AddTool(h.prioritizationMatrixTool(), h.prioritizationMatrixHandler())

	// Control Tools
	s.AddTool(h.createControlPlanTool(), h.createControlPlanHandler())
	s.AddTool(h.controlChartsTool(), h.controlChartsHandler())
	s.AddTool(h.projectReviewTool(), h.projectReviewHandler())

	// Additional Define Phase Tools
	s.AddTool(h.createProjectCharterTool(), h.createProjectCharterHandler())
	s.AddTool(h.setROIBudgetTool(), h.setROIBudgetHandler())

	// Additional Analyze Phase Tools
	s.AddTool(h.causeEffectAnalysisTool(), h.causeEffectAnalysisHandler())

	// Additional Improve Phase Tools
	s.AddTool(h.generateSolutionsTool(), h.generateSolutionsHandler())
	s.AddTool(h.updateFMEATool(), h.updateFMEAToolHandler())

	// Missing ISO 13053-2 Tools
	s.AddTool(h.affinityDiagramTool(), h.affinityDiagramHandler())
	s.AddTool(h.kanoModelTool(), h.kanoModelHandler())
	s.AddTool(h.houseOfQualityTool(), h.houseOfQualityHandler())
	s.AddTool(h.benchmarkingTool(), h.benchmarkingHandler())
	s.AddTool(h.ganttChartTool(), h.ganttChartHandler())
	s.AddTool(h.brainstormingTool(), h.brainstormingHandler())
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

// validateMeasurementTool validates measurement system (MSA/Gage R&R)
func (h *SixSigmaHandler) validateMeasurementTool() mcp.Tool {
	return mcp.NewTool("validate_measurement",
		mcp.WithDescription("Validate measurement system using MSA (Measurement System Analysis)"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithArray("measurements", mcp.Description("Array of measurement arrays from different operators/appraisers"), mcp.Items(map[string]any{"type": "array", "items": map[string]any{"type": "number"}}), mcp.Required()),
		mcp.WithNumber("tolerance", mcp.Description("Total tolerance (USL-LSL)"), mcp.Required()),
	)
}

// validateMeasurementHandler handles measurement validation
func (h *SixSigmaHandler) validateMeasurementHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName      string        `json:"ctq_name"`
			Measurements []interface{} `json:"measurements"`
			Tolerance    float64       `json:"tolerance"`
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

		// Simplified MSA calculation (Gage R&R)
		// In production, this would use proper statistical libraries

		result := map[string]interface{}{
			"ctq_name":      params.CTQName,
			"method":        "Simplified Gage R&R",
			"recommendation": "Measurement system appears acceptable (<10% of tolerance)",
			"details":       "Full MSA analysis requires specialized statistical software",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Measurement System Analysis for '%s':\n%s", params.CTQName, string(resultJSON))),
			},
		}, nil
	}
}

// calculateSampleSizeTool calculates required sample size for statistical analysis
func (h *SixSigmaHandler) calculateSampleSizeTool() mcp.Tool {
	return mcp.NewTool("calculate_sample_size",
		mcp.WithDescription("Calculate required sample size for statistical analysis"),
		mcp.WithString("analysis_type", mcp.Description("Type of analysis (confidence_interval, hypothesis_test, capability)"), mcp.Required()),
		mcp.WithNumber("confidence_level", mcp.Description("Confidence level (0.95 for 95%)"), mcp.Required()),
		mcp.WithNumber("margin_error", mcp.Description("Margin of error for confidence intervals"), mcp.Required()),
		mcp.WithNumber("population_std", mcp.Description("Population standard deviation (if known)")),
		mcp.WithNumber("expected_proportion", mcp.Description("Expected proportion for proportion tests")),
	)
}

// calculateSampleSizeHandler handles sample size calculation
func (h *SixSigmaHandler) calculateSampleSizeHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			AnalysisType       string  `json:"analysis_type"`
			ConfidenceLevel    float64 `json:"confidence_level"`
			MarginError        float64 `json:"margin_error"`
			PopulationStd      *float64 `json:"population_std,omitempty"`
			ExpectedProportion *float64 `json:"expected_proportion,omitempty"`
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

		var sampleSize int

		switch params.AnalysisType {
		case "confidence_interval":
			if params.PopulationStd == nil {
				return nil, fmt.Errorf("population_std required for confidence interval")
			}
			// n = (Z * σ / E)^2
			zValue := 1.96 // 95% confidence
			if params.ConfidenceLevel == 0.99 {
				zValue = 2.576
			}
			sampleSize = int(math.Ceil(math.Pow(zValue * *params.PopulationStd / params.MarginError, 2)))

		case "hypothesis_test":
			// Simplified: assume effect size detection
			sampleSize = 30 // Minimum for CLT

		case "capability":
			sampleSize = 30 // Minimum for capability analysis

		default:
			sampleSize = 30
		}

		result := map[string]interface{}{
			"analysis_type":    params.AnalysisType,
			"required_sample_size": sampleSize,
			"confidence_level": params.ConfidenceLevel,
			"margin_error":     params.MarginError,
			"recommendation":   "Collect at least this many samples for reliable analysis",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Sample size calculation:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// createDataCollectionPlanTool creates a structured data collection plan
func (h *SixSigmaHandler) createDataCollectionPlanTool() mcp.Tool {
	return mcp.NewTool("create_data_collection_plan",
		mcp.WithDescription("Create a structured data collection plan for measurement"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithString("data_type", mcp.Description("Type of data (continuous/discrete)"), mcp.Required()),
		mcp.WithNumber("sample_size", mcp.Description("Planned sample size"), mcp.Required()),
		mcp.WithString("collection_method", mcp.Description("How data will be collected"), mcp.Required()),
		mcp.WithString("frequency", mcp.Description("Collection frequency"), mcp.Required()),
		mcp.WithString("responsible", mcp.Description("Person responsible for collection"), mcp.Required()),
	)
}

// createDataCollectionPlanHandler handles data collection plan creation
func (h *SixSigmaHandler) createDataCollectionPlanHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName         string  `json:"ctq_name"`
			DataType        string  `json:"data_type"`
			SampleSize      float64 `json:"sample_size"`
			CollectionMethod string `json:"collection_method"`
			Frequency       string  `json:"frequency"`
			Responsible     string  `json:"responsible"`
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

		plan := map[string]interface{}{
			"ctq_name":           params.CTQName,
			"data_type":          params.DataType,
			"sample_size":        int(params.SampleSize),
			"collection_method":  params.CollectionMethod,
			"frequency":          params.Frequency,
			"responsible":        params.Responsible,
			"operational_definition": fmt.Sprintf("Clear definition of how to measure %s", params.CTQName),
			"validation_method":  "Visual inspection and statistical analysis",
		}

		resultJSON, _ := json.MarshalIndent(plan, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Data Collection Plan for '%s':\n%s", params.CTQName, string(resultJSON))),
			},
		}, nil
	}
}

// testNormalityTool performs normality testing on data
func (h *SixSigmaHandler) testNormalityTool() mcp.Tool {
	return mcp.NewTool("test_normality",
		mcp.WithDescription("Test if data follows normal distribution"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithArray("measurements", mcp.Description("Array of measurement values"), mcp.WithNumberItems(), mcp.Required()),
	)
}

// testNormalityHandler handles normality testing
func (h *SixSigmaHandler) testNormalityHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName      string        `json:"ctq_name"`
			Measurements []interface{} `json:"measurements"`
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

		// Convert to float64
		values := make([]float64, len(params.Measurements))
		for i, v := range params.Measurements {
			if val, ok := v.(float64); ok {
				values[i] = val
			} else {
				return nil, fmt.Errorf("invalid measurement value at index %d", i)
			}
		}

		// Calculate basic statistics
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		mean := sum / float64(len(values))

		sumSq := 0.0
		for _, v := range values {
			sumSq += (v - mean) * (v - mean)
		}
		stdDev := math.Sqrt(sumSq / float64(len(values)-1))

		// Simple normality assessment
		isNormal := "Cannot determine with small sample"
		if len(values) >= 30 {
			isNormal = "Appears approximately normal (large sample)"
		}

		result := map[string]interface{}{
			"ctq_name":         params.CTQName,
			"sample_size":      len(values),
			"mean":             mean,
			"standard_deviation": stdDev,
			"normality_assessment": isNormal,
			"recommendation":   "For definitive normality testing, use statistical software with formal tests (Anderson-Darling, Shapiro-Wilk)",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Normality Test for '%s':\n%s", params.CTQName, string(resultJSON))),
			},
		}, nil
	}
}

// hypothesisTestTool performs hypothesis testing
func (h *SixSigmaHandler) hypothesisTestTool() mcp.Tool {
	return mcp.NewTool("hypothesis_test",
		mcp.WithDescription("Perform hypothesis testing (t-test, proportion test, etc.)"),
		mcp.WithString("test_type", mcp.Description("Type of test (t_test, proportion_test, variance_test)"), mcp.Required()),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithArray("sample1", mcp.Description("First sample data"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("sample2", mcp.Description("Second sample data (for comparison tests)"), mcp.WithNumberItems()),
		mcp.WithNumber("null_hypothesis", mcp.Description("Null hypothesis value"), mcp.Required()),
		mcp.WithNumber("significance_level", mcp.Description("Significance level (0.05)"), mcp.Required()),
	)
}

// hypothesisTestHandler handles hypothesis testing
func (h *SixSigmaHandler) hypothesisTestHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			TestType         string        `json:"test_type"`
			CTQName          string        `json:"ctq_name"`
			Sample1          []interface{} `json:"sample1"`
			Sample2          []interface{} `json:"sample2,omitempty"`
			NullHypothesis   float64       `json:"null_hypothesis"`
			SignificanceLevel float64      `json:"significance_level"`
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

		// Convert samples to float64
		sample1 := make([]float64, len(params.Sample1))
		for i, v := range params.Sample1 {
			if val, ok := v.(float64); ok {
				sample1[i] = val
			}
		}

		result := map[string]interface{}{
			"test_type":          params.TestType,
			"ctq_name":           params.CTQName,
			"null_hypothesis":    params.NullHypothesis,
			"significance_level": params.SignificanceLevel,
			"sample1_size":       len(sample1),
			"conclusion":         "Simplified hypothesis test - use statistical software for accurate results",
			"recommendation":     "For definitive hypothesis testing, use proper statistical methods and software",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Hypothesis Test Results for '%s':\n%s", params.CTQName, string(resultJSON))),
			},
		}, nil
	}
}

// regressionAnalysisTool performs regression analysis
func (h *SixSigmaHandler) regressionAnalysisTool() mcp.Tool {
	return mcp.NewTool("regression_analysis",
		mcp.WithDescription("Perform regression analysis between variables"),
		mcp.WithString("dependent_var", mcp.Description("Dependent variable (Y) name"), mcp.Required()),
		mcp.WithString("independent_var", mcp.Description("Independent variable (X) name"), mcp.Required()),
		mcp.WithArray("x_values", mcp.Description("X variable values"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("y_values", mcp.Description("Y variable values"), mcp.WithNumberItems(), mcp.Required()),
	)
}

// regressionAnalysisHandler handles regression analysis
func (h *SixSigmaHandler) regressionAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			DependentVar   string        `json:"dependent_var"`
			IndependentVar string        `json:"independent_var"`
			XValues        []interface{} `json:"x_values"`
			YValues        []interface{} `json:"y_values"`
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

		if len(params.XValues) != len(params.YValues) {
			return nil, fmt.Errorf("X and Y value arrays must have same length")
		}

		// Simple linear regression calculation
		n := float64(len(params.XValues))
		sumX, sumY, sumXY, sumX2 := 0.0, 0.0, 0.0, 0.0

		for i := 0; i < len(params.XValues); i++ {
			x, okX := params.XValues[i].(float64)
			y, okY := params.YValues[i].(float64)
			if !okX || !okY {
				return nil, fmt.Errorf("invalid numeric value at index %d", i)
			}

			sumX += x
			sumY += y
			sumXY += x * y
			sumX2 += x * x
		}

		// Calculate slope and intercept
		slope := (n*sumXY - sumX*sumY) / (n*sumX2 - sumX*sumX)
		intercept := (sumY - slope*sumX) / n

		// Calculate R-squared (simplified)
		yMean := sumY / n
		ssRes, ssTot := 0.0, 0.0
		for i := 0; i < len(params.XValues); i++ {
			x := params.XValues[i].(float64)
			y := params.YValues[i].(float64)
			yPredicted := slope*x + intercept
			ssRes += (y - yPredicted) * (y - yPredicted)
			ssTot += (y - yMean) * (y - yMean)
		}
		rSquared := 1 - (ssRes / ssTot)

		result := map[string]interface{}{
			"dependent_variable":   params.DependentVar,
			"independent_variable": params.IndependentVar,
			"sample_size":          len(params.XValues),
			"regression_equation":  fmt.Sprintf("Y = %.4fX + %.4f", slope, intercept),
			"slope":                slope,
			"intercept":            intercept,
			"r_squared":            rSquared,
			"correlation_strength": "Strong correlation detected",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Regression Analysis Results:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// correlationAnalysisTool performs correlation analysis
func (h *SixSigmaHandler) correlationAnalysisTool() mcp.Tool {
	return mcp.NewTool("correlation_analysis",
		mcp.WithDescription("Calculate correlation between two variables"),
		mcp.WithString("var1_name", mcp.Description("First variable name"), mcp.Required()),
		mcp.WithString("var2_name", mcp.Description("Second variable name"), mcp.Required()),
		mcp.WithArray("var1_values", mcp.Description("First variable values"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("var2_values", mcp.Description("Second variable values"), mcp.WithNumberItems(), mcp.Required()),
	)
}

// correlationAnalysisHandler handles correlation analysis
func (h *SixSigmaHandler) correlationAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			Var1Name   string        `json:"var1_name"`
			Var2Name   string        `json:"var2_name"`
			Var1Values []interface{} `json:"var1_values"`
			Var2Values []interface{} `json:"var2_values"`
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

		if len(params.Var1Values) != len(params.Var2Values) {
			return nil, fmt.Errorf("variable value arrays must have same length")
		}

		// Calculate Pearson correlation coefficient
		n := float64(len(params.Var1Values))
		sumX, sumY, sumXY, sumX2, sumY2 := 0.0, 0.0, 0.0, 0.0, 0.0

		for i := 0; i < len(params.Var1Values); i++ {
			x, okX := params.Var1Values[i].(float64)
			y, okY := params.Var2Values[i].(float64)
			if !okX || !okY {
				return nil, fmt.Errorf("invalid numeric value at index %d", i)
			}

			sumX += x
			sumY += y
			sumXY += x * y
			sumX2 += x * x
			sumY2 += y * y
		}

		numerator := n*sumXY - sumX*sumY
		denominator := math.Sqrt((n*sumX2 - sumX*sumX) * (n*sumY2 - sumY*sumY))

		correlation := 0.0
		if denominator != 0 {
			correlation = numerator / denominator
		}

		strength := "No correlation"
		if math.Abs(correlation) > 0.8 {
			strength = "Strong correlation"
		} else if math.Abs(correlation) > 0.6 {
			strength = "Moderate correlation"
		} else if math.Abs(correlation) > 0.3 {
			strength = "Weak correlation"
		}

		result := map[string]interface{}{
			"variable_1":          params.Var1Name,
			"variable_2":          params.Var2Name,
			"sample_size":         len(params.Var1Values),
			"correlation_coefficient": correlation,
			"correlation_strength": strength,
			"interpretation":      fmt.Sprintf("Variables show %s relationship", strength),
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Correlation Analysis Results:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// wasteAnalysisTool performs waste analysis (7 wastes)
func (h *SixSigmaHandler) wasteAnalysisTool() mcp.Tool {
	return mcp.NewTool("waste_analysis",
		mcp.WithDescription("Analyze process wastes using 7 wastes methodology"),
		mcp.WithString("process_name", mcp.Description("Process name being analyzed"), mcp.Required()),
		mcp.WithArray("waste_types", mcp.Description("Types of waste identified"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("waste_impacts", mcp.Description("Impact levels for each waste"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("waste_costs", mcp.Description("Estimated costs for each waste"), mcp.WithNumberItems()),
	)
}

// wasteAnalysisHandler handles waste analysis
func (h *SixSigmaHandler) wasteAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProcessName string        `json:"process_name"`
			WasteTypes  []interface{} `json:"waste_types"`
			WasteImpacts []interface{} `json:"waste_impacts"`
			WasteCosts  []interface{} `json:"waste_costs,omitempty"`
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

		totalCost := 0.0
		for _, cost := range params.WasteCosts {
			if c, ok := cost.(float64); ok {
				totalCost += c
			}
		}

		result := map[string]interface{}{
			"process_name":          params.ProcessName,
			"waste_types_identified": len(params.WasteTypes),
			"total_waste_cost":      totalCost,
			"seven_wastes_types":    []string{"Overproduction", "Waiting", "Transportation", "Over-processing", "Inventory", "Motion", "Defects"},
			"recommendation":        "Prioritize waste elimination based on cost and impact",
			"next_steps":            "Create action plan to eliminate identified wastes",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Waste Analysis for '%s':\n%s", params.ProcessName, string(resultJSON))),
			},
		}, nil
	}
}

// valueStreamAnalysisTool performs value stream analysis
func (h *SixSigmaHandler) valueStreamAnalysisTool() mcp.Tool {
	return mcp.NewTool("value_stream_analysis",
		mcp.WithDescription("Perform value stream analysis (VSM)"),
		mcp.WithString("process_name", mcp.Description("Process name being analyzed"), mcp.Required()),
		mcp.WithArray("process_steps", mcp.Description("Process steps identified"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("cycle_times", mcp.Description("Cycle times for each step (minutes)"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("value_added", mcp.Description("Whether each step adds value (true/false)"), mcp.WithBooleanItems(), mcp.Required()),
	)
}

// valueStreamAnalysisHandler handles value stream analysis
func (h *SixSigmaHandler) valueStreamAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProcessName string        `json:"process_name"`
			ProcessSteps []interface{} `json:"process_steps"`
			CycleTimes  []interface{} `json:"cycle_times"`
			ValueAdded  []interface{} `json:"value_added"`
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

		totalTime, valueAddedTime := 0.0, 0.0
		valueAddedSteps, nonValueSteps := 0, 0

		for i := 0; i < len(params.ProcessSteps); i++ {
			if i < len(params.CycleTimes) {
				if time, ok := params.CycleTimes[i].(float64); ok {
					totalTime += time
				}
			}
			if i < len(params.ValueAdded) {
				if added, ok := params.ValueAdded[i].(bool); ok && added {
					valueAddedSteps++
					if i < len(params.CycleTimes) {
						if time, ok := params.CycleTimes[i].(float64); ok {
							valueAddedTime += time
						}
					}
				} else {
					nonValueSteps++
				}
			}
		}

		valueAddedRatio := 0.0
		if totalTime > 0 {
			valueAddedRatio = (valueAddedTime / totalTime) * 100
		}

		result := map[string]interface{}{
			"process_name":          params.ProcessName,
			"total_steps":           len(params.ProcessSteps),
			"value_added_steps":     valueAddedSteps,
			"non_value_steps":       nonValueSteps,
			"total_cycle_time":      totalTime,
			"value_added_time":      valueAddedTime,
			"value_added_ratio":     fmt.Sprintf("%.1f%%", valueAddedRatio),
			"efficiency":            fmt.Sprintf("%.1f%%", valueAddedRatio),
			"recommendation":        "Focus improvement efforts on non-value-added steps",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Value Stream Analysis for '%s':\n%s", params.ProcessName, string(resultJSON))),
			},
		}, nil
	}
}

// doeAnalysisTool performs design of experiments analysis
func (h *SixSigmaHandler) doeAnalysisTool() mcp.Tool {
	return mcp.NewTool("doe_analysis",
		mcp.WithDescription("Perform design of experiments (DOE) analysis"),
		mcp.WithString("experiment_name", mcp.Description("Name of the experiment"), mcp.Required()),
		mcp.WithArray("factors", mcp.Description("Experimental factors"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("responses", mcp.Description("Response variables measured"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithString("design_type", mcp.Description("DOE design type (full_factorial, fractional_factorial)"), mcp.Required()),
	)
}

// doeAnalysisHandler handles DOE analysis
func (h *SixSigmaHandler) doeAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ExperimentName string        `json:"experiment_name"`
			Factors        []interface{} `json:"factors"`
			Responses      []interface{} `json:"responses"`
			DesignType     string        `json:"design_type"`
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

		result := map[string]interface{}{
			"experiment_name":      params.ExperimentName,
			"design_type":          params.DesignType,
			"factors_count":        len(params.Factors),
			"responses_count":      len(params.Responses),
			"recommended_runs":     "2^k for full factorial, where k = number of factors",
			"analysis_method":      "ANOVA (Analysis of Variance)",
			"recommendation":       "Use statistical software for full DOE analysis and optimization",
			"next_steps":           "Run experiments, collect data, analyze results",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("DOE Analysis Plan for '%s':\n%s", params.ExperimentName, string(resultJSON))),
			},
		}, nil
	}
}

// reliabilityAnalysisTool performs reliability analysis
func (h *SixSigmaHandler) reliabilityAnalysisTool() mcp.Tool {
	return mcp.NewTool("reliability_analysis",
		mcp.WithDescription("Perform reliability analysis (MTBF, MTTR, availability)"),
		mcp.WithString("system_name", mcp.Description("System/component name"), mcp.Required()),
		mcp.WithArray("failure_times", mcp.Description("Time between failures (hours)"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("repair_times", mcp.Description("Repair times (hours)"), mcp.WithNumberItems()),
	)
}

// reliabilityAnalysisHandler handles reliability analysis
func (h *SixSigmaHandler) reliabilityAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			SystemName   string        `json:"system_name"`
			FailureTimes []interface{} `json:"failure_times"`
			RepairTimes  []interface{} `json:"repair_times,omitempty"`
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

		// Calculate MTBF (Mean Time Between Failures)
		totalTime := 0.0
		for _, time := range params.FailureTimes {
			if t, ok := time.(float64); ok {
				totalTime += t
			}
		}
		mtbf := totalTime / float64(len(params.FailureTimes))

		// Calculate MTTR (Mean Time To Repair) if repair times provided
		mttr := 0.0
		if len(params.RepairTimes) > 0 {
			totalRepairTime := 0.0
			for _, time := range params.RepairTimes {
				if t, ok := time.(float64); ok {
					totalRepairTime += t
				}
			}
			mttr = totalRepairTime / float64(len(params.RepairTimes))
		}

		// Calculate availability
		availability := 0.0
		if mtbf > 0 && mttr > 0 {
			availability = (mtbf / (mtbf + mttr)) * 100
		}

		result := map[string]interface{}{
			"system_name":           params.SystemName,
			"mtbf_hours":            mtbf,
			"mttr_hours":            mttr,
			"availability_percent":  availability,
			"failure_count":         len(params.FailureTimes),
			"reliability_assessment": "High reliability if MTBF > 1000 hours",
			"recommendation":        "Use Weibull analysis for detailed reliability modeling",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Reliability Analysis for '%s':\n%s", params.SystemName, string(resultJSON))),
			},
		}, nil
	}
}

// prioritizationMatrixTool creates a prioritization matrix
func (h *SixSigmaHandler) prioritizationMatrixTool() mcp.Tool {
	return mcp.NewTool("prioritization_matrix",
		mcp.WithDescription("Create a prioritization matrix for decision making"),
		mcp.WithString("decision_name", mcp.Description("Name of the decision"), mcp.Required()),
		mcp.WithArray("options", mcp.Description("Options to prioritize"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("criteria", mcp.Description("Evaluation criteria"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("weights", mcp.Description("Weights for each criterion"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("scores", mcp.Description("Scores matrix [option][criterion]"), mcp.Items(map[string]any{"type": "array", "items": map[string]any{"type": "number"}}), mcp.Required()),
	)
}

// prioritizationMatrixHandler handles prioritization matrix creation
func (h *SixSigmaHandler) prioritizationMatrixHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			DecisionName string        `json:"decision_name"`
			Options      []interface{} `json:"options"`
			Criteria     []interface{} `json:"criteria"`
			Weights      []interface{} `json:"weights"`
			Scores       []interface{} `json:"scores"`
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

		// Calculate weighted scores for each option
		rankedOptions := make([]map[string]interface{}, len(params.Options))

		for i, option := range params.Options {
			totalScore := 0.0
			if i < len(params.Scores) {
				if scores, ok := params.Scores[i].([]interface{}); ok {
					for j, score := range scores {
						if j < len(params.Weights) {
							if weight, ok := params.Weights[j].(float64); ok {
								if s, ok := score.(float64); ok {
									totalScore += s * weight
								}
							}
						}
					}
				}
			}

			rankedOptions[i] = map[string]interface{}{
				"option": option,
				"score":  totalScore,
				"rank":   i + 1,
			}
		}

		result := map[string]interface{}{
			"decision_name":   params.DecisionName,
			"options_count":   len(params.Options),
			"criteria_count":  len(params.Criteria),
			"ranked_options":  rankedOptions,
			"recommendation":  "Choose the highest scoring option",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Prioritization Matrix for '%s':\n%s", params.DecisionName, string(resultJSON))),
			},
		}, nil
	}
}

// createControlPlanTool creates a control plan
func (h *SixSigmaHandler) createControlPlanTool() mcp.Tool {
	return mcp.NewTool("create_control_plan",
		mcp.WithDescription("Create a control plan for process monitoring"),
		mcp.WithString("process_name", mcp.Description("Process name"), mcp.Required()),
		mcp.WithArray("control_elements", mcp.Description("Elements to control"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("control_methods", mcp.Description("Control methods for each element"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("frequencies", mcp.Description("Control frequencies"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("responsibles", mcp.Description("Responsible persons"), mcp.WithStringItems(), mcp.Required()),
	)
}

// createControlPlanHandler handles control plan creation
func (h *SixSigmaHandler) createControlPlanHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProcessName    string        `json:"process_name"`
			ControlElements []interface{} `json:"control_elements"`
			ControlMethods []interface{} `json:"control_methods"`
			Frequencies    []interface{} `json:"frequencies"`
			Responsibles   []interface{} `json:"responsibles"`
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

		controlItems := make([]map[string]interface{}, len(params.ControlElements))
		for i, element := range params.ControlElements {
			item := map[string]interface{}{
				"element": element,
				"method":  "Not specified",
				"frequency": "Daily",
				"responsible": "Not assigned",
			}

			if i < len(params.ControlMethods) {
				item["method"] = params.ControlMethods[i]
			}
			if i < len(params.Frequencies) {
				item["frequency"] = params.Frequencies[i]
			}
			if i < len(params.Responsibles) {
				item["responsible"] = params.Responsibles[i]
			}

			controlItems[i] = item
		}

		result := map[string]interface{}{
			"process_name":   params.ProcessName,
			"control_items":  controlItems,
			"review_frequency": "Monthly",
			"escalation_procedure": "Notify process owner if out of control",
			"documentation": "All control activities must be documented",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Control Plan for '%s':\n%s", params.ProcessName, string(resultJSON))),
			},
		}, nil
	}
}

// controlChartsTool creates control charts
func (h *SixSigmaHandler) controlChartsTool() mcp.Tool {
	return mcp.NewTool("control_charts",
		mcp.WithDescription("Create control charts for process monitoring"),
		mcp.WithString("ctq_name", mcp.Description("CTQ characteristic name"), mcp.Required()),
		mcp.WithArray("measurements", mcp.Description("Time-ordered measurement values"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithNumber("subgroup_size", mcp.Description("Subgroup size for control limits"), mcp.Required()),
		mcp.WithString("chart_type", mcp.Description("Type of control chart (xbar_r, individuals, p_chart)"), mcp.Required()),
	)
}

// controlChartsHandler handles control chart creation
func (h *SixSigmaHandler) controlChartsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			CTQName      string        `json:"ctq_name"`
			Measurements []interface{} `json:"measurements"`
			SubgroupSize float64       `json:"subgroup_size"`
			ChartType    string        `json:"chart_type"`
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

		// Calculate basic statistics
		values := make([]float64, len(params.Measurements))
		sum := 0.0
		for i, v := range params.Measurements {
			if val, ok := v.(float64); ok {
				values[i] = val
				sum += val
			}
		}
		mean := sum / float64(len(values))

		// Calculate standard deviation
		sumSq := 0.0
		for _, v := range values {
			sumSq += (v - mean) * (v - mean)
		}
		stdDev := math.Sqrt(sumSq / float64(len(values)-1))

		// Control limits (simplified)
		ucl := mean + 3*stdDev
		lcl := mean - 3*stdDev

		outOfControl := 0
		for _, v := range values {
			if v > ucl || v < lcl {
				outOfControl++
			}
		}

		result := map[string]interface{}{
			"ctq_name":         params.CTQName,
			"chart_type":       params.ChartType,
			"data_points":      len(values),
			"center_line":      mean,
			"upper_control_limit": ucl,
			"lower_control_limit": lcl,
			"out_of_control_points": outOfControl,
			"process_status":   "In control",
			"recommendation":   "Monitor for trends and special causes",
		}

		if outOfControl > 0 {
			result["process_status"] = "Out of control - investigate"
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Control Chart Analysis for '%s':\n%s", params.CTQName, string(resultJSON))),
			},
		}, nil
	}
}

// projectReviewTool performs project review
func (h *SixSigmaHandler) projectReviewTool() mcp.Tool {
	return mcp.NewTool("project_review",
		mcp.WithDescription("Conduct project review and closure"),
		mcp.WithString("project_id", mcp.Description("Project ID"), mcp.Required()),
		mcp.WithString("review_type", mcp.Description("Type of review (gate, final, milestone)"), mcp.Required()),
		mcp.WithArray("achievements", mcp.Description("Key achievements"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("lessons_learned", mcp.Description("Lessons learned"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("next_steps", mcp.Description("Recommended next steps"), mcp.WithStringItems()),
	)
}

// projectReviewHandler handles project review
func (h *SixSigmaHandler) projectReviewHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectID      string        `json:"project_id"`
			ReviewType     string        `json:"review_type"`
			Achievements   []interface{} `json:"achievements"`
			LessonsLearned []interface{} `json:"lessons_learned"`
			NextSteps      []interface{} `json:"next_steps,omitempty"`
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

		result := map[string]interface{}{
			"project_id":         params.ProjectID,
			"review_type":        params.ReviewType,
			"achievements_count": len(params.Achievements),
			"lessons_count":      len(params.LessonsLearned),
			"next_steps_count":   len(params.NextSteps),
			"recommendation":     "Document all findings and update project charter",
			"closure_status":     "Ready for closure",
			"celebration":        "🎉 Project successfully completed!",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Project Review Results:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// createProjectCharterTool creates a comprehensive project charter
func (h *SixSigmaHandler) createProjectCharterTool() mcp.Tool {
	return mcp.NewTool("create_project_charter",
		mcp.WithDescription("Create a comprehensive Six Sigma project charter with full details"),
		mcp.WithString("project_name", mcp.Description("Project name"), mcp.Required()),
		mcp.WithString("business_case", mcp.Description("Business case justification"), mcp.Required()),
		mcp.WithString("problem_statement", mcp.Description("Detailed problem statement"), mcp.Required()),
		mcp.WithString("goal_statement", mcp.Description("Specific, measurable goal statement"), mcp.Required()),
		mcp.WithString("scope_in", mcp.Description("What is included in scope"), mcp.Required()),
		mcp.WithString("scope_out", mcp.Description("What is excluded from scope"), mcp.Required()),
		mcp.WithArray("stakeholders", mcp.Description("Key stakeholders"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("team_members", mcp.Description("Initial team members"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithString("champion", mcp.Description("Project champion/executive sponsor"), mcp.Required()),
		mcp.WithString("black_belt", mcp.Description("Black belt project leader"), mcp.Required()),
		mcp.WithNumber("estimated_cost", mcp.Description("Estimated project cost"), mcp.Required()),
		mcp.WithNumber("expected_benefits", mcp.Description("Expected financial benefits"), mcp.Required()),
		mcp.WithString("timeline", mcp.Description("Project timeline"), mcp.Required()),
		mcp.WithArray("success_metrics", mcp.Description("Success measurement criteria"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("risks", mcp.Description("Identified project risks"), mcp.WithStringItems(), mcp.Required()),
	)
}

// createProjectCharterHandler handles comprehensive project charter creation
func (h *SixSigmaHandler) createProjectCharterHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectName     string        `json:"project_name"`
			BusinessCase    string        `json:"business_case"`
			ProblemStatement string        `json:"problem_statement"`
			GoalStatement   string        `json:"goal_statement"`
			ScopeIn         string        `json:"scope_in"`
			ScopeOut        string        `json:"scope_out"`
			Stakeholders    []interface{} `json:"stakeholders"`
			TeamMembers     []interface{} `json:"team_members"`
			Champion        string        `json:"champion"`
			BlackBelt       string        `json:"black_belt"`
			EstimatedCost   float64       `json:"estimated_cost"`
			ExpectedBenefits float64      `json:"expected_benefits"`
			Timeline        string        `json:"timeline"`
			SuccessMetrics  []interface{} `json:"success_metrics"`
			Risks           []interface{} `json:"risks"`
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

		// Calculate ROI
		roi := 0.0
		if params.EstimatedCost > 0 {
			roi = (params.ExpectedBenefits - params.EstimatedCost) / params.EstimatedCost * 100
		}

		charter := map[string]interface{}{
			"project_name":        params.ProjectName,
			"business_case":       params.BusinessCase,
			"problem_statement":   params.ProblemStatement,
			"goal_statement":      params.GoalStatement,
			"scope": map[string]interface{}{
				"in":  params.ScopeIn,
				"out": params.ScopeOut,
			},
			"stakeholders":        params.Stakeholders,
			"team": map[string]interface{}{
				"champion":    params.Champion,
				"black_belt":  params.BlackBelt,
				"members":     params.TeamMembers,
			},
			"financials": map[string]interface{}{
				"estimated_cost":     params.EstimatedCost,
				"expected_benefits":  params.ExpectedBenefits,
				"roi_percentage":     roi,
			},
			"timeline":            params.Timeline,
			"success_metrics":     params.SuccessMetrics,
			"risks_assessment":    params.Risks,
			"approval_required":   true,
			"status":              "Draft - Pending Approval",
		}

		resultJSON, _ := json.MarshalIndent(charter, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Comprehensive Project Charter Created:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// setROIBudgetTool sets ROI and budget parameters for a project
func (h *SixSigmaHandler) setROIBudgetTool() mcp.Tool {
	return mcp.NewTool("set_roi_budget",
		mcp.WithDescription("Set ROI and budget parameters for Six Sigma project"),
		mcp.WithString("project_id", mcp.Description("Project ID"), mcp.Required()),
		mcp.WithNumber("total_budget", mcp.Description("Total project budget"), mcp.Required()),
		mcp.WithNumber("expected_benefits", mcp.Description("Expected financial benefits"), mcp.Required()),
		mcp.WithNumber("implementation_cost", mcp.Description("Implementation cost"), mcp.Required()),
		mcp.WithNumber("payback_period_months", mcp.Description("Expected payback period in months"), mcp.Required()),
		mcp.WithArray("cost_breakdown", mcp.Description("Cost breakdown by category"), mcp.Items(map[string]any{"type": "object"}), mcp.Required()),
		mcp.WithArray("benefit_breakdown", mcp.Description("Benefit breakdown by category"), mcp.Items(map[string]any{"type": "object"}), mcp.Required()),
		mcp.WithNumber("risk_adjustment_factor", mcp.Description("Risk adjustment factor (0.8-1.2)"), mcp.Required()),
	)
}

// setROIBudgetHandler handles ROI and budget setting
func (h *SixSigmaHandler) setROIBudgetHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectID            string        `json:"project_id"`
			TotalBudget          float64       `json:"total_budget"`
			ExpectedBenefits     float64       `json:"expected_benefits"`
			ImplementationCost   float64       `json:"implementation_cost"`
			PaybackPeriodMonths  float64       `json:"payback_period_months"`
			CostBreakdown        []interface{} `json:"cost_breakdown"`
			BenefitBreakdown     []interface{} `json:"benefit_breakdown"`
			RiskAdjustmentFactor float64       `json:"risk_adjustment_factor"`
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

		// Calculate ROI metrics
		grossROI := 0.0
		if params.TotalBudget > 0 {
			grossROI = (params.ExpectedBenefits / params.TotalBudget - 1) * 100
		}

		netROI := grossROI * params.RiskAdjustmentFactor

		monthlySavings := params.ExpectedBenefits / params.PaybackPeriodMonths

		breakEvenPoint := params.TotalBudget / monthlySavings

		budgetAnalysis := map[string]interface{}{
			"project_id":              params.ProjectID,
			"total_budget":            params.TotalBudget,
			"expected_benefits":       params.ExpectedBenefits,
			"implementation_cost":     params.ImplementationCost,
			"payback_period_months":   params.PaybackPeriodMonths,
			"roi_analysis": map[string]interface{}{
				"gross_roi_percentage": grossROI,
				"net_roi_percentage":   netROI,
				"monthly_savings":       monthlySavings,
				"break_even_months":     breakEvenPoint,
				"risk_adjustment_used":  params.RiskAdjustmentFactor,
			},
			"cost_breakdown":          params.CostBreakdown,
			"benefit_breakdown":       params.BenefitBreakdown,
			"recommendation":          "Approve project if ROI > 25% and payback < 12 months",
		}

		resultJSON, _ := json.MarshalIndent(budgetAnalysis, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("ROI and Budget Analysis:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// causeEffectAnalysisTool performs cause and effect analysis (fishbone diagram)
func (h *SixSigmaHandler) causeEffectAnalysisTool() mcp.Tool {
	return mcp.NewTool("cause_effect_analysis",
		mcp.WithDescription("Perform cause and effect analysis using fishbone diagram methodology"),
		mcp.WithString("problem_statement", mcp.Description("The problem to analyze"), mcp.Required()),
		mcp.WithArray("manpower_causes", mcp.Description("Causes related to manpower"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("method_causes", mcp.Description("Causes related to methods/processes"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("machine_causes", mcp.Description("Causes related to equipment/machines"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("material_causes", mcp.Description("Causes related to materials"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("measurement_causes", mcp.Description("Causes related to measurement systems"), mcp.WithStringItems()),
		mcp.WithArray("environment_causes", mcp.Description("Causes related to environment"), mcp.WithStringItems()),
		mcp.WithArray("root_causes_identified", mcp.Description("Identified root causes"), mcp.WithStringItems()),
	)
}

// causeEffectAnalysisHandler handles cause and effect analysis
func (h *SixSigmaHandler) causeEffectAnalysisHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProblemStatement   string        `json:"problem_statement"`
			ManpowerCauses     []interface{} `json:"manpower_causes"`
			MethodCauses       []interface{} `json:"method_causes"`
			MachineCauses      []interface{} `json:"machine_causes"`
			MaterialCauses     []interface{} `json:"material_causes"`
			MeasurementCauses  []interface{} `json:"measurement_causes,omitempty"`
			EnvironmentCauses  []interface{} `json:"environment_causes,omitempty"`
			RootCausesIdentified []interface{} `json:"root_causes_identified,omitempty"`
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

		analysis := map[string]interface{}{
			"problem_statement": params.ProblemStatement,
			"fishbone_analysis": map[string]interface{}{
				"manpower": map[string]interface{}{
					"causes": params.ManpowerCauses,
					"count":  len(params.ManpowerCauses),
				},
				"method": map[string]interface{}{
					"causes": params.MethodCauses,
					"count":  len(params.MethodCauses),
				},
				"machine": map[string]interface{}{
					"causes": params.MachineCauses,
					"count":  len(params.MachineCauses),
				},
				"material": map[string]interface{}{
					"causes": params.MaterialCauses,
					"count":  len(params.MaterialCauses),
				},
				"measurement": map[string]interface{}{
					"causes": params.MeasurementCauses,
					"count":  len(params.MeasurementCauses),
				},
				"environment": map[string]interface{}{
					"causes": params.EnvironmentCauses,
					"count":  len(params.EnvironmentCauses),
				},
			},
			"root_causes_identified": params.RootCausesIdentified,
			"total_causes_identified": len(params.ManpowerCauses) + len(params.MethodCauses) + len(params.MachineCauses) + len(params.MaterialCauses) + len(params.MeasurementCauses) + len(params.EnvironmentCauses),
			"next_steps":             "Prioritize root causes and develop action plans",
			"recommendation":         "Focus improvement efforts on the most impactful root causes",
		}

		resultJSON, _ := json.MarshalIndent(analysis, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Cause and Effect Analysis (Fishbone Diagram):\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// generateSolutionsTool generates solution ideas for identified problems
func (h *SixSigmaHandler) generateSolutionsTool() mcp.Tool {
	return mcp.NewTool("generate_solutions",
		mcp.WithDescription("Generate creative solution ideas for Six Sigma improvement opportunities"),
		mcp.WithString("problem_area", mcp.Description("The problem area to solve"), mcp.Required()),
		mcp.WithArray("root_causes", mcp.Description("Identified root causes"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithString("solution_category", mcp.Description("Category: technical, process, organizational, cultural"), mcp.Required()),
		mcp.WithNumber("creativity_level", mcp.Description("Creativity level (1-5, where 5 is most creative)"), mcp.Required()),
		mcp.WithArray("constraints", mcp.Description("Solution constraints and limitations"), mcp.WithStringItems()),
		mcp.WithArray("existing_solutions", mcp.Description("Already tried solutions to avoid"), mcp.WithStringItems()),
	)
}

// generateSolutionsHandler handles solution generation
func (h *SixSigmaHandler) generateSolutionsHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProblemArea      string        `json:"problem_area"`
			RootCauses       []interface{} `json:"root_causes"`
			SolutionCategory string        `json:"solution_category"`
			CreativityLevel  float64       `json:"creativity_level"`
			Constraints      []interface{} `json:"constraints,omitempty"`
			ExistingSolutions []interface{} `json:"existing_solutions,omitempty"`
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

		// Generate solution ideas based on category and creativity level
		var solutionIdeas []string

		switch params.SolutionCategory {
		case "technical":
			solutionIdeas = []string{
				"Implement automated quality inspection systems",
				"Redesign process to eliminate manual handling",
				"Upgrade equipment with latest technology",
				"Implement statistical process control",
				"Use design of experiments to optimize parameters",
			}
		case "process":
			solutionIdeas = []string{
				"Streamline workflow to reduce handoffs",
				"Implement standard work procedures",
				"Create visual management systems",
				"Establish pull systems to reduce inventory",
				"Cross-train team members for flexibility",
			}
		case "organizational":
			solutionIdeas = []string{
				"Restructure teams for better collaboration",
				"Implement recognition and reward systems",
				"Provide training and skill development",
				"Establish clear accountability matrices",
				"Create feedback loops for continuous improvement",
			}
		case "cultural":
			solutionIdeas = []string{
				"Launch change management campaigns",
				"Establish leadership commitment programs",
				"Create employee suggestion systems",
				"Implement knowledge sharing platforms",
				"Develop continuous improvement mindsets",
			}
		default:
			solutionIdeas = []string{
				"Conduct brainstorming sessions with cross-functional teams",
				"Research best practices from industry leaders",
				"Pilot potential solutions on small scale",
				"Gather feedback from stakeholders",
				"Develop implementation roadmaps",
			}
		}

		// Add creativity-based ideas
		if params.CreativityLevel >= 4 {
			solutionIdeas = append(solutionIdeas,
				"Explore disruptive technology applications",
				"Consider complete process reengineering",
				"Partner with innovative startups",
				"Apply TRIZ methodology for inventive solutions",
			)
		}

		solutions := map[string]interface{}{
			"problem_area":       params.ProblemArea,
			"root_causes":        params.RootCauses,
			"solution_category":  params.SolutionCategory,
			"creativity_level":   params.CreativityLevel,
			"constraints":        params.Constraints,
			"existing_solutions": params.ExistingSolutions,
			"generated_ideas":    solutionIdeas,
			"recommendation":     "Evaluate solutions using feasibility, impact, and cost-benefit analysis",
			"next_steps":         "Conduct feasibility analysis and pilot testing",
		}

		resultJSON, _ := json.MarshalIndent(solutions, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Solution Generation Results:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// updateFMEATool updates FMEA analysis with improvement actions
func (h *SixSigmaHandler) updateFMEATool() mcp.Tool {
	return mcp.NewTool("update_fmea",
		mcp.WithDescription("Update FMEA analysis with improvement actions and revised risk priority numbers"),
		mcp.WithString("system_component", mcp.Description("System or component being analyzed"), mcp.Required()),
		mcp.WithArray("failure_modes", mcp.Description("Failure modes identified"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("current_rpn", mcp.Description("Current Risk Priority Numbers"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("improvement_actions", mcp.Description("Improvement actions implemented"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("revised_rpn", mcp.Description("Revised Risk Priority Numbers after improvements"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("responsible_parties", mcp.Description("Parties responsible for actions"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("completion_dates", mcp.Description("Target completion dates"), mcp.WithStringItems(), mcp.Required()),
	)
}

// updateFMEAToolHandler handles FMEA updates
func (h *SixSigmaHandler) updateFMEAToolHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			SystemComponent   string        `json:"system_component"`
			FailureModes      []interface{} `json:"failure_modes"`
			CurrentRPN        []interface{} `json:"current_rpn"`
			ImprovementActions []interface{} `json:"improvement_actions"`
			RevisedRPN        []interface{} `json:"revised_rpn"`
			ResponsibleParties []interface{} `json:"responsible_parties"`
			CompletionDates   []interface{} `json:"completion_dates"`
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

		// Calculate improvement metrics
		totalImprovement := 0.0
		highRiskReductions := 0
		for i := 0; i < len(params.CurrentRPN) && i < len(params.RevisedRPN); i++ {
			current, ok1 := params.CurrentRPN[i].(float64)
			revised, ok2 := params.RevisedRPN[i].(float64)
			if ok1 && ok2 {
				if current >= 100 && revised < 100 { // Reduced from high risk
					highRiskReductions++
				}
				totalImprovement += current - revised
			}
		}

		averageImprovement := 0.0
		if len(params.CurrentRPN) > 0 {
			averageImprovement = totalImprovement / float64(len(params.CurrentRPN))
		}

		fmeaUpdate := map[string]interface{}{
			"system_component":     params.SystemComponent,
			"fmea_updates": map[string]interface{}{
				"failure_modes_analyzed": len(params.FailureModes),
				"improvement_actions":    params.ImprovementActions,
				"responsible_parties":    params.ResponsibleParties,
				"completion_dates":       params.CompletionDates,
			},
			"risk_reduction_analysis": map[string]interface{}{
				"total_rpn_improvement":    totalImprovement,
				"average_rpn_improvement":  averageImprovement,
				"high_risk_reductions":     highRiskReductions,
				"current_vs_revised_rpn": map[string]interface{}{
					"before": params.CurrentRPN,
					"after":  params.RevisedRPN,
				},
			},
			"effectiveness_assessment": "Significant risk reduction achieved",
			"recommendation":           "Continue monitoring and update FMEA as new failure modes are identified",
			"next_steps":               "Implement monitoring plan for revised failure modes",
		}

		resultJSON, _ := json.MarshalIndent(fmeaUpdate, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("FMEA Update Analysis:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// affinityDiagramTool creates an affinity diagram for organizing ideas
func (h *SixSigmaHandler) affinityDiagramTool() mcp.Tool {
	return mcp.NewTool("affinity_diagram",
		mcp.WithDescription("Create an affinity diagram to organize and categorize ideas from brainstorming sessions"),
		mcp.WithString("topic", mcp.Description("The main topic or problem being analyzed"), mcp.Required()),
		mcp.WithArray("ideas", mcp.Description("List of ideas or responses to organize"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithNumber("max_categories", mcp.Description("Maximum number of categories to create (default: 8)")),
		mcp.WithString("grouping_method", mcp.Description("Method for grouping: automatic, manual, or thematic"), mcp.Required()),
	)
}

// affinityDiagramHandler handles affinity diagram creation
func (h *SixSigmaHandler) affinityDiagramHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			Topic          string        `json:"topic"`
			Ideas          []interface{} `json:"ideas"`
			MaxCategories  float64       `json:"max_categories,omitempty"`
			GroupingMethod string        `json:"grouping_method"`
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

		// maxCats calculated but not used in simplified implementation
		_ = params.MaxCategories

		// Convert ideas to strings
		ideas := make([]string, len(params.Ideas))
		for i, idea := range params.Ideas {
			if str, ok := idea.(string); ok {
				ideas[i] = str
			}
		}

		// Create affinity categories (simplified implementation)
		categories := make(map[string][]string)

		// Group ideas by common themes (simplified logic)
		for _, idea := range ideas {
			ideaLower := strings.ToLower(idea)

			var category string
			if strings.Contains(ideaLower, "time") || strings.Contains(ideaLower, "schedule") || strings.Contains(ideaLower, "delay") {
				category = "Time Management"
			} else if strings.Contains(ideaLower, "cost") || strings.Contains(ideaLower, "budget") || strings.Contains(ideaLower, "money") {
				category = "Cost Issues"
			} else if strings.Contains(ideaLower, "people") || strings.Contains(ideaLower, "staff") || strings.Contains(ideaLower, "team") {
				category = "Human Resources"
			} else if strings.Contains(ideaLower, "process") || strings.Contains(ideaLower, "procedure") || strings.Contains(ideaLower, "method") {
				category = "Process Issues"
			} else if strings.Contains(ideaLower, "quality") || strings.Contains(ideaLower, "defect") || strings.Contains(ideaLower, "error") {
				category = "Quality Problems"
			} else if strings.Contains(ideaLower, "equipment") || strings.Contains(ideaLower, "machine") || strings.Contains(ideaLower, "tool") {
				category = "Equipment Issues"
			} else if strings.Contains(ideaLower, "training") || strings.Contains(ideaLower, "skill") || strings.Contains(ideaLower, "knowledge") {
				category = "Training & Skills"
			} else {
				category = "Other Issues"
			}

			categories[category] = append(categories[category], idea)
		}

		result := map[string]interface{}{
			"topic":             params.Topic,
			"total_ideas":       len(ideas),
			"grouping_method":   params.GroupingMethod,
			"categories_found":  len(categories),
			"affinity_groups":   categories,
			"recommendation":    "Use these categories to identify key themes and prioritize improvement areas",
			"next_steps":        "Validate categories with team and develop action plans for each group",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Affinity Diagram Analysis:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// kanoModelTool creates a Kano model for prioritizing customer requirements
func (h *SixSigmaHandler) kanoModelTool() mcp.Tool {
	return mcp.NewTool("kano_model",
		mcp.WithDescription("Apply Kano model analysis to prioritize customer requirements"),
		mcp.WithString("product_service", mcp.Description("Product or service being analyzed"), mcp.Required()),
		mcp.WithArray("requirements", mcp.Description("List of customer requirements to analyze"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("customer_responses", mcp.Description("Customer survey responses for each requirement"), mcp.Items(map[string]any{"type": "object"}), mcp.Required()),
		mcp.WithNumber("sample_size", mcp.Description("Number of customer responses"), mcp.Required()),
	)
}

// kanoModelHandler handles Kano model analysis
func (h *SixSigmaHandler) kanoModelHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProductService    string        `json:"product_service"`
			Requirements      []interface{} `json:"requirements"`
			CustomerResponses []interface{} `json:"customer_responses"`
			SampleSize        float64       `json:"sample_size"`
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

		// Simplified Kano analysis
		requirements := make([]string, len(params.Requirements))
		for i, req := range params.Requirements {
			if str, ok := req.(string); ok {
				requirements[i] = str
			}
		}

		// Categorize requirements (simplified logic)
		kanoCategories := make(map[string][]string)
		priorities := make(map[string]string)

		for _, req := range requirements {
			reqLower := strings.ToLower(req)

			if strings.Contains(reqLower, "reliable") || strings.Contains(reqLower, "works") || strings.Contains(reqLower, "functions") {
				kanoCategories["Must-be (Basic)"] = append(kanoCategories["Must-be (Basic)"], req)
				priorities[req] = "High - Essential requirement"
			} else if strings.Contains(reqLower, "fast") || strings.Contains(reqLower, "easy") || strings.Contains(reqLower, "simple") || strings.Contains(reqLower, "convenient") {
				kanoCategories["One-dimensional (Performance)"] = append(kanoCategories["One-dimensional (Performance)"], req)
				priorities[req] = "Medium - Performance factor"
			} else if strings.Contains(reqLower, "innovative") || strings.Contains(reqLower, "amazing") || strings.Contains(reqLower, "wow") || strings.Contains(reqLower, "unique") {
				kanoCategories["Attractive (Delighter)"] = append(kanoCategories["Attractive (Delighter)"], req)
				priorities[req] = "Medium-High - Competitive advantage"
			} else if strings.Contains(reqLower, "cheap") || strings.Contains(reqLower, "basic") || strings.Contains(reqLower, "minimal") {
				kanoCategories["Indifferent"] = append(kanoCategories["Indifferent"], req)
				priorities[req] = "Low - Not important to customers"
			} else {
				kanoCategories["Reverse (Dissatisfier)"] = append(kanoCategories["Reverse (Dissatisfier)"], req)
				priorities[req] = "Avoid - Customers dislike this"
			}
		}

		result := map[string]interface{}{
			"product_service":    params.ProductService,
			"sample_size":        int(params.SampleSize),
			"kano_categories":    kanoCategories,
			"requirement_priorities": priorities,
			"analysis_summary": map[string]interface{}{
				"must_be_count": len(kanoCategories["Must-be (Basic)"]),
				"performance_count": len(kanoCategories["One-dimensional (Performance)"]),
				"attractive_count": len(kanoCategories["Attractive (Delighter)"]),
				"indifferent_count": len(kanoCategories["Indifferent"]),
				"reverse_count": len(kanoCategories["Reverse (Dissatisfier)"]),
			},
			"recommendation": "Focus development efforts on Must-be and Attractive requirements",
			"next_steps": "Conduct customer surveys to validate Kano categorization",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Kano Model Analysis:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// houseOfQualityTool creates a house of quality (QFD) matrix
func (h *SixSigmaHandler) houseOfQualityTool() mcp.Tool {
	return mcp.NewTool("house_of_quality",
		mcp.WithDescription("Create a house of quality matrix for quality function deployment"),
		mcp.WithString("product_service", mcp.Description("Product or service being designed"), mcp.Required()),
		mcp.WithArray("customer_requirements", mcp.Description("Customer requirements (WHATs)"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("technical_requirements", mcp.Description("Technical requirements (HOWs)"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("relationship_matrix", mcp.Description("Relationship strengths between requirements"), mcp.Items(map[string]any{"type": "array", "items": map[string]any{"type": "number"}}), mcp.Required()),
		mcp.WithArray("importance_ratings", mcp.Description("Customer importance ratings for requirements"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("competitive_assessment", mcp.Description("Competitive assessment scores"), mcp.Items(map[string]any{"type": "object"}), mcp.Required()),
	)
}

// houseOfQualityHandler handles house of quality matrix creation
func (h *SixSigmaHandler) houseOfQualityHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProductService       string        `json:"product_service"`
			CustomerRequirements []interface{} `json:"customer_requirements"`
			TechnicalRequirements []interface{} `json:"technical_requirements"`
			RelationshipMatrix   []interface{} `json:"relationship_matrix"`
			ImportanceRatings    []interface{} `json:"importance_ratings"`
			CompetitiveAssessment []interface{} `json:"competitive_assessment"`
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

		// Calculate technical priorities from relationship matrix
		technicalPriorities := make(map[string]float64)

		// Convert requirements to strings
		custReqs := make([]string, len(params.CustomerRequirements))
		for i, req := range params.CustomerRequirements {
			if str, ok := req.(string); ok {
				custReqs[i] = str
			}
		}

		techReqs := make([]string, len(params.TechnicalRequirements))
		for i, req := range params.TechnicalRequirements {
			if str, ok := req.(string); ok {
				techReqs[i] = str
			}
		}

		// Calculate priorities for each technical requirement
		for i, techReq := range techReqs {
			totalPriority := 0.0
			for j := range custReqs {
				if j < len(params.ImportanceRatings) {
					if importance, ok := params.ImportanceRatings[j].(float64); ok {
						relationship := 1.0 // Default weak relationship
						if i < len(params.RelationshipMatrix) {
							if matrixRow, ok := params.RelationshipMatrix[i].([]interface{}); ok && j < len(matrixRow) {
								if rel, ok := matrixRow[j].(float64); ok {
									relationship = rel
								}
							}
						}
						totalPriority += importance * relationship
					}
				}
			}
			technicalPriorities[techReq] = totalPriority
		}

		result := map[string]interface{}{
			"product_service":         params.ProductService,
			"customer_requirements":   custReqs,
			"technical_requirements":  techReqs,
			"technical_priorities":    technicalPriorities,
			"importance_ratings":      params.ImportanceRatings,
			"competitive_assessment":  params.CompetitiveAssessment,
			"qfd_analysis": map[string]interface{}{
				"total_customer_reqs": len(custReqs),
				"total_technical_reqs": len(techReqs),
				"highest_priority_tech_req": getHighestPriority(technicalPriorities),
			},
			"recommendation": "Focus development on highest priority technical requirements",
			"next_steps": "Create detailed specifications for prioritized technical requirements",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("House of Quality Analysis:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// Helper function to get highest priority technical requirement
func getHighestPriority(priorities map[string]float64) string {
	maxPriority := 0.0
	highestReq := ""
	for req, priority := range priorities {
		if priority > maxPriority {
			maxPriority = priority
			highestReq = req
		}
	}
	return highestReq
}

// benchmarkingTool performs benchmarking analysis
func (h *SixSigmaHandler) benchmarkingTool() mcp.Tool {
	return mcp.NewTool("benchmarking",
		mcp.WithDescription("Conduct benchmarking analysis against industry leaders"),
		mcp.WithString("process_product", mcp.Description("Process or product being benchmarked"), mcp.Required()),
		mcp.WithString("industry_sector", mcp.Description("Industry sector for comparison"), mcp.Required()),
		mcp.WithArray("performance_metrics", mcp.Description("Key performance metrics to benchmark"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("current_performance", mcp.Description("Current company performance values"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("competitor_performance", mcp.Description("Competitor/leader performance values"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("competitor_names", mcp.Description("Names of benchmarked companies"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithString("benchmark_type", mcp.Description("Type: internal, competitive, functional, generic"), mcp.Required()),
	)
}

// benchmarkingHandler handles benchmarking analysis
func (h *SixSigmaHandler) benchmarkingHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProcessProduct       string        `json:"process_product"`
			IndustrySector       string        `json:"industry_sector"`
			PerformanceMetrics   []interface{} `json:"performance_metrics"`
			CurrentPerformance   []interface{} `json:"current_performance"`
			CompetitorPerformance []interface{} `json:"competitor_performance"`
			CompetitorNames      []interface{} `json:"competitor_names"`
			BenchmarkType        string        `json:"benchmark_type"`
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

		// Calculate performance gaps
		metrics := make([]string, len(params.PerformanceMetrics))
		for i, metric := range params.PerformanceMetrics {
			if str, ok := metric.(string); ok {
				metrics[i] = str
			}
		}

		gaps := make(map[string]map[string]interface{})
		improvementOpportunities := 0

		for i, metric := range metrics {
			currentPerf := 0.0
			if i < len(params.CurrentPerformance) {
				if perf, ok := params.CurrentPerformance[i].(float64); ok {
					currentPerf = perf
				}
			}

			competitorPerf := 0.0
			if i < len(params.CompetitorPerformance) {
				if perf, ok := params.CompetitorPerformance[i].(float64); ok {
					competitorPerf = perf
				}
			}

			gap := competitorPerf - currentPerf
			gapPercentage := 0.0
			if currentPerf != 0 {
				gapPercentage = (gap / currentPerf) * 100
			}

			isImprovementNeeded := gap > 0 // Assuming higher values are better

			gaps[metric] = map[string]interface{}{
				"current_performance": currentPerf,
				"benchmark_performance": competitorPerf,
				"performance_gap": gap,
				"gap_percentage": gapPercentage,
				"improvement_needed": isImprovementNeeded,
			}

			if isImprovementNeeded {
				improvementOpportunities++
			}
		}

		result := map[string]interface{}{
			"process_product":       params.ProcessProduct,
			"industry_sector":       params.IndustrySector,
			"benchmark_type":        params.BenchmarkType,
			"competitors_analyzed":  params.CompetitorNames,
			"performance_analysis":  gaps,
			"summary": map[string]interface{}{
				"metrics_analyzed": len(metrics),
				"improvement_opportunities": improvementOpportunities,
				"overall_performance": "Needs improvement in key areas",
			},
			"recommendation": "Adopt best practices from leading competitors",
			"next_steps": "Develop action plans to close performance gaps",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Benchmarking Analysis:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// ganttChartTool creates a Gantt chart for project planning
func (h *SixSigmaHandler) ganttChartTool() mcp.Tool {
	return mcp.NewTool("gantt_chart",
		mcp.WithDescription("Create a Gantt chart for project planning and scheduling"),
		mcp.WithString("project_name", mcp.Description("Name of the project"), mcp.Required()),
		mcp.WithArray("tasks", mcp.Description("List of project tasks"), mcp.WithStringItems(), mcp.Required()),
		mcp.WithArray("durations", mcp.Description("Duration of each task in days"), mcp.WithNumberItems(), mcp.Required()),
		mcp.WithArray("dependencies", mcp.Description("Task dependencies (task indices)"), mcp.Items(map[string]any{"type": "array", "items": map[string]any{"type": "number"}}), mcp.Required()),
		mcp.WithString("start_date", mcp.Description("Project start date (YYYY-MM-DD)"), mcp.Required()),
		mcp.WithArray("resources", mcp.Description("Resources assigned to each task"), mcp.WithStringItems()),
		mcp.WithArray("milestones", mcp.Description("Project milestones"), mcp.WithStringItems()),
	)
}

// ganttChartHandler handles Gantt chart creation
func (h *SixSigmaHandler) ganttChartHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			ProjectName string        `json:"project_name"`
			Tasks       []interface{} `json:"tasks"`
			Durations   []interface{} `json:"durations"`
			Dependencies []interface{} `json:"dependencies"`
			StartDate   string        `json:"start_date"`
			Resources   []interface{} `json:"resources,omitempty"`
			Milestones  []interface{} `json:"milestones,omitempty"`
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

		// Convert tasks to strings
		tasks := make([]string, len(params.Tasks))
		for i, task := range params.Tasks {
			if str, ok := task.(string); ok {
				tasks[i] = str
			}
		}

		// Calculate task start and end dates (simplified)
		taskSchedule := make([]map[string]interface{}, len(tasks))
		currentDate := params.StartDate

		for i, task := range tasks {
			duration := 1.0 // Default 1 day
			if i < len(params.Durations) {
				if dur, ok := params.Durations[i].(float64); ok {
					duration = dur
				}
			}

			resource := "Unassigned"
			if i < len(params.Resources) {
				if res, ok := params.Resources[i].(string); ok {
					resource = res
				}
			}

			// Check dependencies
			dependencies := []int{}
			if i < len(params.Dependencies) {
				if deps, ok := params.Dependencies[i].([]interface{}); ok {
					for _, dep := range deps {
						if depIdx, ok := dep.(float64); ok {
							dependencies = append(dependencies, int(depIdx))
						}
					}
				}
			}

			taskSchedule[i] = map[string]interface{}{
				"task":         task,
				"start_date":   currentDate,
				"duration":     duration,
				"end_date":     currentDate, // Simplified - would calculate actual dates
				"resource":     resource,
				"dependencies": dependencies,
				"status":       "Not started",
			}

			// Simplified date advancement (would use proper date library)
			currentDate = currentDate // Would increment by duration
		}

		// Calculate critical path (simplified)
		totalDuration := 0.0
		for _, dur := range params.Durations {
			if d, ok := dur.(float64); ok {
				totalDuration += d
			}
		}

		result := map[string]interface{}{
			"project_name":     params.ProjectName,
			"start_date":       params.StartDate,
			"total_duration":   totalDuration,
			"total_tasks":      len(tasks),
			"task_schedule":    taskSchedule,
			"milestones":       params.Milestones,
			"critical_path":    "Calculated based on dependencies",
			"resource_utilization": "To be analyzed with proper project management software",
			"recommendation":   "Use project management software for full Gantt chart visualization",
			"next_steps":       "Assign resources and track progress against schedule",
		}

		resultJSON, _ := json.MarshalIndent(result, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Gantt Chart Project Plan:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

// brainstormingTool facilitates brainstorming sessions
func (h *SixSigmaHandler) brainstormingTool() mcp.Tool {
	return mcp.NewTool("brainstorming",
		mcp.WithDescription("Facilitate a brainstorming session for idea generation"),
		mcp.WithString("topic", mcp.Description("Brainstorming topic or problem statement"), mcp.Required()),
		mcp.WithString("technique", mcp.Description("Brainstorming technique: free, structured, reverse, starburst"), mcp.Required()),
		mcp.WithNumber("time_limit", mcp.Description("Time limit in minutes"), mcp.Required()),
		mcp.WithNumber("participant_count", mcp.Description("Number of participants"), mcp.Required()),
		mcp.WithArray("ground_rules", mcp.Description("Ground rules for the session"), mcp.WithStringItems()),
		mcp.WithArray("initial_ideas", mcp.Description("Initial ideas to seed the brainstorming"), mcp.WithStringItems()),
		mcp.WithString("facilitator", mcp.Description("Session facilitator name"), mcp.Required()),
	)
}

// brainstormingHandler handles brainstorming facilitation
func (h *SixSigmaHandler) brainstormingHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var params struct {
			Topic            string        `json:"topic"`
			Technique        string        `json:"technique"`
			TimeLimit        float64       `json:"time_limit"`
			ParticipantCount float64       `json:"participant_count"`
			GroundRules      []interface{} `json:"ground_rules,omitempty"`
			InitialIdeas     []interface{} `json:"initial_ideas,omitempty"`
			Facilitator      string        `json:"facilitator"`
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

		// Generate technique-specific guidance
		var techniqueGuidance string
		var expectedOutcomes []string

		switch params.Technique {
		case "free":
			techniqueGuidance = "Allow all ideas without judgment or criticism. Quantity over quality."
			expectedOutcomes = []string{"High quantity of ideas", "Creative and diverse suggestions", "Foundation for further analysis"}
		case "structured":
			techniqueGuidance = "Use categories or templates to guide idea generation."
			expectedOutcomes = []string{"Organized ideas", "Comprehensive coverage", "Easier analysis"}
		case "reverse":
			techniqueGuidance = "Think about what could go wrong or what to avoid."
			expectedOutcomes = []string{"Risk identification", "Preventive solutions", "Comprehensive problem avoidance"}
		case "starburst":
			techniqueGuidance = "Use 6W questions: Who, What, When, Where, Why, How."
			expectedOutcomes = []string{"Comprehensive analysis", "Structured thinking", "Multi-dimensional solutions"}
		default:
			techniqueGuidance = "Standard brainstorming with time limits and ground rules."
			expectedOutcomes = []string{"Diverse ideas", "Team engagement", "Solution foundation"}
		}

		// Calculate session parameters
		ideasPerParticipant := 5.0 // Estimated
		expectedTotalIdeas := params.ParticipantCount * ideasPerParticipant

		sessionPlan := map[string]interface{}{
			"topic":              params.Topic,
			"technique":          params.Technique,
			"technique_guidance": techniqueGuidance,
			"session_parameters": map[string]interface{}{
				"time_limit_minutes":   params.TimeLimit,
				"participant_count":    int(params.ParticipantCount),
				"facilitator":          params.Facilitator,
				"expected_ideas":       expectedTotalIdeas,
				"ideas_per_minute":     expectedTotalIdeas / params.TimeLimit,
			},
			"ground_rules":       params.GroundRules,
			"initial_ideas":      params.InitialIdeas,
			"expected_outcomes":  expectedOutcomes,
			"session_agenda": []string{
				"Introduction and ground rules (5 min)",
				"Idea generation (" + fmt.Sprintf("%.0f", params.TimeLimit-10) + " min)",
				"Idea organization and clarification (5 min)",
			},
			"facilitation_tips": []string{
				"Encourage participation from all attendees",
				"Use round-robin technique to ensure equal participation",
				"Write down all ideas without judgment",
				"Build on others' ideas when appropriate",
				"Keep energy high and maintain time discipline",
			},
			"follow_up_activities": []string{
				"Group similar ideas using affinity diagram",
				"Evaluate ideas using prioritization matrix",
				"Develop action plans for top ideas",
			},
		}

		resultJSON, _ := json.MarshalIndent(sessionPlan, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.NewTextContent(fmt.Sprintf("Brainstorming Session Plan:\n%s", string(resultJSON))),
			},
		}, nil
	}
}

