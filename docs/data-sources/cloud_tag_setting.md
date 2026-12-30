---
page_title: "oneuptime_cloud_tag_setting Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  How your project is told about a new cloud resource without a required tag: who is emailed and how often, and whether an alert is raised.
---

# oneuptime_cloud_tag_setting (Data Source)

How your project is told about a new cloud resource without a required tag: who is emailed and how often, and whether an alert is raised.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud tag setting may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_tag_setting" "example" {
  alert_severity_id = oneuptime_alert_severity.example.id
}

# Or by id:
data "oneuptime_cloud_tag_setting" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `alert_severity_id` (String) ID of the severity of the alerts raised. Empty: the project's least severe. The ID of a `oneuptime_alert_severity`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `email_each_resource` (Boolean) Email each new resource on its own, as soon as it is found. Off: one email an hour with everything new.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `notify_people` (Boolean) Email who created a new resource without a required tag, and its owners. Nobody to tell: the Project Owners.
- `raise_alert` (Boolean) Also raise an alert for each account a new resource without a required tag is found in.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `on_call_duty_policies` (Set of String) The on-call policies the alerts page. IDs of `oneuptime_on_call_policy` resources.
- `project_id` (String) ID of the project these settings belong to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
