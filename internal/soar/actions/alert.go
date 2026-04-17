package actions

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AlertActions requires a DB pool injected at startup.
// Use NewAlertActions to create bound action functions.
type AlertActions struct {
	db *pgxpool.Pool
}

func NewAlertActions(db *pgxpool.Pool) *AlertActions {
	return &AlertActions{db: db}
}

// UpdateAlertStatusAction changes the status of an alert.
//
// Required params:
//   - alert_id string
//   - status   string — new, in_progress, resolved, false_positive, closed
func (a *AlertActions) UpdateStatus(ctx context.Context, params map[string]interface{}) (string, error) {
	alertID, _ := params["alert_id"].(string)
	status, _  := params["status"].(string)
	tenantID, _ := params["tenant_id"].(string)

	if alertID == "" || status == "" {
		return "", fmt.Errorf("alert:update_status — alert_id and status are required")
	}

	ct, err := a.db.Exec(ctx,
		`UPDATE alerts SET status=$1 WHERE id=$2 AND ($3::uuid IS NULL OR tenant_id=$3::uuid)`,
		status, alertID, nilIfEmpty(tenantID),
	)
	if err != nil {
		return "", fmt.Errorf("updating alert: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return "", fmt.Errorf("alert %s not found", alertID)
	}
	return fmt.Sprintf("alert %s status set to %s", alertID, status), nil
}

// AssignAlertAction assigns an alert to a specific user.
func (a *AlertActions) Assign(ctx context.Context, params map[string]interface{}) (string, error) {
	alertID, _  := params["alert_id"].(string)
	assigneeID, _ := params["assignee_id"].(string)

	if alertID == "" || assigneeID == "" {
		return "", fmt.Errorf("alert:assign — alert_id and assignee_id are required")
	}

	ct, err := a.db.Exec(ctx,
		`UPDATE alerts SET assignee_id=$1 WHERE id=$2`,
		assigneeID, alertID,
	)
	if err != nil {
		return "", fmt.Errorf("assigning alert: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return "", fmt.Errorf("alert %s not found", alertID)
	}
	return fmt.Sprintf("alert %s assigned to %s", alertID, assigneeID), nil
}

// AddAlertTagAction appends a tag to an alert's title for triage tracking.
func (a *AlertActions) AddTag(ctx context.Context, params map[string]interface{}) (string, error) {
	alertID, _ := params["alert_id"].(string)
	tag, _      := params["tag"].(string)

	if alertID == "" || tag == "" {
		return "", fmt.Errorf("alert:add_tag — alert_id and tag are required")
	}

	_, err := a.db.Exec(ctx,
		`UPDATE alerts SET title = title || ' [' || $1 || ']' WHERE id=$2`,
		tag, alertID,
	)
	if err != nil {
		return "", fmt.Errorf("adding tag: %w", err)
	}
	return fmt.Sprintf("tag %q added to alert %s", tag, alertID), nil
}

// Package-level stubs so they satisfy the registry interface even without a DB.
// The executor should replace these with NewAlertActions(db).XXX bindings at startup.
func UpdateAlertStatusAction(_ context.Context, params map[string]interface{}) (string, error) {
	return "", fmt.Errorf("alert:update_status — not initialized with DB (call RegisterAlertActions)")
}
func AssignAlertAction(_ context.Context, params map[string]interface{}) (string, error) {
	return "", fmt.Errorf("alert:assign — not initialized with DB")
}
func AddAlertTagAction(_ context.Context, params map[string]interface{}) (string, error) {
	return "", fmt.Errorf("alert:add_tag — not initialized with DB")
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
