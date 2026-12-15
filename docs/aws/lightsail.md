# lightsail (AWS)

API groups: `lightsail.aws.upbound.io` (cluster-scoped), `lightsail.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_lightsail_bucket` | `Bucket` | name | `name` |  | yes | low | none |
| `aws_lightsail_certificate` | `Certificate` | name | `name` |  | yes | low | none |
| `aws_lightsail_container_service` | `ContainerService` | name | `name` |  | yes | low | none |
| `aws_lightsail_disk` | `Disk` | name | `name` |  | yes | low | none |
| `aws_lightsail_disk_attachment` | `DiskAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lightsail_domain` | `Domain` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lightsail_domain_entry` | `DomainEntry` | templated | `name` | `{name}_{domain_name}_{type}_{<no value>}` | yes | low | none |
| `aws_lightsail_instance` | `Instance` | name | `name` |  | yes | low | none |
| `aws_lightsail_instance_public_ports` | `InstancePublicPorts` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lightsail_key_pair` | `KeyPair` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lightsail_lb` | `LB` | name | `name` |  | yes | low | none |
| `aws_lightsail_lb_attachment` | `LBAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lightsail_lb_certificate` | `LBCertificate` | templated | `name` | `{lb_name},{name}` | yes | low | none |
| `aws_lightsail_lb_stickiness_policy` | `LBStickinessPolicy` | parameter | `lb_name` |  | yes | low | none |
| `aws_lightsail_static_ip` | `StaticIP` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_lightsail_static_ip_attachment` | `StaticIPAttachment` | provider-generated | cloud-generated ID |  | no | high | none |
