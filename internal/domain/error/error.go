/**
 * Copyright (c) 2026 Bivex
 *
 * Author: Bivex
 * Available for contact via email: support@b-b.top
 * For up-to-date contact information:
 * https://github.com/bivex
 *
 * Created: 2026-01-04T05:26:50
 * Last Updated: 2026-01-04T05:27:57
 *
 * Licensed under the MIT License.
 * Commercial licensing available upon request.
 */

package error

import "fmt"

// DomainError represents a business rule violation
type DomainError interface {
	error
	Code() string
	Message() string
	Is() bool
}

// Base domain error implementation
type domainError struct {
	code    string
	message string
}

func (e *domainError) Error() string {
	return fmt.Sprintf("%s: %s", e.code, e.message)
}

func (e *domainError) Code() string {
	return e.code
}

func (e *domainError) Message() string {
	return e.message
}

func (e *domainError) Is() bool {
	return true
}

// Predefined domain error codes
const (
	// Project errors
	ErrCodeProjectNotFound      = "PROJECT_NOT_FOUND"
	ErrCodeProjectInvalidState  = "PROJECT_INVALID_STATE"
	ErrCodeProjectAlreadyExists = "PROJECT_ALREADY_EXISTS"
	ErrCodeProjectTeamRequired  = "PROJECT_TEAM_REQUIRED"

	// Phase errors
	ErrCodeInvalidPhaseTransition = "INVALID_PHASE_TRANSITION"
	ErrCodePhaseNotCompleted      = "PHASE_NOT_COMPLETED"

	// CTQ errors
	ErrCodeCTQNotFound       = "CTQ_NOT_FOUND"
	ErrCodeCTQInvalidTarget  = "CTQ_INVALID_TARGET"
	ErrCodeCTQInvalidUOM     = "CTQ_INVALID_UOM"
	ErrCodeCTQAlreadyDefined = "CTQ_ALREADY_DEFINED"

	// Measurement errors
	ErrCodeMeasurementNotFound   = "MEASUREMENT_NOT_FOUND"
	ErrCodeMeasurementInvalid    = "MEASUREMENT_INVALID"
	ErrCodeMeasurementOutOfRange = "MEASUREMENT_OUT_OF_RANGE"

	// Analysis errors
	ErrCodeInsufficientData  = "INSUFFICIENT_DATA"
	ErrCodeInvalidSample     = "INVALID_SAMPLE"
	ErrCodeCalculationFailed = "CALCULATION_FAILED"
	ErrCodeTestFailed        = "HYPOTHESIS_TEST_FAILED"

	// Validation errors
	ErrCodeValidationFailed     = "VALIDATION_FAILED"
	ErrCodeMissingRequiredField = "MISSING_REQUIRED_FIELD"

	// Aggregate errors
	ErrCodeConcurrencyConflict = "CONCURRENCY_CONFLICT"
	ErrCodeVersionMismatch     = "VERSION_MISMATCH"
)

// NewDomainError creates a new domain error
func NewDomainError(code, message string) DomainError {
	return &domainError{
		code:    code,
		message: message,
	}
}

// Specific error constructors for convenience

// Project errors
func NewProjectNotFoundError(id string) DomainError {
	return NewDomainError(ErrCodeProjectNotFound, fmt.Sprintf("project not found: %s", id))
}

func NewProjectInvalidStateError(projectID, currentState, expectedState string) DomainError {
	return NewDomainError(ErrCodeProjectInvalidState,
		fmt.Sprintf("project %s is in %s state, expected %s", projectID, currentState, expectedState))
}

func NewInvalidPhaseTransitionError(projectID string, from, to Phase) DomainError {
	return NewDomainError(ErrCodeInvalidPhaseTransition,
		fmt.Sprintf("cannot transition project %s from %s to %s", projectID, from, to))
}

func NewPhaseNotCompletedError(projectID string, phase Phase) DomainError {
	return NewDomainError(ErrCodePhaseNotCompleted,
		fmt.Sprintf("phase %s not completed for project %s", phase, projectID))
}

// CTQ errors
func NewCTQNotFoundError(id string) DomainError {
	return NewDomainError(ErrCodeCTQNotFound, fmt.Sprintf("CTQ not found: %s", id))
}

func NewCTQInvalidTargetError(target string) DomainError {
	return NewDomainError(ErrCodeCTQInvalidTarget, fmt.Sprintf("invalid CTQ target: %s", target))
}

// Measurement errors
func NewMeasurementNotFoundError(id string) DomainError {
	return NewDomainError(ErrCodeMeasurementNotFound, fmt.Sprintf("measurement not found: %s", id))
}

func NewMeasurementInvalidError(reason string) DomainError {
	return NewDomainError(ErrCodeMeasurementInvalid, fmt.Sprintf("invalid measurement: %s", reason))
}

// Analysis errors
func NewInsufficientDataError(required, actual int) DomainError {
	return NewDomainError(ErrCodeInsufficientData,
		fmt.Sprintf("insufficient data: required %d, got %d", required, actual))
}

func NewCalculationFailedError(operation, reason string) DomainError {
	return NewDomainError(ErrCodeCalculationFailed,
		fmt.Sprintf("%s calculation failed: %s", operation, reason))
}

// Phase represents the DMAIC phases
type Phase string

const (
	PhaseDefine   Phase = "DEFINE"
	PhaseMeasure  Phase = "MEASURE"
	PhaseAnalyze  Phase = "ANALYZE"
	PhaseImprove  Phase = "IMPROVE"
	PhaseControl  Phase = "CONTROL"
	PhaseComplete Phase = "COMPLETE"
)

func (p Phase) String() string {
	return string(p)
}

func (p Phase) IsValid() bool {
	switch p {
	case PhaseDefine, PhaseMeasure, PhaseAnalyze, PhaseImprove, PhaseControl, PhaseComplete:
		return true
	default:
		return false
	}
}
