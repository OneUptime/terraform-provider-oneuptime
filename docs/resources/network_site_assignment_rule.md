---
page_title: "oneuptime_network_site_assignment_rule Resource - oneuptime"
subcategory: "Network"
description: |-
  Rules that automatically assign discovered Network Devices and Endpoints to a Network Site by subnet CIDR or hostname pattern. At least one of the two matchers must be set.
---

# oneuptime_network_site_assignment_rule (Resource)

Rules that automatically assign discovered Network Devices and Endpoints to a Network Site by subnet CIDR or hostname pattern. At least one of the two matchers must be set.

## Example Usage

```terraform
resource "oneuptime_network_site_assignment_rule" "example" {
  site_id = oneuptime_network_site.example.id
}
```

<a id="order"></a>
## Order

`priority` is this network site assignment rule's place among the network site assignment rules of its project, the highest number first. Setting it places this network site assignment rule and moves no other, so a configuration that numbers every network site assignment rule of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.network_site_assignment_rules`:

```terraform
priority = length(local.network_site_assignment_rules) - index(local.network_site_assignment_rules, each.key)
```

- Give each network site assignment rule a number of its own: two network site assignment rules at one number are shown the older first.
- A network site assignment rule created without `priority` goes below the last one of its project, one number lower.
- Deleting a network site assignment rule leaves a gap in the numbers, which changes nothing: network site assignment rules go by their numbers, not by counting.
- Moving a network site assignment rule in the OneUptime Dashboard numbers the project's network site assignment rules n..1 again; the next plan shows that as changes to `priority`.


## Schema

### Required

- `site_id` (String) ID of the Network Site matched resources are assigned to. The ID of a `oneuptime_network_site`.

### Optional

- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `hostname_pattern` (String) Devices whose hostname, SNMP system name, display name or DNS name matches this wildcard pattern are assigned to the site. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `priority` (Number) Where this rule sits in the list: when several rules match a device, the one highest in the list wins. The rule at the top has the highest number. A new rule is added to the end of the list, with the lowest number. Setting a number places this rule there and moves no other rule: two rules at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).
- `subnet_cidr` (String) Devices and endpoints with an IP in this CIDR are assigned to the site. A rule that has criteria goes by them until a setting like this one is written: see criteria.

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

Import an existing network site assignment rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_network_site_assignment_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_network_site_assignment_rule.example <id>
```
