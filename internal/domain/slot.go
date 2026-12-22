package domain

import (
	"time"
	"uuid"
)

// Slot is a concrete time interval a guest can book. Its duration equals the
// selected meeting type duration.
type Slot struct {
	Start time.Time
	End   time.Time
}

// Overlaps reports whether two half-open intervals [Start, End) intersect.
// Adjacent intervals do not overlap.
func Overlaps(a, b Slot) bool {
	return a.Start.Before(b.End) && b.Start.Before(a.End)
}

// Booking is a confirmed guest appointment occupying a Slot interval.
type Booking struct {
	ID               uuid.UUID
	MeetingTypeID    uuid.UUID
	MeetingTypeTitle string
	Start            time.Time
	End              time.Time
	GuestName        string
	GuestEmail       string
	GuestNote        string
	CreatedAt        time.Time
}

// Slot returns the time interval occupied by the booking.
func (b Booking) Slot() Slot {
	return Slot{Start: b.Start, End: b.End}
}

// BookingInput is the data needed to create a booking.
type BookingInput struct {
	MeetingTypeID uuid.UUID
	Start         time.Time
	GuestName     string
	GuestEmail    string
	GuestNote     string
}
