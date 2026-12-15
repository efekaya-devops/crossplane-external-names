# tags (GCP)

API groups: `tags.gcp.upbound.io` (cluster-scoped), `tags.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_tags_location_tag_binding` | `LocationTagBinding` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_tags_tag_binding` | `TagBinding` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_tags_tag_key` | `TagKey` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_tags_tag_value` | `TagValue` | provider-generated | cloud-generated ID |  | no | high | none |
