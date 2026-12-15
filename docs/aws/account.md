# account (AWS)

API groups: `account.aws.m.upbound.io` (cluster-scoped), `account.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_account_alternate_contact` | `AlternateContact` | templated | - | no | low | none |
| `aws_account_primary_contact` | `PrimaryContact` | provider-generated | cloud-generated ID | no | high | none |
| `aws_account_region` | `Region` | templated | - | no | low | none |
