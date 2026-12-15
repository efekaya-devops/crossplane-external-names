# bigquery (GCP)

API groups: `bigquery.gcp.upbound.io` (cluster-scoped), `bigquery.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_bigquery_analytics_hub_data_exchange` | `AnalyticsHubDataExchange` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_analytics_hub_data_exchange_iam_member` | `AnalyticsHubDataExchangeIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_analytics_hub_listing` | `AnalyticsHubListing` | templated | `listing_id` | `projects/{project}/locations/{location}/dataExchanges/{data_exchange_id}/listings/{name}` | yes | low | none |
| `google_bigquery_analytics_hub_listing_subscription` | `AnalyticsHubListingSubscription` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_connection` | `Connection` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_data_transfer_config` | `DataTransferConfig` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_dataset` | `Dataset` | templated | `dataset_id` | `projects/{project}/datasets/{name}` | yes | low | none |
| `google_bigquery_dataset_access` | `DatasetAccess` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_dataset_iam_binding` | `DatasetIAMBinding` | templated | - | `{dataset_id} {role}` | no | low | none |
| `google_bigquery_dataset_iam_member` | `DatasetIAMMember` | templated | - | `{dataset_id} {role} {member}` | no | low | none |
| `google_bigquery_dataset_iam_policy` | `DatasetIAMPolicy` | templated | - | `{dataset_id}` | no | low | none |
| `google_bigquery_job` | `Job` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_reservation` | `Reservation` | templated | `name` | `projects/{project}/locations/{location}/reservations/{name}` | yes | low | none |
| `google_bigquery_reservation_assignment` | `ReservationAssignment` | templated | - | `{reservation}/assignments/{name}` | yes | low | none |
| `google_bigquery_routine` | `Routine` | templated | `routine_id` | `{dataset_id}/routines/{name}` | yes | low | none |
| `google_bigquery_table` | `Table` | templated | `table_id` | `{project}/{dataset_id}/{name}` | yes | low | none |
| `google_bigquery_table_iam_binding` | `TableIAMBinding` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_bigquery_table_iam_member` | `TableIAMMember` | templated | - | `projects/{project}/datasets/{dataset_id}/tables/{table_id} {member}` | no | low | none |
| `google_bigquery_table_iam_policy` | `TableIAMPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
