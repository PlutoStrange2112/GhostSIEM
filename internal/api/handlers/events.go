package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/siem/storage"
)

type EventsHandler struct {
	store storage.EventStore
	log   *zap.Logger
}

func NewEventsHandler(store storage.EventStore, log *zap.Logger) *EventsHandler {
	return &EventsHandler{store: store, log: log}
}

func (h *EventsHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	limit, offset := parsePagination(r)
	q := r.URL.Query()

	events, err := h.store.QueryEvents(r.Context(), storage.EventQuery{
		TenantID: tenantID.String(),
		AgentID:  q.Get("agent_id"),
		Source:   q.Get("source"),
		Severity: q.Get("severity"),
		From:     q.Get("from"),
		To:       q.Get("to"),
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		h.log.Error("querying events", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *EventsHandler) Get(w http.ResponseWriter, r *http.Request) {
	eventID, err := uuid.Parse(chi.URLParam(r, "eventID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}

	event, err := h.store.GetEvent(r.Context(), eventID.String())
	if err != nil {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	writeJSON(w, http.StatusOK, event)
}
