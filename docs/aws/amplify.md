# amplify (AWS)

API groups: `amplify.aws.m.upbound.io` (cluster-scoped), `amplify.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_amplify_app` | `App` | provider-generated | cloud-generated ID | no | high | none |
| `aws_amplify_backend_environment` | `BackendEnvironment` | templated | `environment_name` | yes | low | none |
| `aws_amplify_branch` | `Branch` | templated | `branch_name` | yes | low | none |
| `aws_amplify_webhook` | `Webhook` | provider-generated | cloud-generated ID | no | high | none |
