---
page_title: "oneuptime_openstack_cloud_user_owner Resource - oneuptime"
subcategory: "Infrastructure"
description: |-
  Add users as owners to your OpenStack clouds.
---

# oneuptime_openstack_cloud_user_owner (Resource)

Add users as owners to your OpenStack clouds.

~> **Renamed:** this resource was called `oneuptime_open_stack_cloud_user_owner` before. The old name still works, but is deprecated. To switch, rename the resource in your configuration and add a `moved` block, so Terraform keeps the existing openstack cloud user owner:

```terraform
moved {
  from = oneuptime_open_stack_cloud_user_owner.example
  to   = oneuptime_openstack_cloud_user_owner.example
}
```

## Example Usage

```terraform
resource "oneuptime_openstack_cloud_user_owner" "example" {
  open_stack_cloud_id = oneuptime_openstack_cloud.example.id
  user_email          = "alice@example.com"
}
```

## Schema

### Required

- `open_stack_cloud_id` (String) ID of the OpenStack cloud the user owns. The ID of a `oneuptime_openstack_cloud`. Changing it makes Terraform replace the resource.

### Optional

- `user_email` (String) The email address of the person in `user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.
- `user_id` (String) ID of the user who owns the OpenStack cloud. The ID of a `oneuptime_user` (see the data source). Or name them by email address, in `user_email`. Changing it makes Terraform replace the resource.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `is_owner_notified` (Boolean) Are owners notified of this resource ownership?
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing openstack cloud user owner by its openstack cloud and the person's email address (or user ID), with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_openstack_cloud_user_owner.example
  id = "<open_stack_cloud_id>/alice@example.com"
}
```

or on the command line:

```shell
terraform import oneuptime_openstack_cloud_user_owner.example <open_stack_cloud_id>/alice@example.com
```

Imported by an address, the person's `user_email` stays as you wrote it. Its own ID works too.
