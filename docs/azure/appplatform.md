# appplatform (Azure)

API groups: `appplatform.azure.m.upbound.io` (cluster-scoped), `appplatform.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_spring_cloud_accelerator` | `SpringCloudAccelerator` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_active_deployment` | `SpringCloudActiveDeployment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_api_portal` | `SpringCloudAPIPortal` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_api_portal_custom_domain` | `SpringCloudAPIPortalCustomDomain` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_app` | `SpringCloudApp` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_app_cosmosdb_association` | `SpringCloudAppCosmosDBAssociation` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_app_mysql_association` | `SpringCloudAppMySQLAssociation` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_app_redis_association` | `SpringCloudAppRedisAssociation` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_build_deployment` | `SpringCloudBuildDeployment` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_build_pack_binding` | `SpringCloudBuildPackBinding` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_builder` | `SpringCloudBuilder` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_certificate` | `SpringCloudCertificate` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_configuration_service` | `SpringCloudConfigurationService` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_container_deployment` | `SpringCloudContainerDeployment` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_custom_domain` | `SpringCloudCustomDomain` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_customized_accelerator` | `SpringCloudCustomizedAccelerator` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_dev_tool_portal` | `SpringCloudDevToolPortal` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_gateway` | `SpringCloudGateway` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_gateway_custom_domain` | `SpringCloudGatewayCustomDomain` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_spring_cloud_java_deployment` | `SpringCloudJavaDeployment` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_service` | `SpringCloudService` | templated | `name` | yes | low | none |
| `azurerm_spring_cloud_storage` | `SpringCloudStorage` | templated | `name` | yes | low | none |
