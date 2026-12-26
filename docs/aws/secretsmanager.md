# secretsmanager (AWS)

API groups: `secretsmanager.aws.upbound.io` (cluster-scoped), `secretsmanager.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_secretsmanager_secret` | `Secret` | provider-generated | cloud-generated ID |  | no | high | [aws#1565](https://github.com/crossplane-contrib/provider-upjet-aws/issues/1565) closed |
| `aws_secretsmanager_secret_policy` | `SecretPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_secretsmanager_secret_rotation` | `SecretRotation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_secretsmanager_secret_version` | `SecretVersion` | provider-generated | cloud-generated ID |  | no | high | none |
