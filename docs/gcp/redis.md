# redis (GCP)

API groups: `redis.gcp.m.upbound.io` (cluster-scoped), `redis.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_redis_cluster` | `Cluster` | templated | `name` | yes | low | none |
| `google_redis_cluster_user_created_connections` | `ClusterUserCreatedConnections` | templated | `name` | yes | low | none |
| `google_redis_instance` | `Instance` | templated | `name` | yes | low | none |
