# amplify (AWS)

API groups: `amplify.aws.upbound.io` (cluster-scoped), `amplify.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_amplify_app` | `App` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_amplify_backend_environment` | `BackendEnvironment` | templated | `environment_name` | `{app_id}/{name}` | yes | low | none |
| `aws_amplify_branch` | `Branch` | templated | `branch_name` | `{app_id}/{name}` | yes | low | none |
| `aws_amplify_webhook` | `Webhook` | provider-generated | cloud-generated ID |  | no | high | none |
