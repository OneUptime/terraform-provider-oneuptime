---
page_title: "oneuptime_user_override Resource - oneuptime"
subcategory: "On-Call & Escalation"
description: |-
  While someone is away, a user override sends the alerts that would page them to the person who covers, for a set time. With nobody named to cover, it skips them instead: each of their turns in an on-call schedule goes to the next person in the rotation. An override on an on-call schedule applies to their shifts on that schedule only, whichever on-call policies page it. An override on an on-call policy applies to that policy only. One on neither applies to every on-call policy. Where several apply at once, the one on the schedule is used, then the one on the policy, then the one for every policy. One person's overrides on the same schedule, on the same policy, or for every policy, may not overlap in time.
---

# oneuptime_user_override (Resource)

While someone is away, a user override sends the alerts that would page them to the person who covers, for a set time. With nobody named to cover, it skips them instead: each of their turns in an on-call schedule goes to the next person in the rotation. An override on an on-call schedule applies to their shifts on that schedule only, whichever on-call policies page it. An override on an on-call policy applies to that policy only. One on neither applies to every on-call policy. Where several apply at once, the one on the schedule is used, then the one on the policy, then the one for every policy. One person's overrides on the same schedule, on the same policy, or for every policy, may not overlap in time.

## Example Usage

```terraform
resource "oneuptime_user_override" "example" {
  ends_at             = "2030-01-01T00:00:00Z"
  starts_at           = "2030-01-01T00:00:00Z"
  override_user_email = "alice@example.com"
}
```

## Schema

### Required

- `ends_at` (String) When the override ends, which has to be after it starts. From then on, alerts page the Override User again, and their turns in each rotation are theirs again. It can be changed until the override ends, to a time from now on: an end of now ends it now.
- `starts_at` (String) When the override starts sending the Override User's alerts to the Route Alerts To User - or, with none, skipping their turns. It can be changed until the override starts, to a time from now on.

### Optional

- `on_call_duty_policy_id` (String) ID of the on-call policy this override applies to. Leave it empty for an override on an on-call schedule, or for a global override, which applies to every on-call policy. The ID of a `oneuptime_on_call_policy`. Changing it makes Terraform replace the resource.
- `on_call_duty_policy_schedule_id` (String) ID of the on-call schedule this override applies to: the shifts of the user who is away on this schedule, and nothing else, whichever on-call policies page it, now or later. An override is on a schedule, on an on-call policy, or on neither for a global override, never on both. The ID of a `oneuptime_on_call_policy_schedule`. Changing it makes Terraform replace the resource.
- `override_user_email` (String) The email address of the person in `override_user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.
- `override_user_id` (String) ID of the user who is away. While the override is in force, alerts that would page this user go to the user in Route Alerts To User ID instead. With no Route Alerts To User ID, they are skipped: each of their turns in an on-call schedule goes to the next person in the rotation who is not away. The ID of a `oneuptime_user` (see the data source). Or name them by email address, in `override_user_email`. Changing it makes Terraform replace the resource.
- `route_alerts_to_user_email` (String) The email address of the person in `route_alerts_to_user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.
- `route_alerts_to_user_id` (String) ID of the user who covers. While the override is in force, this user gets the alerts that would page the user in Override User ID. Leave it empty to skip that user instead: each of their turns in an on-call schedule goes to the next person in the rotation who is not away, and teams and escalation rules that name them do not page them until the override ends. The ID of a `oneuptime_user` (see the data source). Or name them by email address, in `route_alerts_to_user_email`.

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

Import an existing user override by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_user_override.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_user_override.example <id>
```
