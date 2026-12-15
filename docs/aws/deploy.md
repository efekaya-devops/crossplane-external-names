# deploy (AWS)

API groups: `deploy.aws.upbound.io` (cluster-scoped), `deploy.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_codedeploy_app` | `App` | templated | `name` | `{application_id}:{name}` | yes | low | none |
| `aws_codedeploy_deployment_config` | `DeploymentConfig` | parameter | `deployment_config_name` |  | yes | low | none |
| `aws_codedeploy_deployment_group` | `DeploymentGroup` | templated | `deployment_group_name` | `{app_name}:{name}` | yes | low | none |
