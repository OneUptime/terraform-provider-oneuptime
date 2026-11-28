---
page_title: "oneuptime_cloud_cost_setting Resource - oneuptime"
subcategory: "Cloud"
description: |-
  How Cloud shows a project's costs - billed, amortized or net - and when it alerts on the project's Savings Plans, reservations and committed use discounts.
---

# oneuptime_cloud_cost_setting (Resource)

How Cloud shows a project's costs - billed, amortized or net - and when it alerts on the project's Savings Plans, reservations and committed use discounts.

## Example Usage

```terraform
resource "oneuptime_cloud_cost_setting" "example" {

}
```

## Schema

### Optional

- `commitment_alert_owner_teams` (Set of String) Teams who own the alerts commitments raise, and are told of them. IDs of `oneuptime_team` resources.
- `commitment_alert_owner_user_emails` (Set of String) The email addresses of the people in `commitment_alert_owner_users`, instead of their IDs: each one of someone in this project, or invited to it. Give one of the two.
- `commitment_alert_owner_users` (Set of String) People who own the alerts commitments raise, and are told of them. IDs of `oneuptime_user` records. Or name them by email address, in `commitment_alert_owner_user_emails`.
- `commitment_alert_severity_id` (String) ID of the severity of the alerts commitments raise. Empty: the project's least severe. The ID of a `oneuptime_alert_severity`.
- `commitment_coverage_threshold` (Number) An account whose commitments' coverage falls below this percent alerts. Empty: coverage does not alert. Defaults to `60`.
- `commitment_expiry_alert_days` (String) How many days before a commitment ends to alert, separated by commas. Each is one alert. Defaults to `90, 30, 7`.
- `commitment_on_call_duty_policies` (Set of String) The on-call policies the alerts commitments raise page. IDs of `oneuptime_on_call_policy` resources.
- `commitment_utilization_threshold` (Number) A commitment whose last 7 days' utilization is below this percent alerts, with what its unused part cost. Defaults to `80`.
- `cost_basis` (String) The cost basis the Cloud pages open on and budgets watch unless they pick their own: billed, amortized (commitment fees spread over what they cover) or net (less credits, refunds and discounts). Allowed values: `billed`, `amortized`, `net`. Defaults to `amortized`.
- `is_commitment_alerts_enabled` (Boolean) Whether OneUptime alerts before a commitment ends, while one is under-used, and when an account's coverage falls. Defaults to `true`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project these settings belong to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing cloud cost setting by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_cloud_cost_setting.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_cloud_cost_setting.example <id>
```
