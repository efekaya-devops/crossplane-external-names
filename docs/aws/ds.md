# ds (AWS)

API groups: `ds.aws.m.upbound.io` (cluster-scoped), `ds.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_directory_service_conditional_forwarder` | `ConditionalForwarder` | templated | - | no | low | none |
| `aws_directory_service_directory` | `Directory` | provider-generated | cloud-generated ID | no | high | none |
| `aws_directory_service_shared_directory` | `SharedDirectory` | provider-generated | cloud-generated ID | no | high | none |
