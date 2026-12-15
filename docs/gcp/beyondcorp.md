# beyondcorp (GCP)

API groups: `beyondcorp.gcp.m.upbound.io` (cluster-scoped), `beyondcorp.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_beyondcorp_app_connection` | `AppConnection` | provider-generated | cloud-generated ID | no | high | none |
| `google_beyondcorp_app_connector` | `AppConnector` | templated | `name` | yes | low | none |
| `google_beyondcorp_app_gateway` | `AppGateway` | templated | `name` | yes | low | none |
