# orgpolicy (GCP)

API groups: `orgpolicy.gcp.m.upbound.io` (cluster-scoped), `orgpolicy.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_org_policy_custom_constraint` | `CustomConstraint` | templated | `name` | yes | low | none |
| `google_org_policy_policy` | `Policy` | templated | `name` | yes | low | none |
