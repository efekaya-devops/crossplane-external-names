# networksecurity (GCP)

API groups: `networksecurity.gcp.upbound.io` (cluster-scoped), `networksecurity.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_network_security_address_group` | `AddressGroup` | templated | `name` | `{parent}/locations/{location}/addressGroups/{name}` | yes | low | none |
| `google_network_security_backend_authentication_config` | `BackendAuthenticationConfig` | templated | `name` | `projects/{project}/locations/{location}/backendAuthenticationConfigs/{name}` | yes | low | none |
| `google_network_security_client_tls_policy` | `ClientTLSPolicy` | templated | `name` | `projects/{project}/locations/{location}/clientTlsPolicies/{name}` | yes | low | none |
| `google_network_security_dns_threat_detector` | `DNSThreatDetector` | templated | `name` | `projects/{project}/locations/{location}/dnsThreatDetectors/{name}` | yes | low | none |
| `google_network_security_gateway_security_policy` | `GatewaySecurityPolicy` | templated | `name` | `projects/{project}/locations/{location}/gatewaySecurityPolicies/{name}` | yes | low | none |
| `google_network_security_gateway_security_policy_rule` | `GatewaySecurityPolicyRule` | templated | `name` | `projects/{project}/locations/{location}/gatewaySecurityPolicies/{gateway_security_policy}/rules/{name}` | yes | low | none |
| `google_network_security_server_tls_policy` | `ServerTLSPolicy` | templated | `name` | `projects/{project}/locations/{location}/serverTlsPolicies/{name}` | yes | low | none |
| `google_network_security_tls_inspection_policy` | `TLSInspectionPolicy` | templated | `name` | `projects/{project}/locations/{location}/tlsInspectionPolicies/{name}` | yes | low | none |
| `google_network_security_url_lists` | `URLLists` | templated | `name` | `projects/{project}/locations/{location}/urlLists/{name}` | yes | low | none |
