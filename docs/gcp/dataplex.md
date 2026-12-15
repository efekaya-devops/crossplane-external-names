# dataplex (GCP)

API groups: `dataplex.gcp.m.upbound.io` (cluster-scoped), `dataplex.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_dataplex_aspect_type` | `AspectType` | templated | `aspect_type_id` | yes | low | none |
| `google_dataplex_asset` | `Asset` | templated | `name` | yes | low | none |
| `google_dataplex_lake` | `Lake` | templated | `name` | yes | low | none |
| `google_dataplex_lake_iam_policy` | `LakeIAMPolicy` | templated | - | no | low | none |
| `google_dataplex_zone` | `Zone` | templated | `name` | yes | low | none |
