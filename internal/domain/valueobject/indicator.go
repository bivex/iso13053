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
	"math"
)

// Indicator represents a performance measure
type Indicator struct {
	id         ID
	name       string
	typeValue  IndicatorType
	value      float64
	unit       string
	target     *float64
	lowerLimit *float64
	upperLimit *float64
	timestamp  int64
}

// IndicatorType represents the type of indicator
type IndicatorType string

const (
	IndicatorTypePPM         IndicatorType = "PPM"         // Parts Per Million
	IndicatorTypeDPMO        IndicatorType = "DPMO"        // Defects Per Million Opportunities
	IndicatorTypeYield       IndicatorType = "YIELD"       // Yield percentage
	IndicatorTypeCp          IndicatorType = "CP"          // Process Capability Index
	IndicatorTypeCpk         IndicatorType = "CPK"         // Process Capability Index (centered)
	IndicatorTypePp          IndicatorType = "PP"          // Process Performance Index
	IndicatorTypePpk         IndicatorType = "PPK"         // Process Performance Index (centered)
	IndicatorTypeZValue      IndicatorType = "ZVALUE"      // Sigma score
	IndicatorTypeDefectRate  IndicatorType = "DEFECT_RATE" // Defect rate
	IndicatorTypePassRate    IndicatorType = "PASS_RATE"   // Pass rate
	IndicatorTypeUtilization IndicatorType = "UTILIZATION" // Utilization percentage
)

func (t IndicatorType) String() string {
	return string(t)
}

// NewIndicator creates a new indicator
func NewIndicator(id, name string, typeValue IndicatorType, value float64, unit string) (Indicator, error) {
	if name == "" {
		return Indicator{}, fmt.Errorf("indicator name cannot be empty")
	}

	indID := IDFromValue(id)
	if indID.IsEmpty() {
		indID = NewID()
	}

	return Indicator{
		id:        indID,
		name:      name,
		typeValue: typeValue,
		value:     value,
		unit:      unit,
	}, nil
}

// ID returns the indicator identifier
func (i Indicator) ID() ID {
	return i.id
}

// Name returns the indicator name
func (i Indicator) Name() string {
	return i.name
}

// Type returns the indicator type
func (i Indicator) Type() IndicatorType {
	return i.typeValue
}

// Value returns the indicator value
func (i Indicator) Value() float64 {
	return i.value
}

// Unit returns the unit of measure
func (i Indicator) Unit() string {
	return i.unit
}

// SetLimits sets the target and specification limits
func (i *Indicator) SetLimits(target, lowerLimit, upperLimit *float64) {
	i.target = target
	i.lowerLimit = lowerLimit
	i.upperLimit = upperLimit
}

// IsWithinLimits checks if the indicator value is within limits
func (i Indicator) IsWithinLimits() bool {
	if i.lowerLimit == nil && i.upperLimit == nil {
		return true
	}
	value := i.value
	if i.lowerLimit != nil && value < *i.lowerLimit {
		return false
	}
	if i.upperLimit != nil && value > *i.upperLimit {
		return false
	}
	return true
}

// ProcessCapability represents process capability metrics
type ProcessCapability struct {
	cp    float64
	cpk   float64
	pp    float64
	ppk   float64
	z     float64
	ppm   float64
	dpmo  float64
	yield float64
}

// NewProcessCapability creates a new process capability calculation
func NewProcessCapability() *ProcessCapability {
	return &ProcessCapability{}
}

// CalculateCp calculates Cp index
// Cp = (USL - LSL) / (6 * σ)
func (pc *ProcessCapability) CalculateCp(upperSpec, lowerSpec, standardDeviation float64) error {
	if standardDeviation == 0 {
		return fmt.Errorf("standard deviation cannot be zero")
	}
	pc.cp = (upperSpec - lowerSpec) / (6 * standardDeviation)
	return nil
}

// CalculateCpk calculates Cpk index
// Cpk = min((USL - μ) / (3σ), (μ - LSL) / (3σ))
func (pc *ProcessCapability) CalculateCpk(upperSpec, lowerSpec, mean, standardDeviation float64) error {
	if standardDeviation == 0 {
		return fmt.Errorf("standard deviation cannot be zero")
	}
	cpu := (upperSpec - mean) / (3 * standardDeviation)
	cpl := (mean - lowerSpec) / (3 * standardDeviation)
	pc.cpk = math.Min(cpu, cpl)
	return nil
}

// CalculatePp calculates Pp index (uses standard deviation of all samples)
// Pp = (USL - LSL) / (6 * σ)
func (pc *ProcessCapability) CalculatePp(upperSpec, lowerSpec, sampleStandardDeviation float64) error {
	if sampleStandardDeviation == 0 {
		return fmt.Errorf("sample standard deviation cannot be zero")
	}
	pc.pp = (upperSpec - lowerSpec) / (6 * sampleStandardDeviation)
	return nil
}

// CalculatePpk calculates Ppk index
// Ppk = min((USL - μ) / (3σ), (μ - LSL) / (3σ))
func (pc *ProcessCapability) CalculatePpk(upperSpec, lowerSpec, mean, sampleStandardDeviation float64) error {
	if sampleStandardDeviation == 0 {
		return fmt.Errorf("sample standard deviation cannot be zero")
	}
	ppu := (upperSpec - mean) / (3 * sampleStandardDeviation)
	ppl := (mean - lowerSpec) / (3 * sampleStandardDeviation)
	pc.ppk = math.Min(ppu, ppl)
	return nil
}

