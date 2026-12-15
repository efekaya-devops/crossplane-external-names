# managedidentity (Azure)

API groups: `managedidentity.azure.upbound.io` (cluster-scoped), `managedidentity.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_federated_identity_credential` | `FederatedIdentityCredential` | templated | `name` | `{user_assigned_identity_id}/federatedIdentityCredentials/{name}` | yes | low | none |
| `azurerm_user_assigned_identity` | `UserAssignedIdentity` | provider-generated | cloud-generated ID |  | no | high | [azure#571](https://github.com/crossplane-contrib/provider-upjet-azure/issues/571) closed; [azure#650](https://github.com/crossplane-contrib/provider-upjet-azure/issues/650) closed |
