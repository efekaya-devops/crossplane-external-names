# workspaces (AWS)

API groups: `workspaces.aws.m.upbound.io` (cluster-scoped), `workspaces.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_workspaces_directory` | `Directory` | provider-generated | cloud-generated ID | no | high | none |
| `aws_workspaces_ip_group` | `IPGroup` | provider-generated | cloud-generated ID | no | high | none |
