// Package handlers implements the generated API Handler interface.
package handlers

import (
	"context"

	api "github.com/pmurzin/ai-for-developers-project-387/internal/api/generated"
	"github.com/pmurzin/ai-for-developers-project-387/internal/domain"
	"github.com/pmurzin/ai-for-developers-project-387/internal/store"
)

// Handler implements api.Handler.
type Handler struct {
	store *store.Store
	clock domain.Clock
}

var _ api.Handler = (*Handler)(nil)

// New creates a Handler backed by the given store and clock.
func New(st *store.Store, clock domain.Clock) *Handler {
	if clock == nil {
		clock = domain.SystemClock
	}
	return &Handler{store: st, clock: clock}
}

// Healthz reports that the server is alive.
func (h *Handler) Healthz(_ context.Context) (*api.Health, error) {
	return &api.Health{Status: api.HealthStatusOk}, nil
}
