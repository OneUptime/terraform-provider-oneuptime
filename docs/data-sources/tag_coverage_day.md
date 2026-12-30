---
page_title: "oneuptime_tag_coverage_day Data Source - oneuptime"
subcategory: "Other"
description: |-
  How many of a cloud account's resources carried its required tags, counted once a day.
---

# oneuptime_tag_coverage_day (Data Source)

How many of a cloud account's resources carried its required tags, counted once a day.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one tag coverage day may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_tag_coverage_day" "example" {
  cloud_account_id = oneuptime_cloud_account.example.id
}

# Or by id:
data "oneuptime_tag_coverage_day" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `cloud_account_id` (String) ID of the account counted. The ID of a `oneuptime_cloud_account`.
- `covered_count` (Number) Of them, those that carried every required tag, each with a value allowed.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `resource_count` (Number) The resources the account's connection listed that day.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `day` (String) The UTC day counted, at its start.
- `key_counts` (String) Of them, how many carried each required tag with a value allowed, by the tag's key in lower case. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
