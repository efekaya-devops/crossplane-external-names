# networksecurity (GCP)

API groups: `networksecurity.gcp.m.upbound.io` (cluster-scoped), `networksecurity.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_network_security_address_group` | `AddressGroup` | templated | `name` | yes | low | none |
| `google_network_security_backend_authentication_config` | `BackendAuthenticationConfig` | templated | `name` | yes | low | none |
| `google_network_security_client_tls_policy` | `ClientTLSPolicy` | templated | `name` | yes | low | none |
| `google_network_security_dns_threat_detector` | `DNSThreatDetector` | templated | `name` | yes | low | none |
| `google_network_security_gateway_security_policy` | `GatewaySecurityPolicy` | templated | `name` | yes | low | none |
| `google_network_security_gateway_security_policy_rule` | `GatewaySecurityPolicyRule` | templated | `name` | yes | low | none |
| `google_network_security_server_tls_policy` | `ServerTLSPolicy` | templated | `name` | yes | low | none |
| `google_network_security_tls_inspection_policy` | `TLSInspectionPolicy` | templated | `name` | yes | low | none |
| `google_network_security_url_lists` | `URLLists` | templated | `name` | yes | low | none |
