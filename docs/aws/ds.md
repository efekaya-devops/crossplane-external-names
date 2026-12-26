# ds (AWS)

API groups: `ds.aws.upbound.io` (cluster-scoped), `ds.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_directory_service_conditional_forwarder` | `ConditionalForwarder` | templated | - | `{directory_id}:{remote_domain_name}` | no | low | none |
| `aws_directory_service_directory` | `Directory` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_directory_service_shared_directory` | `SharedDirectory` | provider-generated | cloud-generated ID |  | no | high | none |
