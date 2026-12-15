# datacatalog (GCP)

API groups: `datacatalog.gcp.m.upbound.io` (cluster-scoped), `datacatalog.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_data_catalog_entry` | `Entry` | provider-generated | cloud-generated ID | no | high | none |
| `google_data_catalog_entry_group` | `EntryGroup` | provider-generated | cloud-generated ID | no | high | none |
| `google_data_catalog_policy_tag` | `PolicyTag` | provider-generated | cloud-generated ID | no | high | none |
| `google_data_catalog_tag` | `Tag` | provider-generated | cloud-generated ID | no | high | none |
| `google_data_catalog_tag_template` | `TagTemplate` | templated | `tag_template_id` | yes | low | none |
| `google_data_catalog_taxonomy` | `Taxonomy` | provider-generated | cloud-generated ID | no | high | none |
