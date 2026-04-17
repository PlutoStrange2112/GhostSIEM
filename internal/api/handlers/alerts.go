package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/audit"
	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type AlertsHandler struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewAlertsHandler(db *pgxpool.Pool, log *zap.Logger) *AlertsHandler {
	return &AlertsHandler{db: db, log: log}
}

func (h *AlertsHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	limit, offset := parsePagination(r)
	status := r.URL.Query().Get("status")
	severity := r.URL.Query().Get("severity")

	countQuery := `SELECT COUNT(*) FROM alerts WHERE tenant_id=$1`
	countArgs := []any{tenantID}
	i := 2

	listQuery := `SELECT id, tenant_id, title, description, severity, status, rule_id,
	                     agent_id, event_ids, assignee_id, closed_at, created_at, updated_at
	              FROM alerts WHERE tenant_id=$1`
	listArgs := []any{tenantID}

	if status != "" {
		clause := " AND status=$" + itoa(i)
		countQuery += clause
		listQuery += clause
		countArgs = append(countArgs, status)
		listArgs = append(listArgs, status)
		i++
	}
	if severity != "" {
		clause := " AND severity=$" + itoa(i)
		countQuery += clause
		listQuery += clause
		countArgs = append(countArgs, severity)
		listArgs = append(listArgs, severity)
		i++
	}
	listQuery += " ORDER BY created_at DESC LIMIT $" + itoa(i) + " OFFSET $" + itoa(i+1)
	listArgs = append(listArgs, limit, offset)

	var total int
	_ = h.db.QueryRow(r.Context(), countQuery, countArgs...).Scan(&total)

	rows, err := h.db.Query(r.Context(), listQuery, listArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	alerts := []models.Alert{}
	for rows.Next() {
		var a models.Alert
		if err := rows.Scan(&a.ID, &a.TenantID, &a.Title, &a.Description,
			&a.Severity, &a.Status, &a.RuleID, &a.AgentID, &a.EventIDs,
			&a.AssigneeID, &a.ClosedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
			h.log.Warn("scanning alert row", zap.Error(err))
			continue
		}
		alerts = append(alerts, a)
	}
	writePaged(w, alerts, total, limit, offset)
}

func (h *AlertsHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	alertID, err := uuid.Parse(chi.URLParam(r, "alertID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	var a models.Alert
	err = h.db.QueryRow(r.Context(),
		`SELECT id, tenant_id, title, description, severity, status, rule_id,
		        agent_id, event_ids, assignee_id, closed_at, created_at, updated_at
		 FROM alerts WHERE id=$1 AND tenant_id=$2`, alertID, tenantID,
	).Scan(&a.ID, &a.TenantID, &a.Title, &a.Description, &a.Severity, &a.Status,
		&a.RuleID, &a.AgentID, &a.EventIDs, &a.AssigneeID, &a.ClosedAt, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "alert not found")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

type updateStatusRequest struct {
	Status models.AlertStatus `json:"status"`
}

func (h *AlertsHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	callerID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)
	alertID, err := uuid.Parse(chi.URLParam(r, "alertID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	var req updateStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch req.Status {
	case models.AlertStatusNew, models.AlertStatusInProgress,
		models.AlertStatusResolved, models.AlertStatusFalsePositive, models.AlertStatusClosed:
	default:
		writeError(w, http.StatusBadRequest, "invalid status value")
		return
	}

	ct, err := h.db.Exec(r.Context(),
		`UPDATE alerts SET status=$1 WHERE id=$2 AND tenant_id=$3`, req.Status, alertID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "alert not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, callerID, "alert.status_change", "alert", alertID.String(), r.RemoteAddr,
		map[string]any{"status": string(req.Status)})
	writeJSON(w, http.StatusOK, map[string]string{"status": string(req.Status)})
}

type assignRequest struct {
	AssigneeID uuid.UUID `json:"assignee_id"`
}

func (h *AlertsHandler) Assign(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	callerID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)
	alertID, err := uuid.Parse(chi.URLParam(r, "alertID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	var req assignRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ct, err := h.db.Exec(r.Context(),
		`UPDATE alerts SET assignee_id=$1 WHERE id=$2 AND tenant_id=$3`,
		req.AssigneeID, alertID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "alert not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, callerID, "alert.assign", "alert", alertID.String(), r.RemoteAddr,
		map[string]any{"assignee_id": req.AssigneeID.String()})
	writeJSON(w, http.StatusOK, map[string]string{"assigned": req.AssigneeID.String()})
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
