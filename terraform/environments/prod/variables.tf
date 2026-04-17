variable "project_id" { type = string }
variable "region"     { type = string; default = "us-east1" }

variable "master_authorized_cidr_blocks" {
  type    = list(object({ cidr_block = string; display_name = string }))
  default = []
}

variable "db_password"    { type = string; sensitive = true }
variable "jwt_secret"     { type = string; sensitive = true }
variable "redis_password" { type = string; sensitive = true }

variable "armor_allowed_cidrs" {
  type    = list(string)
  default = []
}

variable "armor_blocked_countries" {
  type    = list(string)
  default = []
}
