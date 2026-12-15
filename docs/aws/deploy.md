# deploy (AWS)

API groups: `deploy.aws.m.upbound.io` (cluster-scoped), `deploy.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_codedeploy_app` | `App` | templated | `name` | yes | low | none |
| `aws_codedeploy_deployment_config` | `DeploymentConfig` | parameter | `deployment_config_name` | yes | low | none |
| `aws_codedeploy_deployment_group` | `DeploymentGroup` | templated | `deployment_group_name` | yes | low | none |
