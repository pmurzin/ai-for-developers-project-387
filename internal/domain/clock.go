package domain

import "time"

// Clock returns the current time.
type Clock func() time.Time

// SystemClock returns the current time in production.
func SystemClock() time.Time {
	return time.Now()
}
