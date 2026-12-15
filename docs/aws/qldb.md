# qldb (AWS)

API groups: `qldb.aws.m.upbound.io` (cluster-scoped), `qldb.aws.upbound.io` (cluster-scoped). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `aws_qldb_ledger` | `Ledger` | name | `name` | yes | low | none |
| `aws_qldb_stream` | `Stream` | provider-generated | cloud-generated ID | no | high | none |
