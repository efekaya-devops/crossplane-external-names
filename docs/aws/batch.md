# batch (AWS)

API groups: `batch.aws.upbound.io` (cluster-scoped), `batch.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_batch_compute_environment` | `ComputeEnvironment` | name | `name` |  | yes | low | none |
| `aws_batch_job_definition` | `JobDefinition` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_batch_job_queue` | `JobQueue` | templated | `name` | `arn:{partition}:batch:{region}:{accountId}:job-queue/{name}` | yes | low | none |
| `aws_batch_scheduling_policy` | `SchedulingPolicy` | templated | `name` | `arn:{partition}:batch:{region}:{accountId}:scheduling-policy/{name}` | yes | low | none |
