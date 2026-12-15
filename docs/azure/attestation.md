# attestation (Azure)

API groups: `attestation.azure.upbound.io` (cluster-scoped), `attestation.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_attestation_provider` | `Provider` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.Attestation/attestationProviders/{name}` | yes | low | none |
