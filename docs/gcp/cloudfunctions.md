# cloudfunctions (GCP)

API groups: `cloudfunctions.gcp.m.upbound.io` (cluster-scoped), `cloudfunctions.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_cloudfunctions_function` | `Function` | templated | `name` | yes | low | none |
| `google_cloudfunctions_function_iam_member` | `FunctionIAMMember` | provider-generated | cloud-generated ID | no | high | none |
