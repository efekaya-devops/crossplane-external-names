# globalaccelerator (AWS)

API groups: `globalaccelerator.aws.m.upbound.io` (cluster-scoped), `globalaccelerator.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_globalaccelerator_accelerator` | `Accelerator` | provider-generated | cloud-generated ID | no | high | none |
| `aws_globalaccelerator_endpoint_group` | `EndpointGroup` | provider-generated | cloud-generated ID | no | high | none |
| `aws_globalaccelerator_listener` | `Listener` | provider-generated | cloud-generated ID | no | high | none |
