# appflow (AWS)

API groups: `appflow.aws.upbound.io` (cluster-scoped), `appflow.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_appflow_flow` | `Flow` | templated | `name` | `arn:{partition}:appflow:{region}:{accountId}:flow/{name}` | yes | low | none |
