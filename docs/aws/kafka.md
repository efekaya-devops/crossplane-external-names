# kafka (AWS)

API groups: `kafka.aws.m.upbound.io` (cluster-scoped), `kafka.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_msk_cluster` | `Cluster` | provider-generated | cloud-generated ID | no | high | none |
| `aws_msk_cluster_policy` | `ClusterPolicy` | templated | - | no | low | none |
| `aws_msk_configuration` | `Configuration` | provider-generated | cloud-generated ID | no | high | none |
| `aws_msk_replicator` | `Replicator` | provider-generated | cloud-generated ID | no | high | none |
| `aws_msk_scram_secret_association` | `ScramSecretAssociation` | provider-generated | cloud-generated ID | no | high | none |
| `aws_msk_serverless_cluster` | `ServerlessCluster` | provider-generated | cloud-generated ID | no | high | none |
| `aws_msk_single_scram_secret_association` | `SingleScramSecretAssociation` | templated | - | no | low | none |
| `aws_msk_vpc_connection` | `VPCConnection` | provider-generated | cloud-generated ID | no | high | none |
