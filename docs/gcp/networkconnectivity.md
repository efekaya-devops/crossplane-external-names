# networkconnectivity (GCP)

API groups: `networkconnectivity.gcp.upbound.io` (cluster-scoped), `networkconnectivity.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_network_connectivity_group` | `Group` | templated | `name` | `projects/{project}/locations/global/hubs/{hub}/groups/{name}` | yes | low | none |
| `google_network_connectivity_hub` | `Hub` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_network_connectivity_internal_range` | `InternalRange` | templated | `name` | `projects/{project}/locations/global/internalRanges/{name}` | yes | low | none |
| `google_network_connectivity_regional_endpoint` | `RegionalEndpoint` | templated | `name` | `projects/{project}/locations/{location}/regionalEndpoints/{name}` | yes | low | none |
| `google_network_connectivity_service_connection_policy` | `ServiceConnectionPolicy` | templated | `name` | `projects/{project}/locations/{location}/serviceConnectionPolicies/{name}` | yes | low | none |
| `google_network_connectivity_spoke` | `Spoke` | provider-generated | cloud-generated ID |  | no | high | none |
