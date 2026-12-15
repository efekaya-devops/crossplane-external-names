# kms (GCP)

API groups: `kms.gcp.upbound.io` (cluster-scoped), `kms.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_kms_crypto_key` | `CryptoKey` | templated | `name` | `{key_ring}/cryptoKeys/{name}` | yes | low | none |
| `google_kms_crypto_key_iam_member` | `CryptoKeyIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_kms_crypto_key_version` | `CryptoKeyVersion` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_kms_key_ring` | `KeyRing` | templated | `name` | `projects/{project}/locations/{location}/keyRings/{name}` | yes | low | none |
| `google_kms_key_ring_iam_member` | `KeyRingIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_kms_key_ring_import_job` | `KeyRingImportJob` | templated | `import_job_id` | `{key_ring}/importJobs/{name}` | yes | low | none |
| `google_kms_secret_ciphertext` | `SecretCiphertext` | provider-generated | cloud-generated ID |  | no | high | none |
