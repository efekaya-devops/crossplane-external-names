# devicefarm (AWS)

API groups: `devicefarm.aws.upbound.io` (cluster-scoped), `devicefarm.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.11.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_devicefarm_device_pool` | `DevicePool` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_devicefarm_instance_profile` | `InstanceProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_devicefarm_network_profile` | `NetworkProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_devicefarm_project` | `Project` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_devicefarm_test_grid_project` | `TestGridProject` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_devicefarm_upload` | `Upload` | provider-generated | cloud-generated ID |  | no | high | none |
