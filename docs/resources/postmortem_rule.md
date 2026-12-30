---
page_title: "oneuptime_postmortem_rule Resource - oneuptime"
subcategory: "Incidents"
description: |-
  Choose which resolved incidents OneUptime AI drafts a postmortem for, and the templates a draft may follow. With no rule, every resolved incident gets a draft; with rules, the first rule that matches decides.
---

# oneuptime_postmortem_rule (Resource)

Choose which resolved incidents OneUptime AI drafts a postmortem for, and the templates a draft may follow. With no rule, every resolved incident gets a draft; with rules, the first rule that matches decides.

## Example Usage

```terraform
resource "oneuptime_postmortem_rule" "example" {
  name        = "Example postmortem rule"
  description = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`order` is this postmortem rule's place among the postmortem rules of its project, lowest first. Setting it places this postmortem rule and moves no other, so a configuration that numbers every postmortem rule of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.postmortem_rules`:

```terraform
order = index(local.postmortem_rules, each.key) + 1
```

- Give each postmortem rule a number of its own: two postmortem rules at one number are shown the older first.
- A postmortem rule created without `order` goes after the last one of its project.
- Deleting a postmortem rule leaves a gap in the numbers, which changes nothing: postmortem rules go by their numbers, not by counting.
- Moving a postmortem rule in the OneUptime Dashboard numbers the project's postmortem rules 1..n again; the next plan shows that as changes to `order`.


## Schema

### Required

- `name` (String) Name of this postmortem rule.

### Optional

- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `description` (String) Description of this postmortem rule.
- `description_pattern` (String) Case-insensitive regex matched against the incident's description. Leave empty to match any description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `incident_severities` (Set of String) Match only incidents with these severities. Leave empty to match any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_incident_severity` resources.
- `is_enabled` (Boolean) Whether this rule is enabled. A disabled rule is skipped, as if it were not there. Defaults to `true`.
- `labels` (Set of String) Match only incidents that carry at least one of these labels. Leave empty to match any label. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `llm_provider_id` (String) ID of the LLM provider OneUptime AI uses for everything this rule drafts. Empty: the project's default provider, else the global one. The ID of a `oneuptime_llm_provider`.
- `monitor_labels` (Set of String) Match only when one of the incident's monitors carries at least one of these labels - the natural way to scope rules to environments (e.g. staging vs production). Leave empty to match any monitor label. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `monitors` (Set of String) Match only incidents from these monitors. Leave empty to match any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.
- `order` (Number) Where this rule sits in the list. Rules are evaluated from the top of the list down, lowest number first, and the first one that matches wins. A new rule is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).
- `postmortem_templates` (Set of String) The postmortem templates a draft for the incidents this rule matches may follow. Leave empty for OneUptime AI's standard outline. With more than one, OneUptime AI picks the one that fits the incident best. At most 10. IDs of `oneuptime_incident_postmortem_template` resources.
- `title_pattern` (String) Case-insensitive regex matched against the incident's title. Leave empty to match any title. A rule that has criteria goes by them until a setting like this one is written: see criteria.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object. The ID of a `oneuptime_user` (see the data source).
- `emptied_limits` (String) The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing postmortem rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_postmortem_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_postmortem_rule.example <id>
```
