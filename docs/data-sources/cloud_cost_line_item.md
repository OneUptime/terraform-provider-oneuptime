---
page_title: "oneuptime_cloud_cost_line_item Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  Charges and credits your clouds' bills do not carry, such as a share of a support contract or an internal markup, added to an account or a cost group for chargeback.
---

# oneuptime_cloud_cost_line_item (Data Source)

Charges and credits your clouds' bills do not carry, such as a share of a support contract or an internal markup, added to an account or a cost group for chargeback.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud cost line item may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_cost_line_item" "example" {
  name = "Example cloud cost line item"
}

# Or by id:
data "oneuptime_cloud_cost_line_item" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `amount` (Number) How much, in the line item's currency: once, or each month. Always positive; Kind says whether it adds or takes off.
- `cloud_account_id` (String) ID of the account the line item is added to. The ID of a `oneuptime_cloud_account`.
- `cloud_cost_group_id` (String) ID of the cost group the line item is added to. The ID of a `oneuptime_cloud_cost_group`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this line item. The ID of a `oneuptime_user` (see the data source).
- `currency` (String) The currency of the amount, as three letters. A read in another currency leaves it out.
- `description` (String) Why the line item is added, in your team's words.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `kind` (String) Charge (adds to the spend) or Credit (takes off it, such as a discount).
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) What the charge or credit is.
- `recurrence` (String) Once (on the start date) or Monthly (every month from the start date's month, spread over each month's days).

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `end_date` (String) For a monthly line item, the last month it counts in. Empty: every month from the start.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of the project this line item belongs to. The ID of a `oneuptime_project`.
- `start_date` (String) The day a one-off line item is for, or the first month a monthly one counts in (UTC).
- `updated_at` (String) Date and Time when the object was updated.
