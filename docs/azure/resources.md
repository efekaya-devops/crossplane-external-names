# resources (Azure)

API groups: `resources.azure.upbound.io` (cluster-scoped), `resources.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_resource_deployment_script_azure_cli` | `ResourceDeploymentScriptAzureCli` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_resource_deployment_script_azure_power_shell` | `ResourceDeploymentScriptAzurePowerShell` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_resource_group_template_deployment` | `ResourceGroupTemplateDeployment` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Resources/deployments/{name}` | yes | low | none |
| `azurerm_subscription_template_deployment` | `SubscriptionTemplateDeployment` | templated | `name` | `/subscriptions/{subscriptionId}/providers/Microsoft.Resources/deployments/{name}` | yes | low | none |
