package slots_test

import (
	"errors"
	"testing"
	"time"

	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
	"github.com/pmurzin/ai-for-developers-project-387/internal/slots"
)

func utc(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

func TestCandidatesOnDurations(t *testing.T) {
	day := utc(2026, time.December, 9, 0, 0)

	tests := []struct {
		name          string
		duration      time.Duration
		wantCount     int
		wantFirst     time.Time
		wantLastStart time.Time
		wantLastEnd   time.Time
	}{
		{
			name:          "15 minutes",
			duration:      15 * time.Minute,
			wantCount:     16,
			wantFirst:     utc(2026, time.December, 9, 9, 0),
			wantLastStart: utc(2026, time.December, 9, 16, 30),
			wantLastEnd:   utc(2026, time.December, 9, 16, 45),
		},
		{
			name:          "30 minutes",
			duration:      30 * time.Minute,
			wantCount:     16,
			wantFirst:     utc(2026, time.December, 9, 9, 0),
			wantLastStart: utc(2026, time.December, 9, 16, 30),
			wantLastEnd:   utc(2026, time.December, 9, 17, 0),
		},
		{
			name:          "240 minutes",
			duration:      240 * time.Minute,
			wantCount:     9,
			wantFirst:     utc(2026, time.December, 9, 9, 0),
			wantLastStart: utc(2026, time.December, 9, 13, 0),
			wantLastEnd:   utc(2026, time.December, 9, 17, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slots.CandidatesOn(day, tt.duration)
			if len(got) != tt.wantCount {
				t.Fatalf("len(candidates) = %d, want %d", len(got), tt.wantCount)
			}
			if !got[0].Start.Equal(tt.wantFirst) {
				t.Fatalf("first start = %v, want %v", got[0].Start, tt.wantFirst)
			}
			last := got[len(got)-1]
			if !last.Start.Equal(tt.wantLastStart) {
				t.Fatalf("last start = %v, want %v", last.Start, tt.wantLastStart)
			}
			if !last.End.Equal(tt.wantLastEnd) {
				t.Fatalf("last end = %v, want %v", last.End, tt.wantLastEnd)
			}
			for i, slot := range got {
				if !slot.End.Equal(slot.Start.Add(tt.duration)) {
					t.Fatalf("slot %d duration = %v, want %v", i, slot.End.Sub(slot.Start), tt.duration)
				}
				if slot.End.After(utc(2026, time.December, 9, 17, 0)) {
					t.Fatalf("slot %d ends after 17:00: %v", i, slot.End)
				}
				if i > 0 && slot.Start.Sub(got[i-1].Start) != 30*time.Minute {
					t.Fatalf("grid step = %v, want 30m", slot.Start.Sub(got[i-1].Start))
				}
			}
		})
	}
}

func TestCandidatesOnEndBoundaryInclusive(t *testing.T) {
	day := utc(2026, time.December, 9, 0, 0)
	slotsList := slots.CandidatesOn(day, 30*time.Minute)
	last := slotsList[len(slotsList)-1]
	if !last.Start.Equal(utc(2026, time.December, 9, 16, 30)) {
		t.Fatalf("last start = %v, want 16:30", last.Start)
	}
	if !last.End.Equal(utc(2026, time.December, 9, 17, 0)) {
		t.Fatalf("last end = %v, want 17:00 inclusive", last.End)
	}

	long := slots.CandidatesOn(day, 240*time.Minute)
	lastLong := long[len(long)-1]
	if !lastLong.Start.Equal(utc(2026, time.December, 9, 13, 0)) {
		t.Fatalf("240m last start = %v, want 13:00", lastLong.Start)
	}
	if !lastLong.End.Equal(utc(2026, time.December, 9, 17, 0)) {
		t.Fatalf("240m last end = %v, want 17:00 inclusive", lastLong.End)
	}
}

func TestCandidatesOnWeekends(t *testing.T) {
	saturday := utc(2026, time.December, 12, 0, 0)
	sunday := utc(2026, time.December, 13, 0, 0)
	for _, day := range []time.Time{saturday, sunday} {
		if got := slots.CandidatesOn(day, 30*time.Minute); len(got) != 0 {
			t.Fatalf("CandidatesOn(%v) = %v, want empty", day, got)
		}
	}
}

func TestWindowDaysAndWeekends(t *testing.T) {
	now := utc(2026, time.December, 9, 10, 0)
	days := slots.WindowDays(now)
	if len(days) != 14 {
		t.Fatalf("len(WindowDays) = %d, want 14", len(days))
	}
	for i, day := range days {
		want := utc(2026, time.December, 9, 0, 0).AddDate(0, 0, i)
		if !day.Equal(want) {
			t.Fatalf("days[%d] = %v, want %v", i, day, want)
		}
		if day.Location() != time.UTC {
			t.Fatalf("days[%d] location = %v, want UTC", i, day.Location())
		}
		weekday := day.Weekday()
		weekend := weekday == time.Saturday || weekday == time.Sunday
		got := slots.CandidatesOn(day, 30*time.Minute)
		if weekend && len(got) != 0 {
			t.Fatalf("weekend %v has %d candidates, want 0", day, len(got))
		}
		if !weekend && len(got) == 0 {
			t.Fatalf("weekday %v has no candidates", day)
		}
	}
}

func TestAvailableOnStrictStartAfterNow(t *testing.T) {
	day := utc(2026, time.December, 9, 0, 0)

	tests := []struct {
		name         string
		now          time.Time
		wantFirst    time.Time
		wantCount    int
		wantNoStarts []time.Time
	}{
		{
			name:         "exactly at a grid start excludes it",
			now:          utc(2026, time.December, 9, 10, 0),
			wantFirst:    utc(2026, time.December, 9, 10, 30),
			wantCount:    13,
			wantNoStarts: []time.Time{utc(2026, time.December, 9, 10, 0)},
		},
		{
			name:      "between starts keeps next start",
			now:       utc(2026, time.December, 9, 10, 0).Add(30 * time.Second),
			wantFirst: utc(2026, time.December, 9, 10, 30),
			wantCount: 13,
		},
		{
			name:      "just before start includes it",
			now:       utc(2026, time.December, 9, 9, 59),
			wantFirst: utc(2026, time.December, 9, 10, 0),
			wantCount: 14,
		},
		{
			name:      "after all candidates yields empty",
			now:       utc(2026, time.December, 9, 16, 30),
			wantFirst: time.Time{},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slots.AvailableOn(day, 30*time.Minute, nil, tt.now)
			if len(got) != tt.wantCount {
				t.Fatalf("len(available) = %d, want %d", len(got), tt.wantCount)
			}
			if tt.wantCount > 0 && !got[0].Start.Equal(tt.wantFirst) {
				t.Fatalf("first start = %v, want %v", got[0].Start, tt.wantFirst)
			}
			for _, slot := range got {
				if !slot.Start.After(tt.now) {
					t.Fatalf("start %v is not after now %v", slot.Start, tt.now)
				}
			}
			for _, forbidden := range tt.wantNoStarts {
				for _, slot := range got {
					if slot.Start.Equal(forbidden) {
						t.Fatalf("unexpected start %v", forbidden)
					}
				}
			}
		})
	}
}

