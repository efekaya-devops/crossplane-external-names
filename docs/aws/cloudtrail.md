# cloudtrail (AWS)

API groups: `cloudtrail.aws.upbound.io` (cluster-scoped), `cloudtrail.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_cloudtrail` | `Trail` | templated | `name` | `arn:{partition}:cloudtrail:{region}:{accountId}:trail/{name}` | yes | low | none |
| `aws_cloudtrail_event_data_store` | `EventDataStore` | provider-generated | cloud-generated ID |  | no | high | none |
