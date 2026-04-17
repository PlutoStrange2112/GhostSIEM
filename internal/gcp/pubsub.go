package gcp

import (
	"context"
	"encoding/json"
	"fmt"

	"cloud.google.com/go/pubsub"

	"github.com/ghosttechconsulting/gosiem/internal/models"
)

type PubSubClient struct {
	client    *pubsub.Client
	topic     *pubsub.Topic
	projectID string
	topicID   string
}

func NewPubSubClient(ctx context.Context, projectID, topicID string) (*PubSubClient, error) {
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("creating pubsub client: %w", err)
	}
	topic := client.Topic(topicID)
	return &PubSubClient{client: client, topic: topic, projectID: projectID, topicID: topicID}, nil
}

func (c *PubSubClient) Close() error {
	c.topic.Stop()
	return c.client.Close()
}

// PublishEvents sends a batch of events to the Pub/Sub topic.
func (c *PubSubClient) PublishEvents(ctx context.Context, events []models.Event) error {
	data, err := json.Marshal(events)
	if err != nil {
		return fmt.Errorf("marshalling events: %w", err)
	}
	result := c.topic.Publish(ctx, &pubsub.Message{Data: data})
	_, err = result.Get(ctx)
	return err
}

// NewSubscription returns a Pub/Sub subscription for the ingestion pipeline.
func (c *PubSubClient) NewSubscription(ctx context.Context, subID string) (*pubsub.Subscription, error) {
	sub := c.client.Subscription(subID)
	exists, err := sub.Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("subscription %q does not exist", subID)
	}
	return sub, nil
}
