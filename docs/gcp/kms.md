# kms (GCP)

API groups: `kms.gcp.m.upbound.io` (cluster-scoped), `kms.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_kms_crypto_key` | `CryptoKey` | templated | `name` | yes | low | none |
| `google_kms_crypto_key_iam_member` | `CryptoKeyIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_kms_crypto_key_version` | `CryptoKeyVersion` | provider-generated | cloud-generated ID | no | high | none |
| `google_kms_key_ring` | `KeyRing` | templated | `name` | yes | low | none |
| `google_kms_key_ring_iam_member` | `KeyRingIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_kms_key_ring_import_job` | `KeyRingImportJob` | templated | `import_job_id` | yes | low | none |
| `google_kms_secret_ciphertext` | `SecretCiphertext` | provider-generated | cloud-generated ID | no | high | none |
