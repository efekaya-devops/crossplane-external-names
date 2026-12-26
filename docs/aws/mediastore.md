# mediastore (AWS)

API groups: `mediastore.aws.upbound.io` (cluster-scoped), `mediastore.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_media_store_container` | `Container` | name | `name` |  | yes | low | none |
| `aws_media_store_container_policy` | `ContainerPolicy` | custom (base: provider-generated) | - | `{container_name}` | no | medium | none |
