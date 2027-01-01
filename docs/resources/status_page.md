---
page_title: "oneuptime_status_page Resource - oneuptime"
subcategory: "Status Pages"
description: |-
  Manage status pages for your project.
---

# oneuptime_status_page (Resource)

Manage status pages for your project.

## Example Usage

```terraform
resource "oneuptime_status_page" "example" {
  name        = "Example status page"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Any friendly name of this object.

### Optional

- `allow_subscribers_to_choose_event_types` (Boolean) Can subscribers choose which event type like Announcements, Incidents, Maintenance Events to subscribe to? Defaults to `false`.
- `allow_subscribers_to_choose_resources` (Boolean) Can subscribers choose which resources to subscribe to? Defaults to `false`.
- `allowed_subscriber_email_domains` (String) The domains an email subscriber's address may be at, one a line, such as acme.com. An address at a subdomain of one matches too. Sign-ups and additions at any other domain are refused, and an email subscriber at another domain is sent nothing. Empty: any domain.
- `call_sms_config_id` (String) ID of your Call/SMS Config Resource which is used to send SMS to subscribers. The ID of a `oneuptime_call_and_sms_config`.
- `copyright_text` (String) Copyright Text.
- `cover_image_alt_text` (String) Alternative text for the cover image, read by screen readers for accessibility. Leave blank if the cover image is purely decorative.
- `cover_image_file_id` (String) Status Page Cover Image ID. The ID of a `oneuptime_file`.
- `custom_css` (String) Status Page Custom CSS. Served only from a verified custom domain.
- `custom_fields` (String) Custom Fields on this resource. A JSON value: write it with `jsonencode()`.
- `custom_java_script` (String) Status Page Custom JavaScript. This runs when the status page is loaded from a verified custom domain.
- `dark_theme_logo_file_id` (String) Status Page Dark Theme Logo File ID. The ID of a `oneuptime_file`.
- `default_bar_color` (String) Default color of the bar on the overview page.
- `default_language` (String) Default language that the status page is shown in when a visitor arrives for the first time. Defaults to `en`.
- `description` (String) Friendly description that will help you remember.
- `downtime_monitor_statuses` (Set of String) List of monitors statuses that are considered as "down" for this status page. IDs of `oneuptime_monitor_status` resources.
- `embedded_overall_status_token` (String, Sensitive) Security token required to access the embedded overall status badge. This token must be provided in the URL.
- `enable_custom_subscriber_email_notification_footer_text` (Boolean) Enable custom footer text in subscriber email notifications. Defaults to `false`.
- `enable_email_subscribers` (Boolean) Can email subscribers subscribe to this Status Page? Defaults to `true`.
- `enable_embedded_overall_status` (Boolean) Enable embedded overall status badge that can be displayed on external websites? Defaults to `false`.
- `enable_magic_link_login` (Boolean) Can private users sign in to this private status page with a one-time link emailed to them (a magic link), instead of typing a password? They can still sign in with their password. Not offered while SSO is required. Defaults to `true`.
- `enable_master_password` (Boolean) Require visitors to enter a master password before viewing a private status page. Defaults to `false`.
- `enable_mcp_server` (Boolean) Can AI agents read this status page over the public OneUptime MCP server? This does not affect the status page website, its RSS feed, or its public JSON API. Defaults to `true`.
- `enable_microsoft_teams_subscribers` (Boolean) Can Microsoft Teams subscribers subscribe to this Status Page? Defaults to `false`.
- `enable_search_engine_indexing` (Boolean) Should search engines like Google and Bing be allowed to index this status page? Turn this off to keep the page reachable by link but out of search results. Defaults to `true`.
- `enable_slack_subscribers` (Boolean) Can Slack subscribers subscribe to this Status Page? Defaults to `false`.
- `enable_sms_subscribers` (Boolean) Can SMS subscribers subscribe to this Status Page? Defaults to `false`.
- `enable_webhook_subscribers` (Boolean) Can Webhook subscribers subscribe to this Status Page? Defaults to `false`.
- `enabled_languages` (String) Languages offered in the footer language switcher. Leave empty to offer all supported languages. A JSON value: write it with `jsonencode()`.
- `favicon_file_id` (String) Status Page Favicon File ID. The ID of a `oneuptime_file`.
- `footer_html` (String) Status Page Custom HTML Footer. Served only from a verified custom domain.
- `forms` (Set of String) Forms shown on this status page so visitors can submit requests and follow up on them. IDs of `oneuptime_form` resources.
- `group_incidents_by_episode` (Boolean) When on, an episode shows on the status page as one card that lists its incidents and the resources they affect, instead of a card for each of its incidents. Defaults to `true`.
- `header_html` (String) Status Page Custom HTML Header. Served only from a verified custom domain.
- `hide_powered_by_one_uptime_branding` (Boolean) Hide Powered By OneUptime Branding? Defaults to `false`.
- `ip_whitelist` (String) The networks this status page can be opened from, whoever it is open to: one IPv4 or IPv6 address, or one IPv4 or IPv6 range in CIDR notation (such as 10.0.0.0/8 or 2001:db8::/32), per line. Leave it empty to allow any network.
- `is_archived` (Boolean) Archived status pages are hidden from the Status Pages list, are not served to visitors, and send nothing to their subscribers. Unarchiving puts them back online. Defaults to `false`.
- `is_public_status_page` (Boolean) Is this status page public? Defaults to `true`.
- `is_report_enabled` (Boolean) Whether this status page's email subscribers get reports. Turned on without a schedule, reports go out on the 1st of every month at 09:00 in the report timezone, each covering the calendar month before it. Defaults to `false`.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `limit_subscribers_to_private_users` (Boolean) Only people who can sign in to this status page can be its subscribers, each with the email address they sign in with: no other address, and no phone, Slack, Microsoft Teams or webhook. A subscriber whose address is not a private user of this page - one removed since, by SCIM or by hand - is sent nothing. Defaults to `false`.
- `logo_alt_text` (String) Alternative text for the logo image, read by screen readers for accessibility.
- `logo_file_id` (String) Status Page Logo File ID. The ID of a `oneuptime_file`.
- `master_password` (String, Sensitive) Password required to unlock a private status page. This value is stored as a secure hash.
- `only_show_scoped_incidents` (Boolean) When on, this status page shows and notifies its subscribers about only the incidents limited to it. Incidents that are not limited to any status page never reach it. Defaults to `false`.
- `overall_uptime_percent_precision` (String) Overall Precision of uptime percent for this status page. Allowed values: `99% (No Decimal)`, `99.9% (One Decimal)`, `99.99% (Two Decimal)`, `99.999% (Three Decimal)`. Defaults to `99.99% (Two Decimal)`.
- `overview_page_description` (String) Overview Page description for your status page. This is a markdown field.
- `page_description` (String) Description of your Status Page. This is used for SEO.
- `page_title` (String) Title of your Status Page. This is used for SEO.
- `private_user_session_length_in_hours` (Number) How long, in hours, a private user stays signed in to this private status page after signing in, however active they are - with a password, SSO or OIDC. When the time is up they sign in again. Applies to readers signed in now too. A whole number from 1 to 8760; empty for no limit, where a reader stays signed in while they open the page at least once every 30 days.
- `report_data_in_days` (Number) How many days of data should be included in the report? Defaults to `30`.
- `report_period_type` (String) Should the report cover a rolling number of days, or the previous whole calendar period? Allowed values: `Rolling`, `Previous Calendar Period`. Defaults to `Rolling`.
- `report_recurring_interval` (String) How often a report goes out. Left out when reports are turned on, it is every month. A JSON value: write it with `jsonencode()`.
- `report_start_date_time` (String) When the first report goes out. Every later one follows it by the recurring interval, at the same time of day. Left out when reports are turned on, it is 09:00 in the report timezone at the start of the next period of the interval: the next 1st of the month for a monthly schedule (the default), the next Monday for a weekly one, the next day for a daily one and the next 1 January for a yearly one. An hourly schedule starts at the next full hour.
- `report_timezone` (String) The timezone report periods and send times are resolved in. A monthly report in this timezone runs from the 1st at 00:00 to the last day at 23:59. Defaults to `UTC`.
- `require_sso_for_login` (Boolean) Should SSO be required to login to Private Status Page. Defaults to `false`.
- `send_reports_to_new_subscribers` (Boolean) Whether a new email subscriber gets this status page's reports when nobody chooses for them. Each subscriber can change it for themselves, and those who are subscribed already keep what they have. Defaults to `true`.
- `send_subscriber_notifications` (Boolean) Does this status page tell its subscribers anything? Off, it sends them nothing - no message about an incident, an episode, scheduled maintenance or an announcement, and no report - however the event was created. Its subscribers are kept, and the channel switches still decide how visitors can sign up. Defaults to `true`.
- `service_hours` (String) When the services on this status page are promised to work: daily or weekly windows, in the same form as an on-call schedule layer's restriction times, read in the time zone of the service hours. Only this time counts for the uptime the page shows, its percentages and daily bars, and for its report. Incidents, their updates and the current status show around the clock. Empty: around the clock. A JSON value: write it with `jsonencode()`.
- `service_hours_holiday_calendar_id` (String) The ID of a holiday calendar whose holidays are outside the service hours: nothing on them counts. Empty: the service hours of every day count. The ID of a `oneuptime_holiday_calendar`.
- `service_hours_timezone` (String) The IANA time zone the service hours are in: Europe/London. Written without the service hours, a new zone keeps them on its clock: 09:00 to 17:00 stays 09:00 to 17:00, on the same days.
- `show_announcement_history_in_days` (Number) How many days of announcement history should be shown on the status page (in days)? Defaults to `14`.
- `show_announcements_on_status_page` (Boolean) Show Announcements on Status Page? Defaults to `true`.
- `show_episode_history_in_days` (Number) How many days of episode history to show on the status page. Defaults to `14`.
- `show_episode_labels_on_status_page` (Boolean) Show Episode Labels on Status Page? Defaults to `false`.
- `show_episodes_on_status_page` (Boolean) Show Incident Episodes on Status Page? Defaults to `true`.
- `show_incident_history_in_days` (Number) How many days of incident history should be shown on the status page (in days)? Defaults to `14`.
- `show_incident_labels_on_status_page` (Boolean) Show Incident Labels on Status Page? Defaults to `false`.
- `show_incidents_on_status_page` (Boolean) Show Incidents on Status Page? Defaults to `true`.
- `show_overall_uptime_percent_on_status_page` (Boolean) Show Overall Uptime Percent on Status Page? Defaults to `false`.
- `show_related_incidents_on_episodes` (Boolean) When on, an episode lists its individual incidents under Related incidents on its card, detail page, and RSS feed. Turn off to show only affected resources. Defaults to `true`.
- `show_scheduled_event_history_in_days` (Number) How many days of scheduled event history should be shown on the status page (in days)? Defaults to `14`.
- `show_scheduled_event_labels_on_status_page` (Boolean) Show Maintenance Event Labels on Status Page? Defaults to `false`.
- `show_scheduled_maintenance_events_on_status_page` (Boolean) Show Maintenance Events on Status Page? Defaults to `true`.
- `show_subscriber_page_on_status_page` (Boolean) Show Subscriber Page on Status Page? Defaults to `true`.
- `show_uptime_history_in_days` (Number) How many days of uptime history should be shown on the status page? Maximum is 90 days. Defaults to `90`.
- `smtp_config_id` (String) ID of your SMTP Config Resource which is used to send email to subscribers. The ID of a `oneuptime_smtp_config`.
- `subscriber_email_notification_footer_text` (String) Text to send to subscribers in the footer of the email.
- `subscriber_timezones` (String) Timezones of subscribers to this status page. A JSON value: write it with `jsonencode()`.
- `theme` (String) How the status page looks to visitors: Light, Dark, or System (light or dark, as each visitor's device is set). A status page created without a theme starts with System. Allowed values: `Light`, `Dark`, `System`. Defaults to `Light`.
- `visual_theme` (String) The visual design theme of the public status page: Modern, Bold, Minimal, or Compact. Allowed values: `Modern`, `Bold`, `Minimal`, `Compact`. Defaults to `Modern`.

### Read-Only

- `archived_at` (String) When this status page was archived. Empty while it is not archived.
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `is_owner_notified_of_resource_creation` (Boolean) Are owners notified of when this resource is created?
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `slug` (String) Friendly globally unique name for your object.

## Import

Import an existing status page by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_status_page.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_status_page.example <id>
```
