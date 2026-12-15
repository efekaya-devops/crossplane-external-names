# resources (Azure)

API groups: `resources.azure.m.upbound.io` (cluster-scoped), `resources.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_resource_deployment_script_azure_cli` | `ResourceDeploymentScriptAzureCli` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_resource_deployment_script_azure_power_shell` | `ResourceDeploymentScriptAzurePowerShell` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_resource_group_template_deployment` | `ResourceGroupTemplateDeployment` | templated | `name` | yes | low | none |
| `azurerm_subscription_template_deployment` | `SubscriptionTemplateDeployment` | templated | `name` | yes | low | none |
