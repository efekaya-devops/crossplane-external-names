# codeartifact (AWS)

API groups: `codeartifact.aws.upbound.io` (cluster-scoped), `codeartifact.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_codeartifact_domain` | `Domain` | templated | - | `arn:{partition}:codeartifact:{region}:{accountId}:domain/{name}` | yes | low | none |
| `aws_codeartifact_domain_permissions_policy` | `DomainPermissionsPolicy` | templated | - | `arn:{partition}:codeartifact:{region}:{accountId}:domain/{domain}` | no | low | none |
| `aws_codeartifact_repository` | `Repository` | templated | - | `arn:{partition}:codeartifact:{region}:{accountId}:repository/{domain}/{name}` | yes | low | none |
| `aws_codeartifact_repository_permissions_policy` | `RepositoryPermissionsPolicy` | templated | - | `arn:{partition}:codeartifact:{region}:{accountId}:repository/{domain}/{repository}` | no | low | none |
