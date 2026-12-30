---
page_title: "oneuptime_status_page_monitor_rule Data Source - oneuptime"
subcategory: "Status Pages"
description: |-
  Configure rules that automatically add matching monitors to a status page group, instead of picking every monitor by hand
---

# oneuptime_status_page_monitor_rule (Data Source)

Configure rules that automatically add matching monitors to a status page group, instead of picking every monitor by hand

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one status page monitor rule may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_status_page_monitor_rule" "example" {
  name = "Example status page monitor rule"
}

# Or by id:
data "oneuptime_status_page_monitor_rule" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) Description of this status page monitor rule.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_enabled` (Boolean) Whether this rule is enabled. A disabled rule removes the monitors it had added.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `monitor_description_pattern` (String) Regex (case-insensitive) matched against the monitor description. Leave empty to skip the description filter. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_name_pattern` (String) Regex (case-insensitive) matched against the monitor name. Leave empty to skip the name filter. Use .* to match every monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `name` (String) Name of this status page monitor rule.
- `show_current_status` (Boolean) Show current status like offline, operational or degraded on the resources this rule adds.
- `show_status_history_chart` (Boolean) Show a 90 day uptime history on the resources this rule adds to the status page.
- `show_uptime_percent` (Boolean) Show uptime percent on the resources this rule adds to the status page.
- `status_page_group_id` (String) ID of the group that matched monitors are added to. Empty means ungrouped. The ID of a `oneuptime_status_page_group`.
- `status_page_id` (String) ID of the status page this rule adds matching monitors to. The ID of a `oneuptime_status_page`.
- `uptime_percent_precision` (String) Precision of the uptime percent shown on the resources this rule adds.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: read it with `jsondecode()`.
- `emptied_limits` (String) The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `monitor_labels` (Set of String) Only match monitors that carry at least one of these labels. Leave empty to skip the label filter. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
