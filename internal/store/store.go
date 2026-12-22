// Package store provides the in-memory data store.
package store

import (
	"sort"
	"sync"
	"time"
	"uuid"

	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
	"github.com/pmurzin/ai-for-developers-project-387/internal/slots"
)

// Store keeps meeting types and bookings in memory.
type Store struct {
	mu               sync.RWMutex
	meetingTypes     map[uuid.UUID]domain.MeetingType
	meetingTypeOrder []uuid.UUID
	bookings         map[uuid.UUID]domain.Booking
}

// New creates an empty Store.
func New() *Store {
	return &Store{
		meetingTypes: make(map[uuid.UUID]domain.MeetingType),
		bookings:     make(map[uuid.UUID]domain.Booking),
	}
}

// CreateMeetingType stores a new meeting type and returns it.
func (s *Store) CreateMeetingType(input domain.MeetingTypeInput, createdAt time.Time) domain.MeetingType {
	meetingType := domain.MeetingType{
		ID:              uuid.New(),
		Title:           input.Title,
		Description:     input.Description,
		DurationMinutes: input.DurationMinutes,
		CreatedAt:       createdAt.UTC(),
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.meetingTypes[meetingType.ID] = meetingType
	s.meetingTypeOrder = append(s.meetingTypeOrder, meetingType.ID)
	return meetingType
}

// ListMeetingTypes returns meeting types in creation order.
func (s *Store) ListMeetingTypes() []domain.MeetingType {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]domain.MeetingType, 0, len(s.meetingTypeOrder))
	for _, id := range s.meetingTypeOrder {
		result = append(result, s.meetingTypes[id])
	}
	return result
}

// GetMeetingType returns a meeting type by id.
func (s *Store) GetMeetingType(id uuid.UUID) (domain.MeetingType, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	meetingType, ok := s.meetingTypes[id]
	return meetingType, ok
}

// CreateBooking atomically validates the meeting type, slot and overlaps and
// stores a new booking. On any error the store state is unchanged.
func (s *Store) CreateBooking(input domain.BookingInput, now time.Time) (domain.Booking, error) {
	now = now.UTC()
	start := input.Start.UTC()

	s.mu.Lock()
	defer s.mu.Unlock()

	meetingType, ok := s.meetingTypes[input.MeetingTypeID]
	if !ok {
		return domain.Booking{}, domain.ErrMeetingTypeNotFound
	}
	duration := time.Duration(meetingType.DurationMinutes) * time.Minute
	if err := slots.ValidateStart(start, duration, now); err != nil {
		return domain.Booking{}, err
	}
	candidate := domain.Slot{Start: start, End: start.Add(duration)}
	for _, booking := range s.bookings {
		if domain.Overlaps(candidate, booking.Slot()) {
			return domain.Booking{}, domain.ErrSlotTaken
		}
	}

	booking := domain.Booking{
		ID:               uuid.New(),
		MeetingTypeID:    meetingType.ID,
		MeetingTypeTitle: meetingType.Title,
		Start:            start,
		End:              candidate.End,
		GuestName:        input.GuestName,
		GuestEmail:       input.GuestEmail,
		GuestNote:        input.GuestNote,
		CreatedAt:        now,
	}
	s.bookings[booking.ID] = booking
	return booking, nil
}

// Bookings returns a snapshot of all bookings in ascending start order.
func (s *Store) Bookings() []domain.Booking {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.bookingSnapshot(time.Time{}, false)
}

// ListBookings returns a snapshot of bookings sorted by start ascending.
// When upcomingOnly is true, only bookings with end > now are returned,
// including already started bookings that have not ended yet.
func (s *Store) ListBookings(now time.Time, upcomingOnly bool) []domain.Booking {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.bookingSnapshot(now.UTC(), upcomingOnly)
}

// bookingSnapshot builds a sorted booking snapshot. Caller must hold at least
// a read lock.
func (s *Store) bookingSnapshot(now time.Time, upcomingOnly bool) []domain.Booking {
	result := make([]domain.Booking, 0, len(s.bookings))
	for _, booking := range s.bookings {
		if upcomingOnly && !booking.End.After(now) {
			continue
		}
		result = append(result, booking)
	}
	sortBookings(result)
	return result
}

func sortBookings(bookings []domain.Booking) {
	sort.SliceStable(bookings, func(i, j int) bool {
		if !bookings[i].Start.Equal(bookings[j].Start) {
			return bookings[i].Start.Before(bookings[j].Start)
		}
		return bookings[i].ID.String() < bookings[j].ID.String()
	})
}
