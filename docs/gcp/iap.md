# iap (GCP)

API groups: `iap.gcp.upbound.io` (cluster-scoped), `iap.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_iap_app_engine_service_iam_member` | `AppEngineServiceIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_iap_app_engine_version_iam_member` | `AppEngineVersionIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_iap_tunnel_iam_member` | `TunnelIAMMember` | templated | - | `/projects/{project}/iap_web {role} {member}` | no | low | none |
| `google_iap_web_backend_service_iam_member` | `WebBackendServiceIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_iap_web_iam_member` | `WebIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_iap_web_type_app_engine_iam_member` | `WebTypeAppEngineIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_iap_web_type_compute_iam_member` | `WebTypeComputeIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
