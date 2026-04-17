resource "google_bigquery_dataset" "gosiem" {
  dataset_id  = replace("${var.prefix}_logs", "-", "_")
  location    = var.region
  project     = var.project_id
  description = "GOSIEM security event logs"

  default_table_expiration_ms    = null
  default_partition_expiration_ms = var.partition_expiration_ms

  access {
    role          = "OWNER"
    special_group = "projectOwners"
  }
  access {
    role          = "READER"
    special_group = "projectReaders"
  }
}

resource "google_bigquery_table" "events" {
  dataset_id          = google_bigquery_dataset.gosiem.dataset_id
  table_id            = "events"
  project             = var.project_id
  deletion_protection = true

  time_partitioning {
    type  = "DAY"
    field = "timestamp"
  }

  clustering = ["tenant_id", "severity", "source"]

  schema = jsonencode([
    { name = "id",          type = "STRING",    mode = "REQUIRED" },
    { name = "tenant_id",   type = "STRING",    mode = "REQUIRED" },
    { name = "agent_id",    type = "STRING",    mode = "REQUIRED" },
    { name = "source",      type = "STRING",    mode = "REQUIRED" },
    { name = "category",    type = "STRING",    mode = "NULLABLE" },
    { name = "severity",    type = "STRING",    mode = "REQUIRED" },
    { name = "timestamp",   type = "TIMESTAMP", mode = "REQUIRED" },
    { name = "received_at", type = "TIMESTAMP", mode = "REQUIRED" },
    { name = "raw",         type = "STRING",    mode = "NULLABLE" },
    { name = "tags",        type = "STRING",    mode = "REPEATED" }
  ])
}
