# healthcareapis (Azure)

API groups: `healthcareapis.azure.upbound.io` (cluster-scoped), `healthcareapis.azure.m.upbound.io` (namespaced). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `azurerm_healthcare_dicom_service` | `HealthcareDICOMService` | templated | `name` | `{workspace_id}/dicomServices/{name}` | yes | low | none |
| `azurerm_healthcare_fhir_service` | `HealthcareFHIRService` | templated | `name` | `{workspace_id}/fhirServices/{name}` | yes | low | none |
| `azurerm_healthcare_medtech_service` | `HealthcareMedtechService` | templated | `name` | `{workspace_id}/iotConnectors/{name}` | yes | low | none |
| `azurerm_healthcare_medtech_service_fhir_destination` | `HealthcareMedtechServiceFHIRDestination` | templated | `name` | `{medtech_service_id}/fhirDestinations/{name}` | yes | low | none |
| `azurerm_healthcare_service` | `HealthcareService` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HealthcareApis/services/{name}` | yes | low | none |
| `azurerm_healthcare_workspace` | `HealthcareWorkspace` | templated | `name` | `/subscriptions/{subscriptionId}/resourceGroups/{resource_group_name}/providers/Microsoft.HealthcareApis/workspaces/{name}` | yes | low | none |
