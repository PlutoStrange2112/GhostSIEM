package models

import (
	"time"

	"github.com/google/uuid"
)

type Agent struct {
	ID           uuid.UUID    `db:"id"            json:"id"`
	TenantID     uuid.UUID    `db:"tenant_id"     json:"tenant_id"`
	Hostname     string       `db:"hostname"      json:"hostname"`
	FQDN         string       `db:"fqdn"          json:"fqdn"`
	IPAddress    string       `db:"ip_address"    json:"ip_address"`
	OS           string       `db:"os"            json:"os"`
	OSVersion    string       `db:"os_version"    json:"os_version"`
	AgentVersion string       `db:"agent_version" json:"agent_version"`
	TokenHash    string       `db:"token_hash"    json:"-"`
	CertFingerprint string    `db:"cert_fingerprint" json:"-"`
	Status       AgentStatus  `db:"status"        json:"status"`
	Labels       map[string]string `db:"labels"   json:"labels"`
	LastSeenAt   *time.Time   `db:"last_seen_at"  json:"last_seen_at,omitempty"`
	RegisteredAt time.Time    `db:"registered_at" json:"registered_at"`
	UpdatedAt    time.Time    `db:"updated_at"    json:"updated_at"`
}

type AgentStatus string

const (
	AgentStatusOnline      AgentStatus = "online"
	AgentStatusOffline     AgentStatus = "offline"
	AgentStatusDegraded    AgentStatus = "degraded"
	AgentStatusUnregistered AgentStatus = "unregistered"
)

type AgentHeartbeat struct {
	AgentID   uuid.UUID `json:"agent_id"`
	Timestamp time.Time `json:"timestamp"`
	CPUPct    float64   `json:"cpu_pct"`
	MemPct    float64   `json:"mem_pct"`
	DiskPct   float64   `json:"disk_pct"`
	Uptime    int64     `json:"uptime_seconds"`
}
