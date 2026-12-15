# developerconnect (GCP)

API groups: `developerconnect.gcp.upbound.io` (cluster-scoped), `developerconnect.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_developer_connect_account_connector` | `ConnectAccountConnector` | templated | `account_connector_id` | `projects/{project}/locations/{location}/accountConnectors/{name}` | yes | low | none |
| `google_developer_connect_connection` | `ConnectConnection` | templated | `connection_id` | `projects/{project}/locations/{location}/connections/{name}` | yes | low | none |
| `google_developer_connect_git_repository_link` | `ConnectGitRepositoryLink` | templated | `git_repository_link_id` | `projects/{project}/locations/{location}/connections/{parent_connection}/gitRepositoryLinks/{name}` | yes | low | none |
