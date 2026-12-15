# modelarmor (GCP)

API groups: `modelarmor.gcp.upbound.io` (cluster-scoped), `modelarmor.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_model_armor_floorsetting` | `FloorSetting` | templated | - | `{parent}/locations/{location}/floorSetting` | no | low | none |
| `google_model_armor_template` | `Template` | templated | `template_id` | `projects/{project}/locations/{location}/templates/{name}` | yes | low | none |
