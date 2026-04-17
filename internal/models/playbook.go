package models

import (
	"time"

	"github.com/google/uuid"
)

type Playbook struct {
	ID          uuid.UUID       `db:"id"          json:"id"          yaml:"id"`
	TenantID    uuid.UUID       `db:"tenant_id"   json:"tenant_id"   yaml:"-"`
	Name        string          `db:"name"        json:"name"        yaml:"name"`
	Description string          `db:"description" json:"description" yaml:"description"`
	Trigger     PlaybookTrigger `db:"trigger"     json:"trigger"     yaml:"trigger"`
	Steps       []PlaybookStep  `db:"steps"       json:"steps"       yaml:"steps"`
	Enabled     bool            `db:"enabled"     json:"enabled"     yaml:"enabled"`
	CreatedAt   time.Time       `db:"created_at"  json:"created_at"  yaml:"-"`
	UpdatedAt   time.Time       `db:"updated_at"  json:"updated_at"  yaml:"-"`
}

type PlaybookTrigger struct {
	Type      string            `json:"type"       yaml:"type"`
	Condition map[string]string `json:"condition"  yaml:"condition"`
}

type PlaybookStep struct {
	ID       string                 `json:"id"       yaml:"id"`
	Name     string                 `json:"name"     yaml:"name"`
	Action   string                 `json:"action"   yaml:"action"`
	Params   map[string]interface{} `json:"params"   yaml:"params"`
	OnSuccess string                `json:"on_success,omitempty" yaml:"on_success,omitempty"`
	OnFailure string                `json:"on_failure,omitempty" yaml:"on_failure,omitempty"`
	Timeout  int                    `json:"timeout_seconds" yaml:"timeout_seconds"`
}

type PlaybookRun struct {
	ID         uuid.UUID     `db:"id"          json:"id"`
	PlaybookID uuid.UUID     `db:"playbook_id" json:"playbook_id"`
	TenantID   uuid.UUID     `db:"tenant_id"   json:"tenant_id"`
	AlertID    *uuid.UUID    `db:"alert_id"    json:"alert_id,omitempty"`
	Status     RunStatus     `db:"status"      json:"status"`
	Steps      []StepResult  `db:"steps"       json:"steps"`
	StartedAt  time.Time     `db:"started_at"  json:"started_at"`
	FinishedAt *time.Time    `db:"finished_at" json:"finished_at,omitempty"`
	Error      string        `db:"error"       json:"error,omitempty"`
}

type RunStatus string

const (
	RunStatusPending   RunStatus = "pending"
	RunStatusRunning   RunStatus = "running"
	RunStatusSuccess   RunStatus = "success"
	RunStatusFailed    RunStatus = "failed"
	RunStatusCancelled RunStatus = "cancelled"
)

type StepResult struct {
	StepID    string    `json:"step_id"`
	Status    RunStatus `json:"status"`
	Output    string    `json:"output"`
	Error     string    `json:"error,omitempty"`
	StartedAt time.Time `json:"started_at"`
	Duration  int64     `json:"duration_ms"`
}
