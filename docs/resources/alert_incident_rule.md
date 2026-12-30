---
page_title: "oneuptime_alert_incident_rule Resource - oneuptime"
subcategory: "Alerts"
description: |-
  Declare an incident automatically from alerts that match, right away or once an alert has stayed unresolved for a while. The first rule that matches, from the top of the list down, decides.
---

# oneuptime_alert_incident_rule (Resource)

Declare an incident automatically from alerts that match, right away or once an alert has stayed unresolved for a while. The first rule that matches, from the top of the list down, decides.

## Example Usage

```terraform
resource "oneuptime_alert_incident_rule" "example" {
  name        = "Example alert incident rule"
  description = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`order` is this alert incident rule's place among the alert incident rules of its project, lowest first. Setting it places this alert incident rule and moves no other, so a configuration that numbers every alert incident rule of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.alert_incident_rules`:

```terraform
order = index(local.alert_incident_rules, each.key) + 1
```

- Give each alert incident rule a number of its own: two alert incident rules at one number are shown the older first.
- An alert incident rule created without `order` goes after the last one of its project.
- Deleting an alert incident rule leaves a gap in the numbers, which changes nothing: alert incident rules go by their numbers, not by counting.
- Moving an alert incident rule in the OneUptime Dashboard numbers the project's alert incident rules 1..n again; the next plan shows that as changes to `order`.


## Schema

### Required

- `name` (String) Name of this alert incident rule.

### Optional

- `alert_description_pattern` (String) Regular expression pattern to match alert descriptions. Leave empty to match any description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `alert_labels` (Set of String) Only declare incidents from alerts that have at least one of these labels. Leave empty to match alerts regardless of alert labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `alert_severities` (Set of String) Only declare incidents from alerts with these severities. Leave empty to match alerts of any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_alert_severity` resources.
- `alert_title_pattern` (String) Regular expression pattern to match alert titles. Leave empty to match any title. Example: 'CPU.*high' matches titles containing 'CPU' followed by 'high'. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `declare_after_in_minutes` (Number) How long a matching alert must stay unresolved before the incident is declared, in whole minutes from when the alert was created. 0 declares it as soon as the alert is created. An alert resolved before the wait is up never becomes an incident. Defaults to `0`.
- `description` (String) Description of this alert incident rule.
- `enable_grouping_time_window` (Boolean) When enabled, a matching alert joins an open incident only if it arrives within the grouping time window of the last alert linked to that incident. When off, matching alerts keep joining while the incident is open. Defaults to `true`.
- `group_alerts_into_existing_incident` (Boolean) When enabled, matching alerts are linked to an open incident already declared by this rule with the same grouping key instead of declaring a new incident for every alert. Defaults to `false`.
- `group_by_affected_resource` (Boolean) When grouping into an existing incident, group alerts that affect the same resources (such as a network device, host, cluster or service) into the same incident, even across different monitors. Defaults to `false`.
- `group_by_alert_labels` (Boolean) When grouping into an existing incident, keep alerts with different sets of alert labels in separate incidents. Defaults to `false`.
- `group_by_alert_title` (Boolean) When grouping into an existing incident, group alerts with the same title (ignoring case and numbers) into the same incident. Defaults to `false`.
- `group_by_monitor` (Boolean) When grouping into an existing incident, keep alerts from different monitors in separate incidents. Defaults to `false`.
- `group_by_monitor_labels` (Boolean) When grouping into an existing incident, keep alerts from monitors with different sets of labels in separate incidents. Defaults to `false`.
- `group_by_severity` (Boolean) When grouping into an existing incident, keep alerts with different severities in separate incidents. Defaults to `false`.
- `grouping_time_window_minutes` (Number) How many minutes after the last alert linked to an open incident a new matching alert still joins it instead of declaring a new incident. Defaults to `60`.
- `incident_severity_id` (String) ID of the severity of the incidents this rule declares. Empty gives each incident the severity that corresponds to its alert's. The ID of a `oneuptime_incident_severity`.
- `is_enabled` (Boolean) Whether this rule is enabled. Defaults to `true`.
- `monitor_description_pattern` (String) Regular expression pattern to match monitor descriptions. Leave empty to match any monitor description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_labels` (Set of String) Only declare incidents from alerts raised by monitors that have at least one of these labels. Leave empty to match alerts regardless of monitor labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `monitor_name_pattern` (String) Regular expression pattern to match monitor names. Leave empty to match any monitor name. Example: 'prod-.*' matches monitors starting with 'prod-'. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitors` (Set of String) Only declare incidents from alerts raised by these monitors. Leave empty to match alerts from any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.
- `order` (Number) Where this rule sits in the list. Rules are checked from the top of the list down, lowest number first, and the first enabled one that matches an alert decides. A new rule is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).
- `show_incident_on_status_page` (Boolean) Whether the incidents this rule declares are shown on the status pages that list their monitor, and their subscribers notified, as for any incident declared with Show on Status Page on. Defaults to `true`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `emptied_limits` (String) The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing alert incident rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_alert_incident_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_alert_incident_rule.example <id>
```
