# sql (GCP)

API groups: `sql.gcp.upbound.io` (cluster-scoped), `sql.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_sql_database` | `Database` | templated | `name` | `projects/{project}/instances/{instance}/databases/{name}` | yes | low | none |
| `google_sql_database_instance` | `DatabaseInstance` | templated | `name` | `projects/{project}/instances/{name}` | yes | low | none |
| `google_sql_source_representation_instance` | `SourceRepresentationInstance` | templated | `name` | `projects/{project}/instances/{name}` | yes | low | none |
| `google_sql_ssl_cert` | `SSLCert` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_sql_user` | `User` | custom (base: name) | - |  | no | medium | [gcp#1073](https://github.com/crossplane-contrib/provider-upjet-gcp/issues/1073) closed |
