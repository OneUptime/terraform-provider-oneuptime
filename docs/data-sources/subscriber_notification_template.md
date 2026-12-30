---
page_title: "oneuptime_subscriber_notification_template Data Source - oneuptime"
subcategory: "Status Pages"
description: |-
  Manage custom notification templates for status page subscribers. These templates can be used to customize the notifications sent to subscribers via Email, SMS, Slack and Microsoft Teams. A Webhook template is kept and not used: webhook subscribers always get the standard JSON payload.
---

# oneuptime_subscriber_notification_template (Data Source)

Manage custom notification templates for status page subscribers. These templates can be used to customize the notifications sent to subscribers via Email, SMS, Slack and Microsoft Teams. A Webhook template is kept and not used: webhook subscribers always get the standard JSON payload.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one subscriber notification template may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_subscriber_notification_template" "example" {
  created_by_actor_id = "example-created-by-actor-id"
}

# Or by id:
data "oneuptime_subscriber_notification_template" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `email_subject` (String) The subject line for email notifications. Only used for Email notification method.
- `event_type` (String) The type of event this template is for (e.g., Subscriber Incident Created, Subscriber Announcement Created). For Subscriber Subscription Confirmation, Subscriber Subscribed and Subscriber Report only an Email template is used: one for SMS, Slack or Microsoft Teams is kept and not used.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `notification_method` (String) The notification method this template is for (Email, SMS, Slack, Microsoft Teams, Webhook). A Webhook template is kept and not used: webhook subscribers always get the standard JSON payload.
- `template_body` (String) The template body content. For Email: HTML template. For SMS: Plain text. For Slack/Teams: Markdown.
- `template_description` (String) A description for this notification template.
- `template_name` (String) A friendly name for this notification template.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
