# web (Azure)

API groups: `web.azure.m.upbound.io` (cluster-scoped), `web.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_app_service_certificate_binding` | `AppServiceCertificateBinding` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_app_service_custom_hostname_binding` | `AppServiceCustomHostNameBinding` | templated | `hostname` | yes | low | none |
| `azurerm_app_service_managed_certificate` | `AppServiceManagedCertificate` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_function_app_active_slot` | `FunctionAppActiveSlot` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_function_app_flex_consumption` | `FunctionAppFlexConsumption` | templated | `name` | yes | low | none |
| `azurerm_function_app_function` | `FunctionAppFunction` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_function_app_hybrid_connection` | `FunctionAppHybridConnection` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_linux_function_app` | `LinuxFunctionApp` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_linux_function_app_slot` | `LinuxFunctionAppSlot` | templated | `name` | yes | low | none |
| `azurerm_linux_web_app` | `LinuxWebApp` | templated | `name` | yes | low | [azure#1202](https://github.com/crossplane-contrib/provider-upjet-azure/issues/1202) closed |
| `azurerm_linux_web_app_slot` | `LinuxWebAppSlot` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_service_plan` | `ServicePlan` | templated | `name` | yes | low | none |
| `azurerm_source_control_token` | `SourceControlToken` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_web_app_active_slot` | `AppActiveSlot` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_web_app_hybrid_connection` | `AppHybridConnection` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_windows_function_app` | `WindowsFunctionApp` | templated | `name` | yes | low | none |
| `azurerm_windows_function_app_slot` | `WindowsFunctionAppSlot` | templated | `name` | yes | low | none |
| `azurerm_windows_web_app` | `WindowsWebApp` | templated | `name` | yes | low | none |
| `azurerm_windows_web_app_slot` | `WindowsWebAppSlot` | templated | `name` | yes | low | none |
