package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/crypto"
	"github.com/ghosttechconsulting/gosiem/internal/models"
	"github.com/ghosttechconsulting/gosiem/internal/siem/correlation"
	"github.com/ghosttechconsulting/gosiem/internal/siem/storage"
)

type AgentsHandler struct {
	db         *pgxpool.Pool
	eventStore storage.EventStore
	correlator *correlation.Engine
	log        *zap.Logger
}

func NewAgentsHandler(db *pgxpool.Pool, eventStore storage.EventStore, correlator *correlation.Engine, log *zap.Logger) *AgentsHandler {
	return &AgentsHandler{db: db, eventStore: eventStore, correlator: correlator, log: log}
}

type registerAgentRequest struct {
	Hostname     string            `json:"hostname"`
	FQDN         string            `json:"fqdn"`
	IPAddress    string            `json:"ip_address"`
	OS           string            `json:"os"`
	OSVersion    string            `json:"os_version"`
	AgentVersion string            `json:"agent_version"`
	Labels       map[string]string `json:"labels"`
}

// Register is called by the local agent to obtain its token.
// Authenticated via a short-lived enrollment key sent in X-Enrollment-Key header.
func (h *AgentsHandler) Register(w http.ResponseWriter, r *http.Request) {
	enrollmentKey := r.Header.Get("X-Enrollment-Key")
	if enrollmentKey == "" {
		writeError(w, http.StatusUnauthorized, "missing enrollment key")
		return
	}

	// Look up tenant by hashed enrollment key
	keyHash := crypto.HashAPIKey(enrollmentKey)
	var tenantID uuid.UUID
	err := h.db.QueryRow(r.Context(),
		`SELECT tenant_id FROM api_keys WHERE key_hash=$1 AND active=TRUE
		 AND (expires_at IS NULL OR expires_at > NOW())
		 AND $2=ANY(permissions)`,
		keyHash, "agent:register",
	).Scan(&tenantID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid enrollment key")
		return
	}

	var req registerAgentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	rawToken, err := crypto.GenerateToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	tokenHash := crypto.HashAPIKey(rawToken)

	var agentID uuid.UUID
	err = h.db.QueryRow(r.Context(),
		`INSERT INTO agents(tenant_id, hostname, fqdn, ip_address, os, os_version, agent_version, token_hash, labels, status)
		 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'online') RETURNING id`,
		tenantID, req.Hostname, req.FQDN, req.IPAddress,
		req.OS, req.OSVersion, req.AgentVersion, tokenHash, req.Labels,
	).Scan(&agentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "agent registration failed")
		return
	}

	h.log.Info("agent registered", zap.String("agent_id", agentID.String()), zap.String("hostname", req.Hostname))
	writeJSON(w, http.StatusCreated, map[string]any{
		"agent_id": agentID,
		"token":    rawToken, // Only returned once — agent must store securely
	})
}

// IngestEvents receives a batch of events from a registered agent.
func (h *AgentsHandler) IngestEvents(w http.ResponseWriter, r *http.Request) {
	agent, err := h.authenticateAgent(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid agent token")
		return
	}

	var events []models.Event
	if err := decodeJSON(r, &events); err != nil {
		writeError(w, http.StatusBadRequest, "invalid event payload")
		return
	}

	if len(events) > 1000 {
		writeError(w, http.StatusRequestEntityTooLarge, "batch exceeds 1000 events")
		return
	}

	now := time.Now()
	for i := range events {
		events[i].TenantID = agent.TenantID
		events[i].AgentID = agent.ID
		events[i].ReceivedAt = now
		if events[i].ID == uuid.Nil {
			events[i].ID = uuid.New()
		}
	}

	if err := h.eventStore.InsertEvents(r.Context(), events); err != nil {
		h.log.Error("inserting events", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	for _, ev := range events {
		if err := h.correlator.Evaluate(r.Context(), ev); err != nil {
			h.log.Warn("correlation evaluate", zap.Error(err))
		}
	}

	writeJSON(w, http.StatusAccepted, map[string]any{"accepted": len(events)})
}

// Heartbeat updates the agent's last_seen_at and system metrics.
func (h *AgentsHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	agent, err := h.authenticateAgent(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid agent token")
		return
	}

	now := time.Now()
	_, _ = h.db.Exec(r.Context(),
		`UPDATE agents SET last_seen_at=$1, status='online' WHERE id=$2`,
		now, agent.ID)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AgentsHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)

	rows, err := h.db.Query(r.Context(),
		`SELECT id, tenant_id, hostname, fqdn, ip_address, os, os_version, agent_version,
		        status, labels, last_seen_at, registered_at
		 FROM agents WHERE tenant_id=$1 ORDER BY registered_at DESC`, tenantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	agents := []models.Agent{}
	for rows.Next() {
		var a models.Agent
		if err := rows.Scan(&a.ID, &a.TenantID, &a.Hostname, &a.FQDN, &a.IPAddress,
			&a.OS, &a.OSVersion, &a.AgentVersion, &a.Status, &a.Labels,
			&a.LastSeenAt, &a.RegisteredAt); err != nil {
			h.log.Warn("scanning agent row", zap.Error(err))
			continue
		}
		agents = append(agents, a)
	}
	writeJSON(w, http.StatusOK, agents)
}

func (h *AgentsHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	agentID, err := uuid.Parse(chi.URLParam(r, "agentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid agent id")
		return
	}

	var a models.Agent
	err = h.db.QueryRow(r.Context(),
		`SELECT id, tenant_id, hostname, fqdn, ip_address, os, os_version, agent_version,
		        status, labels, last_seen_at, registered_at
		 FROM agents WHERE id=$1 AND tenant_id=$2`, agentID, tenantID,
	).Scan(&a.ID, &a.TenantID, &a.Hostname, &a.FQDN, &a.IPAddress,
		&a.OS, &a.OSVersion, &a.AgentVersion, &a.Status, &a.Labels,
		&a.LastSeenAt, &a.RegisteredAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *AgentsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	agentID, err := uuid.Parse(chi.URLParam(r, "agentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid agent id")
		return
	}
	_, _ = h.db.Exec(r.Context(), `DELETE FROM agents WHERE id=$1 AND tenant_id=$2`, agentID, tenantID)
	w.WriteHeader(http.StatusNoContent)
}

func (h *AgentsHandler) RevokeToken(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	agentID, err := uuid.Parse(chi.URLParam(r, "agentID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid agent id")
		return
	}

	rawToken, err := crypto.GenerateToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	tokenHash := crypto.HashAPIKey(rawToken)

	ct, err := h.db.Exec(r.Context(),
		`UPDATE agents SET token_hash=$1, status='unregistered' WHERE id=$2 AND tenant_id=$3`,
		tokenHash, agentID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "agent not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"new_token": rawToken})
}

func (h *AgentsHandler) authenticateAgent(r *http.Request) (*models.Agent, error) {
	rawToken := r.Header.Get("X-Agent-Token")
	if rawToken == "" {
		return nil, errorf("missing token")
	}
	tokenHash := crypto.HashAPIKey(rawToken)

	var agent models.Agent
	err := h.db.QueryRow(r.Context(),
		`SELECT id, tenant_id, hostname, status FROM agents WHERE token_hash=$1`, tokenHash,
	).Scan(&agent.ID, &agent.TenantID, &agent.Hostname, &agent.Status)
	if err != nil {
		return nil, errorf("invalid token")
	}
	return &agent, nil
}
