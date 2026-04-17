output "cluster_name"     { value = google_container_cluster.gosiem.name }
output "cluster_endpoint" { value = google_container_cluster.gosiem.endpoint }
output "cluster_ca"       { value = google_container_cluster.gosiem.master_auth[0].cluster_ca_certificate }
