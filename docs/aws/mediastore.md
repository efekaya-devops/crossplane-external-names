# mediastore (AWS)

API groups: `mediastore.aws.m.upbound.io` (cluster-scoped), `mediastore.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_media_store_container` | `Container` | name | `name` | yes | low | none |
| `aws_media_store_container_policy` | `ContainerPolicy` | custom (base: provider-generated) | - | no | medium | none |
