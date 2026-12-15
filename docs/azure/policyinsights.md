# policyinsights (Azure)

API groups: `policyinsights.azure.m.upbound.io` (cluster-scoped), `policyinsights.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_resource_policy_remediation` | `ResourcePolicyRemediation` | provider-generated | cloud-generated ID | no | high | none |
| `azurerm_subscription_policy_remediation` | `SubscriptionPolicyRemediation` | templated | `name` | yes | low | none |
