# cloudidentity (GCP)

API groups: `cloudidentity.gcp.upbound.io` (cluster-scoped), `cloudidentity.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloud_identity_group` | `Group` | custom (base: provider-generated) | - |  | no | medium | none |
| `google_cloud_identity_group_membership` | `GroupMembership` | custom (base: provider-generated) | - |  | no | medium | none |
