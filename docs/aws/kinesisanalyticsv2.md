# kinesisanalyticsv2 (AWS)

API groups: `kinesisanalyticsv2.aws.m.upbound.io` (cluster-scoped), `kinesisanalyticsv2.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_kinesisanalyticsv2_application` | `Application` | templated | `name` | yes | low | none |
| `aws_kinesisanalyticsv2_application_snapshot` | `ApplicationSnapshot` | custom (base: parameter) | `snapshot_name` | no | medium | none |
