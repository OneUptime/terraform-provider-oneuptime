---
page_title: "oneuptime_openstack_cloud_feed Resource - oneuptime"
subcategory: "Infrastructure"
description: |-
  Log of everything that happened to this OpenStack cloud - creation, updates, owner changes and the rules that made them.
---

# oneuptime_openstack_cloud_feed (Resource)

Log of everything that happened to this OpenStack cloud - creation, updates, owner changes and the rules that made them.

~> **Renamed:** this resource was called `oneuptime_open_stack_cloud_feed` before. The old name still works, but is deprecated. To switch, rename the resource in your configuration and add a `moved` block, so Terraform keeps the existing openstack cloud feed:

```terraform
moved {
  from = oneuptime_open_stack_cloud_feed.example
  to   = oneuptime_openstack_cloud_feed.example
}
```

~> **A change replaces it:** OneUptime has no update for this resource. When you change an attribute, Terraform creates a new record, with an `id` of its own. The old one stays in OneUptime, which has no delete for it either.

## Example Usage

```terraform
resource "oneuptime_openstack_cloud_feed" "example" {
  display_color                    = "#ff0000"
  feed_info_in_markdown            = "# Heading\n\nThis is **markdown** content"
  open_stack_cloud_feed_event_type = "OpenStackCloudCreated"
  open_stack_cloud_id              = oneuptime_openstack_cloud.example.id
}
```

## Schema

### Required

- `display_color` (String) Display color for this feed item. Changing it makes Terraform replace the resource.
- `feed_info_in_markdown` (String) Log of the OpenStack cloud change in Markdown. Changing it makes Terraform replace the resource.
- `open_stack_cloud_feed_event_type` (String) OpenStack Cloud Feed Event. Allowed values: `OpenStackCloudCreated`, `OpenStackCloudUpdated`, `OpenStackCloudArchived`, `OpenStackCloudRestored`, `OwnerUserAdded`, `OwnerUserRemoved`, `OwnerTeamAdded`, `OwnerTeamRemoved`, `OwnerRuleExecuted`, `LabelRuleExecuted`, `LifecycleEvent`, `AiFix`. Changing it makes Terraform replace the resource.
- `open_stack_cloud_id` (String) Relation to OpenStack Cloud ID in which this resource belongs. The ID of a `oneuptime_openstack_cloud`. Changing it makes Terraform replace the resource.

### Optional

- `more_information_in_markdown` (String) More information in Markdown. Changing it makes Terraform replace the resource.
- `posted_at` (String) Date and time when the feed was posted. Changing it makes Terraform replace the resource.
- `user_email` (String) The email address of the person in `user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.
- `user_id` (String) User who this feed belongs to (if this feed belongs to a User). The ID of a `oneuptime_user` (see the data source). Or name them by email address, in `user_email`. Changing it makes Terraform replace the resource.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing openstack cloud feed by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_openstack_cloud_feed.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_openstack_cloud_feed.example <id>
```
