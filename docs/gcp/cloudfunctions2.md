# cloudfunctions2 (GCP)

API groups: `cloudfunctions2.gcp.upbound.io` (cluster-scoped), `cloudfunctions2.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_cloudfunctions2_function` | `Function` | templated | `name` | `projects/{project}/locations/{location}/functions/{name}` | yes | low | none |
