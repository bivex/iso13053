/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:27:03
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package dto

import "time"

// CreateProjectRequest represents a request to create a new project
type CreateProjectRequest struct {
	Name    string `json:"name"`
	Problem string `json:"problem"`
	Goal    string `json:"goal"`
}

// ProjectResponse represents a project response
type ProjectResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Problem   string    `json:"problem"`
	Goal      string    `json:"goal"`
	Phase     string    `json:"phase"`
	CreatedAt time.Time `json:"created_at"`
	Version   int       `json:"version"`
}

// CreateCTQRequest represents a request to create a CTQ
type CreateCTQRequest struct {
	ProjectID string   `json:"project_id"`
	Name      string   `json:"name"`
	Target    string   `json:"target"`
	UOM       string   `json:"uom"`
	LowerSpec *float64 `json:"lower_spec,omitempty"`
	UpperSpec *float64 `json:"upper_spec,omitempty"`
}

// CTQResponse represents a CTQ response
type CTQResponse struct {
	ID        string   `json:"id"`
	ProjectID string   `json:"project_id"`
	Name      string   `json:"name"`
	Target    string   `json:"target"`
	UOM       string   `json:"uom"`
	LowerSpec *float64 `json:"lower_spec,omitempty"`
	UpperSpec *float64 `json:"upper_spec,omitempty"`
}

// RecordMeasurementRequest represents a request to record a measurement
type RecordMeasurementRequest struct {
	ProjectID      string  `json:"project_id"`
	Characteristic string  `json:"characteristic"`
	Value          float64 `json:"value"`
	UOM            string  `json:"uom"`
	Notes          string  `json:"notes,omitempty"`
	CollectedBy    string  `json:"collected_by"`
}

// MeasurementResponse represents a measurement response
type MeasurementResponse struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	Characteristic string    `json:"characteristic"`
	Value          float64   `json:"value"`
	UOM            string    `json:"uom"`
	CollectedAt    time.Time `json:"collected_at"`
	CollectedBy    string    `json:"collected_by"`
	Notes          string    `json:"notes"`
	Validated      bool      `json:"validated"`
}

// AddTeamMemberRequest represents a request to add a team member
type AddTeamMemberRequest struct {
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	RACIRole  string `json:"raci_role"`
}

// TeamMemberResponse represents a team member response
type TeamMemberResponse struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	RACIRole  string `json:"raci_role"`
}

// CreateSIPOCRequest represents a request to create SIPOC
type CreateSIPOCRequest struct {
	ProjectID string   `json:"project_id"`
	Suppliers []string `json:"suppliers"`
	Inputs    []string `json:"inputs"`
	Process   string   `json:"process"`
	Outputs   []string `json:"outputs"`
	Customers []string `json:"customers"`
}

// SIPOCResponse represents a SIPOC response
type SIPOCResponse struct {
	ProjectID string   `json:"project_id"`
	Suppliers []string `json:"suppliers"`
	Inputs    []string `json:"inputs"`
	Process   string   `json:"process"`
	Outputs   []string `json:"outputs"`
	Customers []string `json:"customers"`
}

// TransitionPhaseRequest represents a request to transition a project phase
type TransitionPhaseRequest struct {
	ProjectID string `json:"project_id"`
	NewPhase  string `json:"new_phase"`
	UpdatedBy string `json:"updated_by"`
}

// ListProjectsRequest represents a request to list projects
type ListProjectsRequest struct {
	Phase    *string `json:"phase,omitempty"`
	Status   *string `json:"status,omitempty"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}

// ListProjectsResponse represents a paginated list of projects
type ListProjectsResponse struct {
	Projects []ProjectResponse `json:"projects"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

// CalculateCapabilityRequest represents a request to calculate process capability
type CalculateCapabilityRequest struct {
	ProjectID      string  `json:"project_id"`
	Characteristic string  `json:"characteristic"`
	UpperSpec      float64 `json:"upper_spec"`
	LowerSpec      float64 `json:"lower_spec"`
}

// CapabilityResponse represents process capability metrics
type CapabilityResponse struct {
	Cp    float64 `json:"cp"`
	Cpk   float64 `json:"cpk"`
	Pp    float64 `json:"pp"`
	Ppk   float64 `json:"ppk"`
	Z     float64 `json:"z"`
	PPM   float64 `json:"ppm"`
	Yield float64 `json:"yield"`
}

// AnalysisRequest represents a request for statistical analysis
type AnalysisRequest struct {
	ProjectID      string `json:"project_id"`
	Characteristic string `json:"characteristic"`
	AnalysisType   string `json:"analysis_type"`
}

// AnalysisResponse represents analysis results
type AnalysisResponse struct {
	ID          string                 `json:"id"`
	ProjectID   string                 `json:"project_id"`
	Type        string                 `json:"type"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
	Results     map[string]interface{} `json:"results"`
	CreatedAt   string                 `json:"created_at"`
}

// Error represents an error response
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorResponse represents a structured error response
type ErrorResponse struct {
	Error Error `json:"error"`
}
