---
page_title: "oneuptime_alert_grouping_rule Data Source - oneuptime"
subcategory: "Alerts"
description: |-
  Configure rules for automatically grouping related alerts into episodes
---

# oneuptime_alert_grouping_rule (Data Source)

Configure rules for automatically grouping related alerts into episodes

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one alert grouping rule may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_alert_grouping_rule" "example" {
  created_by_user_id           = data.oneuptime_user.example.id
  default_assign_to_user_email = "alice@example.com"
}

# Or by id:
data "oneuptime_alert_grouping_rule" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `alert_description_pattern` (String) Regular expression pattern to match alert descriptions. Leave empty to match any description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `alert_title_pattern` (String) Regular expression pattern to match alert titles. Leave empty to match any title. Example: 'CPU.*high' matches titles containing 'CPU' followed by 'high'. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `default_assign_to_team_id` (String) ID of defaultAssignToTeam. Kept for API compatibility: OneUptime does not show it anywhere. To make a team responsible for the episodes this rule opens, use episodeOwnerTeams. The ID of a `oneuptime_team`.
- `default_assign_to_user_email` (String) Look it up by the email address of the person in `default_assign_to_user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.
- `default_assign_to_user_id` (String) ID of defaultAssignToUser. Kept for API compatibility: OneUptime does not show it anywhere. To make someone responsible for the episodes this rule opens, use episodeOwnerUsers. The ID of a `oneuptime_user` (see the data source). Or look them up by email address, in `default_assign_to_user_email`.
- `description` (String) Description of this alert grouping rule.
- `enable_flapping_detection` (Boolean) Detect repeated alert and recovery cycles on an episode, mark it as Flapping, dampen repeat notifications, and hold resolution until stable.
- `enable_inactivity_timeout` (Boolean) Enable auto-resolving episodes after a period of inactivity. Helps automatically close episodes when no new alerts arrive.
- `enable_minimum_alert_count` (Boolean) Wait for more alerts before opening an episode. When enabled, a matching alert with no open episode to join stays on its own until Minimum Alert Count matching alerts of the same group are ongoing - and, with the time window enabled, arrived within it of each other. The episode then opens with all of them. Until then, each alert runs only its own on-call policies. When disabled, the first matching alert opens an episode.
- `enable_reopen_window` (Boolean) Enable reopening recently resolved episodes instead of creating new ones. Useful when related issues recur shortly after resolution.
- `enable_resolve_delay` (Boolean) Enable grace period before auto-resolving episode after all alerts resolve. Helps prevent rapid state changes during alert flapping.
- `enable_time_window` (Boolean) Enable time-based grouping. When enabled, alerts are grouped within the specified time window. When disabled, all matching alerts are grouped into a single ongoing episode regardless of time.
- `episode_description_template` (String) Template for generating episode descriptions. Supports placeholders like {{alertSeverity}}, {{monitorName}}, {{alertTitle}}, {{alertDescription}}.
- `episode_title_template` (String) Template for generating episode titles. Supports placeholders like {{alertSeverity}}, {{monitorName}}, {{alertTitle}}, {{alertDescription}}.
- `flapping_alert_count_threshold` (Number) Number of alerts added to an episode within the flapping window before marking the episode as Flapping (2 to 100).
- `flapping_cooldown_minutes` (Number) How long all alerts in a flapping episode must stay resolved before the episode clears its Flapping status and auto-resolves.
- `flapping_window_minutes` (Number) Rolling time window in minutes to count repeated alerts when detecting flapping.
- `group_by_affected_resource` (Boolean) When enabled, alerts affecting the same resources (such as a network device, host, cluster or service) are grouped into the same episode, even when raised by different monitors. Alerts with no affected resources are grouped by monitor.
- `group_by_alert_labels` (Boolean) When enabled, alerts with different sets of labels will be grouped into separate episodes (exact set match). When disabled, alert labels are ignored for grouping.
- `group_by_alert_title` (Boolean) When enabled, alerts with different titles will be grouped into separate episodes. When disabled, alerts with any title can be grouped together.
- `group_by_connected_services` (Boolean) When enabled, alerts on services that call each other on the Service Map are grouped into the same episode, and alerts on unconnected services into separate ones. Alerts on no service are grouped by monitor.
- `group_by_monitor` (Boolean) When enabled, alerts from different monitors will be grouped into separate episodes. When disabled, alerts from any monitor can be grouped together.
- `group_by_monitor_labels` (Boolean) When enabled, alerts whose monitors have different sets of labels will be grouped into separate episodes (exact set match). When disabled, monitor labels are ignored for grouping.
- `group_by_series_fingerprint` (Boolean) When enabled, alerts from different series or sub-resources on the same monitor (such as different switch ports, disks, pods, or webhook keys) go into separate episodes.
- `group_by_severity` (Boolean) When enabled, alerts with different severities will be grouped into separate episodes. When disabled, alerts of any severity can be grouped together.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `inactivity_timeout_minutes` (Number) Time in minutes after which an inactive episode will be auto-resolved.
- `is_enabled` (Boolean) Whether this rule is enabled.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `minimum_alert_count` (Number) How many matching alerts of the same group must be ongoing before the rule opens an episode for them, while Enable Minimum Alert Count is on. A whole number from 1 to 100; 1 opens an episode for the first matching alert.
- `monitor_description_pattern` (String) Regular expression pattern to match monitor descriptions. Leave empty to match any monitor description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_name_pattern` (String) Regular expression pattern to match monitor names. Leave empty to match any monitor name. Example: 'prod-.*' matches monitors starting with 'prod-'. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_type` (String) Only match alerts from monitors of this type (for example, Network Device or Ping). Leave empty to match alerts from any monitor type. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `name` (String) Name of this alert grouping rule.
- `priority` (Number) Where this rule sits in the list. Rules are evaluated from the top of the list down, lowest number first. A new rule is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them.
- `reopen_window_minutes` (Number) Time window in minutes to reopen a recently resolved episode instead of creating a new one.
- `resolve_delay_minutes` (Number) Grace period in minutes before auto-resolving an episode after all alerts are resolved.
- `suppress_alert_notifications` (Boolean) When enabled, alerts grouped by this rule skip their own on-call policies, owner creation emails, and workspace chat posts so your team is notified on the episode instead of on every duplicate alert.
- `time_window_minutes` (Number) Rolling time window in minutes. Alerts are grouped if they arrive within this gap from the last alert.

### Read-Only

- `alert_labels` (Set of String) Only group alerts that have at least one of these labels. Leave empty to match alerts regardless of alert labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `alert_severities` (Set of String) Only group alerts with these severities. Leave empty to match alerts of any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_alert_severity` resources.
- `created_at` (String) Date and Time when the object was created.
- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: read it with `jsondecode()`.
- `emptied_limits` (String) The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.
- `episode_labels` (Set of String) Labels to automatically apply to episodes created by this rule. IDs of `oneuptime_label` resources.
- `episode_owner_teams` (Set of String) Teams added as owners of every episode this rule opens, and notified like any owner. Each must be a team of the project. IDs of `oneuptime_team` resources.
- `episode_owner_users` (Set of String) Users added as owners of every episode this rule opens, and notified like any owner. Each must be a member of the project. IDs of `oneuptime_user` records.
- `group_by_fields` (String) Kept for API compatibility: OneUptime does not read it, so it does not change how alerts are grouped. To choose that, use the Group By settings, such as groupByMonitor and groupBySeverity. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `match_criteria` (String) Kept for API compatibility: OneUptime does not read it, so it does not change which alerts this rule matches. To choose them, use criteria, or single settings such as monitors and alertTitlePattern. A JSON value: read it with `jsondecode()`.
- `monitor_labels` (Set of String) Only group alerts from monitors that have at least one of these labels. Leave empty to match alerts regardless of monitor labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `monitors` (Set of String) Only group alerts from these monitors. Leave empty to match alerts from any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.
- `on_call_duty_policies` (Set of String) List of on-call policies to execute for episodes created by this rule. IDs of `oneuptime_on_call_policy` resources.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
