package handlers

import (
	"context"
	"time"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
	"github.com/pmurzin/ai-for-developers-project-387/internal/slots"
)

// ListAvailableSlots returns free slots of a meeting type within the booking
// window, optionally clamped to an inclusive from/to date range.
func (h *Handler) ListAvailableSlots(_ context.Context, params api.ListAvailableSlotsParams) (api.ListAvailableSlotsRes, error) {
	meetingType, ok := h.store.GetMeetingType(params.MeetingTypeId)
	if !ok {
		return nil, domain.ErrMeetingTypeNotFound
	}

	now := h.clock().UTC()
	var from, to *string
	if value, ok := params.From.Get(); ok {
		from = &value
	}
	if value, ok := params.To.Get(); ok {
		to = &value
	}

	days, err := slots.ResolveRange(now, from, to)
	if err != nil {
		return nil, err
	}

	bookings := h.store.Bookings()
	duration := time.Duration(meetingType.DurationMinutes) * time.Minute
	items := make([]api.Slot, 0)
	for _, day := range days {
		for _, slot := range slots.AvailableOn(day, duration, bookings, now) {
			items = append(items, api.Slot{Start: slot.Start, End: slot.End})
		}
	}
	return &api.SlotList{Items: items}, nil
}
