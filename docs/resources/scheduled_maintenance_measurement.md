---
page_title: "oneuptime_scheduled_maintenance_measurement Resource - oneuptime"
subcategory: "Scheduled Maintenance"
description: |-
  A named duration between two points in a maintenance event's life, computed automatically for every event
---

# oneuptime_scheduled_maintenance_measurement (Resource)

A named duration between two points in a maintenance event's life, computed automatically for every event

## Example Usage

```terraform
resource "oneuptime_scheduled_maintenance_measurement" "example" {
  end_anchor_type   = "Created At"
  name              = "Example scheduled maintenance measurement"
  start_anchor_type = "Created At"
  description       = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`order` is this scheduled maintenance measurement's place among the scheduled maintenance measurements of its project, lowest first. Setting it places this scheduled maintenance measurement and moves no other, so a configuration that numbers every scheduled maintenance measurement of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.scheduled_maintenance_measurements`:

```terraform
order = index(local.scheduled_maintenance_measurements, each.key) + 1
```

- Give each scheduled maintenance measurement a number of its own: two scheduled maintenance measurements at one number are shown the older first.
- A scheduled maintenance measurement created without `order` goes after the last one of its project.
- Deleting a scheduled maintenance measurement leaves a gap in the numbers, which changes nothing: scheduled maintenance measurements go by their numbers, not by counting.
- Moving a scheduled maintenance measurement in the OneUptime Dashboard numbers the project's scheduled maintenance measurements 1..n again; the next plan shows that as changes to `order`.


## Schema

### Required

- `end_anchor_type` (String) Where the measurement ends - the moment the event was created, either end of the planned window, the start of its timeline, a specific state, or a state role. Allowed values: `Created At`, `Scheduled Starts At`, `Scheduled Ends At`, `Timeline Start`, `State Entered`, `State Role Entered`.
- `name` (String) Human readable name of this measurement, such as Start Delay. This is what charts call it.
- `start_anchor_type` (String) Where the measurement starts - the moment the event was created, either end of the planned window, the start of its timeline, a specific state, or a state role. Allowed values: `Created At`, `Scheduled Starts At`, `Scheduled Ends At`, `Timeline Start`, `State Entered`, `State Role Entered`.

### Optional

- `aggregation_type` (String) How this measurement's chart sums up many maintenance events by default - Avg (the default), P50, P90, P95, P99, Max or Min. View Chart in the dashboard opens the chart this way. Sum is deliberately absent: adding durations up across maintenance events produces a number with no meaning. Allowed values: `Avg`, `Max`, `Min`, `P50`, `P90`, `P95`, `P99`. Defaults to `Avg`.
- `description` (String) Description of what this measurement means to your team.
- `end_scheduled_maintenance_state_id` (String) ID of the state whose entry ends this measurement, when the end anchor is a specific state. The ID of a `oneuptime_scheduled_maintenance_state`.
- `end_scheduled_maintenance_state_role` (String) The role of the state that ends this measurement (Scheduled, Ongoing, Ended or Resolved), when the end anchor is a state role. Resolving by role keeps working when a project renames or replaces the state. Allowed values: `Scheduled`, `Ongoing`, `Ended`, `Resolved`.
- `end_state_occurrence` (String) Which entry to use when the end state is entered more than once - the first time it was entered, or the last. Allowed values: `First`, `Last`. Defaults to `First`.
- `is_enabled` (Boolean) Whether maintenance events are measured by it. While it is off, its numbers are neither on charts nor on the events' pages, past ones included. They come back when it is on again. Defaults to `true`.
- `key` (String) Stable, machine readable identifier for this measurement, unique within the project: lowercase letters, numbers and hyphens. Leave it out and it is made from the name - Time to Start becomes time-to-start, with -2, -3 and so on added when another measurement already has it. It is part of the metric name, so it cannot be changed once the measurement is created; to rename a measurement, change the Name instead. Changing it makes Terraform replace the resource.
- `order` (Number) Where this measurement appears in the list of measurements, lowest number first. A new measurement is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).
- `show_on_scheduled_maintenance_view` (Boolean) Whether this measurement is shown on the maintenance event page. Defaults to `true`.
- `start_scheduled_maintenance_state_id` (String) ID of the state whose entry starts this measurement, when the start anchor is a specific state. The ID of a `oneuptime_scheduled_maintenance_state`.
- `start_scheduled_maintenance_state_role` (String) The role of the state that starts this measurement (Scheduled, Ongoing, Ended or Resolved), when the start anchor is a state role. Resolving by role keeps working when a project renames or replaces the state. Allowed values: `Scheduled`, `Ongoing`, `Ended`, `Resolved`.
- `start_state_occurrence` (String) Which entry to use when the start state is entered more than once - the first time it was entered, or the last. Allowed values: `First`, `Last`. Defaults to `First`.
- `unit` (String) The unit this measurement's charts are in: seconds (the default), minutes, hours or days. Every value is worked out in seconds and stored that way on the maintenance event; each chart point is written in this unit, so a chart in hours reads 1.5 for an hour and a half. With seconds, charts show seconds, minutes, hours or days as the numbers grow. Changing it rewrites the measurement's chart points in the new unit. A value that is not a time unit charts in seconds. Defaults to `seconds`.

### Read-Only

- `backfill_completed_at` (String) When the backfill of this measurement over existing maintenance events finished.
- `backfill_cursor_created_at` (String) How far the backfill has walked this project, so a restart resumes instead of starting over.
- `backfill_cursor_id` (String) The ID of the last maintenance event the backfill worked out, which orders the events created at the same moment.
- `backfill_requested_at` (String) When a backfill of this measurement over existing maintenance events was requested.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `is_system_defined` (Boolean) Whether this measurement was created by OneUptime rather than by your team.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `metric_name` (String) Name of the metric this measurement writes to, derived from the key as oneuptime.scheduled-maintenance.measurement.<key>.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing scheduled maintenance measurement by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_scheduled_maintenance_measurement.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_scheduled_maintenance_measurement.example <id>
```
