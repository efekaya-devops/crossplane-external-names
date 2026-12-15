# elasticsearch (AWS)

API groups: `elasticsearch.aws.upbound.io` (cluster-scoped), `elasticsearch.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_elasticsearch_domain` | `Domain` | templated | `domain_name` | `arn:{partition}:es:{region}:{accountId}:domain/{name}` | yes | low | none |
| `aws_elasticsearch_domain_policy` | `DomainPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_elasticsearch_domain_saml_options` | `DomainSAMLOptions` | parameter | `domain_name` |  | yes | low | none |
