---
page_title: "oneuptime_cloud_commitment Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  The Savings Plans, Reserved Instances, Azure reservations and savings plans and Google Cloud committed use discounts of your connected clouds: their term, when they end, what they commit to, and what of them was used over the last 30 and 7 days. Written by the cloud connections; not user-editable.
---

# oneuptime_cloud_commitment (Data Source)

The Savings Plans, Reserved Instances, Azure reservations and savings plans and Google Cloud committed use discounts of your connected clouds: their term, when they end, what they commit to, and what of them was used over the last 30 and 7 days. Written by the cloud connections; not user-editable.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud commitment may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_commitment" "example" {
  name = "Example cloud commitment"
}

# Or by id:
data "oneuptime_cloud_commitment" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `applies_to` (String) The account, management group or resource group it applies to, as its cloud names it; empty when it is shared.
- `cloud_account_id` (String) ID of the account the commitment is kept on. The ID of a `oneuptime_cloud_account`.
- `commitment_id` (String) The cloud's own id for the commitment: a Savings Plan's ARN, a reservation's id, a Google Cloud commitment's URL.
- `commitment_type` (String) The commitment's type in its cloud's words: 'Compute Savings Plans', 'Amazon Relational Database Service', 'VirtualMachines', 'GENERAL_PURPOSE_E2'.
- `covers` (String) What the commitment pays for, in its cloud's words: an instance type and count, a machine family, vCPUs and memory.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this row (the connection writes as root).
- `currency` (String) The currency its figures are in.
- `hourly_commitment` (Number) What a savings plan commits to spend each hour, in its currency.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_auto_renew` (Boolean) Whether the cloud buys it again when it ends (Azure's and Google Cloud's auto-renew).
- `kind` (String) 'savings-plans' (AWS Savings Plans, Azure savings plans), 'reservations' (AWS Reserved Instances, Azure reservations) or 'committed-use-discounts' (Google Cloud).
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) What the cloud calls the commitment: an Azure reservation's display name, a Google Cloud commitment's name, an AWS one's id.
- `payment_option` (String) How it is paid for: 'all-upfront', 'partial-upfront' or 'no-upfront' (paid as it runs).
- `provider_value` (String) Which cloud the commitment is in: 'aws', 'azure' or 'gcp'.
- `quantity` (Number) How many instances, nodes or units a reservation holds, or vCPUs a Google Cloud commitment does.
- `recurring_hourly_cost` (Number) What it costs each hour besides its upfront payment.
- `region` (String) The Region the commitment applies in; empty for any Region.
- `scope` (String) Who it applies to: 'account' (the one it was bought in), 'shared' (every account of its organization or billing scope), 'management-group' or 'resource-group'.
- `state` (String) 'active', 'queued' (bought to start later), 'pending' (its payment is going through), 'expired' or 'retired'.
- `term_months` (Number) How long the commitment runs, in months: 12, 36 or 60.
- `upfront_cost` (Number) What was paid for it up front, in its currency.
- `utilization_percent` (Number) How much of it was used over the last 30 days, in percent; empty where its cloud does not say.
- `week_utilization_percent` (Number) How much of it was used over the last 7 days, in percent: what an under-use alert judges.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `ends_at` (String) When the commitment ends.
- `figures` (String) What it cost, what of it was used and left unused, and what the usage it covered would have cost on demand, over the last 30 days - and what it cost and left unused over the last 7. A JSON value: read it with `jsondecode()`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_seen_at` (String) When its connection last read the commitment.
- `project_id` (String) ID of the project this commitment belongs to. The ID of a `oneuptime_project`.
- `starts_at` (String) When the commitment started, or starts.
- `updated_at` (String) Date and Time when the object was updated.
