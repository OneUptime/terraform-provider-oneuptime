---
page_title: "oneuptime_postmortem_version Data Source - oneuptime"
subcategory: "Incidents"
description: |-
  An earlier version of an incident's postmortem: what it said, when, and who had been writing it.
---

# oneuptime_postmortem_version (Data Source)

An earlier version of an incident's postmortem: what it said, when, and who had been writing it.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one postmortem version may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_postmortem_version" "example" {
  name = "Example postmortem version"
}

# Or by id:
data "oneuptime_postmortem_version" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the person who saved the version, or who last edited the postmortem before OneUptime kept it. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `incident_id` (String) ID of the incident whose postmortem this is a version of. The ID of a `oneuptime_incident`.
- `kind` (String) Why the version was kept: Saved, by someone, with a name; BeforeReplace, before a template, a draft or a restore replaced it; EditingSession, by OneUptime, after people edited it.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `markdown` (String) What the postmortem said, in Markdown: read by OneUptime from the postmortem as the version is kept, edits not written back yet included.
- `name` (String) A name someone gave the version as they saved it. Empty for a version OneUptime kept.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `editor_user_ids` (String) IDs of the people who had been writing the postmortem when the version was kept. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of the project this version belongs to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
