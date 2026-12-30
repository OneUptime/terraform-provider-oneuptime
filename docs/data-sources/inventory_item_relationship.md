---
page_title: "oneuptime_inventory_item_relationship Data Source - oneuptime"
subcategory: "Infrastructure"
description: |-
  Directed relationships between telemetry entities (runs-on, member-of, hosted-on, part-of, instance-of, depends-on), inferred from resource co-occurrence.
---

# oneuptime_inventory_item_relationship (Data Source)

Directed relationships between telemetry entities (runs-on, member-of, hosted-on, part-of, instance-of, depends-on), inferred from resource co-occurrence.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one inventory item relationship may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_inventory_item_relationship" "example" {
  created_by_actor_id = "example-created-by-actor-id"
}

# Or by id:
data "oneuptime_inventory_item_relationship" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `avg_duration_ms` (Number) Average call duration in milliseconds over this edge in the most recent computation window (depends-on edges only).
- `call_count` (Number) Calls observed over this edge in the most recent computation window (depends-on edges only).
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `error_count` (Number) Errored calls observed over this edge in the most recent computation window (depends-on edges only).
- `from_entity_key` (String) Stable identity key of the source entity of this edge.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `relationship_type` (String) The inferred relationship (runs-on, member-of, hosted-on, part-of, instance-of, depends-on).
- `source` (String) Whether this edge was derived from telemetry or drawn manually by a user. Determines whether stale-edge pruning applies.
- `to_entity_key` (String) Stable identity key of the target entity of this edge.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `first_seen_at` (String) When this relationship was first observed in telemetry.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_seen_at` (String) Most recent time this relationship was observed (bumped, throttled). Drives staleness pruning.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
