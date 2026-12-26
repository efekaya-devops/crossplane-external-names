# kms (AWS)

API groups: `kms.aws.upbound.io` (cluster-scoped), `kms.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_kms_alias` | `Alias` | custom (base: name) | - |  | no | medium | none |
| `aws_kms_ciphertext` | `Ciphertext` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kms_external_key` | `ExternalKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kms_grant` | `Grant` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kms_key` | `Key` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kms_replica_external_key` | `ReplicaExternalKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kms_replica_key` | `ReplicaKey` | provider-generated | cloud-generated ID |  | no | high | none |
