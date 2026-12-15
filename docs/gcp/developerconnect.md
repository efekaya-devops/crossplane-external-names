# developerconnect (GCP)

API groups: `developerconnect.gcp.m.upbound.io` (cluster-scoped), `developerconnect.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_developer_connect_account_connector` | `ConnectAccountConnector` | templated | `account_connector_id` | yes | low | none |
| `google_developer_connect_connection` | `ConnectConnection` | templated | `connection_id` | yes | low | none |
| `google_developer_connect_git_repository_link` | `ConnectGitRepositoryLink` | templated | `git_repository_link_id` | yes | low | none |