// CalculateZValue calculates sigma score (Z-value)
// Z = 3 * Cpk (assuming 1.5 sigma shift)
func (pc *ProcessCapability) CalculateZValue(cpk float64) {
	pc.z = 3 * cpk
}

// CalculatePPM calculates parts per million
func (pc *ProcessCapability) CalculatePPM(zValue float64) {
	// Using standard normal distribution
	pc.ppm = calculatePPMFromZ(zValue)
}

// calculatePPMFromZ calculates PPM from Z-value using normal distribution
// This is a simplified approximation - in production use proper statistical library
func calculatePPMFromZ(z float64) float64 {
	// Simplified approximation of normal distribution tail probability
	// For accurate results, use math.Erf or statistical library
	if z < 0 {
		z = -z
	}

	// Approximate formula for PPM (one-sided)
	// PPM = 1,000,000 * (1 - Φ(z))
	// Using simple approximation - in production use proper normal CDF
	//
	// Common values:
	// Z = 2  -> PPM ≈ 308,538
	// Z = 3  -> PPM ≈ 66,807
	// Z = 4  -> PPM ≈ 6,210
	// Z = 5  -> PPM ≈ 233
	// Z = 6  -> PPM ≈ 3.4

	switch {
	case z < 2:
		return 308538.0
	case z < 2.5:
		return 158655.0
	case z < 3:
		return 66807.0
	case z < 3.5:
		return 22750.0
	case z < 4:
		return 6210.0
	case z < 4.5:
		return 1350.0
	case z < 5:
		return 233.0
	case z < 5.5:
		return 32.0
	case z < 6:
		return 3.4
	default:
		return 0.0
	}
}

// CalculateDPMO calculates defects per million opportunities
// DPMO = (Defects / (Units * Opportunities)) * 1,000,000
func (pc *ProcessCapability) CalculateDPMO(defects, units, opportunities int) (float64, error) {
	if units == 0 || opportunities == 0 {
		return 0, fmt.Errorf("units and opportunities cannot be zero")
	}
	pc.dpmo = (float64(defects) / float64(units*opportunities)) * 1_000_000
	return pc.dpmo, nil
}

// CalculateYield calculates yield from DPMO
// Yield = (1 - DPMO/1,000,000) * 100
func (pc *ProcessCapability) CalculateYield(dpmo float64) {
	pc.yield = (1 - (dpmo / 1_000_000)) * 100
}

// Getters for all capability metrics

func (pc *ProcessCapability) Cp() float64     { return pc.cp }
func (pc *ProcessCapability) Cpk() float64    { return pc.cpk }
func (pc *ProcessCapability) Pp() float64     { return pc.pp }
func (pc *ProcessCapability) Ppk() float64    { return pc.ppk }
func (pc *ProcessCapability) ZValue() float64 { return pc.z }
func (pc *ProcessCapability) PPM() float64    { return pc.ppm }
func (pc *ProcessCapability) DPMO() float64   { return pc.dpmo }
func (pc *ProcessCapability) Yield() float64  { return pc.yield }

// IsCapable checks if process is capable (Cpk >= 1.33 is generally considered capable)
func (pc *ProcessCapability) IsCapable(threshold float64) bool {
	return pc.cpk >= threshold
}

// IsCentered checks if process is centered (Cp ≈ Cpk)
func (pc *ProcessCapability) IsCentered(tolerance float64) bool {
	return math.Abs(pc.cp-pc.cpk) <= tolerance
}

// SigmaLevel returns the sigma level description
func (pc *ProcessCapability) SigmaLevel() string {
	if pc.z < 2 {
		return "Two Sigma"
	}
	if pc.z < 3 {
		return "Three Sigma"
	}
	if pc.z < 4 {
		return "Four Sigma"
	}
	if pc.z < 5 {
		return "Five Sigma"
	}
	if pc.z < 6 {
		return "Six Sigma"
	}
	return "World Class (>6 Sigma)"
}

// DefectCount represents defect counting for quality metrics
type DefectCount struct {
	units         int
	defects       int
	opportunities int
}

// NewDefectCount creates a new defect count
func NewDefectCount(units, defects, opportunities int) (DefectCount, error) {
	if units <= 0 {
		return DefectCount{}, fmt.Errorf("units must be positive")
	}
	if defects < 0 {
		return DefectCount{}, fmt.Errorf("defects cannot be negative")
	}
	if opportunities <= 0 {
		return DefectCount{}, fmt.Errorf("opportunities must be positive")
	}

	return DefectCount{
		units:         units,
		defects:       defects,
		opportunities: opportunities,
	}, nil
}

// DefectRate calculates defect rate
func (dc DefectCount) DefectRate() float64 {
	if dc.units == 0 {
		return 0
	}
	return float64(dc.defects) / float64(dc.units)
}

// PPM calculates parts per million
func (dc DefectCount) PPM() float64 {
	return dc.DefectRate() * 1_000_000
}

// DPMO calculates defects per million opportunities
func (dc DefectCount) DPMO() float64 {
	totalOpportunities := dc.units * dc.opportunities
	if totalOpportunities == 0 {
		return 0
	}
	return (float64(dc.defects) / float64(totalOpportunities)) * 1_000_000
}

// Yield calculates yield percentage
func (dc DefectCount) Yield() float64 {
	return (1 - dc.DefectRate()) * 100
}

// DefectiveUnits calculates the number of defective units
func (dc DefectCount) DefectiveUnits() int {
	// This is an approximation - in reality need to track unique defective units
	return min(dc.defects, dc.units)
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
