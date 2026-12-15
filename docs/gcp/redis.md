# redis (GCP)

API groups: `redis.gcp.upbound.io` (cluster-scoped), `redis.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_redis_cluster` | `Cluster` | templated | `name` | `projects/{project}/locations/{region}/clusters/{name}` | yes | low | none |
| `google_redis_cluster_user_created_connections` | `ClusterUserCreatedConnections` | templated | `name` | `projects/{project}/locations/{region}/clusters/{name}` | yes | low | none |
| `google_redis_instance` | `Instance` | templated | `name` | `projects/{project}/locations/{region}/instances/{name}` | yes | low | none |
