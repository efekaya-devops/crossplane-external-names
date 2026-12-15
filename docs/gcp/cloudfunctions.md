# cloudfunctions (GCP)

API groups: `cloudfunctions.gcp.upbound.io` (cluster-scoped), `cloudfunctions.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloudfunctions_function` | `Function` | templated | `name` | `{project}/{region}/{name}` | yes | low | none |
| `google_cloudfunctions_function_iam_member` | `FunctionIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
