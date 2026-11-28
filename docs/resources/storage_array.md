---
page_title: "oneuptime_storage_array Resource - oneuptime"
subcategory: "Infrastructure"
description: |-
  Storage arrays (Pure Storage FlashArray and FlashBlade) that are being monitored in this project. Each array is auto-discovered when the OneUptime Storage Array Agent sends metrics, or can be registered by hand.
---

# oneuptime_storage_array (Resource)

Storage arrays (Pure Storage FlashArray and FlashBlade) that are being monitored in this project. Each array is auto-discovered when the OneUptime Storage Array Agent sends metrics, or can be registered by hand.

## Example Usage

```terraform
resource "oneuptime_storage_array" "example" {
  name        = "Example storage array"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Name of this storage array in OneUptime. This is the join key — it must match the storage.array.name OTel resource attribute stamped by the OneUptime Storage Array Agent.

### Optional

- `description` (String) Friendly description for this storage array.
- `is_archived` (Boolean) Is this storage array archived? Archived storage arrays are hidden from lists but keep collecting telemetry. Defaults to `false`.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `retain_telemetry_data_for_days` (Number) Number of days to retain telemetry data for this storage array. Leave blank to use the project-wide default.
- `telemetry_retention_config` (String) Per-pillar retention overrides for this storage array (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the storage array default, then the project's retention settings. A JSON value: write it with `jsonencode()`.

### Read-Only

- `agent_version` (String) Version of the OneUptime Storage Array Agent reporting telemetry, as self-reported via the oneuptime.agent.version resource attribute.
- `archived_at` (String) When was this storage array archived?
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `bucket_count` (Number) Cached count of object store buckets on the array (FlashBlade).
- `capacity_bytes` (Number) Cached usable capacity of the array in bytes, from its platform's array capacity series. Null until the first array metric batch arrives.
- `capacity_used_percent` (Number) Cached array space utilization in percent, from its platform's capacity series. Stored as decimal so sub-percent precision survives the round trip. Null until the first array metric batch arrives.
- `counts_by_kind` (String) Cached count of the objects the array reports, by kind (StorageArrayResource.kind), for example {"Volume": 120, "Host": 14}. A kind is counted from the first batch that lists all of its objects; null until then. A JSON value: read it with `jsondecode()`.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `critical_alert_count` (Number) Cached count of open array alerts with critical severity.
- `data_reduction_ratio` (Number) Cached data reduction ratio of the array, from its platform's capacity series, for example 4.2 for 4.2:1. Null until the first array metric batch arrives.
- `file_system_count` (Number) Cached count of file systems on the array (FlashBlade).
- `hardware_component_count` (Number) Cached count of hardware components the array reports (chassis, controllers, drive bays, power supplies, fans, ports, blades...).
- `health_status` (Number) Cached array health derived from the array's open alerts and hardware state: 0 = OK, 1 = Warning (a warning alert, or a degraded or unknown component), 2 = Critical (a critical alert, or a failed or critical component). Rendered as the health pill. Null until the first metric batch arrives.
- `host_count` (Number) Cached count of hosts defined on the array (FlashArray).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_seen_at` (String) When metrics were last received from this storage array.
- `open_alert_count` (Number) Cached count of alerts open on the array itself (its platform's open alert series, hidden alerts excluded).
- `os_name` (String) Name of the array's operating system as it reports it on its platform's identity series.
- `os_version` (String) Version of the array's operating system as it reports it on its platform's identity series.
- `otel_collector_status` (String) Connection status of the OTel Collector agent (connected or disconnected).
- `pod_count` (Number) Cached count of pods (ActiveCluster / ActiveDR replication containers) on the array (FlashArray).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `reported_name` (String) The name the array reports for itself (the array name on its platform's identity series). Can differ from the OneUptime name, which comes from the agent configuration.
- `slug` (String) Friendly globally unique name for your object.
- `storage_system` (String) The storage platform this array runs, normalized from the storage.system OTel resource attribute (or detected from the metric names): purestorage.flasharray or purestorage.flashblade.
- `system_id` (String) The array's own system identifier, as its platform's identity series reports it.
- `unhealthy_hardware_count` (Number) Cached count of hardware components, drives and controllers in a critical, degraded, failed or unknown state.
- `updated_at` (String) Date and Time when the object was updated.
- `used_bytes` (Number) Cached physical space used on the array in bytes: capacity minus empty space, or capacity times utilization when the empty series is missing. Null until the first array metric batch arrives.
- `volume_count` (Number) Cached count of volumes on the array (FlashArray).
- `warning_alert_count` (Number) Cached count of open array alerts with warning severity.

## Import

Import an existing storage array by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_storage_array.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_storage_array.example <id>
```
