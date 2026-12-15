# athena (AWS)

API groups: `athena.aws.m.upbound.io` (cluster-scoped), `athena.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_athena_data_catalog` | `DataCatalog` | name | `name` | yes | low | none |
| `aws_athena_database` | `Database` | name | `name` | yes | low | none |
| `aws_athena_named_query` | `NamedQuery` | provider-generated | cloud-generated ID | no | high | none |
| `aws_athena_workgroup` | `Workgroup` | name | `name` | yes | low | none |
