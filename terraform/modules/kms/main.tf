resource "google_kms_key_ring" "gosiem" {
  name     = "${var.prefix}-keyring"
  location = var.region
  project  = var.project_id
}

# Primary data-encryption key (envelope encryption for PII / sensitive fields)
resource "google_kms_crypto_key" "data_encryption" {
  name            = "data-encryption"
  key_ring        = google_kms_key_ring.gosiem.id
  rotation_period = "7776000s" # 90 days

  version_template {
    algorithm        = "GOOGLE_SYMMETRIC_ENCRYPTION"
    protection_level = "SOFTWARE"
  }

  lifecycle {
    prevent_destroy = true
  }
}

# Key for wrapping database credentials
resource "google_kms_crypto_key" "secrets_wrapping" {
  name            = "secrets-wrapping"
  key_ring        = google_kms_key_ring.gosiem.id
  rotation_period = "2592000s" # 30 days

  version_template {
    algorithm        = "GOOGLE_SYMMETRIC_ENCRYPTION"
    protection_level = "SOFTWARE"
  }

  lifecycle {
    prevent_destroy = true
  }
}

# Grant the server SA encrypt/decrypt permissions
resource "google_kms_crypto_key_iam_member" "server_data_encrypter" {
  crypto_key_id = google_kms_crypto_key.data_encryption.id
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${var.server_sa_email}"
}

resource "google_kms_crypto_key_iam_member" "server_secrets_encrypter" {
  crypto_key_id = google_kms_crypto_key.secrets_wrapping.id
  role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
  member        = "serviceAccount:${var.server_sa_email}"
}
