---
page_title: "oneuptime_holiday Resource - oneuptime"
subcategory: "Other"
description: |-
  One holiday of a holiday calendar: its name and the days it covers, from its first to its last.
---

# oneuptime_holiday (Resource)

One holiday of a holiday calendar: its name and the days it covers, from its first to its last.

## Example Usage

```terraform
resource "oneuptime_holiday" "example" {
  holiday_calendar_id = oneuptime_holiday_calendar.example.id
  name                = "Example holiday"
  starts_on           = "2026-12-25"
}
```

## Schema

### Required

- `holiday_calendar_id` (String) ID of the holiday calendar this holiday is one of. The ID of a `oneuptime_holiday_calendar`. Changing it makes Terraform replace the resource.
- `name` (String) What the holiday is called: Christmas Day.
- `starts_on` (String) The first day of the holiday, YYYY-MM-DD. It starts at midnight on the clock of the schedule or working hours that read it.

### Optional

- `ends_on` (String) The last day of the holiday, YYYY-MM-DD: the same as its first for a holiday of one day, which it is when left out. It ends at the midnight after it.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `is_from_calendar_link` (Boolean) True for a holiday read from the calendar's link: it changes in the calendar the link points at, and cannot be changed or deleted here.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing holiday by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_holiday.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_holiday.example <id>
```
