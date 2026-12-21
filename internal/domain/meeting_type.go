// Package domain contains the booking calendar domain models and rules.
package domain

import (
	"time"
	"uuid"
)

// MeetingType is a meeting template created by the organizer.
type MeetingType struct {
	ID              uuid.UUID
	Title           string
	Description     string
	DurationMinutes int
	CreatedAt       time.Time
}
