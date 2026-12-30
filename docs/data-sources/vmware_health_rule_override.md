---
page_title: "oneuptime_vmware_health_rule_override Data Source - oneuptime"
subcategory: "Other"
description: |-
  VMware health rules of their own for one vCenter, cluster, ESXi host or VM, replacing some of the project's for what it covers. The most specific override of a rule wins.
---

# oneuptime_vmware_health_rule_override (Data Source)

VMware health rules of their own for one vCenter, cluster, ESXi host or VM, replacing some of the project's for what it covers. The most specific override of a rule wins.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one vmware health rule override may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

~> **Renamed:** this data source was called `oneuptime_v_mware_health_rule_override` before. The old name still works, but is deprecated.

## Example Usage

```terraform
data "oneuptime_vmware_health_rule_override" "example" {
  cluster_name = "example-cluster-name"
}

# Or by id:
data "oneuptime_vmware_health_rule_override" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `cluster_name` (String) The cluster the overridden part is, or is in: its hosts and VMs are found by it.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `datacenter_name` (String) The datacenter the overridden part is in.
- `host_name` (String) The ESXi host the overridden part is, or runs on: its VMs are found by it.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `resource_external_id` (String) The cluster's, host's or VM's id in the vCenter (its VMware resource's External ID: cluster/<datacenter>/<cluster>, host/<datacenter>/<host>, vm/<instance uuid>). Empty for a whole vCenter.
- `resource_name` (String) The cluster's, host's or VM's name when the override was made.
- `scope` (String) What the override covers: VCenter (everything in it), Cluster (the cluster, its hosts, their VMs and its resource pools), Host (the host and its VMs) or VirtualMachine (one VM).
- `vmware_v_center_id` (String) ID of the vCenter the overridden part is in. The ID of a `oneuptime_vcenter`.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of the project this override belongs to. The ID of a `oneuptime_project`.
- `rules` (String) The rules this override sets, by the project's rule names (hostCpuWarningPercent, vmSwapEvaluationMinutes, ...): a number, or null to turn a threshold off. A rule it does not hold is the next override's, or the project's. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
