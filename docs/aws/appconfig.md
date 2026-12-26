# appconfig (AWS)

API groups: `appconfig.aws.upbound.io` (cluster-scoped), `appconfig.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_appconfig_application` | `Application` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appconfig_configuration_profile` | `ConfigurationProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appconfig_deployment` | `Deployment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appconfig_deployment_strategy` | `DeploymentStrategy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appconfig_environment` | `Environment` | custom (base: provider-generated) | - |  | no | medium | none |
| `aws_appconfig_extension` | `Extension` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appconfig_extension_association` | `ExtensionAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_appconfig_hosted_configuration_version` | `HostedConfigurationVersion` | provider-generated | cloud-generated ID |  | no | high | none |
