---
page_title: "oneuptime_escalation_rule_schedule Resource - oneuptime"
subcategory: "On-Call & Escalation"
description: |-
  Add on-call schedules to your escalation rules.
---

# oneuptime_escalation_rule_schedule (Resource)

Add on-call schedules to your escalation rules.

~> **Renamed:** this resource was called `oneuptime_schedules_on_call_duty_escalation_rule` before. The old name still works, but is deprecated. To switch, rename the resource in your configuration and add a `moved` block, so Terraform keeps the existing escalation rule schedule:

```terraform
moved {
  from = oneuptime_schedules_on_call_duty_escalation_rule.example
  to   = oneuptime_escalation_rule_schedule.example
}
```

## Example Usage

```terraform
resource "oneuptime_escalation_rule_schedule" "example" {
  on_call_duty_policy_escalation_rule_id = oneuptime_escalation_rule.example.id
  on_call_duty_policy_id                 = oneuptime_on_call_policy.example.id
  on_call_duty_policy_schedule_id        = oneuptime_on_call_policy_schedule.example.id
}
```

## Schema

### Required

- `on_call_duty_policy_escalation_rule_id` (String) ID of the escalation rule that pages the schedule. The ID of a `oneuptime_escalation_rule`. Changing it makes Terraform replace the resource.
- `on_call_duty_policy_id` (String) ID of the on-call policy the escalation rule is in. The ID of a `oneuptime_on_call_policy`. Changing it makes Terraform replace the resource.
- `on_call_duty_policy_schedule_id` (String) ID of the on-call schedule the escalation rule pages: whoever is on call in it. The ID of a `oneuptime_on_call_policy_schedule`. Changing it makes Terraform replace the resource.

### Optional

- `page_next_in_rotation` (Boolean) When true, the escalation rule pages the next person in this schedule's rotation - the person after whoever is on call, passing over anyone who is away - instead of whoever is on call. Use it on the level after the one that pages the schedule, so a page nobody acknowledges goes to the backup from the same rotation. Defaults to `false`. Changing it makes Terraform replace the resource.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing escalation rule schedule by its escalation rule and its `on_call_duty_policy_schedule_id`, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_escalation_rule_schedule.example
  id = "<on_call_duty_policy_escalation_rule_id>/<on_call_duty_policy_schedule_id>"
}
```

or on the command line:

```shell
terraform import oneuptime_escalation_rule_schedule.example <on_call_duty_policy_escalation_rule_id>/<on_call_duty_policy_schedule_id>
```

Its own ID works too.
