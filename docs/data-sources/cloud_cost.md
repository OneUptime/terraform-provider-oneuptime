---
page_title: "oneuptime_cloud_cost Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  API endpoints for Cloud Cost
---

# oneuptime_cloud_cost (Data Source)

API endpoints for Cloud Cost

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud cost may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_cost" "example" {
  cloud_account_id = "example-cloud-account-id"
}

# Or by id:
data "oneuptime_cloud_cost" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `account_id` (String) Account.
- `amortized_cost` (Number) Amortized Cost.
- `amortized_cost_in_usd` (Number) Amortized Cost in USD.
- `cloud_account_id` (String) Cloud Account ID.
- `cloud_connection_id` (String) Cloud Connection ID.
- `cost` (Number) Cost.
- `cost_in_usd` (Number) Cost in USD.
- `currency` (String) Currency.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `net_cost` (Number) Net Cost.
- `net_cost_in_usd` (Number) Net Cost in USD.
- `provider_value` (String) Cloud Provider.
- `region` (String) Region.
- `resource_id` (String) Resource.
- `service` (String) Service.
- `tags` (String) Tags.

### Read-Only

- `day` (String) Day.
- `project_id` (String) Project ID.
- `read_at` (String) Read At.
