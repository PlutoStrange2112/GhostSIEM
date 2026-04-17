package storage

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type BigQueryStore struct {
	client  *bigquery.Client
	dataset string
	table   string
}

// EventRow is the BigQuery schema for a security event.
type EventRow struct {
	ID         string                 `bigquery:"id"`
	TenantID   string                 `bigquery:"tenant_id"`
	AgentID    string                 `bigquery:"agent_id"`
	Source     string                 `bigquery:"source"`
	Category   string                 `bigquery:"category"`
	Severity   string                 `bigquery:"severity"`
	Timestamp  time.Time              `bigquery:"timestamp"`
	ReceivedAt time.Time              `bigquery:"received_at"`
	Raw        string                 `bigquery:"raw"`
	Tags       []string               `bigquery:"tags"`
}

func NewBigQueryStore(ctx context.Context, projectID, dataset, table string) (*BigQueryStore, error) {
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("creating bigquery client: %w", err)
	}
	return &BigQueryStore{client: client, dataset: dataset, table: table}, nil
}

func (s *BigQueryStore) Close() error {
	return s.client.Close()
}

// InsertEvents streams events into BigQuery using the Storage Write API.
func (s *BigQueryStore) InsertEvents(ctx context.Context, events []models.Event) error {
	ins := s.client.Dataset(s.dataset).Table(s.table).Inserter()
	rows := make([]*EventRow, 0, len(events))
	for _, e := range events {
		row := &EventRow{
			ID:         e.ID.String(),
			TenantID:   e.TenantID.String(),
			AgentID:    e.AgentID.String(),
			Source:     string(e.Source),
			Category:   string(e.Category),
			Severity:   string(e.Severity),
			Timestamp:  e.Timestamp,
			ReceivedAt: e.ReceivedAt,
			Raw:        e.Raw,
			Tags:       e.Tags,
		}
		rows = append(rows, row)
	}
	return ins.Put(ctx, rows)
}

// QueryEvents queries events from BigQuery with optional filters.
func (s *BigQueryStore) QueryEvents(ctx context.Context, q EventQuery) ([]models.Event, error) {
	if q.Limit <= 0 || q.Limit > 1000 {
		q.Limit = 200
	}

	sql := fmt.Sprintf(
		`SELECT id, tenant_id, agent_id, source, category, severity, timestamp, received_at, raw, tags
		 FROM %s.%s WHERE 1=1`,
		s.dataset, s.table,
	)
	params := []bigquery.QueryParameter{}

	if q.TenantID != "" {
		sql += " AND tenant_id = @tenant_id"
		params = append(params, bigquery.QueryParameter{Name: "tenant_id", Value: q.TenantID})
	}
	if q.AgentID != "" {
		sql += " AND agent_id = @agent_id"
		params = append(params, bigquery.QueryParameter{Name: "agent_id", Value: q.AgentID})
	}
	if q.Source != "" {
		sql += " AND source = @source"
		params = append(params, bigquery.QueryParameter{Name: "source", Value: q.Source})
	}
	if q.Severity != "" {
		sql += " AND severity = @severity"
		params = append(params, bigquery.QueryParameter{Name: "severity", Value: q.Severity})
	}
	if q.From != "" {
		sql += " AND timestamp >= @from_ts"
		params = append(params, bigquery.QueryParameter{Name: "from_ts", Value: q.From})
	}
	if q.To != "" {
		sql += " AND timestamp <= @to_ts"
		params = append(params, bigquery.QueryParameter{Name: "to_ts", Value: q.To})
	}
	sql += fmt.Sprintf(" ORDER BY timestamp DESC LIMIT %d", q.Limit)

	bqQuery := s.client.Query(sql)
	bqQuery.Parameters = params

	it, err := bqQuery.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("executing query: %w", err)
	}

	var events []models.Event
	for {
		var row EventRow
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading row: %w", err)
		}
		events = append(events, rowToEvent(row))
	}
	return events, nil
}

// GetEvent fetches a single event by ID.
func (s *BigQueryStore) GetEvent(ctx context.Context, eventID string) (*models.Event, error) {
	sql := fmt.Sprintf(
		`SELECT id, tenant_id, agent_id, source, category, severity, timestamp, received_at, raw, tags
		 FROM %s.%s WHERE id = @id LIMIT 1`,
		s.dataset, s.table,
	)
	q := s.client.Query(sql)
	q.Parameters = []bigquery.QueryParameter{{Name: "id", Value: eventID}}

	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}
	var row EventRow
	if err := it.Next(&row); err != nil {
		return nil, fmt.Errorf("event not found")
	}
	e := rowToEvent(row)
	return &e, nil
}

func rowToEvent(row EventRow) models.Event {
	return models.Event{
		ID:         uuid.MustParse(row.ID),
		TenantID:   uuid.MustParse(row.TenantID),
		AgentID:    uuid.MustParse(row.AgentID),
		Source:     models.EventSource(row.Source),
		Category:   models.EventCategory(row.Category),
		Severity:   models.Severity(row.Severity),
		Timestamp:  row.Timestamp,
		ReceivedAt: row.ReceivedAt,
		Raw:        row.Raw,
		Tags:       row.Tags,
	}
}
