# ecs (AWS)

API groups: `ecs.aws.m.upbound.io` (cluster-scoped), `ecs.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_ecs_account_setting_default` | `AccountSettingDefault` | provider-generated | cloud-generated ID | no | high | none |
| `aws_ecs_capacity_provider` | `CapacityProvider` | templated | `name` | yes | low | none |
| `aws_ecs_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `aws_ecs_cluster_capacity_providers` | `ClusterCapacityProviders` | provider-generated | cloud-generated ID | no | high | none |
| `aws_ecs_service` | `Service` | templated | `name` | yes | low | none |
| `aws_ecs_task_definition` | `TaskDefinition` | custom (base: provider-generated) | - | no | medium | none |
