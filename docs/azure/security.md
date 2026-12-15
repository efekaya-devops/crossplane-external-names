# security (Azure)

API groups: `security.azure.upbound.io` (cluster-scoped), `security.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_advanced_threat_protection` | `AdvancedThreatProtection` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_iot_security_device_group` | `IOTSecurityDeviceGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_iot_security_solution` | `IOTSecuritySolution` | templated | - | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Security/iotSecuritySolutions/{name}` | yes | low | none |
| `azurerm_security_center_assessment` | `SecurityCenterAssessment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_security_center_assessment_policy` | `SecurityCenterAssessmentPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_security_center_contact` | `SecurityCenterContact` | templated | - | `/subscriptions/{subscriptionId}/providers/Microsoft.Security/securityContacts/default1` | no | low | none |
| `azurerm_security_center_server_vulnerability_assessment_virtual_machine` | `SecurityCenterServerVulnerabilityAssessmentVirtualMachine` | templated | - | `{virtual_machine_id}/providers/Microsoft.Security/serverVulnerabilityAssessments/Default` | no | low | none |
| `azurerm_security_center_setting` | `SecurityCenterSetting` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_security_center_storage_defender` | `StorageDefender` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_security_center_subscription_pricing` | `SecurityCenterSubscriptionPricing` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_security_center_workspace` | `SecurityCenterWorkspace` | templated | - | `/subscriptions/{subscriptionId}/providers/Microsoft.Security/workspaceSettings/default` | no | low | none |
