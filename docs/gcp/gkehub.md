# gkehub (GCP)

API groups: `gkehub.gcp.m.upbound.io` (cluster-scoped), `gkehub.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_gke_hub_membership` | `Membership` | templated | `membership_id` | yes | low | none |
| `google_gke_hub_membership_iam_member` | `MembershipIAMMember` | provider-generated | cloud-generated ID | no | high | none |
