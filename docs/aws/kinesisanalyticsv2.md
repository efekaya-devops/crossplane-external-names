# kinesisanalyticsv2 (AWS)

API groups: `kinesisanalyticsv2.aws.upbound.io` (cluster-scoped), `kinesisanalyticsv2.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_kinesisanalyticsv2_application` | `Application` | templated | `name` | `arn:{partition}:kinesisanalytics:{region}:{accountId}:application/{name}` | yes | low | none |
| `aws_kinesisanalyticsv2_application_snapshot` | `ApplicationSnapshot` | custom (base: parameter) | `snapshot_name` | `{application_name}/{name}` | yes | medium | none |
