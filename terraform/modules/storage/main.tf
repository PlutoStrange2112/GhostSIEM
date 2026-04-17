# Cloud Storage buckets for GOSIEM: agent binaries, playbook configs, audit exports

resource "google_storage_bucket" "agent_binaries" {
  name                        = "${var.project_id}-${var.prefix}-agents"
  location                    = var.region
  project                     = var.project_id
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  versioning { enabled = true }

  lifecycle_rule {
    condition { num_newer_versions = 5 }
    action    { type = "Delete" }
  }

  lifecycle_rule {
    condition { age = 365 }
    action    { type = "Delete" }
  }

  retention_policy {
    is_locked        = false
    retention_period = 2592000 # 30 days minimum retention
  }
}

resource "google_storage_bucket" "playbooks" {
  name                        = "${var.project_id}-${var.prefix}-playbooks"
  location                    = var.region
  project                     = var.project_id
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  versioning { enabled = true }
}

resource "google_storage_bucket" "audit_exports" {
  name                        = "${var.project_id}-${var.prefix}-audit-exports"
  location                    = var.region
  project                     = var.project_id
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  versioning { enabled = false }

  lifecycle_rule {
    condition { age = var.audit_export_retention_days }
    action    { type = "Delete" }
  }

  # Transition to Nearline after 30 days, Coldline after 90
  lifecycle_rule {
    condition { age = 30; matches_storage_class = ["STANDARD"] }
    action    { type = "SetStorageClass"; storage_class = "NEARLINE" }
  }

  lifecycle_rule {
    condition { age = 90; matches_storage_class = ["NEARLINE"] }
    action    { type = "SetStorageClass"; storage_class = "COLDLINE" }
  }
}

# IAM: only the server SA can read agent binaries (for agent update distribution)
resource "google_storage_bucket_iam_member" "server_reads_agents" {
  bucket = google_storage_bucket.agent_binaries.name
  role   = "roles/storage.objectViewer"
  member = "serviceAccount:${var.server_sa_email}"
}

resource "google_storage_bucket_iam_member" "server_reads_playbooks" {
  bucket = google_storage_bucket.playbooks.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${var.server_sa_email}"
}

resource "google_storage_bucket_iam_member" "server_writes_audit" {
  bucket = google_storage_bucket.audit_exports.name
  role   = "roles/storage.objectCreator"
  member = "serviceAccount:${var.server_sa_email}"
}
