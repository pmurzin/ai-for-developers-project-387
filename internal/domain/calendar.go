package domain

// CalendarParams are the fixed parameters of the organizer calendar.
type CalendarParams struct {
	Timezone            string
	WorkingDays         []int
	WorkStart           string
	WorkEnd             string
	SlotStepMinutes     int
	WindowDays          int
	MinDurationMinutes  int
	MaxDurationMinutes  int
	DurationStepMinutes int
}

// DefaultCalendarParams is the single source of calendar parameters.
var DefaultCalendarParams = CalendarParams{
	Timezone:            "UTC",
	WorkingDays:         []int{1, 2, 3, 4, 5},
	WorkStart:           "09:00",
	WorkEnd:             "17:00",
	SlotStepMinutes:     30,
	WindowDays:          14,
	MinDurationMinutes:  15,
	MaxDurationMinutes:  240,
	DurationStepMinutes: 15,
}
