package handlers

import (
	"context"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
)

// GetOrganizerProfile returns the fixed calendar parameters.
func (h *Handler) GetOrganizerProfile(_ context.Context) (*api.OrganizerProfile, error) {
	params := domain.DefaultCalendarParams
	workingDays := make([]int32, 0, len(params.WorkingDays))
	for _, day := range params.WorkingDays {
		workingDays = append(workingDays, int32(day))
	}
	return &api.OrganizerProfile{
		Timezone:            params.Timezone,
		WorkingDays:         workingDays,
		WorkStart:           params.WorkStart,
		WorkEnd:             params.WorkEnd,
		SlotStepMinutes:     int32(params.SlotStepMinutes),
		WindowDays:          int32(params.WindowDays),
		MinDurationMinutes:  int32(params.MinDurationMinutes),
		MaxDurationMinutes:  int32(params.MaxDurationMinutes),
		DurationStepMinutes: int32(params.DurationStepMinutes),
	}, nil
}
