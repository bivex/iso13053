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
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// ID represents a unique identifier for domain entities
type ID struct {
	value string
}

// NewID creates a new unique ID
func NewID() ID {
	return ID{value: uuid.New().String()}
}

// NewIDFromString creates an ID from an existing string
// Returns error if the string is not a valid UUID
func NewIDFromString(s string) (ID, error) {
	_, err := uuid.Parse(s)
	if err != nil {
		return ID{}, fmt.Errorf("invalid ID format: %w", err)
	}
	return ID{value: s}, nil
}

// IDFromValue creates an ID without validation (for internal use)
// Use with caution - only for known valid IDs
func IDFromValue(s string) ID {
	return ID{value: s}
}

// String returns the string representation of the ID
func (id ID) String() string {
	return id.value
}

// IsEmpty checks if the ID is empty
func (id ID) IsEmpty() bool {
	return id.value == ""
}

// Equals checks if two IDs are equal
func (id ID) Equals(other ID) bool {
	return id.value == other.value
}

// MarshalJSON implements json.Marshaler
func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(id.value)
}

// UnmarshalJSON implements json.Unmarshaler
func (id *ID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	parsed, err := uuid.Parse(s)
	if err != nil {
		return fmt.Errorf("invalid ID format: %w", err)
	}
	id.value = parsed.String()
	return nil
}
