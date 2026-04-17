resource "google_service_account" "gosiem_server" {
  account_id   = "${var.prefix}-server"
  display_name = "GOSIEM Server"
  project      = var.project_id
}

resource "google_service_account" "gosiem_pipeline" {
  account_id   = "${var.prefix}-pipeline"
  display_name = "GOSIEM Ingestion Pipeline"
  project      = var.project_id
}

# Server SA — read secrets, publish to pubsub, write to bigquery
resource "google_project_iam_member" "server_secret_accessor" {
  project = var.project_id
  role    = "roles/secretmanager.secretAccessor"
  member  = "serviceAccount:${google_service_account.gosiem_server.email}"
}

resource "google_project_iam_member" "server_pubsub_publisher" {
  project = var.project_id
  role    = "roles/pubsub.publisher"
  member  = "serviceAccount:${google_service_account.gosiem_server.email}"
}

resource "google_project_iam_member" "server_bq_dataeditor" {
  project = var.project_id
  role    = "roles/bigquery.dataEditor"
  member  = "serviceAccount:${google_service_account.gosiem_server.email}"
}

resource "google_project_iam_member" "server_bq_jobuser" {
  project = var.project_id
  role    = "roles/bigquery.jobUser"
  member  = "serviceAccount:${google_service_account.gosiem_server.email}"
}

resource "google_project_iam_member" "server_cloudsql_client" {
  project = var.project_id
  role    = "roles/cloudsql.client"
  member  = "serviceAccount:${google_service_account.gosiem_server.email}"
}

# Pipeline SA — subscribe to pubsub, write to bigquery
resource "google_project_iam_member" "pipeline_pubsub_subscriber" {
  project = var.project_id
  role    = "roles/pubsub.subscriber"
  member  = "serviceAccount:${google_service_account.gosiem_pipeline.email}"
}

resource "google_project_iam_member" "pipeline_bq_dataeditor" {
  project = var.project_id
  role    = "roles/bigquery.dataEditor"
  member  = "serviceAccount:${google_service_account.gosiem_pipeline.email}"
}

# Workload Identity bindings so GKE pods can use these SAs
resource "google_service_account_iam_member" "server_workload_identity" {
  service_account_id = google_service_account.gosiem_server.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[gosiem/gosiem-server]"
}

resource "google_service_account_iam_member" "pipeline_workload_identity" {
  service_account_id = google_service_account.gosiem_pipeline.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[gosiem/gosiem-pipeline]"
}
