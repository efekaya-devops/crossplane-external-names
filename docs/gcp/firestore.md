# firestore (GCP)

API groups: `firestore.gcp.m.upbound.io` (cluster-scoped), `firestore.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_firestore_database` | `Database` | templated | `name` | yes | low | none |
| `google_firestore_field` | `Field` | templated | `field` | yes | low | none |
| `google_firestore_index` | `Index` | provider-generated | cloud-generated ID | no | high | none |
