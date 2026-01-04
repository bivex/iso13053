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
	"regexp"
	"strings"
)

// CTQ represents a Critical-to-Quality characteristic
type CTQ struct {
	id        ID
	name      string
	target    string
	uom       string // Unit of Measure
	lowerSpec *float64
	upperSpec *float64
}

// NewCTQ creates a new CTQ characteristic
func NewCTQ(id, name, target, uom string) (CTQ, error) {
	// Validate name
	if strings.TrimSpace(name) == "" {
		return CTQ{}, fmt.Errorf("CTQ name cannot be empty")
	}

	// Validate target
	if strings.TrimSpace(target) == "" {
		return CTQ{}, fmt.Errorf("CTQ target cannot be empty")
	}

	// Validate UOM
	if strings.TrimSpace(uom) == "" {
		return CTQ{}, fmt.Errorf("CTQ unit of measure cannot be empty")
	}

	// Create CTQ ID if not provided
	ctqID := IDFromValue(id)
	if ctqID.IsEmpty() {
		ctqID = NewID()
	}

	return CTQ{
		id:     ctqID,
		name:   strings.TrimSpace(name),
		target: strings.TrimSpace(target),
		uom:    strings.TrimSpace(uom),
	}, nil
}

// NewCTQWithSpecs creates a CTQ with specification limits
func NewCTQWithSpecs(id, name, target, uom string, lowerSpec, upperSpec float64) (CTQ, error) {
	ctq, err := NewCTQ(id, name, target, uom)
	if err != nil {
		return CTQ{}, err
	}

	// Validate specification limits
	if lowerSpec >= upperSpec {
		return CTQ{}, fmt.Errorf("lower specification must be less than upper specification")
	}

	ctq.lowerSpec = &lowerSpec
	ctq.upperSpec = &upperSpec

	return ctq, nil
}

// ID returns the CTQ identifier
func (c CTQ) ID() ID {
	return c.id
}

// Name returns the CTQ name
func (c CTQ) Name() string {
	return c.name
}

// Target returns the target value
func (c CTQ) Target() string {
	return c.target
}

// UOM returns the unit of measure
func (c CTQ) UOM() string {
	return c.uom
}

// LowerSpec returns the lower specification limit if defined
func (c CTQ) LowerSpec() *float64 {
	return c.lowerSpec
}

// UpperSpec returns the upper specification limit if defined
func (c CTQ) UpperSpec() *float64 {
	return c.upperSpec
}

// HasSpecs checks if specification limits are defined
func (c CTQ) HasSpecs() bool {
	return c.lowerSpec != nil && c.upperSpec != nil
}

// WithinSpecs checks if a value is within specification limits
func (c CTQ) WithinSpecs(value float64) (bool, error) {
	if !c.HasSpecs() {
		return false, fmt.Errorf("specification limits not defined")
	}
	return value >= *c.lowerSpec && value <= *c.upperSpec, nil
}

// Equals checks if two CTQs are equal
func (c CTQ) Equals(other CTQ) bool {
	return c.id.Equals(other.id)
}

// Validate validates the CTQ definition
func (c CTQ) Validate() error {
	if c.name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if c.target == "" {
		return fmt.Errorf("target cannot be empty")
	}
	if c.uom == "" {
		return fmt.Errorf("unit of measure cannot be empty")
	}
	return nil
}

// CTQType represents the type of CTQ characteristic
type CTQType string

const (
	CTQTypeAttribute  CTQType = "ATTRIBUTE"  // Discrete/attribute data
	CTQTypeContinuous CTQType = "CONTINUOUS" // Continuous/measurable data
	CTQTypeCount      CTQType = "COUNT"      // Count data
	CTQTypeBinary     CTQType = "BINARY"     // Binary/pass-fail data
	CTQTypeTime       CTQType = "TIME"       // Time-based data
	CTQTypeRating     CTQType = "RATING"     // Rating/score data
)

func (t CTQType) String() string {
	return string(t)
}

func (t CTQType) IsValid() bool {
	switch t {
	case CTQTypeAttribute, CTQTypeContinuous, CTQTypeCount,
		CTQTypeBinary, CTQTypeTime, CTQTypeRating:
		return true
	default:
		return false
	}
}

// DataType represents the data type for CTQ characteristics
type DataType string

