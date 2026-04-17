package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/models"
	"github.com/ghosttechconsulting/gosiem/internal/soar/executor"
)

type PlaybooksHandler struct {
	db       *pgxpool.Pool
	executor *executor.Executor
	log      *zap.Logger
}

func NewPlaybooksHandler(db *pgxpool.Pool, exec *executor.Executor, log *zap.Logger) *PlaybooksHandler {
	return &PlaybooksHandler{db: db, executor: exec, log: log}
}

func (h *PlaybooksHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	limit, offset := parsePagination(r)

	var total int
	_ = h.db.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM playbooks WHERE tenant_id=$1`, tenantID,
	).Scan(&total)

	rows, err := h.db.Query(r.Context(),
		`SELECT id, tenant_id, name, description, trigger, steps, enabled, created_at, updated_at
		 FROM playbooks WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	playbooks := []models.Playbook{}
	for rows.Next() {
		var p models.Playbook
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Description,
			&p.Trigger, &p.Steps, &p.Enabled, &p.CreatedAt, &p.UpdatedAt); err != nil {
			h.log.Warn("scanning playbook row", zap.Error(err))
			continue
		}
		playbooks = append(playbooks, p)
	}
	writePaged(w, playbooks, total, limit, offset)
}

func (h *PlaybooksHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	id, err := uuid.Parse(chi.URLParam(r, "playbookID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid playbook id")
		return
	}

	var p models.Playbook
	err = h.db.QueryRow(r.Context(),
		`SELECT id, tenant_id, name, description, trigger, steps, enabled, created_at, updated_at
		 FROM playbooks WHERE id=$1 AND tenant_id=$2`, id, tenantID,
	).Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Trigger, &p.Steps,
		&p.Enabled, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "playbook not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *PlaybooksHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	var p models.Playbook
	if err := decodeJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var id uuid.UUID
	err := h.db.QueryRow(r.Context(),
		`INSERT INTO playbooks(tenant_id, name, description, trigger, steps, enabled)
		 VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		tenantID, p.Name, p.Description, p.Trigger, p.Steps, p.Enabled,
	).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *PlaybooksHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	id, err := uuid.Parse(chi.URLParam(r, "playbookID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid playbook id")
		return
	}
	var p models.Playbook
	if err := decodeJSON(r, &p); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ct, err := h.db.Exec(r.Context(),
		`UPDATE playbooks SET name=$1, description=$2, trigger=$3, steps=$4, enabled=$5
		 WHERE id=$6 AND tenant_id=$7`,
		p.Name, p.Description, p.Trigger, p.Steps, p.Enabled, id, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "playbook not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *PlaybooksHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	id, err := uuid.Parse(chi.URLParam(r, "playbookID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid playbook id")
		return
	}
	_, _ = h.db.Exec(r.Context(), `DELETE FROM playbooks WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	w.WriteHeader(http.StatusNoContent)
}

func (h *PlaybooksHandler) Run(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	id, err := uuid.Parse(chi.URLParam(r, "playbookID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid playbook id")
		return
	}

	runID, err := h.executor.TriggerManual(r.Context(), id, tenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to trigger playbook")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"run_id": runID})
}

func (h *PlaybooksHandler) ListRuns(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	id, err := uuid.Parse(chi.URLParam(r, "playbookID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid playbook id")
		return
	}

	rows, err := h.db.Query(r.Context(),
		`SELECT id, playbook_id, tenant_id, alert_id, status, steps, started_at, finished_at, error
		 FROM playbook_runs WHERE playbook_id=$1 AND tenant_id=$2 ORDER BY started_at DESC LIMIT 50`,
		id, tenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	runs := []models.PlaybookRun{}
	for rows.Next() {
		var run models.PlaybookRun
		if err := rows.Scan(&run.ID, &run.PlaybookID, &run.TenantID, &run.AlertID,
			&run.Status, &run.Steps, &run.StartedAt, &run.FinishedAt, &run.Error); err != nil {
			h.log.Warn("scanning playbook run row", zap.Error(err))
			continue
		}
		runs = append(runs, run)
	}
	writeJSON(w, http.StatusOK, runs)
}
