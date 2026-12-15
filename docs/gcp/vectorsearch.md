# vectorsearch (GCP)

API groups: `vectorsearch.gcp.upbound.io` (cluster-scoped), `vectorsearch.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_vector_search_collection` | `Collection` | templated | `collection_id` | `projects/{project}/locations/{location}/collections/{name}` | yes | low | none |
| `google_vector_search_index` | `Index` | templated | `index_id` | `projects/{project}/locations/{location}/collections/{collection_id}/indexes/{name}` | yes | low | none |
