# pubsub (GCP)

API groups: `pubsub.gcp.m.upbound.io` (cluster-scoped), `pubsub.gcp.upbound.io` (cluster-scoped). Source: provider-upjet-gcp v3.2.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `google_pubsub_lite_reservation` | `LiteReservation` | templated | `name` | yes | low | none |
| `google_pubsub_lite_subscription` | `LiteSubscription` | templated | `name` | yes | low | none |
| `google_pubsub_lite_topic` | `LiteTopic` | templated | `name` | yes | low | none |
| `google_pubsub_schema` | `Schema` | templated | `name` | yes | low | none |
| `google_pubsub_subscription` | `Subscription` | templated | `name` | yes | low | none |
| `google_pubsub_subscription_iam_member` | `SubscriptionIAMMember` | provider-generated | cloud-generated ID | no | high | none |
| `google_pubsub_topic` | `Topic` | templated | `name` | yes | low | none |
| `google_pubsub_topic_iam_member` | `TopicIAMMember` | provider-generated | cloud-generated ID | no | high | none |
