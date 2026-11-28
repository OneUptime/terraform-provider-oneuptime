---
page_title: "oneuptime_cloud_cost_report Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  What your clouds cost, sent weekly or monthly by email to people, teams and addresses, and to Slack and Microsoft Teams channels: every account, one account, a cost group or a cost view with a section for each group's team.
---

# oneuptime_cloud_cost_report (Data Source)

What your clouds cost, sent weekly or monthly by email to people, teams and addresses, and to Slack and Microsoft Teams channels: every account, one account, a cost group or a cost view with a section for each group's team.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud cost report may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_cost_report" "example" {
  name = "Example cloud cost report"
}

# Or by id:
data "oneuptime_cloud_cost_report" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `cloud_account_id` (String) ID of the account a report of one account covers (scope Account). The ID of a `oneuptime_cloud_account`.
- `cloud_cost_group_id` (String) ID of the cost group a report of one group covers (scope CostGroup). The ID of a `oneuptime_cloud_cost_group`.
- `cloud_cost_view_id` (String) ID of the cost view a report of a view covers (scope CostView). The ID of a `oneuptime_cloud_cost_view`.
- `cost_basis` (String) The cost basis the report's figures are on: billed, amortized or net. Empty: the project's cost basis.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this report. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_enabled` (Boolean) Whether the report goes out on its schedule.
- `is_sent_to_group_teams` (Boolean) For a report of a cost view: each group that has a team gets its own section, by email to that team's members.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `microsoft_teams_team_name` (String) The Microsoft Teams team its channels are in, by name or ID. Empty: the connection's team.
- `name` (String) What the report is called: its emails' subject. One of its kind in the project.
- `outside_recipients_set_by_user_id` (String) ID of the Cloud admin who last set the report's addresses and channels. The ID of a `oneuptime_user` (see the data source).
- `period` (String) The days each report covers: LastWeek (Monday to Sunday), LastMonth, or MonthToDate.
- `scope` (String) What the report covers: AllAccounts, Account (its cloudAccountId), CostGroup (its cloudCostGroupId) or CostView (its cloudCostViewId, with all its groups).
- `timezone` (String) The IANA time zone the schedule is read in, such as Europe/Berlin: the report goes out at the same time of day there all year. Left out, the time zone in the creator's profile, or UTC.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `email_addresses` (String) Addresses outside the project the report is emailed to, such as an accountant's: a list of up to 25. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_send_result` (String) What the last send did: who it reached, and who it left out and why. Written by OneUptime only. A JSON value: read it with `jsondecode()`.
- `last_sent_at` (String) When the report last went out to anyone.
- `microsoft_teams_channel_names` (String) The Microsoft Teams channels a short summary is posted to, by name. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: read it with `jsondecode()`.
- `next_send_at` (String) When the report goes out next.
- `project_id` (String) ID of the project this report belongs to. The ID of a `oneuptime_project`.
- `recipient_teams` (Set of String) The teams whose members the report is emailed to, each as they may read the costs. IDs of `oneuptime_team` resources.
- `recipient_users` (Set of String) The project's members the report is emailed to, each through their own notification settings and as they may read the costs. IDs of `oneuptime_user` records.
- `recurring_interval` (String) How often the report goes out: {"_type": "Recurring", "value": {"intervalType": "Week", "intervalCount": 1}}, Week or Month. Every week when left out. A JSON value: read it with `jsondecode()`.
- `send_first_report_at` (String) When the first report goes out: the day of the week (or of the month) and the time of day every report after it keeps. Next Monday (or the 1st) at 09:00 in the report's time zone when left out.
- `slack_channel_names` (String) The Slack channels a short summary is posted to, by name, such as #finops. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
