---
page_title: "oneuptime_off_hours_schedule Data Source - oneuptime"
subcategory: "Other"
description: |-
  Schedules that stop non-production instances and databases outside working hours and start them again, picked by a cloud tag. The saving is the hours they no longer run.
---

# oneuptime_off_hours_schedule (Data Source)

Schedules that stop non-production instances and databases outside working hours and start them again, picked by a cloud tag. The saving is the hours they no longer run.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one off hours schedule may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_off_hours_schedule" "example" {
  name = "Example off hours schedule"
}

# Or by id:
data "oneuptime_off_hours_schedule" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `cloud_account_id` (String) ID of the account whose resources the schedule stops. Empty: every account of the project. The ID of a `oneuptime_cloud_account`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this schedule. The ID of a `oneuptime_user` (see the data source).
- `description` (String) What the schedule is for, in your team's words.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_enabled` (Boolean) Whether the schedule stops and starts its resources.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) What the schedule is called.
- `start_time` (String) When the resources start on a working day, as HH:MM on a 24-hour clock.
- `stop_time` (String) When the resources stop on a working day, as HH:MM on a 24-hour clock.
- `stops_databases` (Boolean) Whether the schedule stops databases (Amazon RDS).
- `stops_instances` (Boolean) Whether the schedule stops virtual machines and instances.
- `tag_key` (String) The cloud tag that picks the resources the schedule stops, such as Schedule.
- `tag_value` (String) The tag's value on the resources the schedule stops, such as office-hours.
- `timezone` (String) The time zone the working hours are in, as the IANA database names it.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_run_at` (String) When the schedule last looked at its resources. Empty until its first run after it is created, switched on or given other resources to stop.
- `last_run_summary` (String) What the schedule found and did last: the resources its tag matched, those it stopped and started, those it left alone and why, and the hours it saved this month. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of the project this schedule belongs to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
- `working_days` (String) The days resources run: Monday to Sunday. Every other day they stay stopped. A JSON value: read it with `jsondecode()`.
