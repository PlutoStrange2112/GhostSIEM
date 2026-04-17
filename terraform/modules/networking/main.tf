resource "google_compute_network" "gosiem" {
  name                    = "${var.prefix}-vpc"
  auto_create_subnetworks = false
  project                 = var.project_id
}

resource "google_compute_subnetwork" "gke" {
  name          = "${var.prefix}-gke-subnet"
  ip_cidr_range = var.gke_subnet_cidr
  region        = var.region
  network       = google_compute_network.gosiem.id
  project       = var.project_id

  private_ip_google_access = true

  secondary_ip_range {
    range_name    = "pods"
    ip_cidr_range = var.pods_cidr
  }
  secondary_ip_range {
    range_name    = "services"
    ip_cidr_range = var.services_cidr
  }

  log_config {
    aggregation_interval = "INTERVAL_5_SEC"
    flow_sampling        = 0.5
    metadata             = "INCLUDE_ALL_METADATA"
  }
}

resource "google_compute_subnetwork" "db" {
  name                     = "${var.prefix}-db-subnet"
  ip_cidr_range            = var.db_subnet_cidr
  region                   = var.region
  network                  = google_compute_network.gosiem.id
  project                  = var.project_id
  private_ip_google_access = true
}

resource "google_compute_router" "gosiem" {
  name    = "${var.prefix}-router"
  region  = var.region
  network = google_compute_network.gosiem.id
  project = var.project_id
}

resource "google_compute_router_nat" "gosiem" {
  name                               = "${var.prefix}-nat"
  router                             = google_compute_router.gosiem.name
  region                             = var.region
  project                            = var.project_id
  nat_ip_allocate_option             = "AUTO_ONLY"
  source_subnetwork_ip_ranges_to_nat = "ALL_SUBNETWORKS_ALL_IP_RANGES"

  log_config {
    enable = true
    filter = "ERRORS_ONLY"
  }
}

# Deny all ingress by default; explicit firewall rules below
resource "google_compute_firewall" "deny_all_ingress" {
  name    = "${var.prefix}-deny-all-ingress"
  network = google_compute_network.gosiem.name
  project = var.project_id

  priority  = 65534
  direction = "INGRESS"
  deny { protocol = "all" }
  source_ranges = ["0.0.0.0/0"]
}

resource "google_compute_firewall" "allow_internal" {
  name    = "${var.prefix}-allow-internal"
  network = google_compute_network.gosiem.name
  project = var.project_id

  priority  = 1000
  direction = "INGRESS"
  allow { protocol = "tcp" }
  allow { protocol = "udp" }
  allow { protocol = "icmp" }
  source_ranges = [var.gke_subnet_cidr, var.db_subnet_cidr]
}

resource "google_compute_firewall" "allow_health_checks" {
  name    = "${var.prefix}-allow-hc"
  network = google_compute_network.gosiem.name
  project = var.project_id

  direction = "INGRESS"
  allow { protocol = "tcp" }
  source_ranges = ["130.211.0.0/22", "35.191.0.0/16"]
  target_tags   = ["gke-node"]
}
