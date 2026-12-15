# hdinsight (Azure)

API groups: `hdinsight.azure.m.upbound.io` (cluster-scoped), `hdinsight.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_hdinsight_hadoop_cluster` | `HadoopCluster` | templated | `name` | yes | low | none |
| `azurerm_hdinsight_hbase_cluster` | `HBaseCluster` | templated | `name` | yes | low | none |
| `azurerm_hdinsight_interactive_query_cluster` | `InteractiveQueryCluster` | templated | `name` | yes | low | none |
| `azurerm_hdinsight_kafka_cluster` | `KafkaCluster` | templated | `name` | yes | low | none |
| `azurerm_hdinsight_spark_cluster` | `SparkCluster` | templated | `name` | yes | low | none |
