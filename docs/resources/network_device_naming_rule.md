---
page_title: "oneuptime_network_device_naming_rule Resource - oneuptime"
subcategory: "Network"
description: |-
  Rules that name network devices by your naming convention: which devices, and a name pattern such as UN{site.code}{lookup}. The first enabled rule that matches a device names it when discovery imports it, and the rules can be applied to the devices you already have.
---

# oneuptime_network_device_naming_rule (Resource)

Rules that name network devices by your naming convention: which devices, and a name pattern such as UN{site.code}{lookup}. The first enabled rule that matches a device names it when discovery imports it, and the rules can be applied to the devices you already have.

## Example Usage

```terraform
resource "oneuptime_network_device_naming_rule" "example" {
  name         = "Example network device naming rule"
  name_pattern = "UN{site.code}{lookup}"
  description  = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`priority` is this network device naming rule's place among the network device naming rules of its project, the highest number first. Setting it places this network device naming rule and moves no other, so a configuration that numbers every network device naming rule of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.network_device_naming_rules`:

```terraform
priority = length(local.network_device_naming_rules) - index(local.network_device_naming_rules, each.key)
```

- Give each network device naming rule a number of its own: two network device naming rules at one number are shown the older first.
- A network device naming rule created without `priority` goes below the last one of its project, one number lower.
- Deleting a network device naming rule leaves a gap in the numbers, which changes nothing: network device naming rules go by their numbers, not by counting.
- Moving a network device naming rule in the OneUptime Dashboard numbers the project's network device naming rules n..1 again; the next plan shows that as changes to `priority`.


## Schema

### Required

- `name` (String) A name for this rule, such as Menu boards.
- `name_pattern` (String) What matched devices are called. Text, with placeholders in curly braces filled in from each device: {site.code}, {site}, {discoveredName}, {ip}, {ip.1} to {ip.4}, {mac}, {vendor} and {lookup}, the value of the rule's lookup table. {n}, {nn}, {nnn} or {nnnn} is the lowest number that makes the name unique. A placeholder can be followed by filters: {vendor|first:3|upper}, with upper, lower, first:N, last:N, digits and nospaces.

### Optional

- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `description` (String) What this rule is for.
- `discovered_name_pattern` (String) Regex or * wildcard pattern (case-insensitive) matched against the name discovery found for the device. Leave empty to match any name. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `ip_match_target` (String) Only devices whose IP address is in this range: a CIDR such as 10.48.145.0/24, or octet ranges such as 10.0-255.0-255.150-159, where * is any number (10.*.*.51). Leave empty to match any address. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `is_enabled` (Boolean) Whether this rule names devices. A disabled rule is skipped and the next one is tried. Defaults to `true`.
- `lookup_entries` (String) Rows of a key and the value it stands for, put where the name pattern says {lookup}. A device whose key has no row is left to the next rule. A JSON value: write it with `jsonencode()`.
- `lookup_key` (String) What the rows of the lookup table are keyed by: lastIpOctet (the last part of the device's IP address), ipAddress, macAddress or discoveredName.
- `mac_address_pattern` (String) Regex or * wildcard pattern (case-insensitive) matched against the device's MAC address, in any spelling: 00:05:0b*, 00-05-0B* and 00050b* match the same devices. Leave empty to match any MAC address. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `priority` (Number) Where this rule sits in the list: the first enabled rule from the top that matches a device, and has every value its name pattern needs, names it. The rule at the top has the highest number. A new rule is added to the end of the list, with the lowest number. Setting a number places this rule there and moves no other rule: two rules at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).
- `sites` (Set of String) Only devices in one of these sites, or in a site below one of them. Leave empty to match devices in any site, or in none. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_network_site` resources.
- `vendor_pattern` (String) Regex or * wildcard pattern (case-insensitive) matched against who made the device. Leave empty to match any vendor. A rule that has criteria goes by them until a setting like this one is written: see criteria.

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

Import an existing network device naming rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_network_device_naming_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_network_device_naming_rule.example <id>
```
