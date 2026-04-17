variable "project_id"          { type = string }
variable "region"              { type = string }
variable "prefix"              { type = string }
variable "network_id"          { type = string }
variable "tier"                { type = string; default = "db-custom-2-7680" }
variable "availability_type"   { type = string; default = "REGIONAL" }
variable "disk_size_gb"        { type = number; default = 50 }
variable "deletion_protection" { type = bool;   default = true }
variable "db_password"         { type = string; sensitive = true }
