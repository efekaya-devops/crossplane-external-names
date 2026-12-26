# glue (AWS)

API groups: `glue.aws.upbound.io` (cluster-scoped), `glue.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_glue_catalog_database` | `CatalogDatabase` | templated | `name` | `{catalog_id}:{name}` | yes | low | none |
| `aws_glue_catalog_table` | `CatalogTable` | templated | `name` | `{catalog_id}:{database_name}:{name}` | yes | low | none |
| `aws_glue_catalog_table_optimizer` | `CatalogTableOptimizer` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_glue_classifier` | `Classifier` | name | `name` |  | yes | low | none |
| `aws_glue_connection` | `Connection` | templated | `name` | `{catalog_id}:{name}` | yes | low | none |
| `aws_glue_crawler` | `Crawler` | name | `name` |  | yes | low | none |
| `aws_glue_data_catalog_encryption_settings` | `DataCatalogEncryptionSettings` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_glue_job` | `Job` | name | `name` |  | yes | low | none |
| `aws_glue_registry` | `Registry` | templated | `registry_name` | `arn:{partition}:glue:{region}:{accountId}:registry/{name}` | yes | low | none |
| `aws_glue_resource_policy` | `ResourcePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_glue_schema` | `Schema` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_glue_security_configuration` | `SecurityConfiguration` | name | `name` |  | yes | low | none |
| `aws_glue_trigger` | `Trigger` | name | `name` |  | yes | low | none |
| `aws_glue_user_defined_function` | `UserDefinedFunction` | templated | `name` | `{catalog_id}:{database_name}:{name}` | yes | low | none |
| `aws_glue_workflow` | `Workflow` | name | `name` |  | yes | low | none |
