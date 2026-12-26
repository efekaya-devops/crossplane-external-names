# ce (AWS)

API groups: `ce.aws.upbound.io` (cluster-scoped), `ce.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ce_anomaly_monitor` | `AnomalyMonitor` | provider-generated | cloud-generated ID |  | no | high | none |
