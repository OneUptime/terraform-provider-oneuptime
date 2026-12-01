---
page_title: "oneuptime_service Resource - oneuptime"
subcategory: "Telemetry & Dashboards"
description: |-
  An application or microservice you run. OneUptime adds one the first time its telemetry arrives, named by its service.name, and brings its logs, traces, metrics, exceptions, incidents and owners together.
---

# oneuptime_service (Resource)

An application or microservice you run. OneUptime adds one the first time its telemetry arrives, named by its service.name, and brings its logs, traces, metrics, exceptions, incidents and owners together.

## Example Usage

```terraform
resource "oneuptime_service" "example" {
  name        = "Example service"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Any friendly name of this object.

### Optional

- `custom_fields` (String) Custom fields on this service. A JSON value: write it with `jsonencode()`.
- `default_on_call_duty_policy_id` (String) ID of the default on-call policy responsible for this service. The ID of a `oneuptime_on_call_policy`.
- `description` (String) Friendly description that will help you remember.
- `is_archived` (Boolean) Is this service archived? Archived services are hidden from lists but keep collecting telemetry. Defaults to `false`.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `lifecycle_value` (String) Current lifecycle stage of this service (Experimental, Production, Deprecated, or End of Life). Allowed values: `Experimental`, `Production`, `Deprecated`, `End of Life`.
- `metric_cardinality_budget` (Number) Max number of distinct metric series this service may emit per metric. When exceeded, the highest-cardinality attribute is auto-bucketed. Null inherits the project default.
- `metric_downsampling_retention_days` (String) Per-tier retention override (raw, 1m, 5m, 1h, 1d) in days. Null fields inherit the project default. A JSON value: write it with `jsonencode()`.
- `repository_url` (String) Link to the source code repository for this service.
- `retain_telemetry_data_for_days` (Number) Number of days to retain telemetry data for this service. Leave blank to use the project-wide default.
- `runbook_url` (String) Link to the primary operational runbook for this service.
- `service_color` (String) Color for this service.
- `service_language` (String) Language in which this service is written. Allowed values: `NodeJS`, `React`, `Python`, `Ruby`, `Go`, `Java`, `PHP`, `C#`, `C++`, `Rust`, `Swift`, `Kotlin`, `TypeScript`, `JavaScript`, `Shell`, `Markdown`, `Other`.
- `service_tier` (String) Business criticality tier of this service. Allowed values: `Tier 1 (Critical)`, `Tier 2 (High)`, `Tier 3 (Standard)`, `Tier 4 (Low)`.
- `tech_stack` (String) Tech stack used in the service. This will help other developers understand the service better. A JSON value: write it with `jsonencode()`.
- `telemetry_retention_config` (String) Per-pillar retention overrides for this service (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the service default, then the project's retention settings. A JSON value: write it with `jsonencode()`.
- `telemetry_service_name` (String) The OpenTelemetry service.name attribute matched to this service. Decoupled from Display Name so renaming a service never creates a duplicate on ingest. Optional for non-OTel services.

### Read-Only

- `archived_at` (String) When was this service archived?
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `cloud_account_id` (String) Last-seen value of the cloud.account.id OpenTelemetry resource attribute.
- `cloud_platform` (String) Last-seen value of the cloud.platform OpenTelemetry resource attribute, e.g. aws_ecs, gcp_cloud_run, aws_lambda.
- `cloud_provider` (String) Last-seen value of the cloud.provider OpenTelemetry resource attribute, e.g. aws, gcp, azure.
- `cloud_region` (String) Last-seen value of the cloud.region OpenTelemetry resource attribute, e.g. us-east-1.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `deployment_environment` (String) Last-seen value of the deployment.environment.name (or deployment.environment) OpenTelemetry resource attribute, e.g. production, staging.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_seen_at` (String) When telemetry was last received for this service.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `runtime_name` (String) Last-seen value of the process.runtime.name OpenTelemetry resource attribute, e.g. nodejs, go, OpenJDK Runtime Environment.
- `runtime_version` (String) Last-seen value of the process.runtime.version OpenTelemetry resource attribute.
- `service_namespace` (String) Last-seen value of the service.namespace OpenTelemetry resource attribute.
- `service_version` (String) Last-seen value of the service.version OpenTelemetry resource attribute.
- `slug` (String) Friendly globally unique name for your object.
- `telemetry_sdk_language` (String) Last-seen value of the telemetry.sdk.language OpenTelemetry resource attribute, e.g. java, dotnet, nodejs, python, go. Drives technology-specific golden metrics on the service overview.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing service by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_service.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_service.example <id>
```
