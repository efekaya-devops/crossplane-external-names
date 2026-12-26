# dlm (AWS)

API groups: `dlm.aws.upbound.io` (cluster-scoped), `dlm.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_dlm_lifecycle_policy` | `LifecyclePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
