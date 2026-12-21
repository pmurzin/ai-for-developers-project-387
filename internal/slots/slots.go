// Package slots implements the booking calendar time grid, window and
// availability rules.
package slots

import (
	"time"

	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

const dateLayout = "2006-01-02"

// Validation messages for slot range query parameters.
const (
	MessageInvalidDate = "Укажите корректную дату в формате YYYY-MM-DD"
	MessageFromAfterTo = "Дата начала диапазона не может быть позже даты окончания"
)

func isWorkingDay(day time.Time) bool {
	weekday := int(day.UTC().Weekday())
	if weekday == 0 {
		weekday = 7
	}
	for _, workingDay := range domain.DefaultCalendarParams.WorkingDays {
		if weekday == workingDay {
			return true
		}
	}
	return false
}

func parseClock(value string) (int, bool) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return 0, false
	}
	return parsed.Hour()*60 + parsed.Minute(), true
}

type workHours struct {
	startMinutes int
	endMinutes   int
	stepMinutes  int
}

func parseWorkHours() (workHours, bool) {
	params := domain.DefaultCalendarParams
	startMinutes, ok := parseClock(params.WorkStart)
	if !ok {
		return workHours{}, false
	}
	endMinutes, ok := parseClock(params.WorkEnd)
	if !ok {
		return workHours{}, false
	}
	if params.SlotStepMinutes <= 0 {
		return workHours{}, false
	}
	return workHours{
		startMinutes: startMinutes,
		endMinutes:   endMinutes,
		stepMinutes:  params.SlotStepMinutes,
	}, true
}

func workdayBounds(day time.Time, hours workHours) (time.Time, time.Time) {
	base := StartOfUTCDay(day)
	workStart := base.Add(time.Duration(hours.startMinutes) * time.Minute)
	workEnd := base.Add(time.Duration(hours.endMinutes) * time.Minute)
	return workStart, workEnd
}

// CandidatesOn returns all grid slots of a working day for the given
// duration, without bookings or the current time. The grid is shared by all
// meeting types: work start + slot step. A candidate is valid when
// start + duration <= work end (inclusive). Weekends yield no candidates.
func CandidatesOn(day time.Time, duration time.Duration) []domain.Slot {
	if duration <= 0 || !isWorkingDay(day) {
		return []domain.Slot{}
	}

	hours, ok := parseWorkHours()
	if !ok {
		return []domain.Slot{}
	}
	workStart, workEnd := workdayBounds(day, hours)
	step := time.Duration(hours.stepMinutes) * time.Minute

	candidates := make([]domain.Slot, 0)
	for start := workStart; !start.Add(duration).After(workEnd); start = start.Add(step) {
		candidates = append(candidates, domain.Slot{
			Start: start,
			End:   start.Add(duration),
		})
	}
	return candidates
}

// AvailableOn returns free grid slots of a working day for the given duration.
// Starts at or before now are excluded, as are candidates overlapping any
// booking regardless of meeting type or duration.
func AvailableOn(day time.Time, duration time.Duration, bookings []domain.Booking, now time.Time) []domain.Slot {
	candidates := CandidatesOn(day, duration)
	now = now.UTC()
	result := make([]domain.Slot, 0, len(candidates))
	for _, candidate := range candidates {
		if !candidate.Start.After(now) {
			continue
		}
		busy := false
		for _, booking := range bookings {
			if domain.Overlaps(candidate, booking.Slot()) {
				busy = true
				break
			}
		}
		if !busy {
			result = append(result, candidate)
		}
	}
	return result
}

// StartOfUTCDay returns midnight UTC of the calendar date containing t.
func StartOfUTCDay(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

// WindowDays returns the 14 dates of the booking window starting from today
// UTC, inclusive.
func WindowDays(now time.Time) []time.Time {
	today := StartOfUTCDay(now)
	days := make([]time.Time, 0, domain.DefaultCalendarParams.WindowDays)
	for i := 0; i < domain.DefaultCalendarParams.WindowDays; i++ {
		days = append(days, today.AddDate(0, 0, i))
	}
	return days
}

// ParseDate parses a strict YYYY-MM-DD UTC date.
func ParseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(dateLayout, value)
	if err != nil || parsed.Format(dateLayout) != value {
		return time.Time{}, domain.NewValidationError(MessageInvalidDate)
	}
	return parsed.UTC(), nil
}

// ResolveRange clamps the optional inclusive from/to dates to the booking
// window and returns the effective days. Values outside the window are clamped
// silently; an empty intersection yields an empty slice. Invalid dates and an
// explicitly provided from after to are validation errors.
func ResolveRange(now time.Time, from, to *string) ([]time.Time, error) {
	window := WindowDays(now)
	first := window[0]
	last := window[len(window)-1]

	parsedFrom := first
	parsedTo := last
	if from != nil {
		value, err := ParseDate(*from)
		if err != nil {
			return nil, err
		}
		parsedFrom = value
	}
	if to != nil {
		value, err := ParseDate(*to)
		if err != nil {
			return nil, err
		}
		parsedTo = value
	}
	if from != nil && to != nil && parsedFrom.After(parsedTo) {
		return nil, domain.NewValidationError(MessageFromAfterTo)
	}

	effectiveFrom := parsedFrom
	if effectiveFrom.Before(first) {
		effectiveFrom = first
	}
	effectiveTo := parsedTo
	if effectiveTo.After(last) {
		effectiveTo = last
	}
	if effectiveFrom.After(effectiveTo) {
		return []time.Time{}, nil
	}

	days := make([]time.Time, 0)
	for day := effectiveFrom; !day.After(effectiveTo); day = day.AddDate(0, 0, 1) {
		days = append(days, day)
	}
	return days, nil
}

// MessageStartNotOnGrid is returned when a booking start is not on the slot grid.
const MessageStartNotOnGrid = "Старт вне сетки слотов"

// ValidateStart checks that start is a valid grid start for a booking of the
// given duration at now. A start off the slot grid is a validation error;
// a start on the grid but outside working hours, working days, the booking
// window, or at/before now is ErrSlotOutOfWindow.
func ValidateStart(start time.Time, duration time.Duration, now time.Time) error {
	start = start.UTC()
	now = now.UTC()
	params := domain.DefaultCalendarParams

	hours, ok := parseWorkHours()
	if !ok || duration <= 0 {
		return domain.ErrSlotOutOfWindow
	}

	if start.Second() != 0 || start.Nanosecond() != 0 {
		return domain.NewValidationError(MessageStartNotOnGrid)
	}
	minutes := start.Hour()*60 + start.Minute()
	offset := minutes - hours.startMinutes
	if offset%hours.stepMinutes != 0 {
		return domain.NewValidationError(MessageStartNotOnGrid)
	}

	today := StartOfUTCDay(now)
	last := today.AddDate(0, 0, params.WindowDays-1)
	day := StartOfUTCDay(start)
	if day.Before(today) || day.After(last) {
		return domain.ErrSlotOutOfWindow
	}
	if !isWorkingDay(day) {
		return domain.ErrSlotOutOfWindow
	}
	if minutes < hours.startMinutes || minutes >= hours.endMinutes {
		return domain.ErrSlotOutOfWindow
	}
	_, workEnd := workdayBounds(day, hours)
	if start.Add(duration).After(workEnd) {
		return domain.ErrSlotOutOfWindow
	}
	if !start.After(now) {
		return domain.ErrSlotOutOfWindow
	}
	return nil
}
