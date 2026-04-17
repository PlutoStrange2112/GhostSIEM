package correlation

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type Rule struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	Name        string
	Description string
	Severity    models.Severity
	Match       func(e models.Event) bool
	WindowSecs  int
	Threshold   int
}

type Engine struct {
	db      *pgxpool.Pool
	log     *zap.Logger
	// In-memory sliding window counters per rule+agent key
	// In production, back this with Redis for multi-pod support
	windows map[string]*slidingWindow
}

type slidingWindow struct {
	events []time.Time
	window time.Duration
}

func (sw *slidingWindow) add(t time.Time) int {
	cutoff := t.Add(-sw.window)
	fresh := sw.events[:0]
	for _, ts := range sw.events {
		if ts.After(cutoff) {
			fresh = append(fresh, ts)
		}
	}
	fresh = append(fresh, t)
	sw.events = fresh
	return len(fresh)
}

func NewEngine(db *pgxpool.Pool, log *zap.Logger) *Engine {
	return &Engine{
		db:      db,
		log:     log,
		windows: make(map[string]*slidingWindow),
	}
}

// Evaluate runs all active tenant rules against a single event.
func (e *Engine) Evaluate(ctx context.Context, event models.Event) error {
	rows, err := e.db.Query(ctx,
		`SELECT id, tenant_id, name, description, severity, query, window_secs, threshold
		 FROM correlation_rules WHERE tenant_id=$1 AND enabled=TRUE`, event.TenantID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var r struct {
			ID          uuid.UUID
			TenantID    uuid.UUID
			Name        string
			Description string
			Severity    string
			Query       string
			WindowSecs  int
			Threshold   int
		}
		if err := rows.Scan(&r.ID, &r.TenantID, &r.Name, &r.Description,
			&r.Severity, &r.Query, &r.WindowSecs, &r.Threshold); err != nil {
			continue
		}

		if !matchesQuery(event, r.Query) {
			continue
		}

		windowKey := r.ID.String() + ":" + event.AgentID.String()
		sw, ok := e.windows[windowKey]
		if !ok {
			sw = &slidingWindow{window: time.Duration(r.WindowSecs) * time.Second}
			e.windows[windowKey] = sw
		}

		count := sw.add(event.Timestamp)
		if count >= r.Threshold {
			if err := e.createAlert(ctx, event, r.ID, r.Name, r.Description, models.Severity(r.Severity)); err != nil {
				e.log.Error("creating alert", zap.Error(err), zap.String("rule", r.Name))
			}
			// Reset window to avoid alert storms
			sw.events = nil
		}
	}
	return nil
}

func (e *Engine) createAlert(ctx context.Context, event models.Event, ruleID uuid.UUID, name, desc string, severity models.Severity) error {
	_, err := e.db.Exec(ctx,
		`INSERT INTO alerts(tenant_id, title, description, severity, status, rule_id, agent_id, event_ids)
		 VALUES($1,$2,$3,$4,'new',$5,$6,$7)`,
		event.TenantID, "Alert: "+name, desc, severity, ruleID.String(),
		event.AgentID, []string{event.ID.String()},
	)
	if err != nil {
		return err
	}
	e.log.Info("alert created", zap.String("rule", name), zap.String("tenant", event.TenantID.String()))
	return nil
}

// matchesQuery evaluates a rule query string against an event.
// Supports: field:value tokens, AND/OR operators, wildcard *.
// Fields: severity, source, category, tag.
// AND takes precedence over OR (terms split by OR, each group by AND).
func matchesQuery(event models.Event, query string) bool {
	if query == "" || query == "*" {
		return true
	}

	orGroups := splitTokens(query, " OR ")
	for _, group := range orGroups {
		andTerms := splitTokens(group, " AND ")
		allMatch := true
		for _, term := range andTerms {
			if !matchesTerm(event, strings.TrimSpace(term)) {
				allMatch = false
				break
			}
		}
		if allMatch {
			return true
		}
	}
	return false
}

func matchesTerm(event models.Event, term string) bool {
	if term == "" || term == "*" {
		return true
	}
	field, value, ok := strings.Cut(term, ":")
	if !ok {
		return strings.Contains(strings.ToLower(event.Raw), strings.ToLower(term))
	}
	switch field {
	case "severity":
		return strings.EqualFold(string(event.Severity), value)
	case "source":
		return strings.EqualFold(string(event.Source), value)
	case "category":
		return strings.EqualFold(string(event.Category), value)
	case "tag":
		for _, t := range event.Tags {
			if strings.EqualFold(t, value) {
				return true
			}
		}
		return false
	}
	return false
}

func splitTokens(s, sep string) []string {
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return []string{s}
	}
	return out
}
