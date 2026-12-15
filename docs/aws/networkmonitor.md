# networkmonitor (AWS)

API groups: `networkmonitor.aws.m.upbound.io` (cluster-scoped), `networkmonitor.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_networkmonitor_monitor` | `Monitor` | parameter | `monitor_name` | yes | low | none |
| `aws_networkmonitor_probe` | `Probe` | custom (base: provider-generated) | - | no | medium | none |
