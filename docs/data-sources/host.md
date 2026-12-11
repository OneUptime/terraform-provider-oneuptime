---
page_title: "oneuptime_host Data Source - oneuptime"
subcategory: "Infrastructure"
description: |-
  Hosts that are being monitored in this project. Each host is auto-discovered when an OTel Collector reports the host.name resource attribute, or can be manually registered.
---

# oneuptime_host (Data Source)

Hosts that are being monitored in this project. Each host is auto-discovered when an OTel Collector reports the host.name resource attribute, or can be manually registered.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one host may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_host" "example" {
  name = "Example host"
}

# Or by id:
data "oneuptime_host" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `agent_version` (String) Version of the OneUptime agent reporting telemetry on this host, as self-reported via the oneuptime.agent.version resource attribute.
- `ai_access_last_error` (String) The most recent failure OneUptime AI hit while running a command on this host, kept until the next successful command. Set by the server.
- `ai_remediation_mode` (String) Disabled: AI never proposes or runs a change on this host. RequireApproval: AI composes a command plan and a human approves it with one click before anything runs. Automatic: safe changes (SafeWrite) run without a human; a riskier change is proposed for approval unless the host's allowlist names its exact shape. BypassApproval: every change the policy allows — safe AND riskier — runs on its own, except what always needs a human. In EVERY mode: Denied commands never run, commands the policy marks requiresHuman always ask, and the agent itself refuses every write unless it was started with ONEUPTIME_AI_ALLOW_WRITES=true (and then only on the targets ONEUPTIME_AI_WRITE_TARGETS allows, never its protected targets). Anyone who may edit the host can lower the mode; raising it needs Project Owner, Project Admin or Edit AI Rule.
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `cloud_account_id` (String) Last-seen value of the cloud.account.id OpenTelemetry resource attribute.
- `cloud_platform` (String) Last-seen value of the cloud.platform OpenTelemetry resource attribute, e.g. aws_ec2, gcp_compute_engine.
- `cloud_provider` (String) Last-seen value of the cloud.provider OpenTelemetry resource attribute, e.g. aws, gcp, azure.
- `cloud_region` (String) Last-seen value of the cloud.region OpenTelemetry resource attribute, e.g. us-east-1.
- `collection_address` (String) Hostname or IP address the probe connects to for agentless host collection.
- `collection_error_code` (String) Structured error code from the last failed agentless host collection. Written by the server from the probe report.
- `collection_error_message` (String) Human-readable explanation from the last failed agentless host collection. Written by the server from the probe report.
- `collection_interval_in_minutes` (Number) How often the probe polls this host when Collection Method is Probe, in whole minutes from 1 to 60.
- `collection_method` (String) How OneUptime collects telemetry for this host: Collector (OpenTelemetry Collector on the host) or Probe (agentless polling from a OneUptime probe).
- `collection_port` (Number) TCP/UDP port used for agentless host collection (defaults to 22 for SSH, 5986 for WinRM HTTPS, 161 for SNMP, 443 for Redfish).
- `collection_probe_id` (String) ID of the OneUptime probe that polls this host when Collection Method is Probe. The ID of a `oneuptime_probe`.
- `collection_protocol` (String) Protocol used when collecting this host without an agent: SSH, WinRM, SNMP, or Redfish.
- `collection_settings_version` (Number) Monotonic counter incremented whenever probe collection settings change so stale reports never overwrite newer state. Written by the server.
- `collection_status` (String) Where agentless probe collection stands for this host. Written by the server and the probe.
- `collection_use_tls` (Boolean) Whether agentless collection uses TLS/HTTPS (default true for WinRM and Redfish).
- `collector_config_error` (String) Why the last config OneUptime sent this host did not start there, as the host reported it. Set by the server.
- `collector_config_hash` (String) The SHA-256 of the config this host reports it runs. Set by the server.
- `collector_config_id` (String) ID of the Collector Config OneUptime sends to this host. Empty when the host runs OneUptime's default for its system. The ID of a `oneuptime_collector_config`.
- `collector_config_status` (String) Where this host stands with the config OneUptime sends it: waiting, applying, applied or failed. Set by the server.
- `collector_config_version_id` (String) ID of the Collector Config version this host reports it runs. Set by the server. The ID of a `oneuptime_collector_config_version` (see the data source).
- `collector_failed_config_hash` (String) The SHA-256 of a config that did not start on this host, which OneUptime does not send it again until the config changes. Clear it to try that config again.
- `collector_health_error` (String) The error the collector OneUptime manages on this host last reported, while it is not healthy. Set by the server.
- `collector_host_features` (String) What the OneUptime installer found on this host for its default config to read: journald, systemd. Set by the server.
- `collector_instance_uid` (String) The OpAMP instance ID of the collector OneUptime manages on this host. Empty when the host's collector was installed by hand. Set by the server.
- `container_runtime` (String) Container runtime detected on this host, if any (e.g. docker, containerd).
- `cpu_cores` (Number) Logical CPU core count, sourced from system.cpu.logical.count metric.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `deployment_environment` (String) Last-seen value of the deployment.environment.name (or deployment.environment) OpenTelemetry resource attribute, e.g. production, staging.
- `description` (String) Friendly description for this host.
- `docker_host_id` (String) Optional FK to the DockerHost record for this same host when it is also running the Docker runtime. The ID of a `oneuptime_docker_host`.
- `failed_systemd_unit_count` (Number) How many systemd units were in the failed state in the host's last report. Linux only. Set by the server.
- `host_arch` (String) CPU architecture from the OTel host.arch resource attribute.
- `host_credential_profile_id` (String) ID of the Host Credential Profile used by the probe to poll this host. The ID of a `oneuptime_host_credential_profile`.
- `host_id` (String) Stable host identifier reported by the OTel host.id resource attribute.
- `host_identifier` (String) Unique identifier for this host, sourced from the host.name OTel resource attribute.
- `host_ip_addresses` (String) Comma-separated list of every IP address reported by the OTel host.ip resource attribute, in the order the collector reported them, deduplicated. The Hosts list shows the most routable one (IPv4, non-loopback, non-link-local) first; the host detail page groups them all by category.
- `host_type` (String) Cloud-instance class reported by the OTel host.type resource attribute.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_ai_investigation_enabled` (Boolean) When on, OneUptime AI runs read-only commands (systemctl status, journalctl, df, free, uptime, ps, ss) on this host, through its Host AI agent, while investigating incidents and alerts linked to it, and uses their output, with secret values redacted, as evidence. Nothing is ever changed by an investigation. On by default. Anyone who may edit the host can turn it on or off.
- `is_archived` (Boolean) Is this host archived? Archived hosts are hidden from lists but keep collecting telemetry.
- `is_collector_config_pinned` (Boolean) Whether the Collector Config was picked for this host on its page. When it is not, the host runs the first config in the list that applies to it.
- `is_collector_healthy` (Boolean) Whether the collector OneUptime manages on this host last reported itself healthy. Set by the server.
- `kubernetes_cluster_id` (String) Optional FK to the KubernetesCluster this host belongs to when k8s.cluster.name is reported. The ID of a `oneuptime_kubernetes_cluster`.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `latest_cpu_percent` (Number) CPU busy time (user and system) across all of the host's cores in its last report, as a percent. Set by the server.
- `latest_disk_mountpoint` (String) The mount point of the host's fullest filesystem in its last report. Set by the server.
- `latest_disk_percent` (Number) How full the host's fullest filesystem was in its last report, as a percent. Set by the server.
- `latest_inodes_mountpoint` (String) The mount point of the filesystem that used the most of its inodes in the host's last report. Set by the server.
- `latest_inodes_percent` (Number) The share of inodes in use on the filesystem that used the most of them in the host's last report. Set by the server.
- `latest_load_average15m` (Number) The host's 15-minute load average in its last report. Set by the server.
- `latest_memory_percent` (Number) Memory in use in the host's last report, buffers and page cache not counted, as a percent. Set by the server.
- `latest_swap_percent` (Number) Swap space in use in the host's last report, as a percent. Empty on a host without swap. Set by the server.
- `name` (String) Friendly name for this host.
- `open_stack_cloud_id` (String) Optional FK to the OpenStack cloud this host belongs to, as a hypervisor or as a guest. The ID of a `oneuptime_openstack_cloud`.
- `os_type` (String) Operating system type of the host.
- `os_version` (String) Operating system version of the host.
- `otel_collector_status` (String) Connection status of the OTel Collector reporting on this host (connected or disconnected).
- `process_count` (Number) Most recent process count from system.processes.count metric.
- `proxmox_cluster_id` (String) Optional FK to the ProxmoxCluster this host runs inside (as a guest VM). The ID of a `oneuptime_proxmox_cluster`.
- `retain_telemetry_data_for_days` (Number) Number of days to retain telemetry data for this host. Leave blank to use the project-wide default.
- `runtime_name` (String) Last-seen value of the process.runtime.name OpenTelemetry resource attribute.
- `runtime_version` (String) Last-seen value of the process.runtime.version OpenTelemetry resource attribute.
- `slug` (String) Friendly globally unique name for your object.
- `total_memory_bytes` (Number) Total physical memory in bytes, sourced from system.memory.usage metric (sum of all states).
- `trusted_identity_fingerprint` (String) Pinned SHA-256 fingerprint of the SSH host key or TLS certificate accepted for this host.

### Read-Only

- `ai_access_configured_at` (String) When OneUptime AI access to this host was first configured by anyone saving an AI access setting. Set by the server; never cleared, so a Host AI agent that registers later never overwrites a setting an operator chose.
- `ai_access_last_verified_at` (String) When a command from OneUptime AI last succeeded on this host through its Host AI agent. Set by the server.
- `ai_agent_reset_at` (String) When this host's AI agent was last reset: its key stopped working at once, and it registers again by itself. Set by the server.
- `ai_command_allowlist` (String) Optional JSON array of command patterns that Automatic mode may run on this host without approval even though they are riskier changes. Each pattern is one command line for this host's agent (systemctl, journalctl and the other host programs it may run) and is compared with the command word by word: * stands for exactly one word (a name, an id), never for extra words or flags, and every flag the command uses must be written out in the pattern. At most 50 patterns of at most 500 characters each; a pattern that is not one valid write command for this host is refused. Destructive commands (Denied tier) never run regardless, and a command that always needs a human still asks. Adding a pattern needs Project Owner, Project Admin or Edit AI Rule; anyone who may edit the host can remove patterns or clear the list. A JSON value: read it with `jsondecode()`.
- `archived_at` (String) When was this host archived?
- `booted_at` (String) When the host last started, from the system.uptime metric its collector reports. Set by the server.
- `collection_options` (String) Optional fine-tuning for agentless host collection (processes, services, mountpoint filters). A JSON value: read it with `jsondecode()`.
- `collection_summary` (String) Summary of what the probe last observed on this host. Written by the server. A JSON value: read it with `jsondecode()`.
- `collector_last_contact_at` (String) When the collector OneUptime manages on this host last reported to OneUptime. Set by the server.
- `collector_registered_at` (String) When the collector OneUptime manages on this host was installed, or installed again: when it first reported to OneUptime. Set by the server.
- `created_at` (String) Date and Time when the object was created.
- `failed_systemd_units` (String) The names of the first systemd units that were in the failed state in the host's last report. Set by the server. A JSON value: read it with `jsondecode()`.
- `labels` (Set of String) Labels to group and filter by. IDs of `oneuptime_label` resources.
- `last_collection_at` (String) When a probe last attempted an agentless collection on this host. Written by the server.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_seen_at` (String) When telemetry was last received from this host.
- `last_successful_collection_at` (String) When a probe last successfully collected telemetry from this host. Written by the server.
- `next_collection_at` (String) When the probe is next scheduled to poll this host. Written by the server.
- `presented_identity` (String) The SSH host key or TLS certificate last presented by this host when untrusted or rotated. Written by the server from the probe report. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `readings_updated_at` (String) When OneUptime last stored the readings the host reported. Set by the server.
- `telemetry_retention_config` (String) Per-pillar retention overrides for this host (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the host default, then the project's retention settings. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
