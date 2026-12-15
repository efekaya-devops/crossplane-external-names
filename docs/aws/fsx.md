# fsx (AWS)

API groups: `fsx.aws.upbound.io` (cluster-scoped), `fsx.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_fsx_backup` | `Backup` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_fsx_data_repository_association` | `DataRepositoryAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_fsx_lustre_file_system` | `LustreFileSystem` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_fsx_ontap_file_system` | `OntapFileSystem` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_fsx_ontap_storage_virtual_machine` | `OntapStorageVirtualMachine` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_fsx_ontap_volume` | `OntapVolume` | provider-generated | cloud-generated ID |  | no | high | none |
| `aws_fsx_windows_file_system` | `WindowsFileSystem` | provider-generated | cloud-generated ID |  | no | high | none |
