variable "project_id"       { type = string }
variable "prefix"           { type = string }
variable "blocked_countries" {
  type    = list(string)
  default = []
  description = "ISO 3166-1 alpha-2 country codes to block (e.g. [\"CN\", \"RU\"])"
}
variable "allowed_cidrs" {
  type    = list(string)
  default = []
  description = "CIDRs that bypass all WAF rules (office IPs, etc.)"
}
