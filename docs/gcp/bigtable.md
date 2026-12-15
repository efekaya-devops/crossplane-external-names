# bigtable (GCP)

API groups: `bigtable.gcp.upbound.io` (cluster-scoped), `bigtable.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_bigtable_app_profile` | `AppProfile` | templated | `app_profile_id` | `projects/{project}/instances/{instance}/appProfiles/{name}` | yes | low | none |
| `google_bigtable_gc_policy` | `GarbageCollectionPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigtable_instance` | `Instance` | templated | `name` | `projects/{project}/instances/{name}` | yes | low | none |
| `google_bigtable_instance_iam_binding` | `InstanceIAMBinding` | templated | - | `projects/{project}/instances/{instance} {role}` | no | low | none |
| `google_bigtable_instance_iam_member` | `InstanceIAMMember` | templated | - | `projects/{project}/instances/{instance} {role} {member}` | no | low | none |
| `google_bigtable_instance_iam_policy` | `InstanceIAMPolicy` | templated | - | `projects/{project}/instances/{instance}` | no | low | none |
| `google_bigtable_table` | `Table` | templated | `name` | `projects/{project}/instances/{instance_name}/tables/{name}` | yes | low | none |
| `google_bigtable_table_iam_binding` | `TableIAMBinding` | templated | - | `projects/{project}/tables/{table} {role}` | no | low | none |
| `google_bigtable_table_iam_member` | `TableIAMMember` | templated | - | `projects/{project}/tables/{table} {role} {member}` | no | low | none |
| `google_bigtable_table_iam_policy` | `TableIAMPolicy` | templated | - | `projects/{project}/instances/{table}` | no | low | none |
