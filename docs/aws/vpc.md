# vpc (AWS)

API groups: `vpc.aws.upbound.io` (cluster-scoped), `vpc.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_vpc_network_performance_metric_subscription` | `NetworkPerformanceMetricSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