const (
	DataTypeContinuous DataType = "CONTINUOUS" // Measured on a scale
	DataTypeDiscrete   DataType = "DISCRETE"   // Classified, not subdivided
	DataTypeNominal    DataType = "NOMINAL"    // Names/labels without order
	DataTypeOrdinal    DataType = "ORDINAL"    // Ordered categories
	DataTypeBinary     DataType = "BINARY"     // Yes/No, Pass/Fail
)

func (t DataType) String() string {
	return string(t)
}

func (t DataType) IsValid() bool {
	switch t {
	case DataTypeContinuous, DataTypeDiscrete, DataTypeNominal,
		DataTypeOrdinal, DataTypeBinary:
		return true
	default:
		return false
	}
}

// CTQDefinition represents a complete CTQ definition with type and data type
type CTQDefinition struct {
	ID        ID
	Name      string
	Target    string
	UOM       string
	Type      CTQType
	DataType  DataType
	LowerSpec *float64
	UpperSpec *float64
	Formula   string // Optional formula for calculation
}

// Validate validates the CTQ definition
func (d CTQDefinition) Validate() error {
	if d.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if d.Target == "" {
		return fmt.Errorf("target cannot be empty")
	}
	if d.UOM == "" {
		return fmt.Errorf("unit of measure cannot be empty")
	}
	if !d.Type.IsValid() {
		return fmt.Errorf("invalid CTQ type: %s", d.Type)
	}
	if !d.DataType.IsValid() {
		return fmt.Errorf("invalid data type: %s", d.DataType)
	}

	// Validate specification limits match data type
	if d.DataType == DataTypeBinary || d.DataType == DataTypeNominal {
		if d.LowerSpec != nil || d.UpperSpec != nil {
			return fmt.Errorf("specification limits not applicable for data type %s", d.DataType)
		}
	}

	return nil
}

// ParseTarget parses and validates a target value string
func ParseTarget(targetStr string) (interface{}, error) {
	targetStr = strings.TrimSpace(targetStr)

	// Try to parse as float
	var value float64
	n, err := fmt.Sscanf(targetStr, "%f", &value)
	if err == nil && n == 1 {
		return value, nil
	}

	// Try to parse as percentage
	if strings.HasSuffix(targetStr, "%") {
		var pct float64
		n, err := fmt.Sscanf(targetStr[:len(targetStr)-1], "%f", &pct)
		if err == nil && n == 1 && pct >= 0 && pct <= 100 {
			return pct, nil
		}
		return 0, fmt.Errorf("invalid percentage: %s", targetStr)
	}

	// Try to parse as time duration
	if strings.Contains(targetStr, ":") {
		pattern := regexp.MustCompile(`^(\d+):(\d+)(?::(\d+))?$`)
		if matches := pattern.FindStringSubmatch(targetStr); len(matches) > 0 {
			return targetStr, nil // Return as-is for time parsing later
		}
	}

	// Return as string
	return targetStr, nil
}

// ValidateUOM validates the unit of measure
func ValidateUOM(uom string) error {
	uom = strings.TrimSpace(uom)
	if uom == "" {
		return fmt.Errorf("unit of measure cannot be empty")
	}

	// Common valid units (can be extended)
	validUnits := map[string]bool{
		// Time units
		"seconds": true, "minutes": true, "hours": true, "days": true,
		"sec": true, "min": true, "hr": true,
		"s": true, "mins": true, "h": true, "d": true,

		// Count/frequency units
		"count": true, "units": true, "items": true,
		"ppm": true, "dpmo": true,

		// Percentage units
		"percent": true, "%": true,

		// Length units
		"mm": true, "cm": true, "m": true, "inches": true, "ft": true,

		// Weight units
		"g": true, "kg": true, "lb": true, "oz": true,

		// Temperature units
		"°C": true, "°F": true, "K": true, "C": true, "F": true,

		// Binary/Pass-fail
		"pass/fail": true, "yes/no": true,

		// Rating units
		"score": true, "rating": true, "stars": true,
	}

	// Check if UOM is in valid list
	if validUnits[uom] {
		return nil
	}

	// Accept custom UOMs as long as they're alphanumeric
	pattern := regexp.MustCompile(`^[a-zA-Z0-9°/%\-\s]+$`)
	if !pattern.MatchString(uom) {
		return fmt.Errorf("invalid unit of measure format: %s", uom)
	}

	return nil
}
