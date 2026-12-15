# containerapp (Azure)

API groups: `containerapp.azure.upbound.io` (cluster-scoped), `containerapp.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_container_app` | `ContainerApp` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.App/containerApps/{name}` | yes | low | none |
| `azurerm_container_app_custom_domain` | `CustomDomain` | templated | `name` | `{container_app_id}/customDomainName/{name}` | yes | low | none |
| `azurerm_container_app_environment` | `Environment` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.App/managedEnvironments/{name}` | yes | low | none |
| `azurerm_container_app_environment_certificate` | `EnvironmentCertificate` | templated | `name` | `{container_app_environment_id}/certificates/{name}` | yes | low | none |
| `azurerm_container_app_environment_custom_domain` | `EnvironmentCustomDomain` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_container_app_environment_dapr_component` | `EnvironmentDaprComponent` | templated | `name` | `{container_app_environment_id}/daprComponents/{name}` | yes | low | none |
| `azurerm_container_app_environment_storage` | `EnvironmentStorage` | templated | `name` | `{container_app_environment_id}/storages/{name}` | yes | low | none |
| `azurerm_container_app_job` | `ContainerJob` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.App/jobs/{name}` | yes | low | none |
