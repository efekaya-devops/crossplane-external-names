# sagemaker (AWS)

API groups: `sagemaker.aws.upbound.io` (cluster-scoped), `sagemaker.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_sagemaker_app` | `App` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_app_image_config` | `AppImageConfig` | parameter | `app_image_config_name` |  | yes | low | none |
| `aws_sagemaker_code_repository` | `CodeRepository` | parameter | `code_repository_name` |  | yes | low | none |
| `aws_sagemaker_device` | `Device` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_device_fleet` | `DeviceFleet` | parameter | `device_fleet_name` |  | yes | low | none |
| `aws_sagemaker_domain` | `Domain` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_endpoint` | `Endpoint` | name | `name` |  | yes | low | none |
| `aws_sagemaker_endpoint_configuration` | `EndpointConfiguration` | name | `name` |  | yes | low | none |
| `aws_sagemaker_feature_group` | `FeatureGroup` | parameter | `feature_group_name` |  | yes | low | none |
| `aws_sagemaker_image` | `Image` | parameter | `image_name` |  | yes | low | none |
| `aws_sagemaker_image_version` | `ImageVersion` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_mlflow_tracking_server` | `MlflowTrackingServer` | parameter | `tracking_server_name` |  | yes | low | none |
| `aws_sagemaker_model` | `Model` | name | `name` |  | yes | low | none |
| `aws_sagemaker_model_package_group` | `ModelPackageGroup` | parameter | `model_package_group_name` |  | yes | low | none |
| `aws_sagemaker_model_package_group_policy` | `ModelPackageGroupPolicy` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_notebook_instance` | `NotebookInstance` | name | `name` |  | yes | low | none |
| `aws_sagemaker_notebook_instance_lifecycle_configuration` | `NotebookInstanceLifecycleConfiguration` | name | `name` |  | yes | low | none |
| `aws_sagemaker_servicecatalog_portfolio_status` | `ServicecatalogPortfolioStatus` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_space` | `Space` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_studio_lifecycle_config` | `StudioLifecycleConfig` | parameter | `studio_lifecycle_config_name` |  | yes | low | none |
| `aws_sagemaker_user_profile` | `UserProfile` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_sagemaker_workforce` | `Workforce` | parameter | `workforce_name` |  | yes | low | none |
| `aws_sagemaker_workteam` | `Workteam` | parameter | `workteam_name` |  | yes | low | none |
