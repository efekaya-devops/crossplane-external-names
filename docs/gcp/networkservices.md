# networkservices (GCP)

API groups: `networkservices.gcp.upbound.io` (cluster-scoped), `networkservices.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_network_services_gateway` | `Gateway` | templated | `name` | `projects/{project}/locations/{location}/gateways/{name}` | yes | low | none |
| `google_network_services_lb_traffic_extension` | `LBTrafficExtension` | templated | `name` | `projects/{project}/locations/{location}/lbTrafficExtensions/{name}` | yes | low | none |
| `google_network_services_wasm_plugin` | `WasmPlugin` | templated | `name` | `projects/{project}/locations/{location}/wasmPlugins/{name}` | yes | low | none |
