---
page_title: "oneuptime_api_key_permission Data Source - oneuptime"
subcategory: "Teams & Access"
description: |-
  Permissions for your API Keys
---

# oneuptime_api_key_permission (Data Source)

Permissions for your API Keys

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one api key permission may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_api_key_permission" "example" {
  api_key_custom_role_id = oneuptime_api_key_custom_role.example.id
}

# Or by id:
data "oneuptime_api_key_permission" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `api_key_custom_role_id` (String) ID of the custom role given to the API key that brought this permission. Empty when the permission was given to the API key directly. The ID of a `oneuptime_api_key_custom_role`.
- `api_key_id` (String) ID of API Key resource in which this object belongs. The ID of a `oneuptime_api_key`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `custom_role_id` (String) ID of the custom role this permission comes from. Empty when the permission was given to the API key directly. The ID of a `oneuptime_custom_role`.
- `custom_role_permission_id` (String) ID of the custom role's own permission this one copies. Empty when the permission was given to the API key directly. The ID of a `oneuptime_custom_role_permission`.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_block_permission` (Boolean) When on, the permission is taken away instead of given. A block permission always wins over one that gives it.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `permission` (String) Permission. You can find list of permissions on the Permissions page.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `labels` (Set of String) Labels that limit the permission to the resources carrying one of them. Empty means every resource. IDs of `oneuptime_label` resources.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
