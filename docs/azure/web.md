# web (Azure)

API groups: `web.azure.upbound.io` (cluster-scoped), `web.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_app_service_certificate_binding` | `AppServiceCertificateBinding` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_app_service_custom_hostname_binding` | `AppServiceCustomHostNameBinding` | templated | `hostname` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Web/sites/{app_service_name}/hostNameBindings/{name}` | yes | low | none |
| `azurerm_app_service_managed_certificate` | `AppServiceManagedCertificate` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_function_app_active_slot` | `FunctionAppActiveSlot` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_function_app_flex_consumption` | `FunctionAppFlexConsumption` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Web/sites/{name}` | yes | low | none |
| `azurerm_function_app_function` | `FunctionAppFunction` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_function_app_hybrid_connection` | `FunctionAppHybridConnection` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_linux_function_app` | `LinuxFunctionApp` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_linux_function_app_slot` | `LinuxFunctionAppSlot` | templated | `name` | `{function_app_id}/slots/{name}` | yes | low | none |
| `azurerm_linux_web_app` | `LinuxWebApp` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Web/sites/{name}` | yes | low | [azure#1202](https://github.com/crossplane-contrib/provider-upjet-azure/issues/1202) closed |
| `azurerm_linux_web_app_slot` | `LinuxWebAppSlot` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_service_plan` | `ServicePlan` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Web/serverFarms/{name}` | yes | low | none |
| `azurerm_source_control_token` | `SourceControlToken` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_web_app_active_slot` | `AppActiveSlot` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_web_app_hybrid_connection` | `AppHybridConnection` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_windows_function_app` | `WindowsFunctionApp` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Web/sites/{name}` | yes | low | none |
| `azurerm_windows_function_app_slot` | `WindowsFunctionAppSlot` | templated | `name` | `{function_app_id}/slots/{name}` | yes | low | none |
| `azurerm_windows_web_app` | `WindowsWebApp` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Web/sites/{name}` | yes | low | none |
| `azurerm_windows_web_app_slot` | `WindowsWebAppSlot` | templated | `name` | `{app_service_id}/slots/{name}` | yes | low | none |
