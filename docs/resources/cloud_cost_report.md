---
page_title: "oneuptime_cloud_cost_report Resource - oneuptime"
subcategory: "Cloud"
description: |-
  What your clouds cost, sent weekly or monthly by email to people, teams and addresses, and to Slack and Microsoft Teams channels: every account, one account, a cost group or a cost view with a section for each group's team.
---

# oneuptime_cloud_cost_report (Resource)

What your clouds cost, sent weekly or monthly by email to people, teams and addresses, and to Slack and Microsoft Teams channels: every account, one account, a cost group or a cost view with a section for each group's team.

## Example Usage

```terraform
resource "oneuptime_cloud_cost_report" "example" {
  name = "Example cloud cost report"
}
```

## Schema

### Required

- `name` (String) What the report is called: its emails' subject. One of its kind in the project.

### Optional

- `cloud_account_id` (String) ID of the account a report of one account covers (scope Account). The ID of a `oneuptime_cloud_account`.
- `cloud_cost_group_id` (String) ID of the cost group a report of one group covers (scope CostGroup). The ID of a `oneuptime_cloud_cost_group`.
- `cloud_cost_view_id` (String) ID of the cost view a report of a view covers (scope CostView). The ID of a `oneuptime_cloud_cost_view`.
- `cost_basis` (String) The cost basis the report's figures are on: billed, amortized or net. Empty: the project's cost basis. Allowed values: `billed`, `amortized`, `net`.
- `email_addresses` (String) Addresses outside the project the report is emailed to, such as an accountant's: a list of up to 25. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: write it with `jsonencode()`.
- `is_enabled` (Boolean) Whether the report goes out on its schedule. Defaults to `true`.
- `is_sent_to_group_teams` (Boolean) For a report of a cost view: each group that has a team gets its own section, by email to that team's members. Defaults to `false`.
- `microsoft_teams_channel_names` (String) The Microsoft Teams channels a short summary is posted to, by name. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: write it with `jsonencode()`.
- `microsoft_teams_team_name` (String) The Microsoft Teams team its channels are in, by name or ID. Empty: the connection's team.
- `period` (String) The days each report covers: LastWeek (Monday to Sunday), LastMonth, or MonthToDate. Allowed values: `LastWeek`, `LastMonth`, `MonthToDate`. Defaults to `LastWeek`.
- `recipient_teams` (Set of String) The teams whose members the report is emailed to, each as they may read the costs. IDs of `oneuptime_team` resources.
- `recipient_user_emails` (Set of String) The email addresses of the people in `recipient_users`, instead of their IDs: each one of someone in this project, or invited to it. Give one of the two.
- `recipient_users` (Set of String) The project's members the report is emailed to, each through their own notification settings and as they may read the costs. IDs of `oneuptime_user` records. Or name them by email address, in `recipient_user_emails`.
- `recurring_interval` (String) How often the report goes out: {"_type": "Recurring", "value": {"intervalType": "Week", "intervalCount": 1}}, Week or Month. Every week when left out. A JSON value: write it with `jsonencode()`.
- `scope` (String) What the report covers: AllAccounts, Account (its cloudAccountId), CostGroup (its cloudCostGroupId) or CostView (its cloudCostViewId, with all its groups). Allowed values: `AllAccounts`, `Account`, `CostGroup`, `CostView`. Defaults to `AllAccounts`.
- `send_first_report_at` (String) When the first report goes out: the day of the week (or of the month) and the time of day every report after it keeps. Next Monday (or the 1st) at 09:00 in the report's time zone when left out.
- `slack_channel_names` (String) The Slack channels a short summary is posted to, by name, such as #finops. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: write it with `jsonencode()`.
- `timezone` (String) The IANA time zone the schedule is read in, such as Europe/Berlin: the report goes out at the same time of day there all year. Left out, the time zone in the creator's profile, or UTC.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this report. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_send_result` (String) What the last send did: who it reached, and who it left out and why. Written by OneUptime only. A JSON value: read it with `jsondecode()`.
- `last_sent_at` (String) When the report last went out to anyone.
- `next_send_at` (String) When the report goes out next.
- `outside_recipients_set_by_user_id` (String) ID of the Cloud admin who last set the report's addresses and channels. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this report belongs to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing cloud cost report by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_cloud_cost_report.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_cloud_cost_report.example <id>
```
