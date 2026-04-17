output "agent_binaries_bucket"  { value = google_storage_bucket.agent_binaries.name }
output "playbooks_bucket"       { value = google_storage_bucket.playbooks.name }
output "audit_exports_bucket"   { value = google_storage_bucket.audit_exports.name }
