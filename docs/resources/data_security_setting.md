---
page_title: "oneuptime_data_security_setting Resource - oneuptime"
subcategory: "Data Security"
description: |-
  How Data Security runs in a project: what it scans, how much it reads, and what it does when it finds a Critical issue.
---

# oneuptime_data_security_setting (Resource)

How Data Security runs in a project: what it scans, how much it reads, and what it does when it finds a Critical issue.

## Example Usage

```terraform
resource "oneuptime_data_security_setting" "example" {

}
```

## Schema

### Optional

- `alert_severity_id` (String) The severity of the alerts raised. The project's most severe when empty. The ID of a `oneuptime_alert_severity`.
- `allowed_values` (String) Values that are never findings, such as your own support address. A JSON value: write it with `jsonencode()`.
- `content_scan_interval_in_hours` (Number) How often a store's content is sampled again. Defaults to `24`.
- `declare_incidents_for_critical_issues` (Boolean) Declare an incident, which runs your incident process, when an issue opens as Critical or becomes Critical. Defaults to `false`.
- `disabled_data_type_ids` (String) Built-in data types the project's scans do not look for. A JSON value: write it with `jsonencode()`.
- `incident_severity_id` (String) The severity of the incidents declared. The project's most severe when empty. The ID of a `oneuptime_incident_severity`.
- `is_configuration_scan_enabled` (Boolean) Read stores' configuration and access, and run the checks. Defaults to `true`.
- `is_content_scan_enabled` (Boolean) Sample stores' content for sensitive data, where the content permission was granted. Defaults to `true`.
- `is_model_scan_enabled` (Boolean) Content scans read free text for people's names and street addresses with a small model that runs inside the scanner. No value leaves the scanner. Defaults to `true`.
- `is_telemetry_model_scan_enabled` (Boolean) With Find Names And Street Addresses on, the hourly telemetry scan also reads log bodies, exception messages and AI conversations with the model. Defaults to `false`.
- `is_telemetry_scan_enabled` (Boolean) Sample the project's logs, traces, exceptions, replays and AI conversations for sensitive data. Defaults to `true`.
- `keep_masked_samples` (Boolean) Keep up to three masked samples with each finding. Off keeps counts only. Defaults to `true`.
- `max_bytes_per_object` (Number) The most bytes read from one object. Defaults to `65536`.
- `max_bytes_per_scan` (Number) The most bytes one content scan reads in all. Defaults to `5.24288e+07`.
- `max_objects_per_scan` (Number) The most objects one content scan of a bucket reads. Defaults to `2000`.
- `max_rows_per_table` (Number) The most rows read from one table. Defaults to `1000`.
- `max_tables_per_scan` (Number) The most tables one database scan reads. Defaults to `200`.
- `notify_owners` (Boolean) Tell a store's owners when an issue opens on it. Defaults to `true`.
- `open_cases_for_critical_issues` (Boolean) Open a security case, grouped by store, when an issue opens as Critical or becomes Critical. Defaults to `true`.
- `raise_alerts_for_critical_issues` (Boolean) Raise an alert, which pages whoever is on call, when an issue opens as Critical or becomes Critical. Defaults to `false`.
- `telemetry_sample_size` (Number) How many recent records of each service and signal a telemetry scan reads. Defaults to `500`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this settings. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this settings belongs to. The ID of a `oneuptime_project`.

## Import

Import an existing data security setting by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_data_security_setting.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_data_security_setting.example <id>
```
