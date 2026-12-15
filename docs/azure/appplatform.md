# appplatform (Azure)

API groups: `appplatform.azure.upbound.io` (cluster-scoped), `appplatform.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_spring_cloud_accelerator` | `SpringCloudAccelerator` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_active_deployment` | `SpringCloudActiveDeployment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_api_portal` | `SpringCloudAPIPortal` | templated | `name` | `{spring_cloud_service_id}/apiPortals/{name}` | yes | low | none |
| `azurerm_spring_cloud_api_portal_custom_domain` | `SpringCloudAPIPortalCustomDomain` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_app` | `SpringCloudApp` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AppPlatform/spring/{service_name}/apps/{name}` | yes | low | none |
| `azurerm_spring_cloud_app_cosmosdb_association` | `SpringCloudAppCosmosDBAssociation` | templated | `name` | `{spring_cloud_app_id}/bindings/{name}` | yes | low | none |
| `azurerm_spring_cloud_app_mysql_association` | `SpringCloudAppMySQLAssociation` | templated | `name` | `{spring_cloud_app_id}/bindings/{name}` | yes | low | none |
| `azurerm_spring_cloud_app_redis_association` | `SpringCloudAppRedisAssociation` | templated | `name` | `{spring_cloud_app_id}/bindings/{name}` | yes | low | none |
| `azurerm_spring_cloud_build_deployment` | `SpringCloudBuildDeployment` | templated | `name` | `{spring_cloud_app_id}/deployments/{name}` | yes | low | none |
| `azurerm_spring_cloud_build_pack_binding` | `SpringCloudBuildPackBinding` | templated | `name` | `{spring_cloud_builder_id}/buildPackBindings/{name}` | yes | low | none |
| `azurerm_spring_cloud_builder` | `SpringCloudBuilder` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_certificate` | `SpringCloudCertificate` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AppPlatform/spring/{service_name}/certificates/{name}` | yes | low | none |
| `azurerm_spring_cloud_configuration_service` | `SpringCloudConfigurationService` | templated | `name` | `{spring_cloud_service_id}/configurationServices/{name}` | yes | low | none |
| `azurerm_spring_cloud_container_deployment` | `SpringCloudContainerDeployment` | templated | `name` | `{spring_cloud_app_id}/deployments/{name}` | yes | low | none |
| `azurerm_spring_cloud_custom_domain` | `SpringCloudCustomDomain` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_customized_accelerator` | `SpringCloudCustomizedAccelerator` | templated | `name` | `{spring_cloud_accelerator_id}/customizedAccelerators/{name}` | yes | low | none |
| `azurerm_spring_cloud_dev_tool_portal` | `SpringCloudDevToolPortal` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_gateway` | `SpringCloudGateway` | templated | `name` | `{spring_cloud_service_id}/gateways/{name}` | yes | low | none |
| `azurerm_spring_cloud_gateway_custom_domain` | `SpringCloudGatewayCustomDomain` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_spring_cloud_java_deployment` | `SpringCloudJavaDeployment` | templated | `name` | `{spring_cloud_app_id}/deployments/{name}` | yes | low | none |
| `azurerm_spring_cloud_service` | `SpringCloudService` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.AppPlatform/spring/{name}` | yes | low | none |
| `azurerm_spring_cloud_storage` | `SpringCloudStorage` | templated | `name` | `{spring_cloud_service_id}/storages/{name}` | yes | low | none |
