# schemas (AWS)

API groups: `schemas.aws.upbound.io` (cluster-scoped), `schemas.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_schemas_discoverer` | `Discoverer` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_schemas_registry` | `Registry` | name | `name` |  | yes | low | none |
| `aws_schemas_schema` | `Schema` | custom (base: provider-generated) | - | `{param.name}/{registry_name}` | no | medium | none |
