# signer (AWS)

API groups: `signer.aws.m.upbound.io` (cluster-scoped), `signer.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_signer_signing_job` | `SigningJob` | provider-generated | cloud-generated ID | no | high | none |
| `aws_signer_signing_profile` | `SigningProfile` | name | `name` | yes | low | none |
| `aws_signer_signing_profile_permission` | `SigningProfilePermission` | templated | - | no | low | none |
