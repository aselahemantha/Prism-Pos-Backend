package uuidv7

import (
	"github.com/google/uuid"
)

// New generates a new UUID v7 (time-ordered UUID)
func New() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		// Fallback to standard V4 if V7 fails
		return uuid.New()
	}
	return id
}

// FromString parses a UUID string into uuid.UUID
func FromString(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
