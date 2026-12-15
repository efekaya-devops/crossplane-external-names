# dataplex (GCP)

API groups: `dataplex.gcp.upbound.io` (cluster-scoped), `dataplex.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_dataplex_aspect_type` | `AspectType` | templated | `aspect_type_id` | `projects/{project}/locations/{location}/aspectTypes/{name}` | yes | low | none |
| `google_dataplex_asset` | `Asset` | templated | `name` | `projects/{project}/locations/{location}/lakes/{lake}/zones/{dataplex_zone}/assets/{name}` | yes | low | none |
| `google_dataplex_lake` | `Lake` | templated | `name` | `projects/{project}/locations/{location}/lakes/{name}` | yes | low | none |
| `google_dataplex_lake_iam_policy` | `LakeIAMPolicy` | templated | - | `projects/{project}/locations/{location}/lakes/{lake}` | no | low | none |
| `google_dataplex_zone` | `Zone` | templated | `name` | `projects/{project}/locations/{location}/lakes/{lake}/zones/{name}` | yes | low | none |
