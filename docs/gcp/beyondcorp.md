# beyondcorp (GCP)

API groups: `beyondcorp.gcp.upbound.io` (cluster-scoped), `beyondcorp.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_beyondcorp_app_connection` | `AppConnection` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_beyondcorp_app_connector` | `AppConnector` | templated | `name` | `projects/{project}/locations/{region}/appConnectors/{name}` | yes | low | none |
| `google_beyondcorp_app_gateway` | `AppGateway` | templated | `name` | `projects/{project}/locations/{region}/appGateways/{name}` | yes | low | none |
