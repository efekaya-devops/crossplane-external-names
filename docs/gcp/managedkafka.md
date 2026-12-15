# managedkafka (GCP)

API groups: `managedkafka.gcp.upbound.io` (cluster-scoped), `managedkafka.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_managed_kafka_acl` | `ACL` | custom (base: templated) | - |  | no | medium | none |
| `google_managed_kafka_cluster` | `Cluster` | templated | `cluster_id` | `projects/{project}/locations/{location}/clusters/{name}` | yes | low | none |
| `google_managed_kafka_connect_cluster` | `ConnectCluster` | templated | `connect_cluster_id` | `projects/{project}/locations/{location}/connectClusters/{name}` | yes | low | none |
| `google_managed_kafka_connector` | `Connector` | templated | `connector_id` | `projects/{project}/locations/{location}/connectClusters/{connect_cluster}/connectors/{name}` | yes | low | none |
| `google_managed_kafka_topic` | `Topic` | templated | `topic_id` | `projects/{project}/locations/{location}/clusters/{cluster}/topics/{name}` | yes | low | none |
