# ecs (AWS)

API groups: `ecs.aws.upbound.io` (cluster-scoped), `ecs.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ecs_account_setting_default` | `AccountSettingDefault` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecs_capacity_provider` | `CapacityProvider` | templated | `name` | `arn:{partition}:ecs:{region}:{accountId}:capacity-provider/{name}` | yes | low | none |
| `aws_ecs_cluster` | `Cluster` | templated | `name` | `arn:{partition}:ecs:{region}:{accountId}:cluster/{name}` | yes | low | none |
| `aws_ecs_cluster_capacity_providers` | `ClusterCapacityProviders` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_ecs_service` | `Service` | templated | `name` | `arn:{partition}:ecs:{region}:{accountId}:service/{cluster}/{name}` | yes | low | none |
| `aws_ecs_task_definition` | `TaskDefinition` | custom (base: provider-generated) | - |  | no | medium | none |
