# lakeformation (AWS)

API groups: `lakeformation.aws.upbound.io` (cluster-scoped), `lakeformation.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lakeformation_data_cells_filter` | `DataCellsFilter` | templated | - | `{table_data[0].database_name},{table_data[0].name},{table_data[0].table_catalog_id},{table_data[0].table_name}` | no | low | none |
| `aws_lakeformation_data_lake_settings` | `DataLakeSettings` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lakeformation_identity_center_configuration` | `IdentityCenterConfiguration` | parameter | `catalog_id` |  | yes | low | none |
| `aws_lakeformation_lf_tag` | `LFTag` | templated | - | `{catalog_id}:{key}` | no | low | none |
| `aws_lakeformation_lf_tag_expression` | `LFTagExpression` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_lakeformation_opt_in` | `OptIn` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_lakeformation_permissions` | `Permissions` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lakeformation_resource` | `Resource` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lakeformation_resource_lf_tag` | `ResourceLFTagAttachment` | custom (base: computed) | - |  | no | medium | none |
| `aws_lakeformation_resource_lf_tags` | `ResourceLFTags` | provider-generated | cloud-generated ID |  | no | high | none |
