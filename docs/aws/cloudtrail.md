# cloudtrail (AWS)

API groups: `cloudtrail.aws.m.upbound.io` (cluster-scoped), `cloudtrail.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_cloudtrail` | `Trail` | templated | `name` | yes | low | none |
| `aws_cloudtrail_event_data_store` | `EventDataStore` | provider-generated | cloud-generated ID | no | high | none |
