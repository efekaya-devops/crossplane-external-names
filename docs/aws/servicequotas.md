# servicequotas (AWS)

API groups: `servicequotas.aws.upbound.io` (cluster-scoped), `servicequotas.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_servicequotas_service_quota` | `ServiceQuota` | custom (base: provider-generated) | - | `{service_code}/{quota_code}` | no | medium | none |
