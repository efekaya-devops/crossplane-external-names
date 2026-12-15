# orgpolicy (GCP)

API groups: `orgpolicy.gcp.upbound.io` (cluster-scoped), `orgpolicy.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_org_policy_custom_constraint` | `CustomConstraint` | templated | `name` | `{parent}/customConstraints/{name}` | yes | low | none |
| `google_org_policy_policy` | `Policy` | templated | `name` | `{parent}/policies/{name}` | yes | low | none |
