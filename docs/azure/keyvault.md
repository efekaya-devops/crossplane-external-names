# keyvault (Azure)

API groups: `keyvault.azure.upbound.io` (cluster-scoped), `keyvault.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_key_vault` | `Vault` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.KeyVault/vaults/{name}` | yes | low | none |
| `azurerm_key_vault_access_policy` | `AccessPolicy` | custom (base: provider-generated) | - |  | no | medium | none |
| `azurerm_key_vault_certificate` | `Certificate` | custom (base: provider-generated) | - |  | no | medium | none |
| `azurerm_key_vault_certificate_contacts` | `CertificateContacts` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_key_vault_certificate_issuer` | `CertificateIssuer` | custom (base: name) | - |  | no | medium | none |
| `azurerm_key_vault_key` | `Key` | custom (base: provider-generated) | - |  | no | medium | [azure#1342](https://github.com/crossplane-contrib/provider-upjet-azure/issues/1342) open |
| `azurerm_key_vault_managed_hardware_security_module` | `ManagedHardwareSecurityModule` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.KeyVault/managedHSMs/{name}` | yes | low | none |
| `azurerm_key_vault_managed_hardware_security_module_key` | `ManagedHardwareSecurityModuleKey` | custom (base: name) | - |  | no | medium | none |
| `azurerm_key_vault_managed_hardware_security_module_key_rotation_policy` | `ManagedHardwareSecurityModuleKeyRotationPolicy` | templated | - | `{managed_hsm_key_id}` | no | low | none |
| `azurerm_key_vault_managed_hardware_security_module_role_assignment` | `ManagedHardwareSecurityModuleRoleAssignment` | custom (base: name) | - |  | no | medium | none |
| `azurerm_key_vault_managed_hardware_security_module_role_definition` | `ManagedHardwareSecurityModuleRoleDefinition` | custom (base: name) | - |  | no | medium | none |
| `azurerm_key_vault_managed_storage_account` | `ManagedStorageAccount` | custom (base: name) | - |  | no | medium | none |
| `azurerm_key_vault_managed_storage_account_sas_token_definition` | `ManagedStorageAccountSASTokenDefinition` | templated | `name` | `{managed_storage_account_id}/sas/{name}` | yes | low | none |
| `azurerm_key_vault_secret` | `Secret` | custom (base: provider-generated) | - |  | no | medium | none |
