# servicecatalog (AWS)

API groups: `servicecatalog.aws.upbound.io` (cluster-scoped), `servicecatalog.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_servicecatalog_budget_resource_association` | `BudgetResourceAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_constraint` | `Constraint` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_portfolio` | `Portfolio` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_portfolio_share` | `PortfolioShare` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_principal_portfolio_association` | `PrincipalPortfolioAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_product` | `Product` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_product_portfolio_association` | `ProductPortfolioAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_provisioning_artifact` | `ProvisioningArtifact` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_service_action` | `ServiceAction` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_tag_option` | `TagOption` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_servicecatalog_tag_option_resource_association` | `TagOptionResourceAssociation` | custom (base: provider-generated) | - | `{tag_option_id}:{resource_id}` | no | medium | none |
