# modelarmor (GCP)

API groups: `modelarmor.gcp.m.upbound.io` (cluster-scoped), `modelarmor.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_model_armor_floorsetting` | `FloorSetting` | templated | - | no | low | none |
| `google_model_armor_template` | `Template` | templated | `template_id` | yes | low | none |
