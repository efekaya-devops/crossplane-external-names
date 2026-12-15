# lakeformation (AWS)

API groups: `lakeformation.aws.upbound.io` (cluster-scoped), `lakeformation.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lakeformation_data_lake_settings` | `DataLakeSettings` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lakeformation_permissions` | `Permissions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lakeformation_resource` | `Resource` | provider-generated | cloud-generated ID |  | no | high | none |
