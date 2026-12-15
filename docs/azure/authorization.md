# authorization (Azure)

API groups: `authorization.azure.upbound.io` (cluster-scoped), `authorization.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_kubernetes_cluster_trusted_access_role_binding` | `TrustedAccessRoleBinding` | templated | `name` | `{kubernetes_cluster_id}/trustedAccessRoleBindings/{name}` | yes | low | none |
| `azurerm_management_group_policy_assignment` | `ManagementGroupPolicyAssignment` | templated | `name` | `{management_group_id}/providers/Microsoft.Authorization/policyAssignments/{name}` | yes | low | none |
| `azurerm_management_group_policy_exemption` | `ManagementGroupPolicyExemption` | templated | `name` | `{management_group_id}/providers/Microsoft.Authorization/policyExemptions/{name}` | yes | low | none |
| `azurerm_management_group_policy_set_definition` | `ManagementGroupPolicySetDefinition` | templated | `name` | `{management_group_id}/providers/Microsoft.Authorization/policySetDefinitions/{name}` | yes | low | none |
| `azurerm_management_lock` | `ManagementLock` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_pim_active_role_assignment` | `PimActiveRoleAssignment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_pim_eligible_role_assignment` | `PimEligibleRoleAssignment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_policy_definition` | `PolicyDefinition` | custom | - |  | no | medium | none |
| `azurerm_policy_set_definition` | `PolicySetDefinition` | custom | - |  | no | medium | none |
| `azurerm_resource_group_policy_assignment` | `ResourceGroupPolicyAssignment` | templated | `name` | `{resource_group_id}/providers/Microsoft.Authorization/policyAssignments/{name}` | yes | low | none |
| `azurerm_resource_group_policy_exemption` | `ResourceGroupPolicyExemption` | templated | `name` | `{resource_group_id}/providers/Microsoft.Authorization/policyExemptions/{name}` | yes | low | none |
| `azurerm_resource_policy_assignment` | `ResourcePolicyAssignment` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_resource_policy_exemption` | `ResourcePolicyExemption` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_role_assignment` | `RoleAssignment` | provider-generated | cloud-generated ID |  | no | high | [azure#685](https://github.com/crossplane-contrib/provider-upjet-azure/issues/685) closed; [azure#943](https://github.com/crossplane-contrib/provider-upjet-azure/issues/943) closed |
| `azurerm_role_definition` | `RoleDefinition` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_role_management_policy` | `RoleManagementPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `azurerm_subscription_policy_assignment` | `SubscriptionPolicyAssignment` | templated | `name` | `/subscriptions/{subscriptionId}/providers/Microsoft.Authorization/policyAssignments/{name}` | yes | low | none |
| `azurerm_subscription_policy_exemption` | `SubscriptionPolicyExemption` | templated | `name` | `/subscriptions/{subscriptionId}/providers/Microsoft.Authorization/policyExemptions/{name}` | yes | low | none |
