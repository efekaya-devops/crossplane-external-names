# location (AWS)

API groups: `location.aws.upbound.io` (cluster-scoped), `location.aws.m.upbound.io` (namespaced). Source: provider-upjet-aws v2.10.0.

| Terraform type | Crossplane kind | Identity | External-name is | ID template | Pinnable | Wedge risk | Known issues |
|---|---|---|---|---|---|---|---|
| `aws_location_geofence_collection` | `GeofenceCollection` | parameter | `collection_name` |  | yes | low | none |
| `aws_location_place_index` | `PlaceIndex` | parameter | `index_name` |  | yes | low | none |
| `aws_location_route_calculator` | `RouteCalculator` | parameter | `calculator_name` |  | yes | low | none |
| `aws_location_tracker` | `Tracker` | parameter | `tracker_name` |  | yes | low | none |
| `aws_location_tracker_association` | `TrackerAssociation` | provider-generated | cloud-generated ID |  | no | high | none |
