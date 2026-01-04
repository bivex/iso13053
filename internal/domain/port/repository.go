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

package port

import (
	"context"

	"github.com/your-org/iso13053/internal/domain/entity"
	"github.com/your-org/iso13053/internal/domain/valueobject"
)

// ProjectRepository defines the interface for project persistence (write side)
type ProjectRepository interface {
	// Save stores a project (command operation)
	Save(ctx context.Context, project *entity.Project) error

	// FindByID retrieves a project by ID
	FindByID(ctx context.Context, id valueobject.ID) (*entity.Project, error)

	// Delete removes a project
	Delete(ctx context.Context, id valueobject.ID) error
}

// ProjectQueryRepository defines the interface for project queries (read side - CQRS)
type ProjectQueryRepository interface {
	// FindByID retrieves a project view by ID
	FindByID(ctx context.Context, id valueobject.ID) (*ProjectView, error)

	// List retrieves projects with optional filtering
	List(ctx context.Context, filter *ProjectFilter) ([]*ProjectView, error)

	// Count returns the count of projects matching filter
	Count(ctx context.Context, filter *ProjectFilter) (int, error)
}

// ProjectView represents a read-optimized projection of a project
type ProjectView struct {
	ID              valueobject.ID
	Name            string
	Problem         string
	Goal            string
	Phase           string
	TeamSize        int
	CTQCount        int
	CreatedAt       string
	StartedAt       *string
	CompletedAt     *string
	PercentComplete float64
	LastUpdated     string
}

// ProjectFilter defines filtering options for project queries
type ProjectFilter struct {
	Phase         *string
	Status        *string
	CreatedAfter  *string
	CreatedBefore *string
	Page          int
	PageSize      int
	SortBy        string
	SortDesc      bool
}

// MeasurementRepository defines the interface for measurement persistence
type MeasurementRepository interface {
	// Save stores a measurement
	Save(ctx context.Context, measurement *valueobject.Measurement) error

	// SaveBatch stores multiple measurements
	SaveBatch(ctx context.Context, measurements []valueobject.Measurement) error

	// FindByID retrieves a measurement by ID
	FindByID(ctx context.Context, id valueobject.ID) (*valueobject.Measurement, error)

	// FindByProject retrieves all measurements for a project
	FindByProject(ctx context.Context, projectID valueobject.ID) ([]valueobject.Measurement, error)

	// FindByCharacteristic retrieves measurements by characteristic
	FindByCharacteristic(ctx context.Context, projectID valueobject.ID, characteristic string) ([]valueobject.Measurement, error)
}

// CTQRepository defines the interface for CTQ persistence
type CTQRepository interface {
	// Save stores a CTQ
	Save(ctx context.Context, projectID valueobject.ID, ctq valueobject.CTQ) error

	// FindByProject retrieves all CTQs for a project
	FindByProject(ctx context.Context, projectID valueobject.ID) ([]valueobject.CTQ, error)

	// FindByID retrieves a CTQ by ID
	FindByID(ctx context.Context, id valueobject.ID) (*valueobject.CTQ, error)
}

// AnalysisResultRepository defines the interface for analysis result persistence
type AnalysisResultRepository interface {
	// Save stores an analysis result
	Save(ctx context.Context, result *AnalysisResult) error

	// FindByProject retrieves all analysis results for a project
	FindByProject(ctx context.Context, projectID valueobject.ID) ([]*AnalysisResult, error)

	// FindByType retrieves analysis results by type
	FindByType(ctx context.Context, projectID valueobject.ID, analysisType AnalysisType) ([]*AnalysisResult, error)
}

// AnalysisResult represents the result of a statistical analysis
type AnalysisResult struct {
	ID          valueobject.ID
	ProjectID   valueobject.ID
	Type        AnalysisType
	Title       string
	Description string
	Parameters  map[string]interface{}
	Results     map[string]interface{}
	CreatedAt   string
	CreatedBy   valueobject.ID
}

// AnalysisType represents the type of analysis performed
type AnalysisType string

const (
	AnalysisTypeDescriptiveStats AnalysisType = "DESCRIPTIVE_STATS"
	AnalysisTypeHypothesisTest   AnalysisType = "HYPOTHESIS_TEST"
	AnalysisTypeRegression       AnalysisType = "REGRESSION"
	AnalysisTypeCorrelation      AnalysisType = "CORRELATION"
	AnalysisTypeDOE              AnalysisType = "DOE"
	AnalysisTypeCapability       AnalysisType = "CAPABILITY"
	AnalysisTypeNormality        AnalysisType = "NORMALITY"
	AnalysisTypePareto           AnalysisType = "PARETO"
	AnalysisTypeFMEA             AnalysisType = "FMEA"
)
