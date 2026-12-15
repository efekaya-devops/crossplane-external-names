# managedidentity (Azure)

API groups: `managedidentity.azure.m.upbound.io` (cluster-scoped), `managedidentity.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_federated_identity_credential` | `FederatedIdentityCredential` | templated | `name` | yes | low | none |
| `azurerm_user_assigned_identity` | `UserAssignedIdentity` | provider-generated | cloud-generated ID | no | high | [azure#571](https://github.com/crossplane-contrib/provider-upjet-azure/issues/571) closed; [azure#650](https://github.com/crossplane-contrib/provider-upjet-azure/issues/650) closed |
