# ecrpublic (AWS)

API groups: `ecrpublic.aws.m.upbound.io` (cluster-scoped), `ecrpublic.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_ecrpublic_repository` | `Repository` | parameter | `repository_name` | yes | low | none |
| `aws_ecrpublic_repository_policy` | `RepositoryPolicy` | provider-generated | cloud-generated ID | no | high | none |
