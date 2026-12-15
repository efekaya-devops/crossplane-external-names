# managedkafka (GCP)

API groups: `managedkafka.gcp.m.upbound.io` (cluster-scoped), `managedkafka.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_managed_kafka_acl` | `ACL` | custom (base: templated) | - | no | medium | none |
| `google_managed_kafka_cluster` | `Cluster` | templated | `cluster_id` | yes | low | none |
| `google_managed_kafka_connect_cluster` | `ConnectCluster` | templated | `connect_cluster_id` | yes | low | none |
| `google_managed_kafka_connector` | `Connector` | templated | `connector_id` | yes | low | none |
| `google_managed_kafka_topic` | `Topic` | templated | `topic_id` | yes | low | none |
