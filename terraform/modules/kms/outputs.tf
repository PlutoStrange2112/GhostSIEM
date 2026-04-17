output "key_ring_id"              { value = google_kms_key_ring.gosiem.id }
output "data_encryption_key_id"   { value = google_kms_crypto_key.data_encryption.id }
output "secrets_wrapping_key_id"  { value = google_kms_crypto_key.secrets_wrapping.id }
