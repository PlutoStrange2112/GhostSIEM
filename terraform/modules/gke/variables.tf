variable "project_id"     { type = string }
variable "region"         { type = string }
variable "prefix"         { type = string }
variable "network_name"   { type = string }
variable "subnet_name"    { type = string }
variable "pods_range_name"     { type = string }
variable "services_range_name" { type = string }
variable "master_authorized_cidr_blocks" {
  type = list(object({ cidr_block = string; display_name = string }))
  default = []
}
