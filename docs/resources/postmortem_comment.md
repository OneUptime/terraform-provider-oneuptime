---
page_title: "oneuptime_postmortem_comment Resource - oneuptime"
subcategory: "Incidents"
description: |-
  A comment on an incident's postmortem, on words of it or on all of it, and the replies to it: a thread that is resolved as one.
---

# oneuptime_postmortem_comment (Resource)

A comment on an incident's postmortem, on words of it or on all of it, and the replies to it: a thread that is resolved as one.

## Example Usage

```terraform
resource "oneuptime_postmortem_comment" "example" {
  incident_id = oneuptime_incident.example.id
  note        = "# Heading\n\nThis is **markdown** content"
}
```

## Schema

### Required

- `incident_id` (String) ID of the incident whose postmortem the comment is on. The ID of a `oneuptime_incident`. Changing it makes Terraform replace the resource.
- `note` (String) What the comment says, in Markdown. A person mentioned in it is written as @ and their name.

### Optional

- `is_resolved` (Boolean) Whether the thread this comment starts is resolved. Resolving records who did and when; reopening clears both. Only a comment that starts a thread is resolved. Defaults to `false`.
- `mentioned_user_ids` (String) IDs of the people the comment mentions, each told once. Only members of the project are kept, and one who cannot read the incident is not told. A JSON value: write it with `jsonencode()`.
- `quoted_text` (String) The words of the postmortem the comment was left on, as they read then. Empty for a comment on the whole postmortem, and for a reply. Changing it makes Terraform replace the resource.
- `thread_id` (String) ID of the comment this one replies to. Empty for a comment that starts a thread. The ID of a `oneuptime_postmortem_comment`. Changing it makes Terraform replace the resource.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the person who wrote the comment. The ID of a `oneuptime_user` (see the data source).
- `edited_at` (String) When the person who wrote the comment last changed what it says. Empty when they never did.
- `id` (String) Unique identifier for the resource.
- `is_mention_notification_pending` (Boolean) Whether people the comment mentions are still to be told. OneUptime tells them within a minute.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `notified_user_ids` (String) IDs of the people the comment's mentions have told. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of the project this comment belongs to. The ID of a `oneuptime_project`.
- `resolved_at` (String) When the thread was resolved. Empty while it is open.
- `resolved_by_user_id` (String) ID of the person who resolved the thread. The ID of a `oneuptime_user` (see the data source).

## Import

Import an existing postmortem comment by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_postmortem_comment.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_postmortem_comment.example <id>
```
