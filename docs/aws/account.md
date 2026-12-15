# account (AWS)

API groups: `account.aws.upbound.io` (cluster-scoped), `account.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_account_alternate_contact` | `AlternateContact` | templated | - | `{alternate_contact_type}` | no | low | none |
| `aws_account_primary_contact` | `PrimaryContact` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_account_region` | `Region` | templated | - | `{region_name}` | no | low | none |
