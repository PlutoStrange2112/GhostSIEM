package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub"
	"go.uber.org/zap"

	"github.com/ghosttechconsulting/gosiem/internal/models"
	"github.com/ghosttechconsulting/gosiem/internal/siem/correlation"
	"github.com/ghosttechconsulting/gosiem/internal/siem/storage"
)

type Pipeline struct {
	sub         *pubsub.Subscription
	store       storage.EventStore
	correlator  *correlation.Engine
	log         *zap.Logger
	concurrency int
}

func NewPipeline(sub *pubsub.Subscription, store storage.EventStore, correlator *correlation.Engine, log *zap.Logger) *Pipeline {
	return &Pipeline{
		sub:         sub,
		store:       store,
		correlator:  correlator,
		log:         log,
		concurrency: 20,
	}
}

// Run starts the ingestion pipeline; blocks until ctx is cancelled.
func (p *Pipeline) Run(ctx context.Context) error {
	p.log.Info("siem ingestion pipeline starting")
	return p.sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		if err := p.processMessage(ctx, msg); err != nil {
			p.log.Error("processing message", zap.Error(err), zap.String("msg_id", msg.ID))
			msg.Nack()
			return
		}
		msg.Ack()
	})
}

func (p *Pipeline) processMessage(ctx context.Context, msg *pubsub.Message) error {
	var events []models.Event
	if err := json.Unmarshal(msg.Data, &events); err != nil {
		return fmt.Errorf("unmarshalling events: %w", err)
	}

	now := time.Now()
	for i := range events {
		events[i].ReceivedAt = now
		if events[i].Timestamp.IsZero() {
			events[i].Timestamp = now
		}
	}

	if err := p.store.InsertEvents(ctx, events); err != nil {
		return fmt.Errorf("inserting into bigquery: %w", err)
	}

	// Run correlation rules against each event
	for _, e := range events {
		if err := p.correlator.Evaluate(ctx, e); err != nil {
			p.log.Warn("correlation error", zap.Error(err), zap.String("event_id", e.ID.String()))
		}
	}

	p.log.Debug("processed batch", zap.Int("count", len(events)))
	return nil
}
