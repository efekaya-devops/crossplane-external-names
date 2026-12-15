# security (Azure)

API groups: `security.azure.m.upbound.io` (cluster-scoped), `security.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_advanced_threat_protection` | `AdvancedThreatProtection` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_iot_security_device_group` | `IOTSecurityDeviceGroup` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_iot_security_solution` | `IOTSecuritySolution` | templated | - | yes | low | none |
| `azurerm_security_center_assessment` | `SecurityCenterAssessment` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_security_center_assessment_policy` | `SecurityCenterAssessmentPolicy` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_security_center_contact` | `SecurityCenterContact` | templated | - | no | low | none |
| `azurerm_security_center_server_vulnerability_assessment_virtual_machine` | `SecurityCenterServerVulnerabilityAssessmentVirtualMachine` | templated | - | no | low | none |
| `azurerm_security_center_setting` | `SecurityCenterSetting` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_security_center_storage_defender` | `StorageDefender` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_security_center_subscription_pricing` | `SecurityCenterSubscriptionPricing` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_security_center_workspace` | `SecurityCenterWorkspace` | templated | - | no | low | none |
