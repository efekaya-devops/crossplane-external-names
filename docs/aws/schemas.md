# schemas (AWS)

API groups: `schemas.aws.m.upbound.io` (cluster-scoped), `schemas.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_schemas_discoverer` | `Discoverer` | provider-generated | cloud-generated ID | no | high | none |
| `aws_schemas_registry` | `Registry` | name | `name` | yes | low | none |
| `aws_schemas_schema` | `Schema` | custom (base: provider-generated) | - | no | medium | none |
