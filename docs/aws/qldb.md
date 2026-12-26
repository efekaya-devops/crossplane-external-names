# qldb (AWS)

API groups: `qldb.aws.upbound.io` (cluster-scoped), `qldb.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_qldb_ledger` | `Ledger` | name | `name` |  | yes | low | none |
| `aws_qldb_stream` | `Stream` | provider-generated | cloud-generated ID |  | no | high | none |
