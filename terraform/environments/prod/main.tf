terraform {
  required_version = ">= 1.7"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.0"
    }
    google-beta = {
      source  = "hashicorp/google-beta"
      version = "~> 5.0"
    }
  }
  backend "gcs" {
    bucket = "ghosttech-gosiem-tfstate-prod"
    prefix = "terraform/state"
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

provider "google-beta" {
  project = var.project_id
  region  = var.region
}

module "networking" {
  source     = "../../modules/networking"
  project_id = var.project_id
  region     = var.region
  prefix     = local.prefix
}

module "gke" {
  source                        = "../../modules/gke"
  project_id                    = var.project_id
  region                        = var.region
  prefix                        = local.prefix
  network_name                  = module.networking.network_name
  subnet_name                   = module.networking.gke_subnet_name
  pods_range_name               = module.networking.pods_range_name
  services_range_name           = module.networking.services_range_name
  master_authorized_cidr_blocks = var.master_authorized_cidr_blocks
}

module "database" {
  source              = "../../modules/database"
  project_id          = var.project_id
  region              = var.region
  prefix              = local.prefix
  network_id          = module.networking.network_id
  tier                = "db-custom-4-15360"
  availability_type   = "REGIONAL"
  deletion_protection = true
  db_password         = var.db_password
}

module "pubsub" {
  source     = "../../modules/pubsub"
  project_id = var.project_id
  region     = var.region
  prefix     = local.prefix
}

module "bigquery" {
  source     = "../../modules/bigquery"
  project_id = var.project_id
  region     = var.region
  prefix     = local.prefix
}

module "iam" {
  source     = "../../modules/iam"
  project_id = var.project_id
  prefix     = local.prefix
}

module "kms" {
  source         = "../../modules/kms"
  project_id     = var.project_id
  region         = var.region
  prefix         = local.prefix
  server_sa_email = module.iam.server_sa_email
  depends_on     = [module.iam]
}

module "secrets" {
  source         = "../../modules/secrets"
  project_id     = var.project_id
  region         = var.region
  prefix         = local.prefix
  db_password    = var.db_password
  jwt_secret     = var.jwt_secret
  redis_password = var.redis_password
}

module "storage" {
  source          = "../../modules/storage"
  project_id      = var.project_id
  region          = var.region
  prefix          = local.prefix
  server_sa_email = module.iam.server_sa_email
  depends_on      = [module.iam]
}

module "armor" {
  source           = "../../modules/armor"
  project_id       = var.project_id
  prefix           = local.prefix
  allowed_cidrs    = var.armor_allowed_cidrs
  blocked_countries = var.armor_blocked_countries
}

locals {
  prefix = "gosiem-prod"
}
