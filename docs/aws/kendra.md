# kendra (AWS)

API groups: `kendra.aws.upbound.io` (cluster-scoped), `kendra.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_kendra_data_source` | `DataSource` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kendra_experience` | `Experience` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kendra_index` | `Index` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kendra_query_suggestions_block_list` | `QuerySuggestionsBlockList` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_kendra_thesaurus` | `Thesaurus` | provider-generated | cloud-generated ID |  | no | high | none |
