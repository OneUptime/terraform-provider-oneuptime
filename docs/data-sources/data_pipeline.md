---
page_title: "oneuptime_data_pipeline Data Source - oneuptime"
subcategory: "Other"
description: |-
  A job that moves data - an Airflow task, a Spark job, a dbt model - as its OpenLineage events describe it, with how its last run went.
---

# oneuptime_data_pipeline (Data Source)

A job that moves data - an Airflow task, a Spark job, a dbt model - as its OpenLineage events describe it, with how its last run went.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one data pipeline may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_data_pipeline" "example" {
  created_by_actor_id = "example-created-by-actor-id"
}

# Or by id:
data "oneuptime_data_pipeline" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `circuit_breaker_stops_on_late_tables` (Boolean) Whether the pipeline's circuit breaker also stops a run when a table it reads is late. A failing check always stops it.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) What the pipeline does and who relies on it, in your own words.
- `expected_run_interval_in_seconds` (Number) The longest the pipeline goes between runs on its schedule, in seconds: the longest gap between the starts of its last 50 runs, once there are five.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `job_name` (String) The job's OpenLineage name, such as orders_daily.load_orders.
- `job_namespace` (String) The job's OpenLineage namespace: where it runs, such as airflow://prod.
- `last_error_message` (String) The error the latest failed run reported.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_run_duration_in_seconds` (Number) How long the latest finished run took, in seconds.
- `last_run_id` (String) The OpenLineage run id of the pipeline's latest run.
- `last_run_state` (String) How the latest run stands: Running, Complete, Fail or Abort.
- `pipeline_key` (String) The job's namespace and name together: what its events are matched by.
- `run_count` (Number) How many runs OneUptime has seen.
- `typical_run_duration_in_seconds` (Number) How long a run usually takes, in seconds: the median of the last 20 completed runs, once there are five.

### Read-Only

- `circuit_breaker_checked_at` (String) When the pipeline's circuit breaker was last asked whether it may run.
- `circuit_breaker_stopped_at` (String) When the pipeline's circuit breaker stopped a run because a table it reads failed a check or was late. Empty once it says go again, or a run starts after it.
- `created_at` (String) Date and Time when the object was created.
- `first_seen_at` (String) When the pipeline's first event arrived.
- `inputs` (String) The datasets the pipeline reads, as namespace and name. A JSON value: read it with `jsondecode()`.
- `last_failure_at` (String) When a run last failed or was aborted.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_run_ended_at` (String) When the latest run ended.
- `last_run_started_at` (String) When the latest run started.
- `last_success_at` (String) When a run last completed.
- `late_at` (String) When the pipeline is late if no run has started by then: its expected interval after its last start, plus a quarter of it and at least fifteen minutes. Empty until it has a schedule to judge by.
- `outputs` (String) The datasets the pipeline writes, as namespace and name. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
