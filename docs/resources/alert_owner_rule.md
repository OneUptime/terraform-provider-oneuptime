---
page_title: "oneuptime_alert_owner_rule Resource - oneuptime"
subcategory: "Alerts"
description: |-
  Configure rules for automatically assigning owner users and teams when matching alerts are created
---

# oneuptime_alert_owner_rule (Resource)

Configure rules for automatically assigning owner users and teams when matching alerts are created

## Example Usage

```terraform
resource "oneuptime_alert_owner_rule" "example" {
  name        = "Example alert owner rule"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Name of this alert owner rule.

### Optional

- `alert_description_pattern` (String) Regex (case-insensitive) matched against the alert description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `alert_labels` (Set of String) Only trigger for alerts that have at least one of these labels. Leave empty to match regardless of alert labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `alert_severities` (Set of String) Only trigger for alerts with these severities. Leave empty to match alerts of any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_alert_severity` resources.
- `alert_title_pattern` (String) Regex (case-insensitive) matched against the alert title. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `creator_teams` (Set of String) Teams added as owners when the person who creates a matching alert is a member of them. Alerts with no creator get none. IDs of `oneuptime_team` resources.
- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `description` (String) Description of this alert owner rule.
- `inherit_owners_from_docker_hosts` (Boolean) When this rule matches, also assign every owner of the alert's affected Docker hosts to the alert. Defaults to `false`.
- `inherit_owners_from_hosts` (Boolean) When this rule matches, also assign every owner of the alert's affected hosts to the alert. Defaults to `false`.
- `inherit_owners_from_kubernetes_clusters` (Boolean) When this rule matches, also assign every owner of the alert's affected Kubernetes clusters to the alert. Defaults to `false`.
- `inherit_owners_from_monitors` (Boolean) When this rule matches, also assign every owner of the alert's monitor to the alert. Defaults to `false`.
- `inherit_owners_from_podman_hosts` (Boolean) When this rule matches, also assign every owner of the alert's affected Podman hosts to the alert. Defaults to `false`.
- `inherit_owners_from_services` (Boolean) When this rule matches, also assign every owner of the alert's affected services to the alert. Defaults to `false`.
- `is_enabled` (Boolean) Whether this rule is enabled. Defaults to `true`.
- `monitor_description_pattern` (String) Regex (case-insensitive) matched against the alert's monitor description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_labels` (Set of String) Only trigger for alerts from monitors that have at least one of these labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `monitor_name_pattern` (String) Regex (case-insensitive) matched against the alert's monitor name. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `monitor_type` (String) Only trigger for alerts from monitors of this type (for example, SSL Certificate or Ping). Leave empty to trigger for alerts from any monitor type. A rule that has criteria goes by them until a setting like this one is written: see criteria. Allowed values: `Manual`, `Website`, `API`, `Ping`, `Kubernetes`, `Docker`, `Host`, `Podman`, `Docker Swarm`, `Proxmox`, `OpenStack`, `VMware`, `XCP-ng`, `Ceph`, `Storage Array`, `IoT Device`, `IP`, `Incoming Request`, `Incoming Email`, `Port`, `Server`, `SSL Certificate`, `SQL Query`, `Database`, `Synthetic Monitor`, `Custom JavaScript Code`, `Logs`, `Metrics`, `Traces`, `Exceptions`, `Profiles`, `Security Events`, `AI / LLM`, `Network Device`, `DNS`, `DNSSEC`, `NTP`, `Domain`, `External Status Page`, `Probe Status`.
- `monitors` (Set of String) Only trigger for alerts from these monitors. Leave empty to match alerts from any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.
- `notify_owners` (Boolean) Send notifications to owner users and teams when they are added by this rule. Defaults to `true`.
- `owner_teams` (Set of String) Teams to add as owners on the alert when this rule matches. IDs of `oneuptime_team` resources.
- `owner_user_emails` (Set of String) The email addresses of the people in `owner_users`, instead of their IDs: each one of someone in this project, or invited to it. Give one of the two.
- `owner_users` (Set of String) Users to add as owners on the alert when this rule matches. IDs of `oneuptime_user` records. Or name them by email address, in `owner_user_emails`.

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

Import an existing alert owner rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_alert_owner_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_alert_owner_rule.example <id>
```
