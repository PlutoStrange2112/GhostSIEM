package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/audit"
)

type RulesHandler struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewRulesHandler(db *pgxpool.Pool, log *zap.Logger) *RulesHandler {
	return &RulesHandler{db: db, log: log}
}

type correlationRule struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	Query       string    `json:"query"`
	WindowSecs  int       `json:"window_secs"`
	Threshold   int       `json:"threshold"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type createRuleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Query       string `json:"query"`
	WindowSecs  int    `json:"window_secs"`
	Threshold   int    `json:"threshold"`
	Enabled     *bool  `json:"enabled"`
}

func (h *RulesHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	limit, offset := parsePagination(r)

	var total int
	_ = h.db.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM correlation_rules WHERE tenant_id=$1`, tenantID,
	).Scan(&total)

	rows, err := h.db.Query(r.Context(),
		`SELECT id, tenant_id, name, description, severity, query, window_secs, threshold, enabled, created_at, updated_at
		 FROM correlation_rules WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	rules := []correlationRule{}
	for rows.Next() {
		var rule correlationRule
		if err := rows.Scan(&rule.ID, &rule.TenantID, &rule.Name, &rule.Description,
			&rule.Severity, &rule.Query, &rule.WindowSecs, &rule.Threshold,
			&rule.Enabled, &rule.CreatedAt, &rule.UpdatedAt); err != nil {
			h.log.Warn("scanning rule row", zap.Error(err))
			continue
		}
		rules = append(rules, rule)
	}
	writePaged(w, rules, total, limit, offset)
}

func (h *RulesHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rule id")
		return
	}
	var rule correlationRule
	err = h.db.QueryRow(r.Context(),
		`SELECT id, tenant_id, name, description, severity, query, window_secs, threshold, enabled, created_at, updated_at
		 FROM correlation_rules WHERE id=$1 AND tenant_id=$2`, ruleID, tenantID,
	).Scan(&rule.ID, &rule.TenantID, &rule.Name, &rule.Description,
		&rule.Severity, &rule.Query, &rule.WindowSecs, &rule.Threshold,
		&rule.Enabled, &rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "rule not found")
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

func (h *RulesHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	userID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)

	var req createRuleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Query == "" {
		writeError(w, http.StatusBadRequest, "name and query are required")
		return
	}
	if !validSeverity(req.Severity) {
		writeError(w, http.StatusBadRequest, "invalid severity")
		return
	}
	if req.WindowSecs <= 0 {
		req.WindowSecs = 300
	}
	if req.Threshold <= 0 {
		req.Threshold = 1
	}
	enabled := req.Enabled == nil || *req.Enabled

	var id uuid.UUID
	err := h.db.QueryRow(r.Context(),
		`INSERT INTO correlation_rules(tenant_id, name, description, severity, query, window_secs, threshold, enabled)
		 VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		tenantID, req.Name, req.Description, req.Severity, req.Query,
		req.WindowSecs, req.Threshold, enabled,
	).Scan(&id)
	if err != nil {
		h.log.Error("creating rule", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	audit.Log(h.db, h.log, tenantID, userID, "rule.create", "correlation_rule", id.String(), r.RemoteAddr,
		map[string]any{"name": req.Name})
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *RulesHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	userID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rule id")
		return
	}

	var req createRuleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" || req.Query == "" {
		writeError(w, http.StatusBadRequest, "name and query are required")
		return
	}
	if !validSeverity(req.Severity) {
		writeError(w, http.StatusBadRequest, "invalid severity")
		return
	}
	if req.WindowSecs <= 0 {
		req.WindowSecs = 300
	}
	if req.Threshold <= 0 {
		req.Threshold = 1
	}
	enabled := req.Enabled == nil || *req.Enabled

	ct, err := h.db.Exec(r.Context(),
		`UPDATE correlation_rules SET name=$1, description=$2, severity=$3, query=$4,
		 window_secs=$5, threshold=$6, enabled=$7 WHERE id=$8 AND tenant_id=$9`,
		req.Name, req.Description, req.Severity, req.Query,
		req.WindowSecs, req.Threshold, enabled, ruleID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "rule not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, userID, "rule.update", "correlation_rule", ruleID.String(), r.RemoteAddr,
		map[string]any{"name": req.Name})
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *RulesHandler) Toggle(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	userID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rule id")
		return
	}

	var enabled bool
	err = h.db.QueryRow(r.Context(),
		`UPDATE correlation_rules SET enabled = NOT enabled
		 WHERE id=$1 AND tenant_id=$2 RETURNING enabled`,
		ruleID, tenantID,
	).Scan(&enabled)
	if err != nil {
		writeError(w, http.StatusNotFound, "rule not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, userID, "rule.toggle", "correlation_rule", ruleID.String(), r.RemoteAddr,
		map[string]any{"enabled": enabled})
	writeJSON(w, http.StatusOK, map[string]bool{"enabled": enabled})
}

func (h *RulesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	userID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)
	ruleID, err := uuid.Parse(chi.URLParam(r, "ruleID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid rule id")
		return
	}

	ct, err := h.db.Exec(r.Context(),
		`DELETE FROM correlation_rules WHERE id=$1 AND tenant_id=$2`, ruleID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "rule not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, userID, "rule.delete", "correlation_rule", ruleID.String(), r.RemoteAddr, nil)
	w.WriteHeader(http.StatusNoContent)
}

func validSeverity(s string) bool {
	switch s {
	case "critical", "high", "medium", "low", "info":
		return true
	}
	return false
}