func TestOverlaps(t *testing.T) {
	at := func(hour, minute int) time.Time {
		return utc(2026, time.December, 9, hour, minute)
	}
	tests := []struct {
		name string
		a    domain.Slot
		b    domain.Slot
		want bool
	}{
		{
			name: "adjacent before",
			a:    domain.Slot{Start: at(9, 30), End: at(10, 0)},
			b:    domain.Slot{Start: at(10, 0), End: at(10, 30)},
			want: false,
		},
		{
			name: "adjacent after",
			a:    domain.Slot{Start: at(10, 0), End: at(10, 30)},
			b:    domain.Slot{Start: at(9, 30), End: at(10, 0)},
			want: false,
		},
		{
			name: "identical",
			a:    domain.Slot{Start: at(10, 0), End: at(10, 30)},
			b:    domain.Slot{Start: at(10, 0), End: at(10, 30)},
			want: true,
		},
		{
			name: "partial overlap",
			a:    domain.Slot{Start: at(10, 0), End: at(11, 0)},
			b:    domain.Slot{Start: at(10, 30), End: at(11, 30)},
			want: true,
		},
		{
			name: "nested candidate inside booking",
			a:    domain.Slot{Start: at(10, 30), End: at(11, 0)},
			b:    domain.Slot{Start: at(10, 0), End: at(12, 0)},
			want: true,
		},
		{
			name: "nested booking inside candidate",
			a:    domain.Slot{Start: at(10, 0), End: at(12, 0)},
			b:    domain.Slot{Start: at(10, 30), End: at(11, 0)},
			want: true,
		},
		{
			name: "different durations overlap",
			a:    domain.Slot{Start: at(10, 0), End: at(11, 0)},
			b:    domain.Slot{Start: at(10, 30), End: at(11, 0)},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.Overlaps(tt.a, tt.b); got != tt.want {
				t.Fatalf("Overlaps(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
			if got := domain.Overlaps(tt.b, tt.a); got != tt.want {
				t.Fatalf("Overlaps symmetric(%v, %v) = %v, want %v", tt.b, tt.a, got, tt.want)
			}
		})
	}
}

func TestAvailableOnBookings(t *testing.T) {
	day := utc(2026, time.December, 9, 0, 0)
	now := utc(2026, time.December, 9, 8, 0)

	tests := []struct {
		name        string
		duration    time.Duration
		bookings    []domain.Booking
		now         time.Time
		wantStarts  []string
		wantAbsent  []string
		wantAllFree bool
	}{
		{
			name:       "booking 10:00-10:30 blocks only that 30-minute slot",
			duration:   30 * time.Minute,
			bookings:   []domain.Booking{{Start: utc(2026, time.December, 9, 10, 0), End: utc(2026, time.December, 9, 10, 30)}},
			wantAbsent: []string{"10:00"},
		},
		{
			name:       "booking 10:00-10:30 allows adjacent 09:30 and 10:30",
			duration:   30 * time.Minute,
			bookings:   []domain.Booking{{Start: utc(2026, time.December, 9, 10, 0), End: utc(2026, time.December, 9, 10, 30)}},
			wantStarts: []string{"09:30", "10:30"},
		},
		{
			name:       "partial overlap blocks intersecting starts",
			duration:   30 * time.Minute,
			bookings:   []domain.Booking{{Start: utc(2026, time.December, 9, 10, 0), End: utc(2026, time.December, 9, 10, 45)}},
			wantStarts: []string{"09:30", "11:00"},
			wantAbsent: []string{"10:00", "10:30"},
		},
		{
			name:       "nested booking blocks longer slots and allows adjacent",
			duration:   60 * time.Minute,
			bookings:   []domain.Booking{{Start: utc(2026, time.December, 9, 10, 0), End: utc(2026, time.December, 9, 10, 30)}},
			wantStarts: []string{"09:00", "10:30"},
			wantAbsent: []string{"09:30", "10:00"},
		},
		{
			name:       "different meeting type booking blocks longer candidate",
			duration:   60 * time.Minute,
			bookings:   []domain.Booking{{Start: utc(2026, time.December, 9, 10, 0), End: utc(2026, time.December, 9, 11, 0), MeetingTypeTitle: "Другой тип"}},
			wantStarts: []string{"09:00", "11:00"},
			wantAbsent: []string{"09:30", "10:00", "10:30"},
		},
		{
			name:       "already started booking blocks overlapping starts until end",
			duration:   60 * time.Minute,
			bookings:   []domain.Booking{{Start: utc(2026, time.December, 9, 9, 30), End: utc(2026, time.December, 9, 10, 15)}},
			now:        utc(2026, time.December, 9, 10, 0),
			wantStarts: []string{"10:30"},
			wantAbsent: []string{"10:00"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testNow := now
			if !tt.now.IsZero() {
				testNow = tt.now
			}
			got := slots.AvailableOn(day, tt.duration, tt.bookings, testNow)
			starts := make(map[string]bool, len(got))
			for _, slot := range got {
				starts[slot.Start.UTC().Format("15:04")] = true
			}
			for _, want := range tt.wantStarts {
				if !starts[want] {
					t.Fatalf("missing start %s in %v", want, starts)
				}
			}
			for _, absent := range tt.wantAbsent {
				if starts[absent] {
					t.Fatalf("start %s should be unavailable, got %v", absent, starts)
				}
			}
		})
	}
}

func TestResolveRange(t *testing.T) {
	now := utc(2026, time.December, 9, 10, 0)
	stringPtr := func(value string) *string { return &value }

	tests := []struct {
		name      string
		from      *string
		to        *string
		wantDays  []string
		wantEmpty bool
		wantErr   string
	}{
		{
			name: "no bounds returns full 14-day window",
			wantDays: []string{
				"2026-12-09", "2026-12-10", "2026-12-11", "2026-12-12", "2026-12-13", "2026-12-14",
				"2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18", "2026-12-19", "2026-12-20",
				"2026-12-21", "2026-12-22",
			},
		},
		{
			name:     "explicit range inclusive",
			from:     stringPtr("2026-12-10"),
			to:       stringPtr("2026-12-12"),
			wantDays: []string{"2026-12-10", "2026-12-11", "2026-12-12"},
		},
		{
			name:     "same from and to",
			from:     stringPtr("2026-12-10"),
			to:       stringPtr("2026-12-10"),
			wantDays: []string{"2026-12-10"},
		},
		{
			name:     "from before window clamped to today",
			from:     stringPtr("2026-12-01"),
			to:       stringPtr("2026-12-10"),
			wantDays: []string{"2026-12-09", "2026-12-10"},
		},
		{
			name:     "to after window clamped to today+13",
			from:     stringPtr("2026-12-21"),
			to:       stringPtr("2027-01-01"),
			wantDays: []string{"2026-12-21", "2026-12-22"},
		},
		{
			name:      "range entirely after window is empty",
			from:      stringPtr("2027-01-01"),
			to:        stringPtr("2027-01-02"),
			wantEmpty: true,
		},
		{
			name:      "from after window without to is empty",
			from:      stringPtr("2027-01-01"),
			wantEmpty: true,
		},
		{
			name:      "to before window is empty",
			to:        stringPtr("2026-12-01"),
			wantEmpty: true,
		},
		{
			name:    "from after to",
			from:    stringPtr("2026-12-12"),
			to:      stringPtr("2026-12-10"),
			wantErr: slots.MessageFromAfterTo,
		},
		{
			name:    "invalid from format",
			from:    stringPtr("10.12.2026"),
			wantErr: slots.MessageInvalidDate,
		},
		{
			name:    "invalid to calendar date",
			to:      stringPtr("2026-02-30"),
			wantErr: slots.MessageInvalidDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			days, err := slots.ResolveRange(now, tt.from, tt.to)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("err = nil, want %q", tt.wantErr)
				}
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("err = %v, want domain.ErrValidation", err)
				}
				if err.Error() != tt.wantErr {
					t.Fatalf("err = %q, want %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantEmpty {
				if len(days) != 0 {
					t.Fatalf("len(days) = %d, want 0", len(days))
				}
				return
			}
			if len(days) != len(tt.wantDays) {
				t.Fatalf("len(days) = %d, want %d (%v)", len(days), len(tt.wantDays), days)
			}
			for i, want := range tt.wantDays {
				if got := days[i].Format("2006-01-02"); got != want {
					t.Fatalf("days[%d] = %s, want %s", i, got, want)
				}
			}
		})
	}
}
