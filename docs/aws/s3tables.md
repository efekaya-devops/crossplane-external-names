# s3tables (AWS)

API groups: `s3tables.aws.upbound.io` (cluster-scoped), `s3tables.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_s3tables_namespace` | `S3TablesNamespace` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3tables_table` | `Table` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3tables_table_bucket` | `TableBucket` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3tables_table_bucket_policy` | `TableBucketPolicy` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3tables_table_bucket_replication` | `TableBucketReplication` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3tables_table_policy` | `TablePolicy` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_s3tables_table_replication` | `TableReplication` | custom (base: provider-generated) | - |  | no | medium | none |
