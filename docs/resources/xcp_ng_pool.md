---
page_title: "oneuptime_xcp_ng_pool Resource - oneuptime"
subcategory: "Infrastructure"
description: |-
  XCP-ng pools that are being monitored in this project, read from Xen Orchestra. Each pool is added on its own when the OneUptime XCP-ng Agent first reports it, one per pool the Xen Orchestra manages, or can be added ahead by its UUID.
---

# oneuptime_xcp_ng_pool (Resource)

XCP-ng pools that are being monitored in this project, read from Xen Orchestra. Each pool is added on its own when the OneUptime XCP-ng Agent first reports it, one per pool the Xen Orchestra manages, or can be added ahead by its UUID.

## Example Usage

```terraform
resource "oneuptime_xcp_ng_pool" "example" {
  name            = "Example xcp ng pool"
  pool_identifier = "b7569d99-30f8-178a-7d94-801de3e29b5b"
  description     = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Name of this XCP-ng pool in OneUptime. Taken from its name in Xen Orchestra when it is first seen, and kept in step with it until someone renames it here. The pool's telemetry is matched on its UUID, so a rename splits nothing.
- `pool_identifier` (String) The pool's XAPI UUID, as Xen Orchestra reports it in the pool_id label. OneUptime matches the pool's telemetry on it, so renaming the pool in Xen Orchestra or here never splits its history.

### Optional

- `ai_command_allowlist` (String) Optional JSON array of command patterns that Automatic mode may run on this XCP-ng pool without approval even though they are riskier changes. Each pattern is one command line for this XCP-ng pool's agent (xo-cli rest post) and is compared with the command word by word: * stands for exactly one word (a path, a value), never for extra words, and every name=value the command uses must be written out in the pattern. At most 50 patterns of at most 500 characters each; a pattern that is not one valid write command for this XCP-ng pool is refused, and so is one for a change that always needs a human. Destructive commands (Denied tier) never run regardless. Adding a pattern needs Project Owner, Project Admin or Edit AI Rule; anyone who may edit the XCP-ng pool can remove patterns or clear the list. A JSON value: write it with `jsonencode()`.
- `ai_remediation_mode` (String) Disabled: AI never proposes or runs a change on this XCP-ng pool. RequireApproval: AI composes a command plan and a human approves it with one click before anything runs. Automatic: safe changes (SafeWrite) run without a human; a riskier change is proposed for approval unless the XCP-ng pool's allowlist names its exact shape. BypassApproval: every change the policy allows — safe AND riskier — runs on its own, except what always needs a human. In EVERY mode: Denied commands never run, commands the policy marks requiresHuman always ask, and the agent itself refuses every write unless it was started with ONEUPTIME_AI_ALLOW_WRITES=true (and then only on the targets ONEUPTIME_AI_WRITE_TARGETS allows, never its protected targets). The XCP-ng AI agent also makes changes only with a Xen Orchestra token of its own for them (ONEUPTIME_AI_XO_WRITE_TOKEN). Anyone who may edit the XCP-ng pool can lower the mode; raising it needs Project Owner, Project Admin or Edit AI Rule. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it. Allowed values: `Disabled`, `RequireApproval`, `Automatic`, `BypassApproval`. Defaults to `Disabled`.
- `collection_method` (String) How this pool's data reaches OneUptime. Agent: the OneUptime XCP-ng Agent, beside its Xen Orchestra, sends it. Probe: one of your probes reads it through the XCP-ng connection named here, with nothing to install. Switching to Agent drops the probe's data for this pool. Allowed values: `Agent`, `Probe`. Defaults to `Agent`.
- `description` (String) Friendly description for this XCP-ng pool.
- `is_ai_investigation_enabled` (Boolean) When on, OneUptime AI runs read-only commands (xo-cli rest get on the pool's hosts, VMs, storage repositories, alarms, tasks and backup logs) on this XCP-ng pool, through its XCP-ng AI agent and Xen Orchestra, while investigating incidents and alerts linked to it, and uses their output, with secret values redacted, as evidence. Nothing is ever changed by an investigation. On by default. Anyone who may edit the XCP-ng pool can turn it on or off. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it. Defaults to `true`.
- `is_archived` (Boolean) Is this XCP-ng pool archived? Archived XCP-ng pools are hidden from lists but keep collecting telemetry. Defaults to `false`.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `retain_telemetry_data_for_days` (Number) Number of days to retain telemetry data for this XCP-ng pool. Leave blank to use the project-wide default.
- `telemetry_retention_config` (String) Per-pillar retention overrides for this XCP-ng pool (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the XCP-ng pool default, then the project's retention settings. A JSON value: write it with `jsonencode()`.
- `xcp_ng_connection_id` (String) ID of the XCP-ng connection a probe reads this pool through. Empty for a pool the XCP-ng Agent reads.

### Read-Only

- `agent_last_seen_at` (String) When the OneUptime XCP-ng Agent last sent anything for this pool.
- `agent_version` (String) Version of the OneUptime XCP-ng Agent reporting this pool, as it reports itself in the oneuptime.agent.version resource attribute.
- `ai_access_configured_at` (String) When OneUptime AI access to this XCP-ng pool was first configured by anyone saving an AI access setting. Set by the server; never cleared, so an XCP-ng AI agent that registers later never overwrites a setting an operator chose.
- `ai_access_last_error` (String) The most recent failure OneUptime AI hit while running a command on this XCP-ng pool, kept until the next successful command. Set by the server.
- `ai_access_last_verified_at` (String) When a command from OneUptime AI last succeeded on this XCP-ng pool through its XCP-ng AI agent. Set by the server.
- `ai_agent_reset_at` (String) When this XCP-ng pool's AI agent was last reset: its key stopped working at once, and it registers again by itself. Set by the server.
- `archived_at` (String) When was this XCP-ng pool archived?
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `backup_jobs` (String) Each Xen Orchestra backup job that backs up this pool's VMs, with how often it runs and its last runs for this pool: succeeded, failed, skipped or interrupted, and the VMs that failed and why. A JSON value: read it with `jsondecode()`.
- `backups_read_at` (String) When a probe last read Xen Orchestra's backup logs for the pool. Empty while nothing reads them: XAPI knows nothing of Xen Orchestra's backups.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `disabled_host_count` (Number) How many of the pool's hosts are disabled: in maintenance mode or being evacuated.
- `event_read_status` (String) How the pool's alarms and backups are read (Xen Orchestra or XAPI) and what the last read could not read, in words. A JSON value: read it with `jsondecode()`.
- `events_read_at` (String) When a probe last read the pool's alarms, HA and master. Empty while nothing reads them (the XCP-ng Agent cannot).
- `ha_host_failures_to_tolerate` (Number) How many host failures HA is set to tolerate (ha_host_failures_to_tolerate). Read straight from XAPI only: Xen Orchestra's REST API does not report it.
- `ha_plan_exists_for` (Number) How many host failures HA's current plan can still survive with every protected VM restarted (ha_plan_exists_for). Read straight from XAPI only.
- `host_count` (Number) How many hosts the pool has, as Xen Orchestra last reported them.
- `id` (String) Unique identifier for the resource.
- `is_ha_enabled` (Boolean) Whether the pool's high availability is on, as a probe last read it from Xen Orchestra or XAPI. Empty until read.
- `is_ha_overcommitted` (Boolean) Whether HA can no longer guarantee to restart the protected VMs after the host failures it is set to tolerate (ha_overcommitted). Read straight from XAPI only.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_seen_at` (String) When the pool was last read: when Xen Orchestra last reported its hosts, VMs, storage repositories or its connection.
- `master_host_external_id` (String) The XAPI UUID of the host that is the pool master, as a probe last read it. A change of master lands on the pool's feed.
- `otel_collector_status` (String) Whether the pool is being read: connected while Xen Orchestra reported it in the last 15 minutes, disconnected once it has not.
- `patches_checked_at` (String) When a probe last asked Xen Orchestra which patches the pool's hosts miss, every six hours.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `reported_name` (String) The pool's name as Xen Orchestra last reported it (pool_name). Empty when the pool has no name in XAPI. The pool's own name follows it until someone renames the pool here.
- `running_host_count` (Number) How many of the pool's hosts Xen Orchestra last reported Running. Shown as 'Hosts X/Y running' beside hostCount.
- `running_vm_count` (Number) How many of the pool's VMs are Running.
- `slug` (String) Friendly globally unique name for your object.
- `storage_capacity_bytes` (Number) The physical size of the pool's storage repositories that hold VM disks, added up (xcp_sr_physical_size_bytes; ISO libraries left out). Stored as bigint.
- `storage_repository_count` (Number) How many storage repositories the pool has, shared and local.
- `storage_used_bytes` (Number) The space used on those storage repositories, added up (xcp_sr_physical_usage_bytes). Stored as bigint.
- `updated_at` (String) Date and Time when the object was updated.
- `vdi_count` (Number) How many virtual disks (VDIs) the pool's storage repositories hold, snapshots left out.
- `vm_count` (Number) How many VMs the pool has, control domains (dom0) and templates left out.
- `xen_orchestra_name` (String) The Xen Orchestra this pool is read from, by the name the XCP-ng Agent was given (XO_NAME). One Xen Orchestra can report many pools.

## Import

Import an existing xcp ng pool by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_xcp_ng_pool.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_xcp_ng_pool.example <id>
```
