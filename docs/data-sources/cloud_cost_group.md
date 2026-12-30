---
page_title: "oneuptime_cloud_cost_group Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  A team, product or cost center of a cost view, and the rules that say which cloud costs are its own. A cost falls into the first group whose rules match it.
---

# oneuptime_cloud_cost_group (Data Source)

A team, product or cost center of a cost view, and the rules that say which cloud costs are its own. A cost falls into the first group whose rules match it.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud cost group may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_cost_group" "example" {
  name = "Example cloud cost group"
}

# Or by id:
data "oneuptime_cloud_cost_group" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `automatic_key` (String) In a view made per tag value or per owner team: the tag value or the team's ID OneUptime made the group for. Empty for a group that a person wrote, or gave other rules.
- `cloud_cost_view_id` (String) The view the group is one of. The ID of a `oneuptime_cloud_cost_view`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this group. The ID of a `oneuptime_user` (see the data source).
- `description` (String) What the group is, in your team's words.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_shared` (Boolean) Whether the group's costs are split across the view's other groups, as a support plan or a shared cluster is.
- `kubernetes_cluster_id` (String) ID of the cluster whose namespaces' costs split a shared group. The ID of a `oneuptime_kubernetes_cluster`.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) The team, product or cost center the group is.
- `order` (Number) Where the group is among its view's groups, lowest number first: a cost falls into the first group whose rules match it. A new group is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them.
- `shared_split` (String) How a shared group's costs are split across the other groups: Even, Proportional (by each one's share of the month's cloud spend), Fixed (by Shared Percentages) or Kubernetes (by what each namespace of Kubernetes Cluster cost that month).
- `team_id` (String) ID of the team the group's spend belongs to. The ID of a `oneuptime_team`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of the project this group belongs to. The ID of a `oneuptime_project`.
- `rules` (String) Which costs are the group's: a list of rules, any of which matches. A rule is {"conditions": [...]}, all of which must match; a condition is {"field", "operator", "values"} and, for a tag, "key". Fields: account, provider, service, region, resource, tag, ownerTeam, label, environment, app, kubernetesCluster, kubernetesNamespace. Operators: is, isNot, contains, doesNotContain, startsWith, endsWith, and for a tag exists and doesNotExist. A JSON value: read it with `jsondecode()`.
- `shared_percentages` (String) For a shared group split by fixed percentages: each other group's ID and its percent, together 100, such as {"<group ID>": 60, "<group ID>": 40}. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
