# codepipeline (AWS)

API groups: `codepipeline.aws.upbound.io` (cluster-scoped), `codepipeline.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_codepipeline` | `Codepipeline` | name | `name` |  | yes | low | none |
| `aws_codepipeline_custom_action_type` | `CustomActionType` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_codepipeline_webhook` | `Webhook` | templated | `name` | `arn:{partition}:codepipeline:{region}:{accountId}:webhook:{name}` | yes | low | none |
