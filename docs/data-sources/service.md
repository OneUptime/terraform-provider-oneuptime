---
page_title: "oneuptime_service Data Source - oneuptime"
subcategory: "Telemetry & Dashboards"
description: |-
  An application or microservice you run. OneUptime adds one the first time its telemetry arrives, named by its service.name, and brings its logs, traces, metrics, exceptions, incidents and owners together.
---

# oneuptime_service (Data Source)

An application or microservice you run. OneUptime adds one the first time its telemetry arrives, named by its service.name, and brings its logs, traces, metrics, exceptions, incidents and owners together.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one service may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_service" "example" {
  name = "Example service"
}

# Or by id:
data "oneuptime_service" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `cloud_account_id` (String) Last-seen value of the cloud.account.id OpenTelemetry resource attribute.
- `cloud_platform` (String) Last-seen value of the cloud.platform OpenTelemetry resource attribute, e.g. aws_ecs, gcp_cloud_run, aws_lambda.
- `cloud_provider` (String) Last-seen value of the cloud.provider OpenTelemetry resource attribute, e.g. aws, gcp, azure.
- `cloud_region` (String) Last-seen value of the cloud.region OpenTelemetry resource attribute, e.g. us-east-1.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `default_on_call_duty_policy_id` (String) ID of the default on-call policy responsible for this service. The ID of a `oneuptime_on_call_policy`.
- `deployment_environment` (String) Last-seen value of the deployment.environment.name (or deployment.environment) OpenTelemetry resource attribute, e.g. production, staging.
- `description` (String) Friendly description that will help you remember.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_archived` (Boolean) Is this service archived? Archived services are hidden from lists but keep collecting telemetry.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `lifecycle_value` (String) Current lifecycle stage of this service (Experimental, Production, Deprecated, or End of Life).
- `metric_cardinality_budget` (Number) Not enforced: OneUptime does not limit how many series a service sends of one metric. Use metric pipeline rules to remove an attribute that has too many values, or to drop a metric.
- `name` (String) Any friendly name of this object.
- `repository_url` (String) Link to the source code repository for this service.
- `retain_telemetry_data_for_days` (Number) Number of days to retain telemetry data for this service. Leave blank to use the project-wide default.
- `runbook_url` (String) Link to the primary operational runbook for this service.
- `runtime_name` (String) Last-seen value of the process.runtime.name OpenTelemetry resource attribute, e.g. nodejs, go, OpenJDK Runtime Environment.
- `runtime_version` (String) Last-seen value of the process.runtime.version OpenTelemetry resource attribute.
- `service_namespace` (String) Last-seen value of the service.namespace OpenTelemetry resource attribute.
- `service_tier` (String) Business criticality tier of this service.
- `service_version` (String) Last-seen value of the service.version OpenTelemetry resource attribute.
- `slug` (String) Friendly globally unique name for your object.
- `telemetry_sdk_language` (String) Last-seen value of the telemetry.sdk.language OpenTelemetry resource attribute, e.g. java, dotnet, nodejs, python, go. Drives technology-specific golden metrics on the service overview.
- `telemetry_service_name` (String) The OpenTelemetry service.name attribute matched to this service. Decoupled from Display Name so renaming a service never creates a duplicate on ingest. Optional for non-OTel services.

### Read-Only

- `archived_at` (String) When was this service archived?
- `created_at` (String) Date and Time when the object was created.
- `custom_fields` (String) Custom fields on this service. A JSON value: read it with `jsondecode()`.
- `labels` (Set of String) Labels to group and filter by. IDs of `oneuptime_label` resources.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_seen_at` (String) When telemetry was last received for this service.
- `metric_downsampling_retention_days` (String) Not enforced: every resolution of this service's metrics (raw, 1m, 5m, 1h, 1d) is kept equally long. Use Telemetry Data Retention Overrides or Retain Telemetry Data For Days to set how long. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `service_color` (String) Color for this service.
- `tech_stack` (String) Tech stack used in the service. This will help other developers understand the service better. A JSON value: read it with `jsondecode()`.
- `telemetry_retention_config` (String) Per-pillar retention overrides for this service (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the service default, then the project's retention settings. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
