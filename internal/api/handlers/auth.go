package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/api/middleware"
	"github.com/ghosttechconsulting/gosiem/internal/auth"
	"github.com/ghosttechconsulting/gosiem/internal/config"
	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type AuthHandler struct {
	db       *pgxpool.Pool
	sessions *auth.SessionService
	passwords *auth.PasswordService
	cfg      config.AuthConfig
	log      *zap.Logger
}

func NewAuthHandler(db *pgxpool.Pool, sessions *auth.SessionService, passwords *auth.PasswordService, cfg config.AuthConfig, log *zap.Logger) *AuthHandler {
	return &AuthHandler{db: db, sessions: sessions, passwords: passwords, cfg: cfg, log: log}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerRequest struct {
	TenantName string `json:"tenant_name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	var user models.User
	err := h.db.QueryRow(r.Context(),
		`SELECT id, tenant_id, email, password_hash, first_name, last_name, role,
		        login_attempts, locked_until, active
		 FROM users WHERE email = $1`, req.Email,
	).Scan(&user.ID, &user.TenantID, &user.Email, &user.PasswordHash,
		&user.FirstName, &user.LastName, &user.Role,
		&user.LoginAttempts, &user.LockedUntil, &user.Active)
	if err != nil {
		// Constant-time failure to prevent user enumeration
		_, _ = h.passwords.Hash("dummy_constant_time_work")
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if !user.Active {
		writeError(w, http.StatusUnauthorized, "account disabled")
		return
	}

	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		writeError(w, http.StatusTooManyRequests, "account temporarily locked")
		return
	}

	ok, err := h.passwords.Verify(req.Password, user.PasswordHash)
	if err != nil || !ok {
		h.incrementLoginAttempts(r, &user)
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Reset login attempts on success
	ip := r.RemoteAddr
	now := time.Now()
	_, _ = h.db.Exec(r.Context(),
		`UPDATE users SET login_attempts=0, locked_until=NULL, last_login_at=$1, last_login_ip=$2 WHERE id=$3`,
		now, ip, user.ID)

	if err := h.sessions.CreateSession(r.Context(), w, &user, ip, r.UserAgent()); err != nil {
		h.log.Error("creating session", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
			"role":       user.Role,
		},
	})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if err := validateRegistration(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	hash, err := h.passwords.Hash(req.Password)
	if err != nil {
		h.log.Error("hashing password", zap.Error(err))
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	tx, err := h.db.Begin(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer tx.Rollback(r.Context())

	slug := slugify(req.TenantName)
	var tenantID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO tenants(name, slug) VALUES($1,$2) RETURNING id`,
		req.TenantName, slug,
	).Scan(&tenantID)
	if err != nil {
		writeError(w, http.StatusConflict, "organization name already taken")
		return
	}

	var userID uuid.UUID
	err = tx.QueryRow(r.Context(),
		`INSERT INTO users(tenant_id, email, password_hash, first_name, last_name, role)
		 VALUES($1,$2,$3,$4,$5,'owner') RETURNING id`,
		tenantID, req.Email, hash, req.FirstName, req.LastName,
	).Scan(&userID)
	if err != nil {
		writeError(w, http.StatusConflict, "email already registered")
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"user_id": userID, "tenant_id": tenantID})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("gt_rt")
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "missing refresh token")
		return
	}
	sd, err := h.sessions.RefreshSession(r.Context(), w, cookie.Value)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "session expired")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tenant_id": sd.TenantID, "user_id": sd.UserID})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("gt_rt")
	if err == nil {
		_ = h.sessions.RevokeSession(r.Context(), w, cookie.Value)
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged out"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.CtxClaims).(*auth.Claims)
	if !ok || claims == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var email, firstName, lastName string
	err := h.db.QueryRow(r.Context(),
		`SELECT email, first_name, last_name FROM users WHERE id=$1 AND tenant_id=$2`,
		claims.UserID, claims.TenantID,
	).Scan(&email, &firstName, &lastName)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":         claims.UserID,
		"email":      email,
		"first_name": firstName,
		"last_name":  lastName,
		"role":       claims.Role,
	})
}

func (h *AuthHandler) incrementLoginAttempts(r *http.Request, user *models.User) {
	attempts := user.LoginAttempts + 1
	var lockedUntil *time.Time
	if attempts >= h.cfg.MaxLoginAttempts {
		t := time.Now().Add(h.cfg.LockoutDuration)
		lockedUntil = &t
	}
	_, _ = h.db.Exec(r.Context(),
		`UPDATE users SET login_attempts=$1, locked_until=$2 WHERE id=$3`,
		attempts, lockedUntil, user.ID)
}

func validateRegistration(req registerRequest) error {
	if req.TenantName == "" || req.Email == "" || req.Password == "" {
		return errorf("tenant_name, email, and password are required")
	}
	if len(req.Password) < 12 {
		return errorf("password must be at least 12 characters")
	}
	if !strings.Contains(req.Email, "@") {
		return errorf("invalid email address")
	}
	return nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	var out strings.Builder
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			out.WriteRune(c)
		} else if c == ' ' || c == '-' || c == '_' {
			out.WriteRune('-')
		}
	}
	return strings.Trim(out.String(), "-")
}

func errorf(msg string) error {
	return &validationError{msg}
}

type validationError struct{ msg string }

func (e *validationError) Error() string { return e.msg }
