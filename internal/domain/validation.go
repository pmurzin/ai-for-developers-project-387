package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxTitleRunes is the maximum allowed meeting type title length.
	MaxTitleRunes = 100
	// MaxDescriptionRunes is the maximum allowed meeting type description length.
	MaxDescriptionRunes = 500
	// MaxGuestNameRunes is the maximum allowed guest name length.
	MaxGuestNameRunes = 100
	// MaxGuestEmailRunes is the maximum allowed guest email length.
	MaxGuestEmailRunes = 254
	// MaxGuestNoteRunes is the maximum allowed guest note length.
	MaxGuestNoteRunes = 500
)

// Validation messages shared by the contract and domain validation.
const (
	MessageTitleRequired       = "Укажите название"
	MessageTitleTooLong        = "Название не должно превышать 100 символов"
	MessageDescriptionRequired = "Укажите описание"
	MessageDescriptionTooLong  = "Описание не должно превышать 500 символов"
	MessageGuestNameRequired   = "Укажите имя гостя"
	MessageGuestNameTooLong    = "Имя гостя не должно превышать 100 символов"
	MessageGuestNameInvalid    = "Имя гостя содержит недопустимые символы"
	MessageGuestEmailRequired  = "Укажите email гостя"
	MessageGuestEmailTooLong   = "Email гостя не должен превышать 254 символа"
	MessageGuestEmailInvalid   = "Укажите корректный email"
	MessageGuestNoteTooLong    = "Заметка не должна превышать 500 символов"
	MessageGuestNoteInvalid    = "Заметка содержит недопустимые символы"
)

// DurationValidationMessage returns the Russian duration validation message.
func DurationValidationMessage() string {
	params := DefaultCalendarParams
	return fmt.Sprintf(
		"Длительность — от %d до %d минут, кратно %d",
		params.MinDurationMinutes,
		params.MaxDurationMinutes,
		params.DurationStepMinutes,
	)
}

// MeetingTypeInput is a validated and normalized meeting type input.
type MeetingTypeInput struct {
	Title           string
	Description     string
	DurationMinutes int
}

// ValidateMeetingTypeInput trims and validates meeting type fields.
func ValidateMeetingTypeInput(title, description string, durationMinutes int) (MeetingTypeInput, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return MeetingTypeInput{}, NewValidationError(MessageTitleRequired)
	}
	if utf8.RuneCountInString(title) > MaxTitleRunes {
		return MeetingTypeInput{}, NewValidationError(MessageTitleTooLong)
	}

	description = strings.TrimSpace(description)
	if description == "" {
		return MeetingTypeInput{}, NewValidationError(MessageDescriptionRequired)
	}
	if utf8.RuneCountInString(description) > MaxDescriptionRunes {
		return MeetingTypeInput{}, NewValidationError(MessageDescriptionTooLong)
	}

	params := DefaultCalendarParams
	if durationMinutes < params.MinDurationMinutes ||
		durationMinutes > params.MaxDurationMinutes ||
		durationMinutes%params.DurationStepMinutes != 0 {
		return MeetingTypeInput{}, NewValidationError(DurationValidationMessage())
	}

	return MeetingTypeInput{
		Title:           title,
		Description:     description,
		DurationMinutes: durationMinutes,
	}, nil
}

// NormalizeGuestNote trims edge whitespace and normalizes line endings to \n.
func NormalizeGuestNote(note string) string {
	note = strings.TrimSpace(note)
	note = strings.ReplaceAll(note, "\r\n", "\n")
	return strings.ReplaceAll(note, "\r", "\n")
}

// GuestInput is a validated and normalized guest input.
type GuestInput struct {
	GuestName  string
	GuestEmail string
	GuestNote  string
}

// ValidateGuestInput trims and validates guest name, email and note fields.
func ValidateGuestInput(guestName, guestEmail, guestNote string) (GuestInput, error) {
	guestName = strings.TrimSpace(guestName)
	if guestName == "" {
		return GuestInput{}, NewValidationError(MessageGuestNameRequired)
	}
	if utf8.RuneCountInString(guestName) > MaxGuestNameRunes {
		return GuestInput{}, NewValidationError(MessageGuestNameTooLong)
	}
	for _, r := range guestName {
		if unicode.IsControl(r) {
			return GuestInput{}, NewValidationError(MessageGuestNameInvalid)
		}
	}

	guestEmail = strings.TrimSpace(guestEmail)
	if guestEmail == "" {
		return GuestInput{}, NewValidationError(MessageGuestEmailRequired)
	}
	if utf8.RuneCountInString(guestEmail) > MaxGuestEmailRunes {
		return GuestInput{}, NewValidationError(MessageGuestEmailTooLong)
	}
	parsed, err := mail.ParseAddress(guestEmail)
	if err != nil || parsed.Address != guestEmail {
		return GuestInput{}, NewValidationError(MessageGuestEmailInvalid)
	}
	at := strings.LastIndexByte(parsed.Address, '@')
	if at < 0 || !strings.Contains(parsed.Address[at+1:], ".") {
		return GuestInput{}, NewValidationError(MessageGuestEmailInvalid)
	}

	note := NormalizeGuestNote(guestNote)
	if utf8.RuneCountInString(note) > MaxGuestNoteRunes {
		return GuestInput{}, NewValidationError(MessageGuestNoteTooLong)
	}
	for _, r := range note {
		if unicode.IsControl(r) && r != '\n' {
			return GuestInput{}, NewValidationError(MessageGuestNoteInvalid)
		}
	}

	return GuestInput{
		GuestName:  guestName,
		GuestEmail: guestEmail,
		GuestNote:  note,
	}, nil
}
