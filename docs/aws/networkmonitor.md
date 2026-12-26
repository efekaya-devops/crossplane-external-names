# networkmonitor (AWS)

API groups: `networkmonitor.aws.upbound.io` (cluster-scoped), `networkmonitor.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_networkmonitor_monitor` | `Monitor` | parameter | `monitor_name` |  | yes | low | none |
| `aws_networkmonitor_probe` | `Probe` | custom (base: provider-generated) | - |  | no | medium | none |
