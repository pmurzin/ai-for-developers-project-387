package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

func TestValidateMeetingTypeInput(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		duration    int
		wantErr     string
		wantTitle   string
		wantDesc    string
	}{
		{
			name:        "valid trims values",
			title:       "  Консультация  ",
			description: "  Разбор задачи  ",
			duration:    30,
			wantTitle:   "Консультация",
			wantDesc:    "Разбор задачи",
		},
		{
			name:        "valid boundaries",
			title:       strings.Repeat("я", 100),
			description: strings.Repeat("я", 500),
			duration:    240,
			wantTitle:   strings.Repeat("я", 100),
			wantDesc:    strings.Repeat("я", 500),
		},
		{
			name:        "empty title",
			title:       "   ",
			description: "Разбор задачи",
			duration:    30,
			wantErr:     domain.MessageTitleRequired,
		},
		{
			name:        "title too long",
			title:       strings.Repeat("я", 101),
			description: "Разбор задачи",
			duration:    30,
			wantErr:     domain.MessageTitleTooLong,
		},
		{
			name:        "empty description",
			title:       "Консультация",
			description: " \t ",
			duration:    30,
			wantErr:     domain.MessageDescriptionRequired,
		},
		{
			name:        "description too long",
			title:       "Консультация",
			description: strings.Repeat("я", 501),
			duration:    30,
			wantErr:     domain.MessageDescriptionTooLong,
		},
		{
			name:        "duration below minimum",
			title:       "Консультация",
			description: "Разбор задачи",
			duration:    14,
			wantErr:     domain.DurationValidationMessage(),
		},
		{
			name:        "duration above maximum",
			title:       "Консультация",
			description: "Разбор задачи",
			duration:    241,
			wantErr:     domain.DurationValidationMessage(),
		},
		{
			name:        "duration not multiple of step",
			title:       "Консультация",
			description: "Разбор задачи",
			duration:    20,
			wantErr:     domain.DurationValidationMessage(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := domain.ValidateMeetingTypeInput(tt.title, tt.description, tt.duration)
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
			if input.Title != tt.wantTitle {
				t.Fatalf("Title = %q, want %q", input.Title, tt.wantTitle)
			}
			if input.Description != tt.wantDesc {
				t.Fatalf("Description = %q, want %q", input.Description, tt.wantDesc)
			}
			if input.DurationMinutes != tt.duration {
				t.Fatalf("DurationMinutes = %d, want %d", input.DurationMinutes, tt.duration)
			}
		})
	}
}

func TestDefaultCalendarParams(t *testing.T) {
	params := domain.DefaultCalendarParams
	if params.Timezone != "UTC" {
		t.Fatalf("Timezone = %q, want UTC", params.Timezone)
	}
	wantDays := []int{1, 2, 3, 4, 5}
	if len(params.WorkingDays) != len(wantDays) {
		t.Fatalf("WorkingDays = %v, want %v", params.WorkingDays, wantDays)
	}
	for i, day := range wantDays {
		if params.WorkingDays[i] != day {
			t.Fatalf("WorkingDays = %v, want %v", params.WorkingDays, wantDays)
		}
	}
	if params.WorkStart != "09:00" || params.WorkEnd != "17:00" {
		t.Fatalf("work hours = %s-%s, want 09:00-17:00", params.WorkStart, params.WorkEnd)
	}
	if params.SlotStepMinutes != 30 {
		t.Fatalf("SlotStepMinutes = %d, want 30", params.SlotStepMinutes)
	}
	if params.WindowDays != 14 {
		t.Fatalf("WindowDays = %d, want 14", params.WindowDays)
	}
	if params.MinDurationMinutes != 15 || params.MaxDurationMinutes != 240 || params.DurationStepMinutes != 15 {
		t.Fatalf("duration limits = %d-%d step %d, want 15-240 step 15",
			params.MinDurationMinutes, params.MaxDurationMinutes, params.DurationStepMinutes)
	}
}

