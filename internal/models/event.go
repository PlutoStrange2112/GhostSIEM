package models

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID         uuid.UUID              `json:"id"`
	TenantID   uuid.UUID              `json:"tenant_id"`
	AgentID    uuid.UUID              `json:"agent_id"`
	Source     EventSource            `json:"source"`
	Category   EventCategory          `json:"category"`
	Severity   Severity               `json:"severity"`
	Timestamp  time.Time              `json:"timestamp"`
	ReceivedAt time.Time              `json:"received_at"`
	Raw        string                 `json:"raw"`
	Parsed     map[string]interface{} `json:"parsed"`
	Tags       []string               `json:"tags"`
}

type EventSource string

const (
	SourceSyslog      EventSource = "syslog"
	SourceWindowsEvent EventSource = "windows_event"
	SourceNetwork     EventSource = "network"
	SourceProcess     EventSource = "process"
	SourceFile        EventSource = "file_integrity"
	SourceAuditd      EventSource = "auditd"
	SourceAgent       EventSource = "agent"
)

type EventCategory string

const (
	CategoryAuthentication EventCategory = "authentication"
	CategoryNetwork        EventCategory = "network"
	CategoryProcess        EventCategory = "process"
	CategoryFile           EventCategory = "file"
	CategorySystem         EventCategory = "system"
	CategoryMalware        EventCategory = "malware"
	CategoryVulnerability  EventCategory = "vulnerability"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type Alert struct {
	ID          uuid.UUID   `db:"id"           json:"id"`
	TenantID    uuid.UUID   `db:"tenant_id"    json:"tenant_id"`
	Title       string      `db:"title"        json:"title"`
	Description string      `db:"description"  json:"description"`
	Severity    Severity    `db:"severity"     json:"severity"`
	Status      AlertStatus `db:"status"       json:"status"`
	RuleID      string      `db:"rule_id"      json:"rule_id"`
	AgentID     *uuid.UUID  `db:"agent_id"     json:"agent_id,omitempty"`
	EventIDs    []string    `db:"event_ids"    json:"event_ids"`
	AssigneeID  *uuid.UUID  `db:"assignee_id"  json:"assignee_id,omitempty"`
	ClosedAt    *time.Time  `db:"closed_at"    json:"closed_at,omitempty"`
	CreatedAt   time.Time   `db:"created_at"   json:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at"   json:"updated_at"`
}

type AlertStatus string

const (
	AlertStatusNew         AlertStatus = "new"
	AlertStatusInProgress  AlertStatus = "in_progress"
	AlertStatusResolved    AlertStatus = "resolved"
	AlertStatusFalsePositive AlertStatus = "false_positive"
	AlertStatusClosed      AlertStatus = "closed"
)
