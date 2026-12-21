package handlers

import (
	"context"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

// ListMeetingTypes returns all meeting types in creation order.
func (h *Handler) ListMeetingTypes(_ context.Context) (api.ListMeetingTypesRes, error) {
	meetingTypes := h.store.ListMeetingTypes()
	items := make([]api.MeetingType, 0, len(meetingTypes))
	for _, meetingType := range meetingTypes {
		items = append(items, toAPIMeetingType(meetingType))
	}
	return &api.MeetingTypeList{Items: items}, nil
}

// CreateMeetingType validates and stores a new meeting type.
func (h *Handler) CreateMeetingType(_ context.Context, req *api.CreateMeetingTypeRequest) (api.CreateMeetingTypeRes, error) {
	now := h.clock().UTC()
	input, err := domain.ValidateMeetingTypeInput(req.Title, req.Description, int(req.DurationMinutes))
	if err != nil {
		return nil, err
	}
	meetingType := h.store.CreateMeetingType(input, now)
	response := toAPIMeetingType(meetingType)
	return &response, nil
}

func toAPIMeetingType(meetingType domain.MeetingType) api.MeetingType {
	return api.MeetingType{
		ID:              meetingType.ID,
		Title:           meetingType.Title,
		Description:     meetingType.Description,
		DurationMinutes: int32(meetingType.DurationMinutes),
		CreatedAt:       meetingType.CreatedAt,
	}
}
