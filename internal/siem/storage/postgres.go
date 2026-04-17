package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// PostgresEventStore implements EventStore using the application's PostgreSQL database.
// Used in dev and self-hosted deployments where GCP is not available.
type PostgresEventStore struct {
	db *pgxpool.Pool
}

func NewPostgresEventStore(db *pgxpool.Pool) *PostgresEventStore {
	return &PostgresEventStore{db: db}
}

func (s *PostgresEventStore) InsertEvents(ctx context.Context, events []models.Event) error {
	for _, e := range events {
		parsed, _ := json.Marshal(e.Parsed)
		_, err := s.db.Exec(ctx,
			`INSERT INTO events(id, tenant_id, agent_id, source, category, severity,
			                    timestamp, received_at, raw, parsed, tags)
			 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			 ON CONFLICT (id) DO NOTHING`,
			e.ID, e.TenantID, e.AgentID,
			string(e.Source), string(e.Category), string(e.Severity),
			e.Timestamp, e.ReceivedAt, e.Raw, parsed, e.Tags,
		)
		if err != nil {
			return fmt.Errorf("inserting event %s: %w", e.ID, err)
		}
	}
	return nil
}

func (s *PostgresEventStore) QueryEvents(ctx context.Context, q EventQuery) ([]models.Event, error) {
	limit := q.Limit
	if limit <= 0 || limit > 1000 {
		limit = 200
	}

	clauses := []string{"1=1"}
	args := []any{}
	n := 1

	addArg := func(clause string, val any) {
		clauses = append(clauses, clause+"$"+strconv.Itoa(n))
		args = append(args, val)
		n++
	}

	if q.TenantID != "" {
		addArg("tenant_id=", q.TenantID)
	}
	if q.AgentID != "" {
		addArg("agent_id=", q.AgentID)
	}
	if q.Source != "" {
		addArg("source=", q.Source)
	}
	if q.Severity != "" {
		addArg("severity=", q.Severity)
	}
	if q.From != "" {
		if t, err := time.Parse(time.RFC3339, q.From); err == nil {
			addArg("timestamp>=", t)
		}
	}
	if q.To != "" {
		if t, err := time.Parse(time.RFC3339, q.To); err == nil {
			addArg("timestamp<=", t)
		}
	}

	query := `SELECT id, tenant_id, agent_id, source, category, severity,
	                 timestamp, received_at, raw, parsed, tags
	          FROM events WHERE ` + strings.Join(clauses, " AND ") +
		fmt.Sprintf(" ORDER BY timestamp DESC LIMIT %d OFFSET %d", limit, q.Offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		var parsedJSON []byte
		if err := rows.Scan(&e.ID, &e.TenantID, &e.AgentID,
			&e.Source, &e.Category, &e.Severity,
			&e.Timestamp, &e.ReceivedAt, &e.Raw, &parsedJSON, &e.Tags); err != nil {
			continue
		}
		if len(parsedJSON) > 0 {
			_ = json.Unmarshal(parsedJSON, &e.Parsed)
		}
		events = append(events, e)
	}
	if events == nil {
		events = []models.Event{}
	}
	return events, nil
}

func (s *PostgresEventStore) GetEvent(ctx context.Context, eventID string) (*models.Event, error) {
	id, err := uuid.Parse(eventID)
	if err != nil {
		return nil, fmt.Errorf("invalid event ID")
	}
	var e models.Event
	var parsedJSON []byte
	err = s.db.QueryRow(ctx,
		`SELECT id, tenant_id, agent_id, source, category, severity,
		        timestamp, received_at, raw, parsed, tags
		 FROM events WHERE id=$1`, id,
	).Scan(&e.ID, &e.TenantID, &e.AgentID,
		&e.Source, &e.Category, &e.Severity,
		&e.Timestamp, &e.ReceivedAt, &e.Raw, &parsedJSON, &e.Tags)
	if err != nil {
		return nil, fmt.Errorf("event not found")
	}
	if len(parsedJSON) > 0 {
		_ = json.Unmarshal(parsedJSON, &e.Parsed)
	}
	return &e, nil
}

func (s *PostgresEventStore) Close() error { return nil }
