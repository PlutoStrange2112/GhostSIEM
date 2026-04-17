package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
)

type AuditHandler struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewAuditHandler(db *pgxpool.Pool, log *zap.Logger) *AuditHandler {
	return &AuditHandler{db: db, log: log}
}

type auditEntry struct {
	ID         uuid.UUID       `json:"id"`
	TenantID   uuid.UUID       `json:"tenant_id"`
	UserID     uuid.UUID       `json:"user_id"`
	Action     string          `json:"action"`
	Resource   string          `json:"resource"`
	ResourceID string          `json:"resource_id"`
	IPAddress  string          `json:"ip_address"`
	Details    json.RawMessage `json:"details,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	limit, offset := parsePagination(r)

	action := r.URL.Query().Get("action")
	resource := r.URL.Query().Get("resource")

	countQ := `SELECT COUNT(*) FROM audit_logs WHERE tenant_id=$1`
	listQ := `SELECT id, tenant_id, user_id, action, resource, resource_id, ip_address, details, created_at
	           FROM audit_logs WHERE tenant_id=$1`
	args := []any{tenantID}
	i := 2

	if action != "" {
		clause := " AND action=$" + itoa(i)
		countQ += clause
		listQ += clause
		args = append(args, action)
		i++
	}
	if resource != "" {
		clause := " AND resource=$" + itoa(i)
		countQ += clause
		listQ += clause
		args = append(args, resource)
		i++
	}
	listQ += " ORDER BY created_at DESC LIMIT $" + itoa(i) + " OFFSET $" + itoa(i+1)

	var total int
	_ = h.db.QueryRow(r.Context(), countQ, args...).Scan(&total)

	listArgs := append(args, limit, offset)
	rows, err := h.db.Query(r.Context(), listQ, listArgs...)
	if err != nil {
		h.log.Error("querying audit logs", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	entries := []auditEntry{}
	for rows.Next() {
		var e auditEntry
		if err := rows.Scan(&e.ID, &e.TenantID, &e.UserID, &e.Action,
			&e.Resource, &e.ResourceID, &e.IPAddress, &e.Details, &e.CreatedAt); err != nil {
			h.log.Warn("scanning audit row", zap.Error(err))
			continue
		}
		entries = append(entries, e)
	}
	writePaged(w, entries, total, limit, offset)
}
