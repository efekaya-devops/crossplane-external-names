# dms (AWS)

API groups: `dms.aws.upbound.io` (cluster-scoped), `dms.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_dms_certificate` | `Certificate` | parameter | `certificate_id` |  | yes | low | none |
| `aws_dms_endpoint` | `Endpoint` | parameter | `endpoint_id` |  | yes | low | none |
| `aws_dms_event_subscription` | `EventSubscription` | name | `name` |  | yes | low | none |
| `aws_dms_replication_instance` | `ReplicationInstance` | parameter | `replication_instance_id` |  | yes | low | none |
| `aws_dms_replication_subnet_group` | `ReplicationSubnetGroup` | parameter | `replication_subnet_group_id` |  | yes | low | none |
| `aws_dms_replication_task` | `ReplicationTask` | parameter | `replication_task_id` |  | yes | low | none |
| `aws_dms_s3_endpoint` | `S3Endpoint` | parameter | `endpoint_id` |  | yes | low | none |
