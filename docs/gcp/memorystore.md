# memorystore (GCP)

API groups: `memorystore.gcp.m.upbound.io` (cluster-scoped), `memorystore.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_memorystore_instance` | `Instance` | templated | `instance_id` | yes | low | none |
| `google_memorystore_instance_desired_user_created_endpoints` | `InstanceDesiredUserCreatedEndpoints` | templated | `name` | yes | low | none |
