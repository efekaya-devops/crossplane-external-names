# eks (AWS)

API groups: `eks.aws.m.upbound.io` (cluster-scoped), `eks.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_eks_access_entry` | `AccessEntry` | custom (base: templated) | - | no | medium | none |
| `aws_eks_access_policy_association` | `AccessPolicyAssociation` | custom (base: templated) | - | no | medium | none |
| `aws_eks_addon` | `Addon` | custom (base: provider-generated) | - | no | medium | none |
| `aws_eks_capability` | `Capability` | custom (base: provider-generated) | - | no | medium | none |
| `aws_eks_cluster` | `Cluster` | name | `name` | yes | low | none |
| `aws_eks_fargate_profile` | `FargateProfile` | custom (base: parameter) | `fargate_profile_name` | no | medium | none |
| `aws_eks_identity_provider_config` | `IdentityProviderConfig` | custom | - | no | medium | none |
| `aws_eks_node_group` | `NodeGroup` | templated | `node_group_name` | yes | low | none |
| `aws_eks_pod_identity_association` | `PodIdentityAssociation` | custom (base: provider-generated) | - | no | medium | [aws#1437](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1437) closed; [aws#2199](https://github.com/crossplane-contrib/provider-upjet-aws/issues/2199) open |
