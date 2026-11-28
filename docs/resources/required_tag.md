---
page_title: "oneuptime_required_tag Resource - oneuptime"
subcategory: "Other"
description: |-
  The tags every resource of your connected cloud accounts must carry, and the values each may take. OneUptime measures how much of your spend and resources carry them, and tells who created a new resource without one.
---

# oneuptime_required_tag (Resource)

The tags every resource of your connected cloud accounts must carry, and the values each may take. OneUptime measures how much of your spend and resources carry them, and tells who created a new resource without one.

## Example Usage

```terraform
resource "oneuptime_required_tag" "example" {
  tag_key     = "team"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `tag_key` (String) The tag every resource must carry, such as team or cost-center. Matched whatever its case: Team, team and TEAM are one key.

### Optional

- `allowed_values` (String) The values the tag may take, whatever their case. An entry with * or ? in it is a pattern: prod-* takes prod-eu and prod-us. Empty: any value but an empty one. A JSON value: write it with `jsonencode()`.
- `cloud_account_id` (String) ID of the account the tag is required in. Empty: every account of the project. The ID of a `oneuptime_cloud_account`.
- `description` (String) What the tag is for, said to the people told about a resource without it.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who required this tag. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing required tag by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_required_tag.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_required_tag.example <id>
```
