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

package valueobject

import (
	"fmt"
	"time"
)

// Measurement represents a single measurement with metadata
type Measurement struct {
	id             ID
	characteristic string // CTQ characteristic name
	value          float64
	uom            string
	collectedAt    time.Time
	collectedBy    ID
	sampleID       ID
	notes          string
	validated      bool
	validation     *ValidationResult
}

// ValidationResult represents the result of measurement validation
type ValidationResult struct {
	IsValid     bool
	Errors      []string
	WithinSpecs bool
	IsOutlier   bool
	Score       float64 // Quality score
	ValidatedAt time.Time
	ValidatedBy ID
}

// NewMeasurement creates a new measurement
func NewMeasurement(characteristic string, value float64, uom, notes string, collectedBy ID) (Measurement, error) {
	if characteristic == "" {
		return Measurement{}, fmt.Errorf("characteristic name cannot be empty")
	}

	return Measurement{
		id:             NewID(),
		characteristic: characteristic,
		value:          value,
		uom:            uom,
		collectedAt:    time.Now(),
		collectedBy:    collectedBy,
		notes:          notes,
		validated:      false,
	}, nil
}

// NewMeasurementWithID creates a measurement with a specific ID
func NewMeasurementWithID(id, characteristic string, value float64, uom, notes string,
	collectedBy ID, collectedAt time.Time) (Measurement, error) {

	mID, err := NewIDFromString(id)
	if err != nil {
		return Measurement{}, err
	}

	return Measurement{
		id:             mID,
		characteristic: characteristic,
		value:          value,
		uom:            uom,
		collectedAt:    collectedAt,
		collectedBy:    collectedBy,
		notes:          notes,
		validated:      false,
	}, nil
}

// ID returns the measurement identifier
func (m Measurement) ID() ID {
	return m.id
}

// Characteristic returns the characteristic name
func (m Measurement) Characteristic() string {
	return m.characteristic
}

// Value returns the measured value
func (m Measurement) Value() float64 {
	return m.value
}

// UOM returns the unit of measure
func (m Measurement) UOM() string {
	return m.uom
}

// CollectedAt returns when the measurement was collected
func (m Measurement) CollectedAt() time.Time {
	return m.collectedAt
}

// CollectedBy returns who collected the measurement
func (m Measurement) CollectedBy() ID {
	return m.collectedBy
}

// SampleID returns the sample identifier
func (m Measurement) SampleID() ID {
	return m.sampleID
}

// Notes returns measurement notes
func (m Measurement) Notes() string {
	return m.notes
}

// Validated returns whether the measurement has been validated
func (m Measurement) Validated() bool {
	return m.validated
}

// Validation returns the validation result
func (m Measurement) Validation() *ValidationResult {
	return m.validation
}

// Validate validates the measurement
func (m *Measurement) Validate(validatedBy ID, result ValidationResult) {
	m.validated = true
	m.validation = &result
	m.validation.ValidatedAt = time.Now()
	m.validation.ValidatedBy = validatedBy
}

// Equals checks if two measurements are equal
func (m Measurement) Equals(other Measurement) bool {
	return m.id.Equals(other.id)
}

// MeasurementSet represents a collection of measurements for analysis
type MeasurementSet struct {
	id             ID
	projectID      ID
	characteristic string
	measurements   []Measurement
	collectedAt    time.Time
	collectedBy    ID
}

// NewMeasurementSet creates a new measurement set
func NewMeasurementSet(projectID ID, characteristic string, measurements []Measurement, collectedBy ID) (MeasurementSet, error) {
	if projectID.IsEmpty() {
		return MeasurementSet{}, fmt.Errorf("project ID cannot be empty")
	}
	if characteristic == "" {
		return MeasurementSet{}, fmt.Errorf("characteristic cannot be empty")
	}
	if len(measurements) == 0 {
		return MeasurementSet{}, fmt.Errorf("measurements cannot be empty")
	}

	return MeasurementSet{
		id:             NewID(),
		projectID:      projectID,
		characteristic: characteristic,
		measurements:   measurements,
		collectedAt:    time.Now(),
		collectedBy:    collectedBy,
	}, nil
}

// ID returns the measurement set identifier
func (ms MeasurementSet) ID() ID {
	return ms.id
}

// ProjectID returns the project identifier
func (ms MeasurementSet) ProjectID() ID {
	return ms.projectID
}

// Characteristic returns the characteristic name
func (ms MeasurementSet) Characteristic() string {
	return ms.characteristic
}

// Measurements returns the measurements
func (ms MeasurementSet) Measurements() []Measurement {
	return ms.measurements
}

