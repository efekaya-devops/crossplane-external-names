# codepipeline (AWS)

API groups: `codepipeline.aws.m.upbound.io` (cluster-scoped), `codepipeline.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_codepipeline` | `Codepipeline` | name | `name` | yes | low | none |
| `aws_codepipeline_custom_action_type` | `CustomActionType` | provider-generated | cloud-generated ID | no | high | none |
| `aws_codepipeline_webhook` | `Webhook` | templated | `name` | yes | low | none |
