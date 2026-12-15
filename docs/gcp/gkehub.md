# gkehub (GCP)

API groups: `gkehub.gcp.upbound.io` (cluster-scoped), `gkehub.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_gke_hub_membership` | `Membership` | templated | `membership_id` | `projects/{project}/locations/{location}/memberships/{name}` | yes | low | none |
| `google_gke_hub_membership_iam_member` | `MembershipIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
