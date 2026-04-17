package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID  `db:"id"              json:"id"`
	TenantID       uuid.UUID  `db:"tenant_id"       json:"tenant_id"`
	Email          string     `db:"email"           json:"email"`
	PasswordHash   string     `db:"password_hash"   json:"-"`
	FirstName      string     `db:"first_name"      json:"first_name"`
	LastName       string     `db:"last_name"       json:"last_name"`
	Role           UserRole   `db:"role"            json:"role"`
	MFAEnabled     bool       `db:"mfa_enabled"     json:"mfa_enabled"`
	MFASecret      string     `db:"mfa_secret"      json:"-"`
	LoginAttempts  int        `db:"login_attempts"  json:"-"`
	LockedUntil    *time.Time `db:"locked_until"    json:"-"`
	LastLoginAt    *time.Time `db:"last_login_at"   json:"last_login_at,omitempty"`
	LastLoginIP    string     `db:"last_login_ip"   json:"-"`
	Active         bool       `db:"active"          json:"active"`
	CreatedAt      time.Time  `db:"created_at"      json:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"      json:"updated_at"`
}

type UserRole string

const (
	RoleOwner   UserRole = "owner"
	RoleAdmin   UserRole = "admin"
	RoleAnalyst UserRole = "analyst"
	RoleViewer  UserRole = "viewer"
)

type APIKey struct {
	ID          uuid.UUID  `db:"id"           json:"id"`
	TenantID    uuid.UUID  `db:"tenant_id"    json:"tenant_id"`
	UserID      uuid.UUID  `db:"user_id"      json:"user_id"`
	Name        string     `db:"name"         json:"name"`
	KeyHash     string     `db:"key_hash"     json:"-"`
	Permissions []string   `db:"permissions"  json:"permissions"`
	LastUsedAt  *time.Time `db:"last_used_at" json:"last_used_at,omitempty"`
	ExpiresAt   *time.Time `db:"expires_at"   json:"expires_at,omitempty"`
	Active      bool       `db:"active"       json:"active"`
	CreatedAt   time.Time  `db:"created_at"   json:"created_at"`
}