func TestValidateGuestInput(t *testing.T) {
	longEmail := strings.Repeat("a", 243) + "@example.com"
	tests := []struct {
		name       string
		guestName  string
		guestEmail string
		wantErr    string
		wantName   string
		wantEmail  string
	}{
		{
			name:       "valid trims values",
			guestName:  "  Иван Петров  ",
			guestEmail: "  Ivan.Petrov@Example.COM  ",
			wantName:   "Иван Петров",
			wantEmail:  "Ivan.Petrov@Example.COM",
		},
		{
			name:       "valid name boundaries and internal spaces",
			guestName:  "  " + strings.Repeat("я", 100) + "  ",
			guestEmail: "guest@example.com",
			wantName:   strings.Repeat("я", 100),
			wantEmail:  "guest@example.com",
		},
		{
			name:       "valid email with plus and subdomain",
			guestName:  "Ivan O'Brien-Smith 2",
			guestEmail: "ivan+tag@mail.example.com",
			wantName:   "Ivan O'Brien-Smith 2",
			wantEmail:  "ivan+tag@mail.example.com",
		},
		{
			name:       "empty name",
			guestName:  " \t ",
			guestEmail: "guest@example.com",
			wantErr:    domain.MessageGuestNameRequired,
		},
		{
			name:       "name too long",
			guestName:  strings.Repeat("я", 101),
			guestEmail: "guest@example.com",
			wantErr:    domain.MessageGuestNameTooLong,
		},
		{
			name:       "name with newline control char",
			guestName:  "Иван\nПетров",
			guestEmail: "guest@example.com",
			wantErr:    domain.MessageGuestNameInvalid,
		},
		{
			name:       "empty email",
			guestName:  "Иван",
			guestEmail: "   ",
			wantErr:    domain.MessageGuestEmailRequired,
		},
		{
			name:       "email too long",
			guestName:  "Иван",
			guestEmail: longEmail,
			wantErr:    domain.MessageGuestEmailTooLong,
		},
		{
			name:       "email without domain dot",
			guestName:  "Иван",
			guestEmail: "ivan@example",
			wantErr:    domain.MessageGuestEmailInvalid,
		},
		{
			name:       "email with display name does not round trip",
			guestName:  "Иван",
			guestEmail: "Иван <ivan@example.com>",
			wantErr:    domain.MessageGuestEmailInvalid,
		},
		{
			name:       "email malformed",
			guestName:  "Иван",
			guestEmail: "ivan@",
			wantErr:    domain.MessageGuestEmailInvalid,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := domain.ValidateGuestInput(tt.guestName, tt.guestEmail, "")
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
			if input.GuestName != tt.wantName {
				t.Fatalf("GuestName = %q, want %q", input.GuestName, tt.wantName)
			}
			if input.GuestEmail != tt.wantEmail {
				t.Fatalf("GuestEmail = %q, want %q", input.GuestEmail, tt.wantEmail)
			}
			if input.GuestNote != "" {
				t.Fatalf("GuestNote = %q, want empty", input.GuestNote)
			}
		})
	}
}

func TestValidateGuestInputNote(t *testing.T) {
	tests := []struct {
		name     string
		note     string
		wantErr  string
		wantNote string
	}{
		{
			name:     "empty note",
			note:     "",
			wantNote: "",
		},
		{
			name:     "whitespace only note",
			note:     " \t\r\n  ",
			wantNote: "",
		},
		{
			name:     "trims edges and keeps internal spaces and newlines",
			note:     "  Первая строка\n\nВторая строка  ",
			wantNote: "Первая строка\n\nВторая строка",
		},
		{
			name:     "normalizes crlf to lf",
			note:     "Первая\r\nВторая\r\n",
			wantNote: "Первая\nВторая",
		},
		{
			name:     "length boundary 500 multibyte runes",
			note:     "  " + strings.Repeat("я", 500) + "  ",
			wantNote: strings.Repeat("я", 500),
		},
		{
			name:    "length over 500 multibyte runes",
			note:    strings.Repeat("я", 501),
			wantErr: domain.MessageGuestNoteTooLong,
		},
		{
			name:    "disallowed control character",
			note:    "Первая\tВторая",
			wantErr: domain.MessageGuestNoteInvalid,
		},
		{
			name:    "disallowed control character inside text",
			note:    "Текст\x00продолжение",
			wantErr: domain.MessageGuestNoteInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := domain.ValidateGuestInput("Иван", "ivan@example.com", tt.note)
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
			if input.GuestNote != tt.wantNote {
				t.Fatalf("GuestNote = %q, want %q", input.GuestNote, tt.wantNote)
			}
		})
	}
}
