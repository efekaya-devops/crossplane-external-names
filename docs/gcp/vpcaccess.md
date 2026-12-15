# vpcaccess (GCP)

API groups: `vpcaccess.gcp.upbound.io` (cluster-scoped), `vpcaccess.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_vpc_access_connector` | `Connector` | templated | `name` | `projects/{project}/locations/{region}/connectors/{name}` | yes | low | none |
