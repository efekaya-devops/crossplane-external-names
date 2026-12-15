# redshiftserverless (AWS)

API groups: `redshiftserverless.aws.upbound.io` (cluster-scoped), `redshiftserverless.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_redshiftserverless_endpoint_access` | `EndpointAccess` | parameter | `endpoint_name` |  | yes | low | none |
| `aws_redshiftserverless_namespace` | `RedshiftServerlessNamespace` | parameter | `namespace_name` |  | yes | low | none |
| `aws_redshiftserverless_resource_policy` | `ResourcePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_redshiftserverless_snapshot` | `Snapshot` | parameter | `snapshot_name` |  | yes | low | none |
| `aws_redshiftserverless_usage_limit` | `UsageLimit` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_redshiftserverless_workgroup` | `Workgroup` | parameter | `workgroup_name` |  | yes | low | none |
