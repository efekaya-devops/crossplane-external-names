# containerazure (GCP)

API groups: `containerazure.gcp.upbound.io` (cluster-scoped), `containerazure.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_container_azure_client` | `Client` | templated | `name` | `projects/{project}/locations/{location}/azureClients/{name}` | yes | low | none |
| `google_container_azure_cluster` | `Cluster` | templated | `name` | `projects/{project}/locations/{location}/clusters/{name}` | yes | low | none |
| `google_container_azure_node_pool` | `NodePool` | templated | `name` | `{project}/{location}/{cluster}/{name}` | yes | low | none |
