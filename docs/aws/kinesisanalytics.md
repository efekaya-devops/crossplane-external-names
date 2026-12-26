# kinesisanalytics (AWS)

API groups: `kinesisanalytics.aws.upbound.io` (cluster-scoped), `kinesisanalytics.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_kinesis_analytics_application` | `Application` | templated | `name` | `arn:{partition}:kinesisanalytics:{region}:{accountId}:application/{name}` | yes | low | none |
