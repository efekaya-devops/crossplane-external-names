# dns (GCP)

API groups: `dns.gcp.upbound.io` (cluster-scoped), `dns.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_dns_managed_zone` | `ManagedZone` | templated | `name` | `projects/{project}/managedZones/{name}` | yes | low | none |
| `google_dns_managed_zone_iam_member` | `ManagedZoneIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_dns_policy` | `Policy` | templated | `name` | `projects/{project}/policies/{name}` | yes | low | none |
| `google_dns_record_set` | `RecordSet` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_dns_response_policy` | `ResponsePolicy` | templated | `response_policy_name` | `projects/{project}/responsePolicies/{name}` | yes | low | none |
| `google_dns_response_policy_rule` | `ResponsePolicyRule` | templated | `rule_name` | `projects/{project}/responsePolicies/{response_policy}/rules/{name}` | yes | low | none |
