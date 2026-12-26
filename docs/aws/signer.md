# signer (AWS)

API groups: `signer.aws.upbound.io` (cluster-scoped), `signer.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_signer_signing_job` | `SigningJob` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_signer_signing_profile` | `SigningProfile` | name | `name` |  | yes | low | none |
| `aws_signer_signing_profile_permission` | `SigningProfilePermission` | custom (base: templated) | - | `{profile_name}/{statement_id}` | no | medium | none |
