output "server_sa_email"   { value = google_service_account.gosiem_server.email }
output "pipeline_sa_email" { value = google_service_account.gosiem_pipeline.email }
