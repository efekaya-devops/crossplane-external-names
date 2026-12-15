# bigquery (GCP)

API groups: `bigquery.gcp.m.upbound.io` (cluster-scoped), `bigquery.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_bigquery_analytics_hub_data_exchange` | `AnalyticsHubDataExchange` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_analytics_hub_data_exchange_iam_member` | `AnalyticsHubDataExchangeIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_analytics_hub_listing` | `AnalyticsHubListing` | templated | `listing_id` | yes | low | none |
| `google_bigquery_analytics_hub_listing_subscription` | `AnalyticsHubListingSubscription` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_connection` | `Connection` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_data_transfer_config` | `DataTransferConfig` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_dataset` | `Dataset` | templated | `dataset_id` | yes | low | none |
| `google_bigquery_dataset_access` | `DatasetAccess` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_dataset_iam_binding` | `DatasetIAMBinding` | templated | - | no | low | none |
| `google_bigquery_dataset_iam_member` | `DatasetIAMMember` | templated | - | no | low | none |
| `google_bigquery_dataset_iam_policy` | `DatasetIAMPolicy` | templated | - | no | low | none |
| `google_bigquery_job` | `Job` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_reservation` | `Reservation` | templated | `name` | yes | low | none |
| `google_bigquery_reservation_assignment` | `ReservationAssignment` | templated | - | yes | low | none |
| `google_bigquery_routine` | `Routine` | templated | `routine_id` | yes | low | none |
| `google_bigquery_table` | `Table` | templated | `table_id` | yes | low | none |
| `google_bigquery_table_iam_binding` | `TableIAMBinding` | provider-generated | cloud-generated ID | no | high | none |
| `google_bigquery_table_iam_member` | `TableIAMMember` | templated | - | no | low | none |
| `google_bigquery_table_iam_policy` | `TableIAMPolicy` | provider-generated | cloud-generated ID | no | high | none |
