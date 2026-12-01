---
page_title: "oneuptime_vmware_health_setting Resource - oneuptime"
subcategory: "Other"
description: |-
  Where a project's VMware health rules mark an ESXi host, datastore, VM or resource pool as needing a look or someone now. An empty threshold turns its rule off.
---

# oneuptime_vmware_health_setting (Resource)

Where a project's VMware health rules mark an ESXi host, datastore, VM or resource pool as needing a look or someone now. An empty threshold turns its rule off.

~> **Renamed:** this resource was called `oneuptime_v_mware_health_setting` before. The old name still works, but is deprecated. To switch, rename the resource in your configuration and add a `moved` block, so Terraform keeps the existing vmware health setting:

```terraform
moved {
  from = oneuptime_v_mware_health_setting.example
  to   = oneuptime_vmware_health_setting.example
}
```

## Example Usage

```terraform
resource "oneuptime_vmware_health_setting" "example" {

}
```

## Schema

### Optional

- `datastore_critical_percent` (Number) A datastore fuller than this percent needs someone now. Empty: no datastore is critical for it. Defaults to `90`.
- `datastore_evaluation_minutes` (Number) How many minutes a datastore must stay fuller than its threshold before it is marked. 0: the latest report. Defaults to `0`.
- `datastore_warning_percent` (Number) A datastore fuller than this percent needs a look. Empty: no datastore is marked for it. Defaults to `80`.
- `host_cpu_warning_percent` (Number) An ESXi host whose CPU is busier than this percent needs a look. Empty: a busy CPU marks no host. Defaults to `90`.
- `host_evaluation_minutes` (Number) How many minutes an ESXi host's CPU or memory must stay above its threshold before it needs a look. 0: the latest report. Defaults to `0`.
- `host_memory_warning_percent` (Number) An ESXi host whose memory is busier than this percent needs a look. Empty: busy memory marks no host. Defaults to `90`.
- `resource_pool_evaluation_minutes` (Number) How many minutes the host must keep swapping a resource pool's memory out before it needs a look. 0: the latest report. Defaults to `0`.
- `resource_pool_swap_out_warning_kib_per_second` (Number) A resource pool whose VMs' memory the host swaps out faster than this many KiB/s needs a look. 0: any swapping out. Empty: off. Defaults to `0`.
- `vm_ballooned_warning_mebibytes` (Number) A VM the host takes more than this many MiB of memory back from by ballooning needs a look. 0: any ballooning. Empty: off. Defaults to `0`.
- `vm_cpu_ready_warning_percent` (Number) A VM that waits for a free physical CPU more than this percent of the time needs a look. Empty: off. Defaults to `10`.
- `vm_memory_cpu_evaluation_minutes` (Number) How many minutes a VM's ballooning or CPU ready must stay past its threshold before it needs a look. 0: the latest report. Defaults to `0`.
- `vm_swap_evaluation_minutes` (Number) How many minutes a VM's swapping must stay past its threshold before it is marked. 0: the latest report. Defaults to `0`.
- `vm_swap_in_warning_kib_per_second` (Number) A VM reading its swapped memory back from the host's swap file faster than this many KiB/s needs a look. Empty: off. Defaults to `1024`.
- `vm_swap_out_critical_kib_per_second` (Number) A VM whose memory the host swaps out to disk faster than this many KiB/s is under memory pressure now, and needs someone. 0: any swapping out. Empty: off. Defaults to `0`.
- `vm_swapped_warning_mebibytes` (Number) A VM with more than this many MiB of memory left in the host's swap file from earlier, while nothing is swapped out now, needs a look. Empty: off. Defaults to `1024`.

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

Import an existing vmware health setting by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_vmware_health_setting.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_vmware_health_setting.example <id>
```
