---
page_title: "oneuptime_cloud_cost_group Resource - oneuptime"
subcategory: "Cloud"
description: |-
  A team, product or cost center of a cost view, and the rules that say which cloud costs are its own. A cost falls into the first group whose rules match it.
---

# oneuptime_cloud_cost_group (Resource)

A team, product or cost center of a cost view, and the rules that say which cloud costs are its own. A cost falls into the first group whose rules match it.

## Example Usage

```terraform
resource "oneuptime_cloud_cost_group" "example" {
  cloud_cost_view_id = oneuptime_cloud_cost_view.example.id
  name               = "Example cloud cost group"
  description        = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`order` is this cloud cost group's place among the cloud cost groups of its cost view, lowest first. Setting it places this cloud cost group and moves no other, so a configuration that numbers every cloud cost group of a cost view is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.cloud_cost_groups`:

```terraform
order = index(local.cloud_cost_groups, each.key) + 1
```

- Give each cloud cost group a number of its own: two cloud cost groups at one number are shown the older first.
- A cloud cost group created without `order` goes after the last one of its cost view.
- Deleting a cloud cost group leaves a gap in the numbers, which changes nothing: cloud cost groups go by their numbers, not by counting.
- Moving a cloud cost group in the OneUptime Dashboard numbers the cost view's cloud cost groups 1..n again; the next plan shows that as changes to `order`.


## Schema

### Required

- `cloud_cost_view_id` (String) The view the group is one of. The ID of a `oneuptime_cloud_cost_view`. Changing it makes Terraform replace the resource.
- `name` (String) The team, product or cost center the group is.

### Optional

- `description` (String) What the group is, in your team's words.
- `is_shared` (Boolean) Whether the group's costs are split across the view's other groups, as a support plan or a shared cluster is. Defaults to `false`.
- `kubernetes_cluster_id` (String) ID of the cluster whose namespaces' costs split a shared group. The ID of a `oneuptime_kubernetes_cluster`.
- `order` (Number) Where the group is among its view's groups, lowest number first: a cost falls into the first group whose rules match it. A new group is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).
- `rules` (String) Which costs are the group's: a list of rules, any of which matches. A rule is {"conditions": [...]}, all of which must match; a condition is {"field", "operator", "values"} and, for a tag, "key". Fields: account, provider, service, region, resource, tag, ownerTeam, label, environment, app, kubernetesCluster, kubernetesNamespace. Operators: is, isNot, contains, doesNotContain, startsWith, endsWith, and for a tag exists and doesNotExist. A JSON value: write it with `jsonencode()`.
- `shared_percentages` (String) For a shared group split by fixed percentages: each other group's ID and its percent, together 100, such as {"<group ID>": 60, "<group ID>": 40}. A JSON value: write it with `jsonencode()`.
- `shared_split` (String) How a shared group's costs are split across the other groups: Even, Proportional (by each one's share of the month's cloud spend), Fixed (by Shared Percentages) or Kubernetes (by what each namespace of Kubernetes Cluster cost that month). Allowed values: `Even`, `Proportional`, `Fixed`, `Kubernetes`. Defaults to `Proportional`.
- `team_id` (String) ID of the team the group's spend belongs to. The ID of a `oneuptime_team`.

### Read-Only

- `automatic_key` (String) In a view made per tag value or per owner team: the tag value or the team's ID OneUptime made the group for. Empty for a group that a person wrote, or gave other rules.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this group. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this group belongs to. The ID of a `oneuptime_project`.

## Import

Import an existing cloud cost group by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_cloud_cost_group.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_cloud_cost_group.example <id>
```
