# bigtable (GCP)

API groups: `bigtable.gcp.m.upbound.io` (cluster-scoped), `bigtable.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_bigtable_app_profile` | `AppProfile` | templated | `app_profile_id` | yes | low | none |
| `google_bigtable_gc_policy` | `GarbageCollectionPolicy` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigtable_instance` | `Instance` | templated | `name` | yes | low | none |
| `google_bigtable_instance_iam_binding` | `InstanceIAMBinding` | templated | - | no | low | none |
| `google_bigtable_instance_iam_member` | `InstanceIAMMember` | templated | - | no | low | none |
| `google_bigtable_instance_iam_policy` | `InstanceIAMPolicy` | templated | - | no | low | none |
| `google_bigtable_table` | `Table` | templated | `name` | yes | low | none |
| `google_bigtable_table_iam_binding` | `TableIAMBinding` | templated | - | no | low | none |
| `google_bigtable_table_iam_member` | `TableIAMMember` | templated | - | no | low | none |
| `google_bigtable_table_iam_policy` | `TableIAMPolicy` | templated | - | no | low | none |
