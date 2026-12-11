---
page_title: "oneuptime_host Resource - oneuptime"
subcategory: "Infrastructure"
description: |-
  Hosts that are being monitored in this project. Each host is auto-discovered when an OTel Collector reports the host.name resource attribute, or can be manually registered.
---

# oneuptime_host (Resource)

Hosts that are being monitored in this project. Each host is auto-discovered when an OTel Collector reports the host.name resource attribute, or can be manually registered.

## Example Usage

```terraform
resource "oneuptime_host" "example" {
  name            = "Example host"
  host_identifier = "host-prod-1"
  description     = "Managed by Terraform"
}
```

## Schema

### Required

- `host_identifier` (String) Unique identifier for this host, sourced from the host.name OTel resource attribute. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it.
- `name` (String) Friendly name for this host.

### Optional

- `ai_command_allowlist` (String) Optional JSON array of command patterns that Automatic mode may run on this host without approval even though they are riskier changes. Each pattern is one command line for this host's agent (systemctl, journalctl and the other host programs it may run) and is compared with the command word by word: * stands for exactly one word (a name, an id), never for extra words or flags, and every flag the command uses must be written out in the pattern. At most 50 patterns of at most 500 characters each; a pattern that is not one valid write command for this host is refused. Destructive commands (Denied tier) never run regardless, and a command that always needs a human still asks. Adding a pattern needs Project Owner, Project Admin or Edit AI Rule; anyone who may edit the host can remove patterns or clear the list. A JSON value: write it with `jsonencode()`.
- `ai_remediation_mode` (String) Disabled: AI never proposes or runs a change on this host. RequireApproval: AI composes a command plan and a human approves it with one click before anything runs. Automatic: safe changes (SafeWrite) run without a human; a riskier change is proposed for approval unless the host's allowlist names its exact shape. BypassApproval: every change the policy allows — safe AND riskier — runs on its own, except what always needs a human. In EVERY mode: Denied commands never run, commands the policy marks requiresHuman always ask, and the agent itself refuses every write unless it was started with ONEUPTIME_AI_ALLOW_WRITES=true (and then only on the targets ONEUPTIME_AI_WRITE_TARGETS allows, never its protected targets). Anyone who may edit the host can lower the mode; raising it needs Project Owner, Project Admin or Edit AI Rule. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it. Allowed values: `Disabled`, `RequireApproval`, `Automatic`, `BypassApproval`. Defaults to `Disabled`.
- `collection_address` (String) Hostname or IP address the probe connects to for agentless host collection.
- `collection_interval_in_minutes` (Number) How often the probe polls this host when Collection Method is Probe, in whole minutes from 1 to 60. Defaults to `1`.
- `collection_method` (String) How OneUptime collects telemetry for this host: Collector (OpenTelemetry Collector on the host) or Probe (agentless polling from a OneUptime probe). Allowed values: `Collector`, `Probe`. Defaults to `Collector`.
- `collection_options` (String) Optional fine-tuning for agentless host collection (processes, services, mountpoint filters). A JSON value: write it with `jsonencode()`.
- `collection_port` (Number) TCP/UDP port used for agentless host collection (defaults to 22 for SSH, 5986 for WinRM HTTPS, 161 for SNMP, 443 for Redfish).
- `collection_probe_id` (String) ID of the OneUptime probe that polls this host when Collection Method is Probe. The ID of a `oneuptime_probe`.
- `collection_protocol` (String) Protocol used when collecting this host without an agent: SSH, WinRM, SNMP, or Redfish. Allowed values: `SSH`, `WinRM`, `SNMP`, `Redfish`.
- `collection_use_tls` (Boolean) Whether agentless collection uses TLS/HTTPS (default true for WinRM and Redfish).
- `collector_config_id` (String) ID of the Collector Config OneUptime sends to this host. Empty when the host runs OneUptime's default for its system. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it. The ID of a `oneuptime_collector_config`.
- `description` (String) Friendly description for this host.
- `host_credential_profile_id` (String) ID of the Host Credential Profile used by the probe to poll this host. The ID of a `oneuptime_host_credential_profile`.
- `is_ai_investigation_enabled` (Boolean) When on, OneUptime AI runs read-only commands (systemctl status, journalctl, df, free, uptime, ps, ss) on this host, through its Host AI agent, while investigating incidents and alerts linked to it, and uses their output, with secret values redacted, as evidence. Nothing is ever changed by an investigation. On by default. Anyone who may edit the host can turn it on or off. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it. Defaults to `true`.
- `is_archived` (Boolean) Is this host archived? Archived hosts are hidden from lists but keep collecting telemetry. Defaults to `false`.
- `is_collector_config_pinned` (Boolean) Whether the Collector Config was picked for this host on its page. When it is not, the host runs the first config in the list that applies to it. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `retain_telemetry_data_for_days` (Number) Number of days to retain telemetry data for this host. Leave blank to use the project-wide default.
- `telemetry_retention_config` (String) Per-pillar retention overrides for this host (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the host default, then the project's retention settings. A JSON value: write it with `jsonencode()`.
- `trusted_identity_fingerprint` (String) Pinned SHA-256 fingerprint of the SSH host key or TLS certificate accepted for this host.

### Read-Only

- `agent_version` (String) Version of the OneUptime agent reporting telemetry on this host, as self-reported via the oneuptime.agent.version resource attribute.
- `ai_access_configured_at` (String) When OneUptime AI access to this host was first configured by anyone saving an AI access setting. Set by the server; never cleared, so a Host AI agent that registers later never overwrites a setting an operator chose.
- `ai_agent_reset_at` (String) When this host's AI agent was last reset: its key stopped working at once, and it registers again by itself. Set by the server.
- `archived_at` (String) When was this host archived?
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `booted_at` (String) When the host last started, from the system.uptime metric its collector reports. Set by the server.
- `cloud_account_id` (String) Last-seen value of the cloud.account.id OpenTelemetry resource attribute.
- `cloud_platform` (String) Last-seen value of the cloud.platform OpenTelemetry resource attribute, e.g. aws_ec2, gcp_compute_engine.
- `cloud_provider` (String) Last-seen value of the cloud.provider OpenTelemetry resource attribute, e.g. aws, gcp, azure.
- `cloud_region` (String) Last-seen value of the cloud.region OpenTelemetry resource attribute, e.g. us-east-1.
- `collection_error_code` (String) Structured error code from the last failed agentless host collection. Written by the server from the probe report.
- `collection_error_message` (String) Human-readable explanation from the last failed agentless host collection. Written by the server from the probe report.
- `collection_settings_version` (Number) Monotonic counter incremented whenever probe collection settings change so stale reports never overwrite newer state. Written by the server.
- `collection_summary` (String) Summary of what the probe last observed on this host. Written by the server. A JSON value: read it with `jsondecode()`.
- `collector_config_hash` (String) The SHA-256 of the config this host reports it runs. Set by the server.
- `collector_config_version_id` (String) ID of the Collector Config version this host reports it runs. Set by the server. The ID of a `oneuptime_collector_config_version` (see the data source).
- `collector_failed_config_hash` (String) The SHA-256 of a config that did not start on this host, which OneUptime does not send it again until the config changes. Clear it to try that config again.
- `collector_host_features` (String) What the OneUptime installer found on this host for its default config to read: journald, systemd. Set by the server.
- `collector_instance_uid` (String) The OpAMP instance ID of the collector OneUptime manages on this host. Empty when the host's collector was installed by hand. Set by the server.
- `collector_registered_at` (String) When the collector OneUptime manages on this host was installed, or installed again: when it first reported to OneUptime. Set by the server.
- `container_runtime` (String) Container runtime detected on this host, if any (e.g. docker, containerd).
- `cpu_cores` (Number) Logical CPU core count, sourced from system.cpu.logical.count metric.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `deployment_environment` (String) Last-seen value of the deployment.environment.name (or deployment.environment) OpenTelemetry resource attribute, e.g. production, staging.
- `docker_host_id` (String) Optional FK to the DockerHost record for this same host when it is also running the Docker runtime. The ID of a `oneuptime_docker_host`.
- `failed_systemd_units` (String) The names of the first systemd units that were in the failed state in the host's last report. Set by the server. A JSON value: read it with `jsondecode()`.
- `host_arch` (String) CPU architecture from the OTel host.arch resource attribute.
- `host_id` (String) Stable host identifier reported by the OTel host.id resource attribute.
- `host_ip_addresses` (String) Comma-separated list of every IP address reported by the OTel host.ip resource attribute, in the order the collector reported them, deduplicated. The Hosts list shows the most routable one (IPv4, non-loopback, non-link-local) first; the host detail page groups them all by category.
- `host_type` (String) Cloud-instance class reported by the OTel host.type resource attribute.
- `id` (String) Unique identifier for the resource.
- `kubernetes_cluster_id` (String) Optional FK to the KubernetesCluster this host belongs to when k8s.cluster.name is reported. The ID of a `oneuptime_kubernetes_cluster`.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `latest_disk_mountpoint` (String) The mount point of the host's fullest filesystem in its last report. Set by the server.
- `latest_inodes_mountpoint` (String) The mount point of the filesystem that used the most of its inodes in the host's last report. Set by the server.
- `latest_load_average15m` (Number) The host's 15-minute load average in its last report. Set by the server.
- `open_stack_cloud_id` (String) Optional FK to the OpenStack cloud this host belongs to, as a hypervisor or as a guest. The ID of a `oneuptime_openstack_cloud`.
- `os_type` (String) Operating system type of the host.
- `os_version` (String) Operating system version of the host.
- `presented_identity` (String) The SSH host key or TLS certificate last presented by this host when untrusted or rotated. Written by the server from the probe report. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `proxmox_cluster_id` (String) Optional FK to the ProxmoxCluster this host runs inside (as a guest VM). The ID of a `oneuptime_proxmox_cluster`.
- `readings_updated_at` (String) When OneUptime last stored the readings the host reported. Set by the server.
- `runtime_name` (String) Last-seen value of the process.runtime.name OpenTelemetry resource attribute.
- `runtime_version` (String) Last-seen value of the process.runtime.version OpenTelemetry resource attribute.
- `slug` (String) Friendly globally unique name for your object.
- `total_memory_bytes` (Number) Total physical memory in bytes, sourced from system.memory.usage metric (sum of all states).

## Import

Import an existing host by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_host.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_host.example <id>
```
