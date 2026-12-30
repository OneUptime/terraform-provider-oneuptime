---
page_title: "oneuptime_openstack_cloud_owner_rule Resource - oneuptime"
subcategory: "Infrastructure"
description: |-
  Configure rules for automatically assigning owner users and teams when matching OpenStack clouds are created
---

# oneuptime_openstack_cloud_owner_rule (Resource)

Configure rules for automatically assigning owner users and teams when matching OpenStack clouds are created

~> **Renamed:** this resource was called `oneuptime_open_stack_cloud_owner_rule` before. The old name still works, but is deprecated. To switch, rename the resource in your configuration and add a `moved` block, so Terraform keeps the existing openstack cloud owner rule:

```terraform
moved {
  from = oneuptime_open_stack_cloud_owner_rule.example
  to   = oneuptime_openstack_cloud_owner_rule.example
}
```

## Example Usage

```terraform
resource "oneuptime_openstack_cloud_owner_rule" "example" {
  name        = "Example openstack cloud owner rule"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Name of this OpenStack cloud owner rule.

### Optional

- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `description` (String) Description of this OpenStack cloud owner rule.
- `is_enabled` (Boolean) Whether this rule is enabled. Defaults to `true`.
- `notify_owners` (Boolean) Send notifications to owner users and teams when they are added by this rule. Defaults to `true`.
- `open_stack_cloud_description_pattern` (String) Regex (case-insensitive) matched against the OpenStack cloud description. Leave empty to match any description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `open_stack_cloud_labels` (Set of String) Only trigger for OpenStack clouds that have at least one of these labels. Leave empty to match regardless of labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `open_stack_cloud_name_pattern` (String) Regex (case-insensitive) matched against the OpenStack cloud name. Leave empty to match any name. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `open_stack_domain_id` (String) Keystone's ID for one domain. Set, this rule adds its owners to every alert and incident that reaches a project in that domain instead of to the cloud.
- `open_stack_project_id` (String) Keystone's ID for one project. Set, this rule adds its owners to every alert and incident that reaches that project instead of to the cloud.
- `owner_teams` (Set of String) Teams to add as owners on the OpenStack cloud when this rule matches. IDs of `oneuptime_team` resources.
- `owner_user_emails` (Set of String) The email addresses of the people in `owner_users`, instead of their IDs: each one of someone in this project, or invited to it. Give one of the two.
- `owner_users` (Set of String) Users to add as owners on the OpenStack cloud when this rule matches. IDs of `oneuptime_user` records. Or name them by email address, in `owner_user_emails`.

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

Import an existing openstack cloud owner rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_openstack_cloud_owner_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_openstack_cloud_owner_rule.example <id>
```
