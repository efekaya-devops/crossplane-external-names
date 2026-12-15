# containerapp (Azure)

API groups: `containerapp.azure.m.upbound.io` (cluster-scoped), `containerapp.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_container_app` | `ContainerApp` | templated | `name` | yes | low | none |
| `azurerm_container_app_custom_domain` | `CustomDomain` | templated | `name` | yes | low | none |
| `azurerm_container_app_environment` | `Environment` | templated | `name` | yes | low | none |
| `azurerm_container_app_environment_certificate` | `EnvironmentCertificate` | templated | `name` | yes | low | none |
| `azurerm_container_app_environment_custom_domain` | `EnvironmentCustomDomain` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_container_app_environment_dapr_component` | `EnvironmentDaprComponent` | templated | `name` | yes | low | none |
| `azurerm_container_app_environment_storage` | `EnvironmentStorage` | templated | `name` | yes | low | none |
| `azurerm_container_app_job` | `ContainerJob` | templated | `name` | yes | low | none |
