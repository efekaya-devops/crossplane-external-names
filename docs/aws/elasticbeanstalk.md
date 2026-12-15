# elasticbeanstalk (AWS)

API groups: `elasticbeanstalk.aws.upbound.io` (cluster-scoped), `elasticbeanstalk.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_elastic_beanstalk_application` | `Application` | name | `name` |  | yes | low | none |
| `aws_elastic_beanstalk_application_version` | `ApplicationVersion` | name | `name` |  | yes | low | none |
| `aws_elastic_beanstalk_configuration_template` | `ConfigurationTemplate` | name | `name` |  | yes | low | none |
