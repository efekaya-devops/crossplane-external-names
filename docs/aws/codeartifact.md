# codeartifact (AWS)

API groups: `codeartifact.aws.m.upbound.io` (cluster-scoped), `codeartifact.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_codeartifact_domain` | `Domain` | templated | - | yes | low | none |
| `aws_codeartifact_domain_permissions_policy` | `DomainPermissionsPolicy` | templated | - | no | low | none |
| `aws_codeartifact_repository` | `Repository` | templated | - | yes | low | none |
| `aws_codeartifact_repository_permissions_policy` | `RepositoryPermissionsPolicy` | templated | - | no | low | none |
