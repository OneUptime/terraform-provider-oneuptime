---
page_title: "oneuptime_new_resource_without_required_tags Data Source - oneuptime"
subcategory: "Other"
description: |-
  New cloud resources found without a required tag: which tags each lacks, the value OneUptime suggests, who created it and when they were told.
---

# oneuptime_new_resource_without_required_tags (Data Source)

New cloud resources found without a required tag: which tags each lacks, the value OneUptime suggests, who created it and when they were told.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one new resource without required tags may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_new_resource_without_required_tags" "example" {
  cloud_account_id = oneuptime_cloud_account.example.id
}

# Or by id:
data "oneuptime_new_resource_without_required_tags" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `cloud_account_id` (String) ID of the account the resource is in. The ID of a `oneuptime_cloud_account`.
- `cloud_resource_id` (String) ID of the new resource. The ID of a `oneuptime_cloud_resource`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `creator_actor` (String) Who created the resource, as its account's change log names the caller: an IAM user or role, an Azure caller, a Google principal.
- `creator_user_id` (String) ID of the member of the project who created the resource, when its change log names one. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `found_at` (String) When OneUptime found the resource without its tags.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `missing_tags` (String) Each required tag the resource lacks or carries a value not allowed for, with the value OneUptime suggests and where it comes from. A JSON value: read it with `jsondecode()`.
- `notified_at` (String) When the people who are told were emailed about it. Empty: not yet.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `resolved_at` (String) When the resource was found carrying every required tag, or gone. Empty: it still lacks one.
- `updated_at` (String) Date and Time when the object was updated.
