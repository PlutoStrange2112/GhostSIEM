variable "project_id"                   { type = string }
variable "region"                       { type = string }
variable "prefix"                       { type = string }
variable "server_sa_email"              { type = string }
variable "audit_export_retention_days"  { type = number; default = 365 }
