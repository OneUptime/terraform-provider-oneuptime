---
page_title: "oneuptime_cloud_budget Resource - oneuptime"
subcategory: "Cloud"
description: |-
  Budgets for what your connected clouds cost: for every account, one account, a cost group or a filter of services, Regions and tags, each month, quarter or year. OneUptime tells the budget's people as the spend passes each threshold, and alerts at the budget and when the period is on course to pass it.
---

# oneuptime_cloud_budget (Resource)

Budgets for what your connected clouds cost: for every account, one account, a cost group or a filter of services, Regions and tags, each month, quarter or year. OneUptime tells the budget's people as the spend passes each threshold, and alerts at the budget and when the period is on course to pass it.

## Example Usage

```terraform
resource "oneuptime_cloud_budget" "example" {
  monthly_amount = 42
  name           = "Example cloud budget"
  description    = "Managed by Terraform"
}
```

## Schema

### Required

- `monthly_amount` (Number) What each period may cost, in its currency. A year split by month: the year's total.
- `name` (String) What the budget is called.

### Optional

- `alert_on_anomaly` (Boolean) Also alert when a day costs far more than usual: a service at twice its usual day, or the whole account at one and a half times. Defaults to `true`.
- `alert_on_projection` (Boolean) Also alert when the period is on course to pass the budget - the rest of this month at the pace of the last full week, the months after it as forecast - before the money is spent. Defaults to `true`.
- `alert_severity_id` (String) ID of the severity of the alerts the budget raises. Empty: the project's least severe. The ID of a `oneuptime_alert_severity`.
- `alert_thresholds` (String) The shares of the budget, in percent, comma separated, that tell someone the first time in a period the spend passes each: below 100 the budget's people, with no alert when it names any; from 100, an alert. Defaults to `80,100`.
- `cloud_account_id` (String) ID of the account the budget is for. Empty: every account of the project. The ID of a `oneuptime_cloud_account`.
- `cloud_cost_group_id` (String) ID of the cost group the budget is for, when its scope is costGroup. The ID of a `oneuptime_cloud_cost_group`.
- `cost_basis` (String) The cost the budget watches: billed, amortized or net. Empty follows the project's cost basis, set in Cloud settings. Allowed values: `billed`, `amortized`, `net`.
- `currency` (String) The currency of the amount, as the clouds bill the accounts: an account billed in another is not counted. Defaults to `USD`.
- `description` (String) What the budget is for, in your team's words.
- `filter_rules` (String) The costs a filter budget counts, as a cost group's rules are written: a list of rules, any of which matches. A rule is {"conditions": [...]}, all of which must match; a condition is {"field", "operator", "values"} and, for a tag, "key". Fields: account, provider, service, region, resource, tag, ownerTeam, label, environment, app, kubernetesCluster, kubernetesNamespace. A JSON value: write it with `jsonencode()`.
- `fiscal_year_start_month` (Number) The month a quarterly or yearly budget's year starts in, 1 (January) to 12 (December): 4 for a fiscal year from April. Defaults to `1`.
- `is_enabled` (Boolean) Whether the budget is watched and raises alerts. Defaults to `true`.
- `monthly_plan` (String) A yearly budget's twelve monthly amounts, in its currency, from the fiscal year's first month on, when its Plan is byMonth. Their total is the budget's amount. A JSON value: write it with `jsonencode()`.
- `notify_cost_group_team` (Boolean) For a cost group's budget: whether the group's team is notified, with the Notify Users and Notify Teams. Defaults to `true`.
- `notify_teams` (Set of String) The teams whose members are told as the spend passes each threshold, each through their own notification settings. Below 100% they are told with no alert; from 100% they own the alert. IDs of `oneuptime_team` resources.
- `notify_user_emails` (Set of String) The email addresses of the people in `notify_users`, instead of their IDs: each one of someone in this project, or invited to it. Give one of the two.
- `notify_users` (Set of String) The people told as the spend passes each threshold, each through their own notification settings. Below 100% they are told with no alert; from 100% they own the alert. IDs of `oneuptime_user` records. Or name them by email address, in `notify_user_emails`.
- `on_call_duty_policies` (Set of String) The on-call policies the budget's alerts page. IDs of `oneuptime_on_call_policy` resources.
- `period` (String) How long the amount is for: month (a calendar month), quarter or year. Quarters and years start in the Fiscal Year Start Month. All in UTC, as the clouds bill. Allowed values: `month`, `quarter`, `year`. Defaults to `month`.
- `plan_split` (String) How a yearly budget's amount is spread: none (the whole year), equal (twelve equal months) or byMonth (the Monthly Plan's amounts). A split budget is checked month by month against each month's share. Allowed values: `none`, `equal`, `byMonth`. Defaults to `none`.
- `scope` (String) What the budget counts: allAccounts (every account), account (the Cloud Account ID's), costGroup (the Cloud Cost Group ID's, as its rules sort the spend now) or filter (the costs the Filter's rules match). When a write leaves it out, what the write gives the budget decides: a cost group, else a filter, else an account. An update that gives none of them leaves it as it is. Allowed values: `allAccounts`, `account`, `costGroup`, `filter`. Defaults to `allAccounts`.
- `unusual_day_threshold` (Number) How far above its usual a day of the budget's scope must cost to be unusual, in the Unusual Day Threshold Unit. Empty: the project-wide rule (a service at twice its usual day, the scope at one and a half times). Changed on its own, it stays in the unit it is in. Emptied, it takes the unit along.
- `unusual_day_threshold_unit` (String) What the Unusual Day Threshold is: amount (in the budget's currency) or percent (of the usual day, up to 1000, with at least 10 more than usual). When a write leaves it out, the threshold keeps the unit it has, and a new one is an amount. A budget without a threshold has no unit. Allowed values: `amount`, `percent`.

### Read-Only

- `alert_state` (String) Which of this period's alerts the budget raised: the period, the thresholds its spend passed, whether its projection alerted, the unusual days alerted and the alerts raised. Written by OneUptime as it checks the budget. A JSON value: read it with `jsondecode()`.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this budget. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this budget belongs to. The ID of a `oneuptime_project`.
- `projected_this_month` (Number) What the accounts are on course to cost this month, at the pace of the last full week, when last checked.
- `projected_this_period` (Number) What the budget's scope is on course to cost by the end of its period, when last checked: the rest of this month at the pace of the last full week, and the period's later months as forecast.
- `spent_this_month` (Number) What the accounts cost this month so far, when last checked.
- `spent_this_period` (Number) What the budget's scope cost in its current period so far (its month, quarter or year), when last checked.

## Import

Import an existing cloud budget by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_cloud_budget.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_cloud_budget.example <id>
```
