# pubsub (GCP)

API groups: `pubsub.gcp.upbound.io` (cluster-scoped), `pubsub.gcp.m.upbound.io` (namespaced). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `google_pubsub_lite_reservation` | `LiteReservation` | templated | `name` | `projects/{project}/locations/{region}/reservations/{name}` | yes | low | none |
| `google_pubsub_lite_subscription` | `LiteSubscription` | templated | `name` | `projects/{project}/locations/{zone}/subscriptions/{name}` | yes | low | none |
| `google_pubsub_lite_topic` | `LiteTopic` | templated | `name` | `projects/{project}/locations/{zone}/topics/{name}` | yes | low | none |
| `google_pubsub_schema` | `Schema` | templated | `name` | `projects/{project}/schemas/{name}` | yes | low | none |
| `google_pubsub_subscription` | `Subscription` | templated | `name` | `projects/{project}/subscriptions/{name}` | yes | low | none |
| `google_pubsub_subscription_iam_member` | `SubscriptionIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
| `google_pubsub_topic` | `Topic` | templated | `name` | `projects/{project}/topics/{name}` | yes | low | none |
| `google_pubsub_topic_iam_member` | `TopicIAMMember` | provider-generated | cloud-generated ID |  | no | high | none |
