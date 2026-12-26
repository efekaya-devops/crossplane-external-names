# redshift (AWS)

API groups: `redshift.aws.upbound.io` (cluster-scoped), `redshift.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_redshift_authentication_profile` | `AuthenticationProfile` | parameter | `authentication_profile_name` |  | yes | low | none |
| `aws_redshift_cluster` | `Cluster` | parameter | `cluster_identifier` |  | yes | low | none |
| `aws_redshift_endpoint_access` | `EndpointAccess` | parameter | `endpoint_name` |  | yes | low | none |
| `aws_redshift_event_subscription` | `EventSubscription` | name | `name` |  | yes | low | none |
| `aws_redshift_hsm_client_certificate` | `HSMClientCertificate` | parameter | `hsm_client_certificate_identifier` |  | yes | low | none |
| `aws_redshift_hsm_configuration` | `HSMConfiguration` | parameter | `hsm_configuration_identifier` |  | yes | low | none |
| `aws_redshift_parameter_group` | `ParameterGroup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_redshift_resource_policy` | `ResourcePolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_redshift_scheduled_action` | `ScheduledAction` | name | `name` |  | yes | low | none |
| `aws_redshift_snapshot_copy_grant` | `SnapshotCopyGrant` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_redshift_snapshot_schedule` | `SnapshotSchedule` | parameter | `identifier` |  | yes | low | none |
| `aws_redshift_snapshot_schedule_association` | `SnapshotScheduleAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_redshift_subnet_group` | `SubnetGroup` | name | `name` |  | yes | low | none |
| `aws_redshift_usage_limit` | `UsageLimit` | provider-generated | cloud-generated ID |  | no | high | none |
