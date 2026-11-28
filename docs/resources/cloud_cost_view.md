---
page_title: "oneuptime_cloud_cost_view Resource - oneuptime"
subcategory: "Cloud"
description: |-
  Ways to sort your cloud spend into groups that never overlap, such as By team or By cost center. Each cost falls into the first group whose rules match it.
---

# oneuptime_cloud_cost_view (Resource)

Ways to sort your cloud spend into groups that never overlap, such as By team or By cost center. Each cost falls into the first group whose rules match it.

## Example Usage

```terraform
resource "oneuptime_cloud_cost_view" "example" {
  name        = "Example cloud cost view"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) What the view is called, as the Costs page lists it.

### Optional

- `description` (String) What the view sorts the spend by, in your team's words.
- `grouping` (String) How the view's groups are made: Rules (each group written by hand), TagValue (one group per value of the tag in Tag Key) or OwnerTeam (one group per team that owns cloud resources). Allowed values: `Rules`, `TagValue`, `OwnerTeam`. Defaults to `Rules`.
- `tag_key` (String) For a view with one group per tag value: the tag's key, as your clouds write it.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this view. The ID of a `oneuptime_user` (see the data source).
- `groups_made_at` (String) When OneUptime last made the groups of a view made per tag value or owner team.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this view belongs to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing cloud cost view by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_cloud_cost_view.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_cloud_cost_view.example <id>
```
