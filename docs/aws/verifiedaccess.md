# verifiedaccess (AWS)

API groups: `verifiedaccess.aws.upbound.io` (cluster-scoped), `verifiedaccess.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_verifiedaccess_endpoint` | `Endpoint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_verifiedaccess_group` | `Group` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_verifiedaccess_instance` | `Instance` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_verifiedaccess_instance_logging_configuration` | `InstanceLoggingConfiguration` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_verifiedaccess_instance_trust_provider_attachment` | `InstanceTrustProviderAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_verifiedaccess_trust_provider` | `TrustProvider` | provider-generated | cloud-generated ID |  | no | high | none |
