# hdinsight (Azure)

API groups: `hdinsight.azure.upbound.io` (cluster-scoped), `hdinsight.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_hdinsight_hadoop_cluster` | `HadoopCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HDInsight/clusters/{name}` | yes | low | none |
| `azurerm_hdinsight_hbase_cluster` | `HBaseCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HDInsight/clusters/{name}` | yes | low | none |
| `azurerm_hdinsight_interactive_query_cluster` | `InteractiveQueryCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HDInsight/clusters/{name}` | yes | low | none |
| `azurerm_hdinsight_kafka_cluster` | `KafkaCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HDInsight/clusters/{name}` | yes | low | none |
| `azurerm_hdinsight_spark_cluster` | `SparkCluster` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HDInsight/clusters/{name}` | yes | low | none |
