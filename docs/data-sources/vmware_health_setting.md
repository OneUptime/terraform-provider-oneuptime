---
page_title: "oneuptime_vmware_health_setting Data Source - oneuptime"
subcategory: "Other"
description: |-
  Where a project's VMware health rules mark an ESXi host, datastore, VM or resource pool as needing a look or someone now. An empty threshold turns its rule off.
---

# oneuptime_vmware_health_setting (Data Source)

Where a project's VMware health rules mark an ESXi host, datastore, VM or resource pool as needing a look or someone now. An empty threshold turns its rule off.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one vmware health setting may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

~> **Renamed:** this data source was called `oneuptime_v_mware_health_setting` before. The old name still works, but is deprecated.

## Example Usage

```terraform
data "oneuptime_vmware_health_setting" "example" {
  created_by_actor_id = "example-created-by-actor-id"
}

# Or by id:
data "oneuptime_vmware_health_setting" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `datastore_critical_percent` (Number) A datastore fuller than this percent needs someone now. Empty: no datastore is critical for it.
- `datastore_evaluation_minutes` (Number) How many minutes a datastore must stay fuller than its threshold before it is marked. 0: the latest report.
- `datastore_warning_percent` (Number) A datastore fuller than this percent needs a look. Empty: no datastore is marked for it.
- `host_cpu_warning_percent` (Number) An ESXi host whose CPU is busier than this percent needs a look. Empty: a busy CPU marks no host.
- `host_evaluation_minutes` (Number) How many minutes an ESXi host's CPU or memory must stay above its threshold before it needs a look. 0: the latest report.
- `host_memory_warning_percent` (Number) An ESXi host whose memory is busier than this percent needs a look. Empty: busy memory marks no host.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `resource_pool_evaluation_minutes` (Number) How many minutes the host must keep swapping a resource pool's memory out before it needs a look. 0: the latest report.
- `resource_pool_swap_out_warning_kib_per_second` (Number) A resource pool whose VMs' memory the host swaps out faster than this many KiB/s needs a look. 0: any swapping out. Empty: off.
- `vm_ballooned_warning_mebibytes` (Number) A VM the host takes more than this many MiB of memory back from by ballooning needs a look. 0: any ballooning. Empty: off.
- `vm_cpu_ready_warning_percent` (Number) A VM that waits for a free physical CPU more than this percent of the time needs a look. Empty: off.
- `vm_memory_cpu_evaluation_minutes` (Number) How many minutes a VM's ballooning or CPU ready must stay past its threshold before it needs a look. 0: the latest report.
- `vm_swap_evaluation_minutes` (Number) How many minutes a VM's swapping must stay past its threshold before it is marked. 0: the latest report.
- `vm_swap_in_warning_kib_per_second` (Number) A VM reading its swapped memory back from the host's swap file faster than this many KiB/s needs a look. Empty: off.
- `vm_swap_out_critical_kib_per_second` (Number) A VM whose memory the host swaps out to disk faster than this many KiB/s is under memory pressure now, and needs someone. 0: any swapping out. Empty: off.
- `vm_swapped_warning_mebibytes` (Number) A VM with more than this many MiB of memory left in the host's swap file from earlier, while nothing is swapped out now, needs a look. Empty: off.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of the project these settings belong to. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
