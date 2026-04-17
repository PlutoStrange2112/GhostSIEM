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

type UsersHandler struct {
	db  *pgxpool.Pool
	log *zap.Logger
}

func NewUsersHandler(db *pgxpool.Pool, log *zap.Logger) *UsersHandler {
	return &UsersHandler{db: db, log: log}
}

type userSummary struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	Role        string     `json:"role"`
	Active      bool       `json:"active"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (h *UsersHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	limit, offset := parsePagination(r)

	var total int
	_ = h.db.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM users WHERE tenant_id=$1`, tenantID,
	).Scan(&total)

	rows, err := h.db.Query(r.Context(),
		`SELECT id, email, first_name, last_name, role, active, last_login_at, created_at
		 FROM users WHERE tenant_id=$1 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()

	users := []userSummary{}
	for rows.Next() {
		var u userSummary
		if err := rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName,
			&u.Role, &u.Active, &u.LastLoginAt, &u.CreatedAt); err != nil {
			h.log.Warn("scanning user row", zap.Error(err))
			continue
		}
		users = append(users, u)
	}
	writePaged(w, users, total, limit, offset)
}

type updateRoleRequest struct {
	Role string `json:"role"`
}

func (h *UsersHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	callerID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)
	callerRole, _ := r.Context().Value(middleware.CtxRole).(string)

	targetID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if targetID == callerID {
		writeError(w, http.StatusBadRequest, "cannot change your own role")
		return
	}

	var req updateRoleRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Role != "admin" && req.Role != "analyst" && req.Role != "viewer" {
		writeError(w, http.StatusBadRequest, "role must be admin, analyst, or viewer")
		return
	}
	// Only owners can promote to admin
	if req.Role == "admin" && callerRole != "owner" {
		writeError(w, http.StatusForbidden, "only owners can assign admin role")
		return
	}

	ct, err := h.db.Exec(r.Context(),
		`UPDATE users SET role=$1 WHERE id=$2 AND tenant_id=$3`, req.Role, targetID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, callerID, "user.role_change", "user", targetID.String(), r.RemoteAddr,
		map[string]any{"new_role": req.Role})
	writeJSON(w, http.StatusOK, map[string]string{"role": req.Role})
}

func (h *UsersHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	tenantID, _ := r.Context().Value(middleware.CtxTenantID).(uuid.UUID)
	callerID, _ := r.Context().Value(middleware.CtxUserID).(uuid.UUID)

	targetID, err := uuid.Parse(chi.URLParam(r, "userID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if targetID == callerID {
		writeError(w, http.StatusBadRequest, "cannot deactivate your own account")
		return
	}

	// Prevent deactivating the last owner
	var ownerCount int
	_ = h.db.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM users WHERE tenant_id=$1 AND role='owner' AND active=TRUE`, tenantID,
	).Scan(&ownerCount)

	var targetRole string
	_ = h.db.QueryRow(r.Context(),
		`SELECT role FROM users WHERE id=$1 AND tenant_id=$2`, targetID, tenantID,
	).Scan(&targetRole)

	if targetRole == "owner" && ownerCount <= 1 {
		writeError(w, http.StatusBadRequest, "cannot deactivate the last owner")
		return
	}

	ct, err := h.db.Exec(r.Context(),
		`UPDATE users SET active=FALSE WHERE id=$1 AND tenant_id=$2`, targetID, tenantID)
	if err != nil || ct.RowsAffected() == 0 {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	audit.Log(h.db, h.log, tenantID, callerID, "user.deactivate", "user", targetID.String(), r.RemoteAddr, nil)
	w.WriteHeader(http.StatusNoContent)
}
