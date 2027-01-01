---
page_title: "oneuptime_workspace_notification_rule Data Source - oneuptime"
subcategory: "Slack, Teams & Video Calls"
description: |-
  Notification Rule for Third Party Workspaces
---

# oneuptime_workspace_notification_rule (Data Source)

Notification Rule for Third Party Workspaces

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one workspace notification rule may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_workspace_notification_rule" "example" {
  name = "Example workspace notification rule"
}

# Or by id:
data "oneuptime_workspace_notification_rule" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `broken_reason` (String) The channel that refused this rule's posts and what the workspace answered, in its own words, for example #incidents: is_archived. Empty while the rule's posts go out.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) Description of the Notification Rule.
- `event_type` (String) Event Type for the Workspace like Incident Created, Monitor Status Updated, etc.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) Name of the Notification Rule.
- `workspace_type` (String) Type of Workspace - slack, microsoft teams etc.

### Read-Only

- `broken_since` (String) Since when a channel this rule posts in has refused its posts, for example because it was archived or deleted. Empty while the rule's posts go out. Written by OneUptime; the rule's next post that goes out clears it.
- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `notification_rule` (String) The rule, as JSON: the events it is for (filters, filterCondition), where it posts (shouldCreateNewChannel, shouldPostToExistingChannel with existingChannelNames, or in Microsoft Teams shouldPostToExistingChat with existingChatIds: at least one), and for incident, alert, incident episode, alert episode, scheduled maintenance, on-call policy and security case rules, updatesToPost: the updates it posts after the record's first message, any of ResolvedAndReopened, StateChanges, SeverityChanges, PublicNotes, PrivateNotes, Owners, Paging, EpisodeMembers, Postmortem, AI, Edits, CustomFields, Reminders and Other - for an on-call policy rule, any of OnCallNow, OnCallNext, NobodyOnCall, Overrides, PolicyChanges and Owners; for a security case rule, any of PriorityReached, Assigned, ApprovalRequested and ResponseTargets - as its kind of rule allows. null posts every update, and so does leaving it out, except on an on-call policy rule: a new one that leaves it out posts the key updates, OnCallNow and NobodyOnCall, as one made in the Dashboard does, and an edit that leaves it out keeps the updates the rule posts. The first message, and a video call's Join button, are posted whatever it lists. descriptionToPost is how much of a record's description its messages show, on every kind of rule but security case, security hunt and SLO: Full, all of it, as when it is left out; FirstLines, its first 5 lines, up to 300 characters, with a link to the rest; or None. An on-call policy rule that posts OnCallNow can set shouldMentionWhoIsOnCall to true: its hand-off line then mentions the person who comes on call, where they connected their chat account. A rule that creates a channel for an incident, alert, episode or scheduled maintenance event in Slack, Mattermost or Matrix keeps the channel's topic (a Mattermost channel's header) up to date with the record's severity, state, Incident Commander and title, unless keepChannelTopicUpToDate is false. A condition in filters has checkOn, the field it checks, conditionType, how it compares, and value, what with. A rule with conditions sets filterCondition to All or Any, for whether all of them have to match or any one; a rule without conditions is for every record. The fields by kind of rule: Incident (Incident Title, Incident Description, Incident Severity, Incident State, Incident Labels, Incident Owner, Monitor Labels, Monitors), Monitor (Monitor Name, Monitor Status, Monitor Type, Monitors, Monitor Labels, Monitor Owner), Alert (Alert Title, Alert Description, Alert Severity, Alert State, Alert Labels, Alert Owner, Monitor Labels, Monitors), Alert Episode (Alert Episode Title, Alert Episode Description, Alert Episode Severity, Alert Episode State, Alert Episode Labels, Alert Episode Owner), Incident Episode (Incident Episode Title, Incident Episode Description, Incident Episode Severity, Incident Episode State, Incident Episode Labels, Incident Episode Owner), Scheduled Maintenance (Scheduled Maintenance Title, Scheduled Maintenance Description, Scheduled Maintenance State, Scheduled Maintenance Labels, Scheduled Maintenance Owner, Monitor Labels, Monitors), On-Call Duty Policy (On-Call Policy, On Call Duty Policy Name, On Call Duty Policy Description, On Call Duty Policy Labels, On-Call Policy Owner), Security Case (Security Case Priority, Security Case Title, Security Case Description, Security Case Status, Security Case Source, Security Case Labels), Security Hunt (Security Hunt Name) and Service Level Objective (SLOs, SLO Labels, SLO Name, Error Budget Policy Change, SLO Status Change, SLO Owner). Titles, descriptions and names compare with a text, by Equal To, Not Equal To, Contains, Not Contains, Starts With or Ends With. Every other field compares with a list, by Contains Any or Not Contains, and labels and monitors also by Contains All. The list holds IDs of this project's records, of people and teams for an owner; for Monitor Type it holds types of monitors, for Security Case Source sources of cases, for Error Budget Policy Change any of Entered a more severe tier, Recovered to a less severe tier, Left every tier, Deployments frozen and Deployments allowed again, and for SLO Status Change any of Became At Risk, Budget exhausted and Healthy again. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
