package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/ghosttechconsulting/gosiem/internal/config"
	"github.com/ghosttechconsulting/gosiem/internal/crypto"
	"github.com/ghosttechconsulting/gosiem/internal/models"
)

const (
	accessTokenCookie  = "gt_at"
	refreshTokenCookie = "gt_rt"
	csrfCookie         = "gt_csrf"
	csrfHeader         = "X-CSRF-Token"
)

type SessionData struct {
	UserID   uuid.UUID        `json:"user_id"`
	TenantID uuid.UUID        `json:"tenant_id"`
	Email    string           `json:"email"`
	Role     models.UserRole  `json:"role"`
}

type SessionService struct {
	rdb     *redis.Client
	jwt     *JWTService
	cfg     config.AuthConfig
}

func NewSessionService(rdb *redis.Client, jwt *JWTService, cfg config.AuthConfig) *SessionService {
	return &SessionService{rdb: rdb, jwt: jwt, cfg: cfg}
}

// CreateSession issues access + refresh tokens, writes secure cookies.
func (s *SessionService) CreateSession(ctx context.Context, w http.ResponseWriter, user *models.User, ip, ua string) error {
	accessToken, err := s.jwt.IssueAccessToken(user.ID, user.TenantID, string(user.Role))
	if err != nil {
		return fmt.Errorf("issuing access token: %w", err)
	}

	rawRefresh, err := crypto.GenerateToken(32)
	if err != nil {
		return fmt.Errorf("generating refresh token: %w", err)
	}
	refreshHash := crypto.HashAPIKey(rawRefresh)

	sessionData := SessionData{
		UserID:   user.ID,
		TenantID: user.TenantID,
		Email:    user.Email,
		Role:     user.Role,
	}
	dataJSON, _ := json.Marshal(sessionData)

	pipe := s.rdb.Pipeline()
	pipe.Set(ctx, refreshSessionKey(refreshHash), dataJSON, s.cfg.RefreshTokenTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("storing session: %w", err)
	}

	csrfToken, err := crypto.GenerateCSRFToken()
	if err != nil {
		return fmt.Errorf("generating csrf token: %w", err)
	}

	secure := s.cfg.CookieSecure
	sameSite := http.SameSiteStrictMode

	// Access token cookie — httpOnly, Secure, SameSite=Strict
	http.SetCookie(w, &http.Cookie{
		Name:     accessTokenCookie,
		Value:    accessToken,
		Path:     "/",
		Domain:   s.cfg.CookieDomain,
		MaxAge:   int(s.cfg.AccessTokenTTL.Seconds()),
		Secure:   secure,
		HttpOnly: true,
		SameSite: sameSite,
	})

	// Refresh token cookie — httpOnly, Secure, SameSite=Strict, restricted path
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookie,
		Value:    rawRefresh,
		Path:     "/api/v1/auth/refresh",
		Domain:   s.cfg.CookieDomain,
		MaxAge:   int(s.cfg.RefreshTokenTTL.Seconds()),
		Secure:   secure,
		HttpOnly: true,
		SameSite: sameSite,
	})

	// CSRF token — readable by JS so NOT httpOnly, but Secure + SameSite=Strict
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    csrfToken,
		Path:     "/",
		Domain:   s.cfg.CookieDomain,
		MaxAge:   int(s.cfg.RefreshTokenTTL.Seconds()),
		Secure:   secure,
		HttpOnly: false,
		SameSite: sameSite,
	})

	_ = ip
	_ = ua
	return nil
}

// RevokeSession deletes the server-side session and clears cookies.
func (s *SessionService) RevokeSession(ctx context.Context, w http.ResponseWriter, refreshToken string) error {
	hash := crypto.HashAPIKey(refreshToken)
	s.rdb.Del(ctx, refreshSessionKey(hash))

	clearCookie(w, accessTokenCookie, "/", s.cfg.CookieDomain, s.cfg.CookieSecure)
	clearCookie(w, refreshTokenCookie, "/api/v1/auth/refresh", s.cfg.CookieDomain, s.cfg.CookieSecure)
	clearCookie(w, csrfCookie, "/", s.cfg.CookieDomain, s.cfg.CookieSecure)
	return nil
}

// RefreshSession rotates the refresh token and issues a new access token.
func (s *SessionService) RefreshSession(ctx context.Context, w http.ResponseWriter, rawRefresh string) (*SessionData, error) {
	oldHash := crypto.HashAPIKey(rawRefresh)
	key := refreshSessionKey(oldHash)

	dataJSON, err := s.rdb.GetDel(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("session not found or expired")
	}
	if err != nil {
		return nil, fmt.Errorf("reading session: %w", err)
	}

	var sd SessionData
	if err := json.Unmarshal(dataJSON, &sd); err != nil {
		return nil, fmt.Errorf("decoding session: %w", err)
	}

	newRefresh, err := crypto.GenerateToken(32)
	if err != nil {
		return nil, fmt.Errorf("generating new refresh token: %w", err)
	}
	newHash := crypto.HashAPIKey(newRefresh)

	newDataJSON, _ := json.Marshal(sd)
	if err := s.rdb.Set(ctx, refreshSessionKey(newHash), newDataJSON, s.cfg.RefreshTokenTTL).Err(); err != nil {
		return nil, fmt.Errorf("storing rotated session: %w", err)
	}

	newAccess, err := s.jwt.IssueAccessToken(sd.UserID, sd.TenantID, string(sd.Role))
	if err != nil {
		return nil, fmt.Errorf("issuing access token: %w", err)
	}

	secure := s.cfg.CookieSecure
	sameSite := http.SameSiteStrictMode

	http.SetCookie(w, &http.Cookie{
		Name:     accessTokenCookie,
		Value:    newAccess,
		Path:     "/",
		Domain:   s.cfg.CookieDomain,
		MaxAge:   int(s.cfg.AccessTokenTTL.Seconds()),
		Secure:   secure,
		HttpOnly: true,
		SameSite: sameSite,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     refreshTokenCookie,
		Value:    newRefresh,
		Path:     "/api/v1/auth/refresh",
		Domain:   s.cfg.CookieDomain,
		MaxAge:   int(s.cfg.RefreshTokenTTL.Seconds()),
		Secure:   secure,
		HttpOnly: true,
		SameSite: sameSite,
	})

	return &sd, nil
}

// ValidateCSRF checks that the CSRF cookie value matches the X-CSRF-Token header.
func ValidateCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(csrfCookie)
	if err != nil || cookie.Value == "" {
		return false
	}
	header := r.Header.Get(csrfHeader)
	return header != "" && header == cookie.Value
}

func refreshSessionKey(hash string) string {
	return "gosiem:session:" + hash
}

func clearCookie(w http.ResponseWriter, name, path, domain string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     path,
		Domain:   domain,
		MaxAge:   -1,
		Secure:   secure,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Unix(0, 0),
	})
}
