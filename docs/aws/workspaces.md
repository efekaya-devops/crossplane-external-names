# workspaces (AWS)

API groups: `workspaces.aws.upbound.io` (cluster-scoped), `workspaces.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_workspaces_directory` | `Directory` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_workspaces_ip_group` | `IPGroup` | provider-generated | cloud-generated ID |  | no | high | none |
