---
page_title: "oneuptime_saved_product_analytics_view Resource - oneuptime"
subcategory: "Other"
description: |-
  Funnels and retention tables saved from a RUM application's product analytics, by name, to open again or show on a dashboard.
---

# oneuptime_saved_product_analytics_view (Resource)

Funnels and retention tables saved from a RUM application's product analytics, by name, to open again or show on a dashboard.

## Example Usage

```terraform
resource "oneuptime_saved_product_analytics_view" "example" {
  name               = "Example saved product analytics view"
  rum_application_id = oneuptime_rum_application.example.id
  view_type          = "funnel"
}
```

## Schema

### Required

- `name` (String) What the team calls this funnel or retention table.
- `rum_application_id` (String) ID of the RUM application whose product analytics this saved view reads. The ID of a `oneuptime_rum_application`. Changing it makes Terraform replace the resource.
- `view_type` (String) What this saved view is: a funnel (funnel) or a retention table (retention). Allowed values: `funnel`, `retention`. Changing it makes Terraform replace the resource.

### Optional

- `definition` (String) What it reads. A funnel: its steps (each an event's kind and name), the time to finish it (windowMs) and its segment (filters). A retention table: its startEvent, returnEvent, period (day, week or month) and segment (filters). The time range is not part of it: a page keeps its own, and a dashboard widget reads the dashboard's. A JSON value: write it with `jsonencode()`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who saved this view. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this saved view belongs to. The ID of a `oneuptime_project`.

## Import

Import an existing saved product analytics view by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_saved_product_analytics_view.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_saved_product_analytics_view.example <id>
```
