---
page_title: "oneuptime_holiday_calendar Data Source - oneuptime"
subcategory: "Other"
description: |-
  The days a team does not work, kept once: a schedule layer can be off on them, and an on-call rule can leave them out of its working hours.
---

# oneuptime_holiday_calendar (Data Source)

The days a team does not work, kept once: a schedule layer can be off on them, and an on-call rule can leave them out of its working hours.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one holiday calendar may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_holiday_calendar" "example" {
  name = "Example holiday calendar"
}

# Or by id:
data "oneuptime_holiday_calendar" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `calendar_host` (String) The host the calendar link points at, such as calendar.google.com - what the page shows in place of the secret link. Empty when the calendar follows no link.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) Whose holidays these are, for whoever reads it later.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_read_error` (String) Why the last read of the link failed - NotFound, AccessDenied, ServerError, Unreachable, NotAllowed, Timeout, TooLarge, TooManyRedirects, NotACalendar or TooComplex. Empty when it worked.
- `last_read_http_status` (Number) The HTTP status the calendar's server answered the last failed read with, when it answered.
- `name` (String) What the calendar holds, as a schedule layer or an on-call rule names it: Denmark, US office. Unique in the project.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_read_at` (String) When OneUptime last read the calendar link without a problem. Empty until the first read.
- `last_read_attempt_at` (String) When OneUptime last tried to read the calendar link.
- `next_read_at` (String) When OneUptime next reads the calendar link. Empty when the calendar follows no link.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
