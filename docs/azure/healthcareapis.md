# healthcareapis (Azure)

API groups: `healthcareapis.azure.m.upbound.io` (cluster-scoped), `healthcareapis.azure.upbound.io` (cluster-scoped). Source: provider-upjet-azure v3.0.0.

| Terraform type | Crossplane kind | Identity | External-name is | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|
| `azurerm_healthcare_dicom_service` | `HealthcareDICOMService` | templated | `name` | yes | low | none |
| `azurerm_healthcare_fhir_service` | `HealthcareFHIRService` | templated | `name` | yes | low | none |
| `azurerm_healthcare_medtech_service` | `HealthcareMedtechService` | templated | `name` | yes | low | none |
| `azurerm_healthcare_medtech_service_fhir_destination` | `HealthcareMedtechServiceFHIRDestination` | templated | `name` | yes | low | none |
| `azurerm_healthcare_service` | `HealthcareService` | templated | `name` | yes | low | none |
| `azurerm_healthcare_workspace` | `HealthcareWorkspace` | templated | `name` | yes | low | none |
