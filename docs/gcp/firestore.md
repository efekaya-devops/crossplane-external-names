# firestore (GCP)

API groups: `firestore.gcp.upbound.io` (cluster-scoped), `firestore.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_firestore_database` | `Database` | templated | `name` | `projects/{project}/databases/{name}` | yes | low | none |
| `google_firestore_field` | `Field` | templated | `field` | `projects/{project}/databases/{database}/collectionGroups/{collection}/fields/{name}` | yes | low | none |
| `google_firestore_index` | `Index` | provider-generated | cloud-generated ID |  | no | high | none |
