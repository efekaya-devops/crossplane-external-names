# transfer (AWS)

API groups: `transfer.aws.m.upbound.io` (cluster-scoped), `transfer.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_transfer_connector` | `Connector` | provider-generated | cloud-generated ID | no | high | none |
| `aws_transfer_server` | `Server` | provider-generated | cloud-generated ID | no | high | none |
| `aws_transfer_ssh_key` | `SSHKey` | provider-generated | cloud-generated ID | no | high | none |
| `aws_transfer_tag` | `Tag` | provider-generated | cloud-generated ID | no | high | none |
| `aws_transfer_user` | `User` | custom (base: parameter) | `user_name` | no | medium | none |
| `aws_transfer_workflow` | `Workflow` | provider-generated | cloud-generated ID | no | high | none |
