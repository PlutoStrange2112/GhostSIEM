resource "google_compute_security_policy" "gosiem" {
  name    = "${var.prefix}-armor-policy"
  project = var.project_id
  description = "GOSIEM Cloud Armor WAF policy"

  # ── Rate limiting ────────────────────────────────────────────────────────────
  rule {
    action      = "rate_based_ban"
    priority    = 100
    description = "Rate-limit individual IPs (1000 req/min, ban 5min on breach)"
    match {
      versioned_expr = "SRC_IPS_V1"
      config { src_ip_ranges = ["*"] }
    }
    rate_limit_options {
      conform_action = "allow"
      exceed_action  = "deny(429)"
      rate_limit_threshold {
        count        = 1000
        interval_sec = 60
      }
      ban_duration_sec = 300
      ban_threshold {
        count        = 2000
        interval_sec = 120
      }
    }
  }

  # ── OWASP Core Rule Set — SQLi ───────────────────────────────────────────────
  rule {
    action      = "deny(403)"
    priority    = 200
    description = "Block SQLi attempts (OWASP CRS)"
    match {
      expr { expression = "evaluatePreconfiguredExpr('sqli-v33-stable')" }
    }
  }

  # ── OWASP Core Rule Set — XSS ────────────────────────────────────────────────
  rule {
    action      = "deny(403)"
    priority    = 201
    description = "Block XSS attempts (OWASP CRS)"
    match {
      expr { expression = "evaluatePreconfiguredExpr('xss-v33-stable')" }
    }
  }

  # ── OWASP Core Rule Set — LFI / RFI ──────────────────────────────────────────
  rule {
    action      = "deny(403)"
    priority    = 202
    description = "Block LFI/RFI attempts"
    match {
      expr { expression = "evaluatePreconfiguredExpr('lfi-v33-stable')" }
    }
  }

  # ── OWASP Core Rule Set — RCE ─────────────────────────────────────────────────
  rule {
    action      = "deny(403)"
    priority    = 203
    description = "Block RCE attempts"
    match {
      expr { expression = "evaluatePreconfiguredExpr('rce-v33-stable')" }
    }
  }

  # ── OWASP Core Rule Set — Scanner detection ───────────────────────────────────
  rule {
    action      = "deny(403)"
    priority    = 204
    description = "Block known scanners"
    match {
      expr { expression = "evaluatePreconfiguredExpr('scannerdetection-v33-stable')" }
    }
  }

  # ── OWASP Core Rule Set — Protocol attacks ────────────────────────────────────
  rule {
    action      = "deny(403)"
    priority    = 205
    description = "Block protocol attacks"
    match {
      expr { expression = "evaluatePreconfiguredExpr('protocolattack-v33-stable')" }
    }
  }

  # ── Geo-restriction (optional) ────────────────────────────────────────────────
  dynamic "rule" {
    for_each = length(var.blocked_countries) > 0 ? [1] : []
    content {
      action      = "deny(403)"
      priority    = 300
      description = "Block traffic from specified countries"
      match {
        expr {
          expression = "origin.region_code == '${join("' || origin.region_code == '", var.blocked_countries)}'"
        }
      }
    }
  }

  # ── Allowlist — trusted CIDRs bypass all rules ──────────────────────────────
  dynamic "rule" {
    for_each = length(var.allowed_cidrs) > 0 ? [1] : []
    content {
      action      = "allow"
      priority    = 50
      description = "Allowlist trusted CIDRs"
      match {
        versioned_expr = "SRC_IPS_V1"
        config { src_ip_ranges = var.allowed_cidrs }
      }
    }
  }

  # ── Default allow ─────────────────────────────────────────────────────────────
  rule {
    action      = "allow"
    priority    = 2147483647
    description = "Default allow"
    match {
      versioned_expr = "SRC_IPS_V1"
      config { src_ip_ranges = ["*"] }
    }
  }

  adaptive_protection_config {
    layer_7_ddos_defense_config {
      enable          = true
      rule_visibility = "STANDARD"
    }
  }
}
