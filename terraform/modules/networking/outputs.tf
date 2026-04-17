output "network_id"        { value = google_compute_network.gosiem.id }
output "network_name"      { value = google_compute_network.gosiem.name }
output "gke_subnet_name"   { value = google_compute_subnetwork.gke.name }
output "gke_subnet_id"     { value = google_compute_subnetwork.gke.id }
output "pods_range_name"   { value = "pods" }
output "services_range_name" { value = "services" }
