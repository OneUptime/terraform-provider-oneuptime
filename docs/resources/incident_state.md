---
page_title: "oneuptime_incident_state Resource - oneuptime"
subcategory: "Incidents"
description: |-
  Where an incident is in your response. A new project starts with Identified, Acknowledged and Resolved: rename them or add your own between them.
---

# oneuptime_incident_state (Resource)

Where an incident is in your response. A new project starts with Identified, Acknowledged and Resolved: rename them or add your own between them.

## Example Usage

```terraform
resource "oneuptime_incident_state" "example" {
  color       = "#ff0000"
  name        = "Example incident state"
  description = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`order` is this incident state's place among the incident states of its project, lowest first. Setting it places this incident state and moves no other, so a configuration that numbers every incident state of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.incident_states`:

```terraform
order = index(local.incident_states, each.key) + 1
```

- Give each incident state a number of its own: two incident states at one number are shown the older first.
- An incident state created without `order` goes just above the resolved state: it takes the resolved state's number, and the resolved state and the incident states right below it step down one. Give it `order` when the configuration numbers the others, or the next plan shows theirs changed.
- The created state, acknowledged state and resolved state stay in that order, from the top: a write that would put two of them at one number, or out of order, is refused. An apply that moves them past each other's numbers can meet that refusal on one write; apply again and it finishes.
- Deleting an incident state leaves a gap in the numbers, which changes nothing: incident states go by their numbers, not by counting.
- Moving an incident state in the OneUptime Dashboard numbers the project's incident states 1..n again; the next plan shows that as changes to `order`.


## Schema

### Required

- `color` (String) Color of this resource in Hex (#32a852 for example).
- `name` (String) Any friendly name of this object.

### Optional

- `description` (String) Friendly description that will help you remember.
- `is_acknowledged_state` (Boolean) Is it the state acknowledging an incident moves it to? From it down, an incident counts as acknowledged. A project has one, and it can't be deleted or archived.
- `is_archived` (Boolean) Archived states stay on the incidents and episodes that are in them, but can't be picked again. The created, acknowledged and resolved states can't be archived. Defaults to `false`.
- `is_created_state` (Boolean) Is it the state new incidents start in? A project has one, and it can't be deleted or archived.
- `is_resolved_state` (Boolean) Is it the state resolving an incident moves it to? From it down, an incident counts as resolved. A project has one, and it can't be deleted or archived.
- `only_for_labels` (Set of String) Offer this state only on incidents and incident episodes that have at least one of these labels. Leave it empty to offer it on all of them. It limits what people are offered, in the dashboard, in the mobile app and in chat: the API and workflows can still move any incident into it. The created, acknowledged and resolved states are offered on every incident, so they can't have labels here. IDs of `oneuptime_label` resources.
- `order` (Number) Where this state sits in the project's list of incident states: 1 is the top. Incidents only ever move down the list, and an incident in a state at or below the acknowledged (or resolved) state counts as acknowledged (or resolved), so the created, acknowledged and resolved states have to stay in that order. A new state without a number goes just above the resolved state. Setting a number places the state there and moves no other: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).

### Read-Only

- `archived_at` (String) When this incident state was archived. Empty while it is not archived.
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

Import an existing incident state by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_incident_state.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_incident_state.example <id>
```
