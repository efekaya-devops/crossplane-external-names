# opensearchserverless (AWS)

API groups: `opensearchserverless.aws.upbound.io` (cluster-scoped), `opensearchserverless.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_opensearchserverless_access_policy` | `AccessPolicy` | name | `name` |  | yes | low | none |
| `aws_opensearchserverless_collection` | `Collection` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_opensearchserverless_collection_group` | `CollectionGroup` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_opensearchserverless_lifecycle_policy` | `LifecyclePolicy` | name | `name` |  | yes | low | none |
| `aws_opensearchserverless_security_config` | `SecurityConfig` | templated | `name` | `{type}/{accountId}/{name}` | yes | low | none |
| `aws_opensearchserverless_security_policy` | `SecurityPolicy` | name | `name` |  | yes | low | none |
| `aws_opensearchserverless_vpc_endpoint` | `VPCEndpoint` | custom (base: provider-generated) | - |  | no | medium | none |
