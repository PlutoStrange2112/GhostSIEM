output "topic_name"    { value = google_pubsub_topic.events.name }
output "topic_id"      { value = google_pubsub_topic.events.id }
output "sub_name"      { value = google_pubsub_subscription.events_sub.name }
output "dlq_topic_id"  { value = google_pubsub_topic.events_dlq.id }
