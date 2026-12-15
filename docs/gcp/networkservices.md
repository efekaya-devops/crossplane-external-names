# networkservices (GCP)

API groups: `networkservices.gcp.m.upbound.io` (cluster-scoped), `networkservices.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_network_services_gateway` | `Gateway` | templated | `name` | yes | low | none |
| `google_network_services_lb_traffic_extension` | `LBTrafficExtension` | templated | `name` | yes | low | none |
| `google_network_services_wasm_plugin` | `WasmPlugin` | templated | `name` | yes | low | none |
