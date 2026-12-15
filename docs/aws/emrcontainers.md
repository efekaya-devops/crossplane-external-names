# emrcontainers (AWS)

API groups: `emrcontainers.aws.upbound.io` (cluster-scoped), `emrcontainers.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_emrcontainers_virtual_cluster` | `VirtualCluster` | provider-generated | cloud-generated ID |  | no | high | none |
