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

package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/domain/entity"
	"github.com/your-org/iso13053/internal/domain/port"
	"github.com/your-org/iso13053/internal/domain/valueobject"
)

// ProjectService handles project-related use cases
type ProjectService struct {
	projectRepo port.ProjectRepository
	queryRepo   port.ProjectQueryRepository
	eventBus    interface{}
}

// NewProjectService creates a new project service
func NewProjectService(
	projectRepo port.ProjectRepository,
	queryRepo port.ProjectQueryRepository,
	eventBus interface{},
) *ProjectService {
	return &ProjectService{
		projectRepo: projectRepo,
		queryRepo:   queryRepo,
		eventBus:    eventBus,
	}
}

// CreateProject creates a new Six Sigma project
func (s *ProjectService) CreateProject(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	// Create project entity
	project, err := entity.NewProject(req.Name, req.Problem, req.Goal)
	if err != nil {
		return nil, err
	}

	// Save project
	if err := s.projectRepo.Save(ctx, project); err != nil {
		return nil, err
	}

	// Emit event (simplified - in real implementation would create proper event)
	// For now, just return response

	return &dto.ProjectResponse{
		ID:        project.ID().String(),
		Name:      project.Name(),
		Problem:   project.Problem(),
		Goal:      project.Goal(),
		Phase:     project.Phase().String(),
		CreatedAt: project.CreatedAt(),
		Version:   project.Version(),
	}, nil
}

// GetProject retrieves a project by ID
func (s *ProjectService) GetProject(ctx context.Context, projectID string) (*dto.ProjectResponse, error) {
	// Parse project ID
	id, err := valueobject.NewIDFromString(projectID)
	if err != nil {
		return nil, fmt.Errorf("invalid project ID: %w", err)
	}

	// Retrieve project
	project, err := s.projectRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.ProjectResponse{
		ID:        project.ID().String(),
		Name:      project.Name(),
		Problem:   project.Problem(),
		Goal:      project.Goal(),
		Phase:     project.Phase().String(),
		CreatedAt: project.CreatedAt(),
		Version:   project.Version(),
	}, nil
}

// ListProjects lists projects with optional filtering
func (s *ProjectService) ListProjects(ctx context.Context, req dto.ListProjectsRequest) (*dto.ListProjectsResponse, error) {
	// Build filter
	filter := &port.ProjectFilter{
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	if req.Phase != nil {
		filter.Phase = req.Phase
	}

	// Query projects
	projectViews, err := s.queryRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Count total
	total, err := s.queryRepo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Convert to DTOs
	projects := make([]dto.ProjectResponse, len(projectViews))
	for i, view := range projectViews {
		var createdAt time.Time
		createdAt, _ = time.Parse(time.RFC3339, view.CreatedAt)

		projects[i] = dto.ProjectResponse{
			ID:        view.ID.String(),
			Name:      view.Name,
			Problem:   view.Problem,
			Goal:      view.Goal,
			Phase:     view.Phase,
			CreatedAt: createdAt,
			Version:   0,
		}
	}

	return &dto.ListProjectsResponse{
		Projects: projects,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// AddTeamMember adds a team member to a project
func (s *ProjectService) AddTeamMember(ctx context.Context, req dto.AddTeamMemberRequest) (*dto.TeamMemberResponse, error) {
	// Parse project ID
	projectID, err := valueobject.NewIDFromString(req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("invalid project ID: %w", err)
	}

	// Create member ID
	memberID := valueobject.NewID()

	// Create team member
	member := entity.TeamMember{
		ID:       memberID,
		Name:     req.Name,
		Role:     req.Role,
		RACIRole: entity.RACIRole(req.RACIRole),
	}

	// Retrieve project
	project, err := s.projectRepo.FindByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Add team member
	if err := project.AddTeamMember(member); err != nil {
		return nil, err
	}

	// Save project
	if err := s.projectRepo.Save(ctx, project); err != nil {
		return nil, err
	}

	return &dto.TeamMemberResponse{
		ID:        memberID.String(),
		ProjectID: projectID.String(),
		Name:      req.Name,
		Role:      req.Role,
		RACIRole:  req.RACIRole,
	}, nil
}

// AddCTQ adds a CTQ to a project
func (s *ProjectService) AddCTQ(ctx context.Context, req dto.CreateCTQRequest) (*dto.CTQResponse, error) {
	// Parse project ID
	projectID, err := valueobject.NewIDFromString(req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("invalid project ID: %w", err)
	}

	// Create CTQ
	var ctq valueobject.CTQ
	if req.LowerSpec != nil && req.UpperSpec != nil {
		ctq, err = valueobject.NewCTQWithSpecs("", req.Name, req.Target, req.UOM, *req.LowerSpec, *req.UpperSpec)
	} else {
		ctq, err = valueobject.NewCTQ("", req.Name, req.Target, req.UOM)
	}

	if err != nil {
		return nil, err
	}

	// Retrieve project
	project, err := s.projectRepo.FindByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Add CTQ
	if err := project.AddCTQ(ctq); err != nil {
		return nil, err
	}

	// Save project
	if err := s.projectRepo.Save(ctx, project); err != nil {
		return nil, err
	}

	return &dto.CTQResponse{
		ID:        ctq.ID().String(),
		ProjectID: projectID.String(),
		Name:      ctq.Name(),
		Target:    ctq.Target(),
		UOM:       ctq.UOM(),
		LowerSpec: ctq.LowerSpec(),
		UpperSpec: ctq.UpperSpec(),
	}, nil
}

// SetSIPOC sets SIPOC diagram for a project
func (s *ProjectService) SetSIPOC(ctx context.Context, req dto.CreateSIPOCRequest) (*dto.SIPOCResponse, error) {
	// Parse project ID
	projectID, err := valueobject.NewIDFromString(req.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("invalid project ID: %w", err)
	}

	// Retrieve project
	project, err := s.projectRepo.FindByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Create SIPOC
	sipoc := entity.SIPOC{
		Suppliers: req.Suppliers,
		Inputs:    req.Inputs,
		Process:   req.Process,
		Outputs:   req.Outputs,
		Customers: req.Customers,
	}

	// Set SIPOC
	project.SetSIPOC(sipoc)

	// Save project
	if err := s.projectRepo.Save(ctx, project); err != nil {
		return nil, err
	}

	return &dto.SIPOCResponse{
		ProjectID: projectID.String(),
		Suppliers: req.Suppliers,
		Inputs:    req.Inputs,
		Process:   req.Process,
		Outputs:   req.Outputs,
		Customers: req.Customers,
	}, nil
}

// ListCTQs retrieves all CTQs for a project
func (s *ProjectService) ListCTQs(ctx context.Context, projectID string) ([]*dto.CTQResponse, error) {
	// Parse project ID
	id, err := valueobject.NewIDFromString(projectID)
	if err != nil {
		return nil, fmt.Errorf("invalid project ID: %w", err)
	}

	// Retrieve project
	project, err := s.projectRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Convert CTQs to response DTOs
	ctqResponses := make([]*dto.CTQResponse, len(project.CTQs()))
	for i, ctq := range project.CTQs() {
		ctqResponses[i] = &dto.CTQResponse{
			ID:        ctq.ID().String(),
			ProjectID: projectID,
			Name:      ctq.Name(),
			Target:    ctq.Target(),
			UOM:       ctq.UOM(),
			LowerSpec: ctq.LowerSpec(),
			UpperSpec: ctq.UpperSpec(),
		}
	}

	return ctqResponses, nil
}
