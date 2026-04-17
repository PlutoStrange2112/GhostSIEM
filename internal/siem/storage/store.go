package storage

import (
	"context"
	"fmt"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

// EventQuery carries all filter parameters for querying events.
// Both the PostgreSQL and BigQuery stores use this struct.
type EventQuery struct {
	TenantID string
	AgentID  string
	Source   string
	Severity string
	From     string // RFC3339
	To       string // RFC3339
	Limit    int
	Offset   int
}

// EventStore is the interface for storing and querying security events.
type EventStore interface {
	InsertEvents(ctx context.Context, events []models.Event) error
	QueryEvents(ctx context.Context, q EventQuery) ([]models.Event, error)
	GetEvent(ctx context.Context, eventID string) (*models.Event, error)
	Close() error
}

// NopEventStore is a no-op implementation used when GCP is not configured.
type NopEventStore struct{}

func (NopEventStore) InsertEvents(_ context.Context, _ []models.Event) error { return nil }
func (NopEventStore) QueryEvents(_ context.Context, _ EventQuery) ([]models.Event, error) {
	return []models.Event{}, nil
}
func (NopEventStore) GetEvent(_ context.Context, _ string) (*models.Event, error) {
	return nil, fmt.Errorf("event store unavailable: GCP not configured")
}
func (NopEventStore) Close() error { return nil }
