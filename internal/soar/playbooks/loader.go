// Package playbooks handles loading and validating playbook definitions
// from YAML files stored in GCS or on the local filesystem.
package playbooks

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// Loader reads playbook YAML definitions and upserts them into the database.
type Loader struct {
	db *pgxpool.Pool
}

func NewLoader(db *pgxpool.Pool) *Loader {
	return &Loader{db: db}
}

// LoadDir reads all *.yaml and *.yml files from dir and upserts them for the given tenant.
func (l *Loader) LoadDir(ctx context.Context, dir string, tenantID uuid.UUID) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, fmt.Errorf("reading playbook dir %q: %w", dir, err)
	}

	count := 0
	var errs []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		path := filepath.Join(dir, name)
		if err := l.LoadFile(ctx, path, tenantID); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		count++
	}

	if len(errs) > 0 {
		return count, fmt.Errorf("errors loading playbooks: %s", strings.Join(errs, "; "))
	}
	return count, nil
}

// LoadFile parses a single YAML playbook file and upserts it for the given tenant.
func (l *Loader) LoadFile(ctx context.Context, path string, tenantID uuid.UUID) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()
	return l.LoadReader(ctx, f, tenantID)
}

// LoadReader parses a YAML playbook from any io.Reader.
func (l *Loader) LoadReader(ctx context.Context, r io.Reader, tenantID uuid.UUID) error {
	var pb models.Playbook
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&pb); err != nil {
		return fmt.Errorf("parsing YAML: %w", err)
	}

	if err := validate(&pb); err != nil {
		return fmt.Errorf("invalid playbook %q: %w", pb.Name, err)
	}

	return l.upsert(ctx, &pb, tenantID)
}

func (l *Loader) upsert(ctx context.Context, pb *models.Playbook, tenantID uuid.UUID) error {
	_, err := l.db.Exec(ctx,
		`INSERT INTO playbooks(tenant_id, name, description, trigger, steps, enabled)
		 VALUES($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (id) DO UPDATE
		   SET name=$2, description=$3, trigger=$4, steps=$5, enabled=$6, updated_at=NOW()`,
		tenantID, pb.Name, pb.Description, pb.Trigger, pb.Steps, pb.Enabled,
	)
	return err
}

// validate checks a playbook definition for structural correctness.
func validate(pb *models.Playbook) error {
	if strings.TrimSpace(pb.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if len(pb.Steps) == 0 {
		return fmt.Errorf("playbook must have at least one step")
	}

	seen := make(map[string]bool)
	for i, s := range pb.Steps {
		if s.ID == "" {
			return fmt.Errorf("step[%d] missing id", i)
		}
		if seen[s.ID] {
			return fmt.Errorf("duplicate step id %q", s.ID)
		}
		seen[s.ID] = true
		if s.Action == "" {
			return fmt.Errorf("step %q missing action", s.ID)
		}
		if s.Timeout <= 0 {
			pb.Steps[i].Timeout = 60 // default 60s timeout
		}
	}
	return nil
}

// ExampleYAML returns a commented example playbook in YAML format.
func ExampleYAML() string {
	return `name: "Isolate Compromised Host"
description: "Automatically isolates a host when critical malware is detected"
enabled: true
trigger:
  type: alert
  condition:
    severity: critical
    category: malware
steps:
  - id: log_start
    name: "Log isolation start"
    action: notify:log
    params:
      message: "Starting host isolation playbook"
      level: info
    timeout_seconds: 5
    on_failure: continue

  - id: notify_team
    name: "Notify security team"
    action: notify:webhook
    params:
      url: "https://hooks.slack.com/services/YOUR/WEBHOOK/URL"
      payload:
        text: "🚨 GOSIEM: Critical malware detected — initiating isolation"
    timeout_seconds: 15
    on_failure: continue

  - id: isolate_host
    name: "Isolate the compromised agent"
    action: agent:isolate
    params:
      agent_id: "{{ .alert.agent_id }}"
      server_url: "https://app.ghosttechconsulting.com"
      api_key: "{{ .secrets.internal_api_key }}"
    timeout_seconds: 30
    on_failure: stop

  - id: update_alert
    name: "Mark alert as in-progress"
    action: alert:update_status
    params:
      alert_id: "{{ .alert.id }}"
      status: in_progress
    timeout_seconds: 10
`
}
