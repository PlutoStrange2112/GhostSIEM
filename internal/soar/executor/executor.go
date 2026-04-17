package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/models"
	"github.com/ghosttechconsulting/gosiem/internal/soar/actions"
)

// ActionFunc is an alias so callers don't need to import the actions package.
type ActionFunc = actions.ActionFn

type Executor struct {
	db       *pgxpool.Pool
	registry *actions.Registry
	log      *zap.Logger
}

func New(db *pgxpool.Pool, log *zap.Logger) *Executor {
	reg := actions.NewRegistry()

	// Wire alert actions that need the DB
	alertActions := actions.NewAlertActions(db)
	reg.Register("alert:update_status", alertActions.UpdateStatus)
	reg.Register("alert:assign", alertActions.Assign)
	reg.Register("alert:add_tag", alertActions.AddTag)

	return &Executor{db: db, registry: reg, log: log}
}

// RegisterAction allows callers to add or override actions at runtime.
func (e *Executor) RegisterAction(name string, fn ActionFunc) {
	e.registry.Register(name, fn)
}

// TriggerManual starts a playbook run without an associated alert.
func (e *Executor) TriggerManual(ctx context.Context, playbookID, tenantID uuid.UUID) (uuid.UUID, error) {
	return e.startRun(ctx, playbookID, tenantID, nil)
}

// TriggerFromAlert starts a playbook run in response to an alert.
func (e *Executor) TriggerFromAlert(ctx context.Context, playbookID, tenantID, alertID uuid.UUID) (uuid.UUID, error) {
	return e.startRun(ctx, playbookID, tenantID, &alertID)
}

func (e *Executor) startRun(ctx context.Context, playbookID, tenantID uuid.UUID, alertID *uuid.UUID) (uuid.UUID, error) {
	var stepsJSON []byte
	var pb models.Playbook

	err := e.db.QueryRow(ctx,
		`SELECT id, name, steps, enabled FROM playbooks WHERE id=$1 AND tenant_id=$2`,
		playbookID, tenantID,
	).Scan(&pb.ID, &pb.Name, &stepsJSON, &pb.Enabled)
	if err != nil {
		return uuid.Nil, fmt.Errorf("playbook not found: %w", err)
	}
	if !pb.Enabled {
		return uuid.Nil, fmt.Errorf("playbook is disabled")
	}

	if err := json.Unmarshal(stepsJSON, &pb.Steps); err != nil {
		return uuid.Nil, fmt.Errorf("parsing steps: %w", err)
	}

	var runID uuid.UUID
	err = e.db.QueryRow(ctx,
		`INSERT INTO playbook_runs(playbook_id, tenant_id, alert_id, status)
		 VALUES($1,$2,$3,'running') RETURNING id`,
		playbookID, tenantID, alertID,
	).Scan(&runID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("creating run record: %w", err)
	}

	// Execute asynchronously
	go e.execute(context.Background(), runID, tenantID, pb)
	return runID, nil
}

func (e *Executor) execute(ctx context.Context, runID, tenantID uuid.UUID, pb models.Playbook) {
	results := make([]models.StepResult, 0, len(pb.Steps))
	finalStatus := models.RunStatusSuccess
	runError := ""

	for _, step := range pb.Steps {
		start := time.Now()
		result := models.StepResult{
			StepID:    step.ID,
			StartedAt: start,
		}

		actionFn, err := e.registry.Get(step.Action)
		if err != nil {
			result.Status = models.RunStatusFailed
			result.Error = err.Error()
			finalStatus = models.RunStatusFailed
			runError = result.Error
		} else {
			stepCtx, cancel := context.WithTimeout(ctx, time.Duration(step.Timeout)*time.Second)
			output, err := actionFn(stepCtx, step.Params)
			cancel()
			result.Duration = time.Since(start).Milliseconds()
			if err != nil {
				result.Status = models.RunStatusFailed
				result.Error = err.Error()
				if step.OnFailure == "stop" {
					finalStatus = models.RunStatusFailed
					runError = err.Error()
					results = append(results, result)
					break
				}
			} else {
				result.Status = models.RunStatusSuccess
				result.Output = output
			}
		}
		results = append(results, result)
	}

	resultsJSON, _ := json.Marshal(results)
	now := time.Now()
	_, err := e.db.Exec(ctx,
		`UPDATE playbook_runs SET status=$1, steps=$2, finished_at=$3, error=$4 WHERE id=$5`,
		finalStatus, resultsJSON, now, runError, runID)
	if err != nil {
		e.log.Error("updating run", zap.Error(err), zap.String("run_id", runID.String()))
	}
	e.log.Info("playbook run complete",
		zap.String("playbook", pb.Name),
		zap.String("status", string(finalStatus)),
		zap.String("run_id", runID.String()))
}

