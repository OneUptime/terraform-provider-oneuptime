---
page_title: "oneuptime_incident_episode Data Source - oneuptime"
subcategory: "Incidents"
description: |-
  Manage incident episodes (groups of related incidents) for your project
---

# oneuptime_incident_episode (Data Source)

Manage incident episodes (groups of related incidents) for your project

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one incident episode may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_incident_episode" "example" {
  acknowledged_by_user_id = data.oneuptime_user.example.id
  assigned_to_user_email  = "alice@example.com"
}

# Or by id:
data "oneuptime_incident_episode" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `acknowledged_by_actor_type` (String) What acknowledged this incident episode: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Set by OneUptime.
- `acknowledged_by_user_id` (String) User ID who acknowledged this incident episode (if a User did). Set by OneUptime. The ID of a `oneuptime_user` (see the data source).
- `assigned_to_team_id` (String) Team ID that is assigned to this episode. The ID of a `oneuptime_team`.
- `assigned_to_user_email` (String) Look it up by the email address of the person in `assigned_to_user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.
- `assigned_to_user_id` (String) User ID who is assigned to this episode. The ID of a `oneuptime_user` (see the data source). Or look them up by email address, in `assigned_to_user_email`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `current_incident_state_id` (String) Current Incident State ID. The ID of a `oneuptime_incident_state`.
- `description` (String) Description of this incident episode. This is in markdown format.
- `description_template` (String) Template used to generate the episode description. Stored for dynamic variable updates.
- `episode_number` (Number) Auto-incrementing episode number per project.
- `episode_number_with_prefix` (String) Episode number with prefix (e.g., 'IE-42' or '#42').
- `grouping_key` (String) Key used for grouping incidents into this episode. Generated from the Group By settings of the matching rule. When a private incident opened the episode, its title is in the key only as a keyed hash.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `incident_count` (Number) Denormalized count of incidents in this episode.
- `incident_grouping_rule_id` (String) ID of the Incident Grouping Rule that created this episode (if applicable). The ID of a `oneuptime_incident_grouping_rule`.
- `incident_severity_id` (String) Incident Severity ID. The ID of a `oneuptime_incident_severity`.
- `is_manually_created` (Boolean) Whether this episode was manually created vs auto-created by a rule.
- `is_on_call_policy_executed` (Boolean) Whether the on-call policy has been executed for this episode.
- `is_owner_notified_of_episode_creation` (Boolean) Are owners notified when this episode is created?
- `is_private` (Boolean) If true, this incident episode is only visible to its owners (users in 'owner users' and members of 'owner teams'), Project Admins, and Project Owners.
- `is_visible_on_status_page` (Boolean) Should this episode be visible on the status page?
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `postmortem_note` (String) User-documented postmortem summary for this episode.
- `remediation_notes` (String) User-documented remediation steps and notes for this episode.
- `root_cause` (String) User-documented root cause of this episode.
- `should_status_page_subscribers_be_notified_on_episode_created` (Boolean) Should status page subscribers be notified when this episode is created?
- `subscriber_notification_status_message` (String) Status message for subscriber notifications - includes success messages, failure reasons, or skip reasons.
- `subscriber_notification_status_on_episode_created` (String) Status of notification sent to subscribers when this episode was created.
- `title` (String) Title of this incident episode.
- `title_template` (String) Template used to generate the episode title. Stored for dynamic variable updates.

### Read-Only

- `acknowledged_at` (String) When this incident episode was last acknowledged. Empty while it is open, and when it was resolved without anyone acknowledging it. Set by OneUptime.
- `all_incidents_resolved_at` (String) When all incidents in this episode were first detected as resolved. Used for resolve delay calculation.
- `created_at` (String) Date and Time when the object was created.
- `declared_at` (String) When this episode was declared.
- `first_paged_at` (String) When an on-call policy or a direct page first notified someone about this episode. Empty until someone is paged. Set by OneUptime.
- `labels` (Set of String) Labels to group and filter by. IDs of `oneuptime_label` resources.
- `last_incident_added_at` (String) When the last incident was added to this episode.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `on_call_duty_policies` (Set of String) List of on-call policies to execute for this episode. IDs of `oneuptime_on_call_policy` resources.
- `post_updates_to_workspace_channels` (String) Workspace channels to post episode updates to (e.g., Slack, Microsoft Teams). A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `resolved_at` (String) When this episode was resolved.
- `updated_at` (String) Date and Time when the object was updated.
