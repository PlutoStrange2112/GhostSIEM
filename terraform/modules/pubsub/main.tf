resource "google_pubsub_topic" "events" {
  name    = "${var.prefix}-events"
  project = var.project_id

  message_retention_duration = "86400s" # 24h

  message_storage_policy {
    allowed_persistence_regions = [var.region]
  }
}

resource "google_pubsub_subscription" "events_sub" {
  name    = "${var.prefix}-events-sub"
  topic   = google_pubsub_topic.events.name
  project = var.project_id

  ack_deadline_seconds       = 60
  message_retention_duration = "86400s"
  retain_acked_messages      = false

  expiration_policy { ttl = "" } # Never expire

  retry_policy {
    minimum_backoff = "10s"
    maximum_backoff = "300s"
  }

  dead_letter_policy {
    dead_letter_topic     = google_pubsub_topic.events_dlq.id
    max_delivery_attempts = 5
  }
}

resource "google_pubsub_topic" "events_dlq" {
  name    = "${var.prefix}-events-dlq"
  project = var.project_id
}

resource "google_pubsub_subscription" "events_dlq_sub" {
  name    = "${var.prefix}-events-dlq-sub"
  topic   = google_pubsub_topic.events_dlq.name
  project = var.project_id
  ack_deadline_seconds = 60
}
