variable "project_id"               { type = string }
variable "region"                   { type = string }
variable "prefix"                   { type = string }
variable "partition_expiration_ms"  { type = number; default = 7776000000 } # 90 days
