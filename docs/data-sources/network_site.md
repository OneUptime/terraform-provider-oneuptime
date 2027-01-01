---
page_title: "oneuptime_network_site Data Source - oneuptime"
subcategory: "Network"
description: |-
  Self-nesting sites (Account Type -> Region / Franchisee -> Market -> Unit) that group Network Devices and Monitors into a drill-down hierarchy with a persisted health rollup.
---

# oneuptime_network_site (Data Source)

Self-nesting sites (Account Type -> Region / Franchisee -> Market -> Unit) that group Network Devices and Monitors into a drill-down hierarchy with a persisted health rollup.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one network site may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_network_site" "example" {
  name = "Example network site"
}

# Or by id:
data "oneuptime_network_site" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `address` (String) Street address of this site, shown on map views.
- `alert_severity_id` (String) ID of the severity used for site-unhealthy alerts. The ID of a `oneuptime_alert_severity`.
- `code` (String) A short code for this site, such as a store or unit number. Naming rules can put it in device names with {site.code}.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `current_active_alert_id` (String) ID of the currently open site-unhealthy alert, if any. Managed by the rollup engine.
- `current_monitor_status_id` (String) Whats the current rolled-up status ID of this site? Computed from the network devices and monitors at this site and at every site below it. The ID of a `oneuptime_monitor_status`.
- `depth` (Number) Number of ancestors above this site (0 for root sites). Managed by the server on parent changes.
- `description` (String) Friendly description for this network site.
- `health_rollup_policy` (String) How this site's status is derived from the devices and monitors beneath it: WorstStatus (any of them offline makes the site offline) or PercentThreshold (the share of them that is down decides).
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `latitude` (Number) Latitude of this site, for US and world map views.
- `longitude` (Number) Longitude of this site, for US and world map views.
- `materialized_path` (String) Slash-separated ancestor IDs of this site (e.g. '/rootId/childId/'). Managed by the server on parent changes; used for subtree queries and rollups.
- `name` (String) Friendly name for this network site.
- `network_site_type_id` (String) ID of the Network Site Type this site belongs to. The ID of a `oneuptime_network_site_type`.
- `offline_threshold_percent` (Number) With the PercentThreshold rollup policy: the share of the reporting devices and monitors beneath this site that must be non-operational before the site itself is marked offline. Below it (but above zero) the site is degraded.
- `parent_site_id` (String) ID of the parent Network Site this site is nested under (empty for root sites). The ID of a `oneuptime_network_site`.
- `probe_id` (String) ID of the probe that polls devices in this site by default. The ID of a `oneuptime_probe`.
- `should_alert_when_unhealthy` (Boolean) When enabled, an alert opens when this site's health rollup turns non-operational and auto-resolves when it recovers.
- `site_type` (String) Deprecated legacy site type string. Use the Network Site Type relation instead; this column exists only for the backfill migration and will be removed.
- `slug` (String) Friendly globally unique name for your object.
- `snmp_credential_profile_id` (String) ID of the SNMP Credential Profile devices in this site inherit. The ID of a `oneuptime_snmp_credential_profile`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `labels` (Set of String) Labels to group and filter sites by. IDs of `oneuptime_label` resources.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_rollup_at` (String) When the health rollup for this site was last computed.
- `next_rollup_due_at` (String) When the health rollup for this site is next worked out if nothing changes before then: at the latest twelve hours after its last rollup.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
