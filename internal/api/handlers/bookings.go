package handlers

import (
	"context"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

// CreateBooking validates guest data and atomically books a slot.
func (h *Handler) CreateBooking(_ context.Context, req *api.CreateBookingRequest) (api.CreateBookingRes, error) {
	now := h.clock().UTC()
	guest, err := domain.ValidateGuestInput(req.GuestName, req.GuestEmail)
	if err != nil {
		return nil, err
	}
	booking, err := h.store.CreateBooking(domain.BookingInput{
		MeetingTypeID: req.MeetingTypeId,
		Start:         req.Start,
		GuestName:     guest.GuestName,
		GuestEmail:    guest.GuestEmail,
	}, now)
	if err != nil {
		return nil, err
	}
	response := toAPIBooking(booking)
	return &response, nil
}

// ListBookings returns all or upcoming bookings sorted by start ascending.
func (h *Handler) ListBookings(_ context.Context, params api.ListBookingsParams) (api.ListBookingsRes, error) {
	now := h.clock().UTC()
	upcoming := false
	if value, ok := params.Upcoming.Get(); ok {
		upcoming = value
	}
	bookings := h.store.ListBookings(now, upcoming)
	items := make([]api.Booking, 0, len(bookings))
	for _, booking := range bookings {
		items = append(items, toAPIBooking(booking))
	}
	return &api.BookingList{Items: items}, nil
}

func toAPIBooking(booking domain.Booking) api.Booking {
	return api.Booking{
		ID:               booking.ID,
		MeetingTypeId:    booking.MeetingTypeID,
		MeetingTypeTitle: booking.MeetingTypeTitle,
		Start:            booking.Start,
		End:              booking.End,
		GuestName:        booking.GuestName,
		GuestEmail:       booking.GuestEmail,
		CreatedAt:        booking.CreatedAt,
	}
}
