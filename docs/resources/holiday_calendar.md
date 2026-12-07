---
page_title: "oneuptime_holiday_calendar Resource - oneuptime"
subcategory: "Other"
description: |-
  The days a team does not work, kept once: a schedule layer can be off on them, and an on-call rule can leave them out of its working hours.
---

# oneuptime_holiday_calendar (Resource)

The days a team does not work, kept once: a schedule layer can be off on them, and an on-call rule can leave them out of its working hours.

## Example Usage

```terraform
resource "oneuptime_holiday_calendar" "example" {
  name        = "Example holiday calendar"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) What the calendar holds, as a schedule layer or an on-call rule names it: Denmark, US office. Unique in the project.

### Optional

- `calendar_url` (String, Sensitive) An iCalendar (.ics) link of holidays to follow, starting with https:// or webcal://: its all-day events become the calendar's holidays, read once a day. It can be a secret link: it is encrypted at rest and never returned by the API. Leave it out to type the holidays in.
- `description` (String) Whose holidays these are, for whoever reads it later.

### Read-Only

- `calendar_host` (String) The host the calendar link points at, such as calendar.google.com - what the page shows in place of the secret link. Empty when the calendar follows no link.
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

Import an existing holiday calendar by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_holiday_calendar.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_holiday_calendar.example <id>
```
