# ecr (AWS)

API groups: `ecr.aws.upbound.io` (cluster-scoped), `ecr.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ecr_lifecycle_policy` | `LifecyclePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecr_pull_through_cache_rule` | `PullThroughCacheRule` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecr_registry_policy` | `RegistryPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecr_registry_scanning_configuration` | `RegistryScanningConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecr_replication_configuration` | `ReplicationConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecr_repository` | `Repository` | name | `name` |  | yes | low | none |
| `aws_ecr_repository_creation_template` | `RepositoryCreationTemplate` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_ecr_repository_policy` | `RepositoryPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