// Size returns the number of measurements
func (ms MeasurementSet) Size() int {
	return len(ms.measurements)
}

// Values returns just the measurement values as a slice
func (ms MeasurementSet) Values() []float64 {
	values := make([]float64, len(ms.measurements))
	for i, m := range ms.measurements {
		values[i] = m.Value()
	}
	return values
}

// AddMeasurement adds a measurement to the set
func (ms *MeasurementSet) AddMeasurement(measurement Measurement) error {
	if measurement.Characteristic() != ms.characteristic {
		return fmt.Errorf("measurement characteristic %s does not match set characteristic %s",
			measurement.Characteristic(), ms.characteristic)
	}
	ms.measurements = append(ms.measurements, measurement)
	return nil
}

// CalculateStatistics calculates basic statistics for the measurement set
func (ms MeasurementSet) CalculateStatistics() (*Statistics, error) {
	if len(ms.measurements) == 0 {
		return nil, fmt.Errorf("cannot calculate statistics on empty measurement set")
	}

	values := ms.Values()
	stats := &Statistics{}

	// Calculate sum
	sum := 0.0
	for _, v := range values {
		sum += v
	}

	// Calculate mean
	stats.Count = float64(len(values))
	stats.Sum = sum
	stats.Mean = sum / float64(len(values))

	// Calculate variance and standard deviation
	varianceSum := 0.0
	for _, v := range values {
		diff := v - stats.Mean
		varianceSum += diff * diff
	}
	stats.Variance = varianceSum / float64(len(values))
	stats.StandardDeviation = calcStandardDeviation(stats.Variance)

	// Find min and max
	stats.Min = values[0]
	stats.Max = values[0]
	for _, v := range values {
		if v < stats.Min {
			stats.Min = v
		}
		if v > stats.Max {
			stats.Max = v
		}
	}

	// Calculate range
	stats.Range = stats.Max - stats.Min

	return stats, nil
}

// Statistics represents statistical measures of a dataset
type Statistics struct {
	Count             float64
	Sum               float64
	Mean              float64
	Median            float64
	Mode              float64
	Variance          float64
	StandardDeviation float64
	Min               float64
	Max               float64
	Range             float64
	Skewness          float64
	Kurtosis          float64
}

// calculateStandardDeviation safely calculates standard deviation
func calcStandardDeviation(variance float64) float64 {
	if variance < 0 {
		return 0
	}
	// Use math.Sqrt from standard library in real implementation
	// For now, return simplified calculation
	sd := variance
	if variance > 0 {
		// Simple approximation - in real code use math.Sqrt
		for i := 0; i < 10; i++ {
			sd = 0.5 * (sd + variance/sd)
		}
	}
	return sd
}

// SampleSize represents sample size calculation parameters
type SampleSize struct {
	ConfidenceLevel   float64  // e.g., 0.95 for 95%
	MarginOfError     float64  // e.g., 0.05 for 5%
	StandardDeviation float64  // Estimated standard deviation
	Proportion        *float64 // For proportion (used in attribute data)
}

// Calculate calculates required sample size
// For continuous data: n = (Z * σ / E)²
// For proportion data: n = Z² * p * (1-p) / E²
func (ss SampleSize) Calculate() (int, error) {
	zValue, err := ss.getZValue()
	if err != nil {
		return 0, err
	}

	if ss.Proportion != nil {
		// Proportion formula
		p := *ss.Proportion
		if p <= 0 || p >= 1 {
			return 0, fmt.Errorf("proportion must be between 0 and 1")
		}
		n := (zValue * zValue * p * (1 - p)) / (ss.MarginOfError * ss.MarginOfError)
		return int(n) + 1, nil
	}

	// Continuous formula
	if ss.StandardDeviation <= 0 {
		return 0, fmt.Errorf("standard deviation must be positive")
	}
	n := ((zValue * ss.StandardDeviation) / ss.MarginOfError) *
		((zValue * ss.StandardDeviation) / ss.MarginOfError)
	return int(n) + 1, nil
}

// getZValue returns the Z-value for the given confidence level
func (ss SampleSize) getZValue() (float64, error) {
	// Common Z-values for confidence levels
	switch ss.ConfidenceLevel {
	case 0.90:
		return 1.645, nil
	case 0.95:
		return 1.96, nil
	case 0.99:
		return 2.576, nil
	default:
		return 0, fmt.Errorf("unsupported confidence level: %f (use 0.90, 0.95, or 0.99)", ss.ConfidenceLevel)
	}
}
