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

package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/your-org/iso13053/internal/application/dto"
	"github.com/your-org/iso13053/internal/application/usecase"
)

// HTTPHandler handles HTTP requests
type HTTPHandler struct {
	projectService *usecase.ProjectService
}

// NewHTTPHandler creates a new HTTP handler
func NewHTTPHandler(projectService *usecase.ProjectService) *HTTPHandler {
	return &HTTPHandler{
		projectService: projectService,
	}
}

// RegisterRoutes registers all HTTP routes
func (h *HTTPHandler) RegisterRoutes(router *mux.Router) {
	// Project routes
	router.HandleFunc("/api/v1/projects", h.CreateProject).Methods("POST")
	router.HandleFunc("/api/v1/projects/{id}", h.GetProject).Methods("GET")
	router.HandleFunc("/api/v1/projects", h.ListProjects).Methods("GET")
	router.HandleFunc("/api/v1/projects/{id}/team", h.AddTeamMember).Methods("POST")
	router.HandleFunc("/api/v1/projects/{id}/ctqs", h.AddCTQ).Methods("POST")
	router.HandleFunc("/api/v1/projects/{id}/sipoc", h.SetSIPOC).Methods("PUT")
}

// CreateProject handles project creation
func (h *HTTPHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req dto.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	// Validate request
	if req.Name == "" {
		h.sendError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Project name is required")
		return
	}
	if req.Problem == "" {
		h.sendError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Problem statement is required")
		return
	}
	if req.Goal == "" {
		h.sendError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Project goal is required")
		return
	}

	project, err := h.projectService.CreateProject(ctx, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusCreated, project)
}

// GetProject retrieves a project by ID
func (h *HTTPHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	projectID := vars["id"]

	project, err := h.projectService.GetProject(ctx, projectID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusOK, project)
}

// ListProjects lists all projects with optional filtering
func (h *HTTPHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	page := parseInt(r.URL.Query().Get("page"), 1)
	pageSize := parseInt(r.URL.Query().Get("page_size"), 20)

	var phase *string
	if phaseStr := r.URL.Query().Get("phase"); phaseStr != "" {
		phase = &phaseStr
	}

	req := dto.ListProjectsRequest{
		Phase:    phase,
		Page:     page,
		PageSize: pageSize,
	}

	response, err := h.projectService.ListProjects(ctx, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusOK, response)
}

// AddTeamMember adds a team member to a project
func (h *HTTPHandler) AddTeamMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	projectID := vars["id"]

	var req dto.AddTeamMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	req.ProjectID = projectID

	member, err := h.projectService.AddTeamMember(ctx, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusCreated, member)
}

// AddCTQ adds a CTQ to a project
func (h *HTTPHandler) AddCTQ(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	projectID := vars["id"]

	var req dto.CreateCTQRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	req.ProjectID = projectID

	ctq, err := h.projectService.AddCTQ(ctx, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusCreated, ctq)
}

// SetSIPOC sets the SIPOC diagram for a project
func (h *HTTPHandler) SetSIPOC(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	projectID := vars["id"]

	var req dto.CreateSIPOCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	req.ProjectID = projectID

	sipoc, err := h.projectService.SetSIPOC(ctx, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.sendJSON(w, http.StatusOK, sipoc)
}

// sendJSON sends a JSON response
func (h *HTTPHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// sendError sends an error response
func (h *HTTPHandler) sendError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(dto.ErrorResponse{
		Error: dto.Error{
			Code:    code,
			Message: message,
		},
	})
}

// handleError handles business errors
func (h *HTTPHandler) handleError(w http.ResponseWriter, err error) {
	// In production, you would check the error type and return appropriate status codes
	// For now, treat all as 500 errors
	h.sendError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
}

// parseInt parses a string to int with default value
func parseInt(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	var result int
	if _, err := fmt.Sscanf(s, "%d", &result); err != nil {
		return defaultValue
	}
	return result
}
