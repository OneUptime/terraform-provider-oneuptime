---
page_title: "oneuptime_monitor_status Resource - oneuptime"
subcategory: "Monitors"
description: |-
  Manage monitor status in your project. Monitor Status are Operational, Degraded and Offline for example. Add custom status like Monitoring or more.
---

# oneuptime_monitor_status (Resource)

Manage monitor status in your project. Monitor Status are Operational, Degraded and Offline for example. Add custom status like Monitoring or more.

## Example Usage

```terraform
resource "oneuptime_monitor_status" "example" {
  color       = "#ff0000"
  name        = "Example monitor status"
  description = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`priority` is this monitor status's place among the monitor statuses of its project, lowest first. Setting it places this monitor status and moves no other, so a configuration that numbers every monitor status of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.monitor_statuses`:

```terraform
priority = index(local.monitor_statuses, each.key) + 1
```

- Give each monitor status a number of its own: two monitor statuses at one number are shown the older first.
- A monitor status created without `priority` goes just above the offline status: it takes the offline status's number, and the offline status and the monitor statuses right below it step down one. Give it `priority` when the configuration numbers the others, or the next plan shows theirs changed.
- Deleting a monitor status leaves a gap in the numbers, which changes nothing: monitor statuses go by their numbers, not by counting.
- Moving a monitor status in the OneUptime Dashboard numbers the project's monitor statuses 1..n again; the next plan shows that as changes to `priority`.


## Schema

### Required

- `color` (String) Color of this resource in Hex (#32a852 for example).
- `name` (String) Any friendly name of this object.

### Optional

- `description` (String) Friendly description that will help you remember.
- `is_archived` (Boolean) Archived statuses stay on the monitors that are in them, but can't be picked again. The operational and offline statuses can't be archived. Defaults to `false`.
- `is_offline_state` (Boolean) Does a monitor in this status count as down? A project has one or more: the last can't be deleted, and none can be archived. Defaults to `false`.
- `is_operational_state` (Boolean) Does a monitor in this status count as up? New monitors start in the first such status. A project has one or more: the last can't be deleted, and none can be archived. Defaults to `false`.
- `priority` (Number) Where this status sits in the project's list of monitor statuses, from the healthiest (the lowest number) down to the worst: where monitors are shown together, as on a status page or in a monitor group, the status furthest down the list wins. A new status without a number goes just above the offline status. Setting a number places the status there and moves no other: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).

### Read-Only

- `archived_at` (String) When this monitor status was archived. Empty while it is not archived.
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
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
- `slug` (String) Friendly globally unique name for your object.

## Import

Import an existing monitor status by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_monitor_status.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_monitor_status.example <id>
```
