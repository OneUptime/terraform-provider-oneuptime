---
page_title: "oneuptime_user_on_call_log_timeline Data Source - oneuptime"
subcategory: "On-Call & Escalation"
description: |-
  Timeline events for user on-call log.
---

# oneuptime_user_on_call_log_timeline (Data Source)

Timeline events for user on-call log.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one user on call log timeline may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_user_on_call_log_timeline" "example" {
  created_by_actor_id = "example-created-by-actor-id"
}

# Or by id:
data "oneuptime_user_on_call_log_timeline" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `custom_notification_channel_id` (String) ID of the Custom Channel this notification was sent on.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_acknowledged` (Boolean) Whether the person acknowledged this notification.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `on_call_duty_policy_escalation_rule_id` (String) ID of your On-Call Policy Escalation Rule where this timeline event belongs. Empty when the person was paged directly, without an on-call policy. The ID of a `oneuptime_escalation_rule`.
- `on_call_duty_policy_execution_log_id` (String) ID of your On-Call Policy Execution Log Timeline where this timeline event belongs. The ID of a `oneuptime_on_call_duty_execution_log`.
- `on_call_duty_policy_execution_log_timeline_id` (String) ID of your On-Call Policy Execution Log where this timeline event belongs. The ID of a `oneuptime_on_call_duty_execution_log_timeline` (see the data source).
- `on_call_duty_policy_id` (String) ID of your OneUptime on-call policy in which this object belongs. Empty when the person was paged directly, without an on-call policy. The ID of a `oneuptime_on_call_policy`.
- `status` (String) Status of this execution timeline event.
- `status_message` (String) Status message of this execution timeline event.
- `triggered_by_alert_episode_id` (String) ID of your OneUptime Alert Episode in which this object belongs. The ID of a `oneuptime_alert_episode`.
- `triggered_by_alert_id` (String) ID of your OneUptime Alert in which this object belongs. The ID of a `oneuptime_alert`.
- `triggered_by_incident_episode_id` (String) ID of your OneUptime Incident Episode in which this object belongs. The ID of a `oneuptime_incident_episode`.
- `triggered_by_incident_id` (String) ID of your OneUptime Incident in which this object belongs. The ID of a `oneuptime_incident`.
- `user_belongs_to_team_id` (String) Which team did the user belong to when the alert was sent? The ID of a `oneuptime_team`.
- `user_call_id` (String) ID of User Call in which this object belongs.
- `user_email_id` (String) ID of User Email in which this object belongs.
- `user_id` (String) User ID who this log belongs to. The ID of a `oneuptime_user` (see the data source).
- `user_mattermost_id` (String) ID of User Mattermost in which this object belongs.
- `user_microsoft_teams_id` (String) ID of User Microsoft Teams in which this object belongs.
- `user_notification_event_type` (String) Notification Event Type of this execution.
- `user_notification_log_id` (String) ID of your OneUptime User Notification Log in which this object belongs. The ID of a `oneuptime_user_notification_log` (see the data source).
- `user_notification_rule_id` (String) ID of your OneUptime User Notification Rule in which this object belongs.
- `user_push_id` (String) ID of User Push in which this object belongs.
- `user_slack_id` (String) ID of User Slack in which this object belongs.
- `user_sms_id` (String) ID of User SMS in which this object belongs.
- `user_telegram_id` (String) ID of User Telegram in which this object belongs.
- `user_webhook_id` (String) ID of User Webhook in which this object belongs.
- `user_whats_app_id` (String) ID of User WhatsApp in which this object belongs.

### Read-Only

- `acknowledged_at` (String) When the person acknowledged this notification. Empty until they do.
- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
