# ecrpublic (AWS)

API groups: `ecrpublic.aws.upbound.io` (cluster-scoped), `ecrpublic.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_ecrpublic_repository` | `Repository` | parameter | `repository_name` |  | yes | low | none |
| `aws_ecrpublic_repository_policy` | `RepositoryPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
