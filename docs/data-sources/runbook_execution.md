---
page_title: "oneuptime_runbook_execution Data Source - oneuptime"
subcategory: "Runbooks & Runners"
description: |-
  A single run of a Runbook.
---

# oneuptime_runbook_execution (Data Source)

A single run of a Runbook.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one runbook execution may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_runbook_execution" "example" {
  alert_id = oneuptime_alert.example.id
}

# Or by id:
data "oneuptime_runbook_execution" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `alert_id` (String) ID of the alert that triggered or hosts this runbook execution. The ID of a `oneuptime_alert`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `failure_reason` (String) Reason this runbook execution failed (if it did).
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `incident_id` (String) ID of the incident that triggered or hosts this runbook execution. The ID of a `oneuptime_incident`.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `requeue_count` (Number) How many times OneUptime queued this execution again because its job in the queue was lost before a worker took it, for example when Valkey restarted. Written by OneUptime alone.
- `runbook_id` (String) ID of the Runbook this execution belongs to. The ID of a `oneuptime_runbook`.
- `runbook_name_snapshot` (String) Name of the runbook at the time this execution was created (preserved even if the runbook is later renamed or deleted).
- `scheduled_maintenance_id` (String) ID of the maintenance event that triggered this runbook execution. The ID of a `oneuptime_scheduled_maintenance_event`.
- `status` (String) Current status of this runbook execution.
- `trigger_type` (String) What started this run: "Manual" (a person, or the API), "Rule" (a runbook rule), "AutoRemediation", "AI" (OneUptime AI), "Schedule" (the runbook's schedule) or "Webhook" (a call to the runbook's webhook URL). Empty for runs started before it was recorded.
- `triggered_by_user_id` (String) ID of the User who triggered this runbook execution. The ID of a `oneuptime_user` (see the data source).

### Read-Only

- `completed_at` (String) Time at which this runbook execution completed.
- `created_at` (String) Date and Time when the object was created.
- `inputs` (String) The values this run was started with: the JSON body of the webhook call that started it. Steps read them as data - Bash as ONEUPTIME_INPUT_<NAME> environment variables, JavaScript as args.inputs - never as script text. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_requeued_at` (String) When OneUptime last queued this execution again because its job in the queue was lost before a worker took it. Empty when it never was.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `started_at` (String) Time at which this runbook execution started.
- `step_executions` (String) Per-step execution state. Each entry mirrors a step from the runbook with status, output, and timestamps. A JSON value: read it with `jsondecode()`.
- `stuck_after` (String) When this execution, while running, is failed as stuck unless it moves on: the time limit of the step it is running, and a grace period. Worked out by OneUptime as the execution runs; empty while it waits on a person, and no longer used once it has ended.
- `trigger_details` (String) More about what started this run: for a scheduled run, the time it was due (scheduledFor) and whether it made up for times OneUptime missed (isCatchUp) or waited for the run before it (waitedForPreviousRun); for a webhook call, the address it came from (callerIp). A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
