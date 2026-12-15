# networkconnectivity (GCP)

API groups: `networkconnectivity.gcp.m.upbound.io` (cluster-scoped), `networkconnectivity.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_network_connectivity_group` | `Group` | templated | `name` | yes | low | none |
| `google_network_connectivity_hub` | `Hub` | provider-generated | cloud-generated ID | no | high | none |
| `google_network_connectivity_internal_range` | `InternalRange` | templated | `name` | yes | low | none |
| `google_network_connectivity_regional_endpoint` | `RegionalEndpoint` | templated | `name` | yes | low | none |
| `google_network_connectivity_service_connection_policy` | `ServiceConnectionPolicy` | templated | `name` | yes | low | none |
| `google_network_connectivity_spoke` | `Spoke` | provider-generated | cloud-generated ID | no | high | none |
