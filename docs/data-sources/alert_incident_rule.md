---
page_title: "oneuptime_alert_incident_rule Data Source - oneuptime"
subcategory: "Alerts"
description: |-
  Declare an incident automatically from alerts that match, right away or once an alert has stayed unresolved for a while. The first rule that matches, from the top of the list down, decides.
---

# oneuptime_alert_incident_rule (Data Source)

Declare an incident automatically from alerts that match, right away or once an alert has stayed unresolved for a while. The first rule that matches, from the top of the list down, decides.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one alert incident rule may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_alert_incident_rule" "example" {
  name = "Example alert incident rule"
}

# Or by id:
data "oneuptime_alert_incident_rule" "by_id" {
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
- `declare_after_in_minutes` (Number) How long a matching alert must stay unresolved before the incident is declared, in whole minutes from when the alert was created. 0 declares it as soon as the alert is created. An alert resolved before the wait is up never becomes an incident.
- `description` (String) Description of this alert incident rule.
- `enable_grouping_time_window` (Boolean) When enabled, a matching alert joins an open incident only if it arrives within the grouping time window of the last alert linked to that incident. When off, matching alerts keep joining while the incident is open.
- `group_alerts_into_existing_incident` (Boolean) When enabled, matching alerts are linked to an open incident already declared by this rule with the same grouping key instead of declaring a new incident for every alert.
- `group_by_affected_resource` (Boolean) When grouping into an existing incident, group alerts that affect the same resources (such as a network device, host, cluster or service) into the same incident, even across different monitors.
- `group_by_alert_labels` (Boolean) When grouping into an existing incident, keep alerts with different sets of alert labels in separate incidents.
- `group_by_alert_title` (Boolean) When grouping into an existing incident, group alerts with the same title (ignoring case and numbers) into the same incident.
- `group_by_monitor` (Boolean) When grouping into an existing incident, keep alerts from different monitors in separate incidents.
- `group_by_monitor_labels` (Boolean) When grouping into an existing incident, keep alerts from monitors with different sets of labels in separate incidents.
- `group_by_severity` (Boolean) When grouping into an existing incident, keep alerts with different severities in separate incidents.
- `grouping_time_window_minutes` (Number) How many minutes after the last alert linked to an open incident a new matching alert still joins it instead of declaring a new incident.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `incident_severity_id` (String) ID of the severity of the incidents this rule declares. Empty gives each incident the severity that corresponds to its alert's. The ID of a `oneuptime_incident_severity`.
- `is_enabled` (Boolean) Whether this rule is enabled.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `monitor_description_pattern` (String) Regular expression pattern to match monitor descriptions. Leave empty to match any monitor description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_name_pattern` (String) Regular expression pattern to match monitor names. Leave empty to match any monitor name. Example: 'prod-.*' matches monitors starting with 'prod-'. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `name` (String) Name of this alert incident rule.
- `order` (Number) Where this rule sits in the list. Rules are checked from the top of the list down, lowest number first, and the first enabled one that matches an alert decides. A new rule is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them.
- `show_incident_on_status_page` (Boolean) Whether the incidents this rule declares are shown on the status pages that list their monitor, and their subscribers notified, as for any incident declared with Show on Status Page on.

### Read-Only

- `alert_labels` (Set of String) Only declare incidents from alerts that have at least one of these labels. Leave empty to match alerts regardless of alert labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `alert_severities` (Set of String) Only declare incidents from alerts with these severities. Leave empty to match alerts of any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_alert_severity` resources.
- `created_at` (String) Date and Time when the object was created.
- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: read it with `jsondecode()`.
- `emptied_limits` (String) The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `monitor_labels` (Set of String) Only declare incidents from alerts raised by monitors that have at least one of these labels. Leave empty to match alerts regardless of monitor labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `monitors` (Set of String) Only declare incidents from alerts raised by these monitors. Leave empty to match alerts from any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
