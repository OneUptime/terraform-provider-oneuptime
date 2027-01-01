---
page_title: "oneuptime_incident_state Data Source - oneuptime"
subcategory: "Incidents"
description: |-
  Where an incident is in your response. A new project starts with Identified, Acknowledged and Resolved: rename them or add your own between them.
---

# oneuptime_incident_state (Data Source)

Where an incident is in your response. A new project starts with Identified, Acknowledged and Resolved: rename them or add your own between them.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one incident state may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_incident_state" "example" {
  name = "Example incident state"
}

# Or by id:
data "oneuptime_incident_state" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) Friendly description that will help you remember.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_acknowledged_state` (Boolean) Is it the state acknowledging an incident moves it to? From it down, an incident counts as acknowledged. A project has one, and it can't be deleted or archived.
- `is_archived` (Boolean) Archived states stay on the incidents and episodes that are in them, but can't be picked again. The created, acknowledged and resolved states can't be archived.
- `is_created_state` (Boolean) Is it the state new incidents start in? A project has one, and it can't be deleted or archived.
- `is_resolved_state` (Boolean) Is it the state resolving an incident moves it to? From it down, an incident counts as resolved. A project has one, and it can't be deleted or archived.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) Any friendly name of this object.
- `order` (Number) Where this state sits in the project's list of incident states: 1 is the top. Incidents only ever move down the list, and an incident in a state at or below the acknowledged (or resolved) state counts as acknowledged (or resolved), so the created, acknowledged and resolved states have to stay in that order. A new state without a number goes just above the resolved state. Setting a number places the state there and moves no other: two at one number are read the older first. In the dashboard, drag the rows to reorder them.
- `slug` (String) Friendly globally unique name for your object.

### Read-Only

- `archived_at` (String) When this incident state was archived. Empty while it is not archived.
- `color` (String) Color of this resource in Hex (#32a852 for example).
- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `only_for_labels` (Set of String) Offer this state only on incidents and incident episodes that have at least one of these labels. Leave it empty to offer it on all of them. It limits what people are offered, in the dashboard, in the mobile app and in chat: the API and workflows can still move any incident into it. The created, acknowledged and resolved states are offered on every incident, so they can't have labels here. IDs of `oneuptime_label` resources.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
