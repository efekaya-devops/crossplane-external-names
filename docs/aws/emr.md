# emr (AWS)

API groups: `emr.aws.upbound.io` (cluster-scoped), `emr.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_emr_security_configuration` | `SecurityConfiguration` | name | `name` |  | yes | low | none |
