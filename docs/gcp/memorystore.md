# memorystore (GCP)

API groups: `memorystore.gcp.upbound.io` (cluster-scoped), `memorystore.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_memorystore_instance` | `Instance` | templated | `instance_id` | `projects/{project}/locations/{location}/instances/{name}` | yes | low | none |
| `google_memorystore_instance_desired_user_created_endpoints` | `InstanceDesiredUserCreatedEndpoints` | templated | `name` | `projects/{project}/locations/{region}/instances/{name}` | yes | low | none |
