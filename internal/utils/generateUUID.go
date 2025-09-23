package utils

import (
    "github.com/google/uuid"
)

// GenerateUUID generates a new UUID v4 string
func GenerateUUID() string {
    return uuid.New().String()
}

// IsValidUUID checks if a string is a valid UUID
func IsValidUUID(str string) bool {
    _, err := uuid.Parse(str)
    return err == nil
}

// ParseUUID parses a string into UUID
func ParseUUID(str string) (uuid.UUID, error) {
    return uuid.Parse(str)
}