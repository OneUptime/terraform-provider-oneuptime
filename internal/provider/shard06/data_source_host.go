package shard06

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "github.com/hashicorp/terraform-plugin-framework/attr"
    "sort"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
    "github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &HostDataSource{}

func NewHostDataSource() datasource.DataSource {
    return &HostDataSource{}
}

// HostDataSource defines the data source implementation.
type HostDataSource struct {
    client *Client
}

// HostDataSourceModel describes the data source data model.
type HostDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    CreatedAt types.String `tfsdk:"created_at"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    ProjectId types.String `tfsdk:"project_id"`
    Name types.String `tfsdk:"name"`
    Slug types.String `tfsdk:"slug"`
    Description types.String `tfsdk:"description"`
    HostIdentifier types.String `tfsdk:"host_identifier"`
    OtelCollectorStatus types.String `tfsdk:"otel_collector_status"`
    AgentVersion types.String `tfsdk:"agent_version"`
    LastSeenAt types.String `tfsdk:"last_seen_at"`
    OsType types.String `tfsdk:"os_type"`
    OsVersion types.String `tfsdk:"os_version"`
    HostId types.String `tfsdk:"host_id"`
    HostArch types.String `tfsdk:"host_arch"`
    HostType types.String `tfsdk:"host_type"`
    HostIpAddresses types.String `tfsdk:"host_ip_addresses"`
    CpuCores types.Number `tfsdk:"cpu_cores"`
    TotalMemoryBytes types.Number `tfsdk:"total_memory_bytes"`
    ProcessCount types.Number `tfsdk:"process_count"`
    ContainerRuntime types.String `tfsdk:"container_runtime"`
    DockerHostId types.String `tfsdk:"docker_host_id"`
    KubernetesClusterId types.String `tfsdk:"kubernetes_cluster_id"`
    ProxmoxClusterId types.String `tfsdk:"proxmox_cluster_id"`
    OpenStackCloudId types.String `tfsdk:"open_stack_cloud_id"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    IsArchived types.Bool `tfsdk:"is_archived"`
    ArchivedAt types.String `tfsdk:"archived_at"`
    ArchivedByUserId types.String `tfsdk:"archived_by_user_id"`
    Labels types.Set `tfsdk:"labels"`
    RetainTelemetryDataForDays types.Number `tfsdk:"retain_telemetry_data_for_days"`
    TelemetryRetentionConfig types.String `tfsdk:"telemetry_retention_config"`
    DeploymentEnvironment types.String `tfsdk:"deployment_environment"`
    RuntimeName types.String `tfsdk:"runtime_name"`
    RuntimeVersion types.String `tfsdk:"runtime_version"`
    CloudProvider types.String `tfsdk:"cloud_provider"`
    CloudPlatform types.String `tfsdk:"cloud_platform"`
    CloudRegion types.String `tfsdk:"cloud_region"`
    CloudAccountId types.String `tfsdk:"cloud_account_id"`
    IsAiInvestigationEnabled types.Bool `tfsdk:"is_ai_investigation_enabled"`
    AiRemediationMode types.String `tfsdk:"ai_remediation_mode"`
    AiCommandAllowlist types.String `tfsdk:"ai_command_allowlist"`
    AiAccessLastVerifiedAt types.String `tfsdk:"ai_access_last_verified_at"`
    AiAccessLastError types.String `tfsdk:"ai_access_last_error"`
    AiAccessConfiguredAt types.String `tfsdk:"ai_access_configured_at"`
    AiAgentResetAt types.String `tfsdk:"ai_agent_reset_at"`
    CollectorInstanceUid types.String `tfsdk:"collector_instance_uid"`
    CollectorLastContactAt types.String `tfsdk:"collector_last_contact_at"`
    CollectorRegisteredAt types.String `tfsdk:"collector_registered_at"`
    CollectorConfigId types.String `tfsdk:"collector_config_id"`
    IsCollectorConfigPinned types.Bool `tfsdk:"is_collector_config_pinned"`
    CollectorConfigVersionId types.String `tfsdk:"collector_config_version_id"`
    CollectorConfigHash types.String `tfsdk:"collector_config_hash"`
    CollectorConfigStatus types.String `tfsdk:"collector_config_status"`
    CollectorConfigError types.String `tfsdk:"collector_config_error"`
    CollectorFailedConfigHash types.String `tfsdk:"collector_failed_config_hash"`
    IsCollectorHealthy types.Bool `tfsdk:"is_collector_healthy"`
    CollectorHealthError types.String `tfsdk:"collector_health_error"`
    CollectorHostFeatures types.String `tfsdk:"collector_host_features"`
    LatestCpuPercent types.Number `tfsdk:"latest_cpu_percent"`
    LatestMemoryPercent types.Number `tfsdk:"latest_memory_percent"`
    LatestSwapPercent types.Number `tfsdk:"latest_swap_percent"`
    LatestDiskPercent types.Number `tfsdk:"latest_disk_percent"`
    LatestDiskMountpoint types.String `tfsdk:"latest_disk_mountpoint"`
    LatestInodesPercent types.Number `tfsdk:"latest_inodes_percent"`
    LatestInodesMountpoint types.String `tfsdk:"latest_inodes_mountpoint"`
    LatestLoadAverage15m types.Number `tfsdk:"latest_load_average15m"`
    BootedAt types.String `tfsdk:"booted_at"`
    FailedSystemdUnitCount types.Number `tfsdk:"failed_systemd_unit_count"`
    FailedSystemdUnits types.String `tfsdk:"failed_systemd_units"`
    ReadingsUpdatedAt types.String `tfsdk:"readings_updated_at"`
    CollectionMethod types.String `tfsdk:"collection_method"`
    CollectionProtocol types.String `tfsdk:"collection_protocol"`
    CollectionAddress types.String `tfsdk:"collection_address"`
    CollectionPort types.Number `tfsdk:"collection_port"`
    CollectionUseTls types.Bool `tfsdk:"collection_use_tls"`
    CollectionProbeId types.String `tfsdk:"collection_probe_id"`
    HostCredentialProfileId types.String `tfsdk:"host_credential_profile_id"`
    TrustedIdentityFingerprint types.String `tfsdk:"trusted_identity_fingerprint"`
    PresentedIdentity types.String `tfsdk:"presented_identity"`
    CollectionIntervalInMinutes types.Number `tfsdk:"collection_interval_in_minutes"`
    CollectionOptions types.String `tfsdk:"collection_options"`
    CollectionStatus types.String `tfsdk:"collection_status"`
    CollectionErrorCode types.String `tfsdk:"collection_error_code"`
    CollectionErrorMessage types.String `tfsdk:"collection_error_message"`
    CollectionSummary types.String `tfsdk:"collection_summary"`
    CollectionSettingsVersion types.Number `tfsdk:"collection_settings_version"`
    NextCollectionAt types.String `tfsdk:"next_collection_at"`
    LastCollectionAt types.String `tfsdk:"last_collection_at"`
    LastSuccessfulCollectionAt types.String `tfsdk:"last_successful_collection_at"`
}

func (d *HostDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_host"
}

func (d *HostDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Hosts that are being monitored in this project. Each host is auto-discovered when an OTel Collector reports the host.name resource attribute, or can be manually registered. Look up an existing host by `id`, or by any of its other arguments (`name`, `agent_version`, `ai_access_last_error`, ...): each one set must match, and exactly one host may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "created_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.",
                Optional: true,
                Computed: true,
            },
            "created_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.",
                Optional: true,
                Computed: true,
            },
            "last_modified_at": schema.StringAttribute{
                MarkdownDescription: "When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.",
                Computed: true,
            },
            "last_modified_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Friendly name for this host.",
                Optional: true,
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description for this host.",
                Optional: true,
                Computed: true,
            },
            "host_identifier": schema.StringAttribute{
                MarkdownDescription: "Unique identifier for this host, sourced from the host.name OTel resource attribute.",
                Optional: true,
                Computed: true,
            },
            "otel_collector_status": schema.StringAttribute{
                MarkdownDescription: "Connection status of the OTel Collector reporting on this host (connected or disconnected).",
                Optional: true,
                Computed: true,
            },
            "agent_version": schema.StringAttribute{
                MarkdownDescription: "Version of the OneUptime agent reporting telemetry on this host, as self-reported via the oneuptime.agent.version resource attribute.",
                Optional: true,
                Computed: true,
            },
            "last_seen_at": schema.StringAttribute{
                MarkdownDescription: "When telemetry was last received from this host.",
                Computed: true,
            },
            "os_type": schema.StringAttribute{
                MarkdownDescription: "Operating system type of the host.",
                Optional: true,
                Computed: true,
            },
            "os_version": schema.StringAttribute{
                MarkdownDescription: "Operating system version of the host.",
                Optional: true,
                Computed: true,
            },
            "host_id": schema.StringAttribute{
                MarkdownDescription: "Stable host identifier reported by the OTel host.id resource attribute.",
                Optional: true,
                Computed: true,
            },
            "host_arch": schema.StringAttribute{
                MarkdownDescription: "CPU architecture from the OTel host.arch resource attribute.",
                Optional: true,
                Computed: true,
            },
            "host_type": schema.StringAttribute{
                MarkdownDescription: "Cloud-instance class reported by the OTel host.type resource attribute.",
                Optional: true,
                Computed: true,
            },
            "host_ip_addresses": schema.StringAttribute{
                MarkdownDescription: "Comma-separated list of every IP address reported by the OTel host.ip resource attribute, in the order the collector reported them, deduplicated. The Hosts list shows the most routable one (IPv4, non-loopback, non-link-local) first; the host detail page groups them all by category.",
                Optional: true,
                Computed: true,
            },
            "cpu_cores": schema.NumberAttribute{
                MarkdownDescription: "Logical CPU core count, sourced from system.cpu.logical.count metric.",
                Optional: true,
                Computed: true,
            },
            "total_memory_bytes": schema.NumberAttribute{
                MarkdownDescription: "Total physical memory in bytes, sourced from system.memory.usage metric (sum of all states).",
                Optional: true,
                Computed: true,
            },
            "process_count": schema.NumberAttribute{
                MarkdownDescription: "Most recent process count from system.processes.count metric.",
                Optional: true,
                Computed: true,
            },
            "container_runtime": schema.StringAttribute{
                MarkdownDescription: "Container runtime detected on this host, if any (e.g. docker, containerd).",
                Optional: true,
                Computed: true,
            },
            "docker_host_id": schema.StringAttribute{
                MarkdownDescription: "Optional FK to the DockerHost record for this same host when it is also running the Docker runtime. The ID of a `oneuptime_docker_host`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_docker_host"),
            },
            "kubernetes_cluster_id": schema.StringAttribute{
                MarkdownDescription: "Optional FK to the KubernetesCluster this host belongs to when k8s.cluster.name is reported. The ID of a `oneuptime_kubernetes_cluster`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_kubernetes_cluster"),
            },
            "proxmox_cluster_id": schema.StringAttribute{
                MarkdownDescription: "Optional FK to the ProxmoxCluster this host runs inside (as a guest VM). The ID of a `oneuptime_proxmox_cluster`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_proxmox_cluster"),
            },
            "open_stack_cloud_id": schema.StringAttribute{
                MarkdownDescription: "Optional FK to the OpenStack cloud this host belongs to, as a hypervisor or as a guest. The ID of a `oneuptime_openstack_cloud`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_openstack_cloud"),
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "is_archived": schema.BoolAttribute{
                MarkdownDescription: "Is this host archived? Archived hosts are hidden from lists but keep collecting telemetry.",
                Optional: true,
                Computed: true,
            },
            "archived_at": schema.StringAttribute{
                MarkdownDescription: "When was this host archived?",
                Computed: true,
            },
            "archived_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "labels": schema.SetAttribute{
                MarkdownDescription: "Labels to group and filter by. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "retain_telemetry_data_for_days": schema.NumberAttribute{
                MarkdownDescription: "Number of days to retain telemetry data for this host. Leave blank to use the project-wide default.",
                Optional: true,
                Computed: true,
            },
            "telemetry_retention_config": schema.StringAttribute{
                MarkdownDescription: "Per-pillar retention overrides for this host (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the host default, then the project's retention settings. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "deployment_environment": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the deployment.environment.name (or deployment.environment) OpenTelemetry resource attribute, e.g. production, staging.",
                Optional: true,
                Computed: true,
            },
            "runtime_name": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the process.runtime.name OpenTelemetry resource attribute.",
                Optional: true,
                Computed: true,
            },
            "runtime_version": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the process.runtime.version OpenTelemetry resource attribute.",
                Optional: true,
                Computed: true,
            },
            "cloud_provider": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the cloud.provider OpenTelemetry resource attribute, e.g. aws, gcp, azure.",
                Optional: true,
                Computed: true,
            },
            "cloud_platform": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the cloud.platform OpenTelemetry resource attribute, e.g. aws_ec2, gcp_compute_engine.",
                Optional: true,
                Computed: true,
            },
            "cloud_region": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the cloud.region OpenTelemetry resource attribute, e.g. us-east-1.",
                Optional: true,
                Computed: true,
            },
            "cloud_account_id": schema.StringAttribute{
                MarkdownDescription: "Last-seen value of the cloud.account.id OpenTelemetry resource attribute.",
                Optional: true,
                Computed: true,
            },
            "is_ai_investigation_enabled": schema.BoolAttribute{
                MarkdownDescription: "When on, OneUptime AI runs read-only commands (systemctl status, journalctl, df, free, uptime, ps, ss) on this host, through its Host AI agent, while investigating incidents and alerts linked to it, and uses their output, with secret values redacted, as evidence. Nothing is ever changed by an investigation. On by default. Anyone who may edit the host can turn it on or off.",
                Optional: true,
                Computed: true,
            },
            "ai_remediation_mode": schema.StringAttribute{
                MarkdownDescription: "Disabled: AI never proposes or runs a change on this host. RequireApproval: AI composes a command plan and a human approves it with one click before anything runs. Automatic: safe changes (SafeWrite) run without a human; a riskier change is proposed for approval unless the host's allowlist names its exact shape. BypassApproval: every change the policy allows — safe AND riskier — runs on its own, except what always needs a human. In EVERY mode: Denied commands never run, commands the policy marks requiresHuman always ask, and the agent itself refuses every write unless it was started with ONEUPTIME_AI_ALLOW_WRITES=true (and then only on the targets ONEUPTIME_AI_WRITE_TARGETS allows, never its protected targets). Anyone who may edit the host can lower the mode; raising it needs Project Owner, Project Admin or Edit AI Rule.",
                Optional: true,
                Computed: true,
            },
            "ai_command_allowlist": schema.StringAttribute{
                MarkdownDescription: "Optional JSON array of command patterns that Automatic mode may run on this host without approval even though they are riskier changes. Each pattern is one command line for this host's agent (systemctl, journalctl and the other host programs it may run) and is compared with the command word by word: * stands for exactly one word (a name, an id), never for extra words or flags, and every flag the command uses must be written out in the pattern. At most 50 patterns of at most 500 characters each; a pattern that is not one valid write command for this host is refused. Destructive commands (Denied tier) never run regardless, and a command that always needs a human still asks. Adding a pattern needs Project Owner, Project Admin or Edit AI Rule; anyone who may edit the host can remove patterns or clear the list. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "ai_access_last_verified_at": schema.StringAttribute{
                MarkdownDescription: "When a command from OneUptime AI last succeeded on this host through its Host AI agent. Set by the server.",
                Computed: true,
            },
            "ai_access_last_error": schema.StringAttribute{
                MarkdownDescription: "The most recent failure OneUptime AI hit while running a command on this host, kept until the next successful command. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "ai_access_configured_at": schema.StringAttribute{
                MarkdownDescription: "When OneUptime AI access to this host was first configured by anyone saving an AI access setting. Set by the server; never cleared, so a Host AI agent that registers later never overwrites a setting an operator chose.",
                Computed: true,
            },
            "ai_agent_reset_at": schema.StringAttribute{
                MarkdownDescription: "When this host's AI agent was last reset: its key stopped working at once, and it registers again by itself. Set by the server.",
                Computed: true,
            },
            "collector_instance_uid": schema.StringAttribute{
                MarkdownDescription: "The OpAMP instance ID of the collector OneUptime manages on this host. Empty when the host's collector was installed by hand. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "collector_last_contact_at": schema.StringAttribute{
                MarkdownDescription: "When the collector OneUptime manages on this host last reported to OneUptime. Set by the server.",
                Computed: true,
            },
            "collector_registered_at": schema.StringAttribute{
                MarkdownDescription: "When the collector OneUptime manages on this host was installed, or installed again: when it first reported to OneUptime. Set by the server.",
                Computed: true,
            },
            "collector_config_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Collector Config OneUptime sends to this host. Empty when the host runs OneUptime's default for its system. The ID of a `oneuptime_collector_config`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_collector_config"),
            },
            "is_collector_config_pinned": schema.BoolAttribute{
                MarkdownDescription: "Whether the Collector Config was picked for this host on its page. When it is not, the host runs the first config in the list that applies to it.",
                Optional: true,
                Computed: true,
            },
            "collector_config_version_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Collector Config version this host reports it runs. Set by the server. The ID of a `oneuptime_collector_config_version` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_collector_config_version"),
            },
            "collector_config_hash": schema.StringAttribute{
                MarkdownDescription: "The SHA-256 of the config this host reports it runs. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "collector_config_status": schema.StringAttribute{
                MarkdownDescription: "Where this host stands with the config OneUptime sends it: waiting, applying, applied or failed. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "collector_config_error": schema.StringAttribute{
                MarkdownDescription: "Why the last config OneUptime sent this host did not start there, as the host reported it. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "collector_failed_config_hash": schema.StringAttribute{
                MarkdownDescription: "The SHA-256 of a config that did not start on this host, which OneUptime does not send it again until the config changes. Clear it to try that config again.",
                Optional: true,
                Computed: true,
            },
            "is_collector_healthy": schema.BoolAttribute{
                MarkdownDescription: "Whether the collector OneUptime manages on this host last reported itself healthy. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "collector_health_error": schema.StringAttribute{
                MarkdownDescription: "The error the collector OneUptime manages on this host last reported, while it is not healthy. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "collector_host_features": schema.StringAttribute{
                MarkdownDescription: "What the OneUptime installer found on this host for its default config to read: journald, systemd. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_cpu_percent": schema.NumberAttribute{
                MarkdownDescription: "CPU busy time (user and system) across all of the host's cores in its last report, as a percent. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_memory_percent": schema.NumberAttribute{
                MarkdownDescription: "Memory in use in the host's last report, buffers and page cache not counted, as a percent. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_swap_percent": schema.NumberAttribute{
                MarkdownDescription: "Swap space in use in the host's last report, as a percent. Empty on a host without swap. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_disk_percent": schema.NumberAttribute{
                MarkdownDescription: "How full the host's fullest filesystem was in its last report, as a percent. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_disk_mountpoint": schema.StringAttribute{
                MarkdownDescription: "The mount point of the host's fullest filesystem in its last report. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_inodes_percent": schema.NumberAttribute{
                MarkdownDescription: "The share of inodes in use on the filesystem that used the most of them in the host's last report. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_inodes_mountpoint": schema.StringAttribute{
                MarkdownDescription: "The mount point of the filesystem that used the most of its inodes in the host's last report. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "latest_load_average15m": schema.NumberAttribute{
                MarkdownDescription: "The host's 15-minute load average in its last report. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "booted_at": schema.StringAttribute{
                MarkdownDescription: "When the host last started, from the system.uptime metric its collector reports. Set by the server.",
                Computed: true,
            },
            "failed_systemd_unit_count": schema.NumberAttribute{
                MarkdownDescription: "How many systemd units were in the failed state in the host's last report. Linux only. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "failed_systemd_units": schema.StringAttribute{
                MarkdownDescription: "The names of the first systemd units that were in the failed state in the host's last report. Set by the server. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "readings_updated_at": schema.StringAttribute{
                MarkdownDescription: "When OneUptime last stored the readings the host reported. Set by the server.",
                Computed: true,
            },
            "collection_method": schema.StringAttribute{
                MarkdownDescription: "How OneUptime collects telemetry for this host: Collector (OpenTelemetry Collector on the host) or Probe (agentless polling from a OneUptime probe).",
                Optional: true,
                Computed: true,
            },
            "collection_protocol": schema.StringAttribute{
                MarkdownDescription: "Protocol used when collecting this host without an agent: SSH, WinRM, SNMP, or Redfish.",
                Optional: true,
                Computed: true,
            },
            "collection_address": schema.StringAttribute{
                MarkdownDescription: "Hostname or IP address the probe connects to for agentless host collection.",
                Optional: true,
                Computed: true,
            },
            "collection_port": schema.NumberAttribute{
                MarkdownDescription: "TCP/UDP port used for agentless host collection (defaults to 22 for SSH, 5986 for WinRM HTTPS, 161 for SNMP, 443 for Redfish).",
                Optional: true,
                Computed: true,
            },
            "collection_use_tls": schema.BoolAttribute{
                MarkdownDescription: "Whether agentless collection uses TLS/HTTPS (default true for WinRM and Redfish).",
                Optional: true,
                Computed: true,
            },
            "collection_probe_id": schema.StringAttribute{
                MarkdownDescription: "ID of the OneUptime probe that polls this host when Collection Method is Probe. The ID of a `oneuptime_probe`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_probe"),
            },
            "host_credential_profile_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Host Credential Profile used by the probe to poll this host. The ID of a `oneuptime_host_credential_profile`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_host_credential_profile"),
            },
            "trusted_identity_fingerprint": schema.StringAttribute{
                MarkdownDescription: "Pinned SHA-256 fingerprint of the SSH host key or TLS certificate accepted for this host.",
                Optional: true,
                Computed: true,
            },
            "presented_identity": schema.StringAttribute{
                MarkdownDescription: "The SSH host key or TLS certificate last presented by this host when untrusted or rotated. Written by the server from the probe report. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "collection_interval_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How often the probe polls this host when Collection Method is Probe, in whole minutes from 1 to 60.",
                Optional: true,
                Computed: true,
            },
            "collection_options": schema.StringAttribute{
                MarkdownDescription: "Optional fine-tuning for agentless host collection (processes, services, mountpoint filters). A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "collection_status": schema.StringAttribute{
                MarkdownDescription: "Where agentless probe collection stands for this host. Written by the server and the probe.",
                Optional: true,
                Computed: true,
            },
            "collection_error_code": schema.StringAttribute{
                MarkdownDescription: "Structured error code from the last failed agentless host collection. Written by the server from the probe report.",
                Optional: true,
                Computed: true,
            },
            "collection_error_message": schema.StringAttribute{
                MarkdownDescription: "Human-readable explanation from the last failed agentless host collection. Written by the server from the probe report.",
                Optional: true,
                Computed: true,
            },
            "collection_summary": schema.StringAttribute{
                MarkdownDescription: "Summary of what the probe last observed on this host. Written by the server. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "collection_settings_version": schema.NumberAttribute{
                MarkdownDescription: "Monotonic counter incremented whenever probe collection settings change so stale reports never overwrite newer state. Written by the server.",
                Optional: true,
                Computed: true,
            },
            "next_collection_at": schema.StringAttribute{
                MarkdownDescription: "When the probe is next scheduled to poll this host. Written by the server.",
                Computed: true,
            },
            "last_collection_at": schema.StringAttribute{
                MarkdownDescription: "When a probe last attempted an agentless collection on this host. Written by the server.",
                Computed: true,
            },
            "last_successful_collection_at": schema.StringAttribute{
                MarkdownDescription: "When a probe last successfully collected telemetry from this host. Written by the server.",
                Computed: true,
            },
        },
    }
}

func (d *HostDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
    // Prevent panic if the provider has not been configured.
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*Client)

    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Data Source Configure Type",
            fmt.Sprintf("Expected *Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
        )

        return
    }

    d.client = client
}

func (d *HostDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data HostDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.CreatedByActorType.IsNull() && !data.CreatedByActorType.IsUnknown() {
        filters["createdByActorType"] = data.CreatedByActorType.ValueString()
        filterNames = append(filterNames, "created_by_actor_type = "+fmt.Sprintf("%q", data.CreatedByActorType.ValueString()))
    }
    if !data.CreatedByActorId.IsNull() && !data.CreatedByActorId.IsUnknown() {
        filters["createdByActorId"] = data.CreatedByActorId.ValueString()
        filterNames = append(filterNames, "created_by_actor_id = "+fmt.Sprintf("%q", data.CreatedByActorId.ValueString()))
    }
    if !data.LastModifiedByActorType.IsNull() && !data.LastModifiedByActorType.IsUnknown() {
        filters["lastModifiedByActorType"] = data.LastModifiedByActorType.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_type = "+fmt.Sprintf("%q", data.LastModifiedByActorType.ValueString()))
    }
    if !data.LastModifiedByActorId.IsNull() && !data.LastModifiedByActorId.IsUnknown() {
        filters["lastModifiedByActorId"] = data.LastModifiedByActorId.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_id = "+fmt.Sprintf("%q", data.LastModifiedByActorId.ValueString()))
    }
    if !data.LastModifiedByUserId.IsNull() && !data.LastModifiedByUserId.IsUnknown() {
        filters["lastModifiedByUserId"] = data.LastModifiedByUserId.ValueString()
        filterNames = append(filterNames, "last_modified_by_user_id = "+fmt.Sprintf("%q", data.LastModifiedByUserId.ValueString()))
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.HostIdentifier.IsNull() && !data.HostIdentifier.IsUnknown() {
        filters["hostIdentifier"] = data.HostIdentifier.ValueString()
        filterNames = append(filterNames, "host_identifier = "+fmt.Sprintf("%q", data.HostIdentifier.ValueString()))
    }
    if !data.OtelCollectorStatus.IsNull() && !data.OtelCollectorStatus.IsUnknown() {
        filters["otelCollectorStatus"] = data.OtelCollectorStatus.ValueString()
        filterNames = append(filterNames, "otel_collector_status = "+fmt.Sprintf("%q", data.OtelCollectorStatus.ValueString()))
    }
    if !data.AgentVersion.IsNull() && !data.AgentVersion.IsUnknown() {
        filters["agentVersion"] = data.AgentVersion.ValueString()
        filterNames = append(filterNames, "agent_version = "+fmt.Sprintf("%q", data.AgentVersion.ValueString()))
    }
    if !data.OsType.IsNull() && !data.OsType.IsUnknown() {
        filters["osType"] = data.OsType.ValueString()
        filterNames = append(filterNames, "os_type = "+fmt.Sprintf("%q", data.OsType.ValueString()))
    }
    if !data.OsVersion.IsNull() && !data.OsVersion.IsUnknown() {
        filters["osVersion"] = data.OsVersion.ValueString()
        filterNames = append(filterNames, "os_version = "+fmt.Sprintf("%q", data.OsVersion.ValueString()))
    }
    if !data.HostId.IsNull() && !data.HostId.IsUnknown() {
        filters["hostId"] = data.HostId.ValueString()
        filterNames = append(filterNames, "host_id = "+fmt.Sprintf("%q", data.HostId.ValueString()))
    }
    if !data.HostArch.IsNull() && !data.HostArch.IsUnknown() {
        filters["hostArch"] = data.HostArch.ValueString()
        filterNames = append(filterNames, "host_arch = "+fmt.Sprintf("%q", data.HostArch.ValueString()))
    }
    if !data.HostType.IsNull() && !data.HostType.IsUnknown() {
        filters["hostType"] = data.HostType.ValueString()
        filterNames = append(filterNames, "host_type = "+fmt.Sprintf("%q", data.HostType.ValueString()))
    }
    if !data.HostIpAddresses.IsNull() && !data.HostIpAddresses.IsUnknown() {
        filters["hostIpAddresses"] = data.HostIpAddresses.ValueString()
        filterNames = append(filterNames, "host_ip_addresses = "+fmt.Sprintf("%q", data.HostIpAddresses.ValueString()))
    }
    if !data.CpuCores.IsNull() && !data.CpuCores.IsUnknown() {
        filters["cpuCores"] = LookupNumber(data.CpuCores)
        filterNames = append(filterNames, "cpu_cores = "+data.CpuCores.ValueBigFloat().String())
    }
    if !data.TotalMemoryBytes.IsNull() && !data.TotalMemoryBytes.IsUnknown() {
        filters["totalMemoryBytes"] = LookupNumber(data.TotalMemoryBytes)
        filterNames = append(filterNames, "total_memory_bytes = "+data.TotalMemoryBytes.ValueBigFloat().String())
    }
    if !data.ProcessCount.IsNull() && !data.ProcessCount.IsUnknown() {
        filters["processCount"] = LookupNumber(data.ProcessCount)
        filterNames = append(filterNames, "process_count = "+data.ProcessCount.ValueBigFloat().String())
    }
    if !data.ContainerRuntime.IsNull() && !data.ContainerRuntime.IsUnknown() {
        filters["containerRuntime"] = data.ContainerRuntime.ValueString()
        filterNames = append(filterNames, "container_runtime = "+fmt.Sprintf("%q", data.ContainerRuntime.ValueString()))
    }
    if !data.DockerHostId.IsNull() && !data.DockerHostId.IsUnknown() {
        filters["dockerHostId"] = data.DockerHostId.ValueString()
        filterNames = append(filterNames, "docker_host_id = "+fmt.Sprintf("%q", data.DockerHostId.ValueString()))
    }
    if !data.KubernetesClusterId.IsNull() && !data.KubernetesClusterId.IsUnknown() {
        filters["kubernetesClusterId"] = data.KubernetesClusterId.ValueString()
        filterNames = append(filterNames, "kubernetes_cluster_id = "+fmt.Sprintf("%q", data.KubernetesClusterId.ValueString()))
    }
    if !data.ProxmoxClusterId.IsNull() && !data.ProxmoxClusterId.IsUnknown() {
        filters["proxmoxClusterId"] = data.ProxmoxClusterId.ValueString()
        filterNames = append(filterNames, "proxmox_cluster_id = "+fmt.Sprintf("%q", data.ProxmoxClusterId.ValueString()))
    }
    if !data.OpenStackCloudId.IsNull() && !data.OpenStackCloudId.IsUnknown() {
        filters["openStackCloudId"] = data.OpenStackCloudId.ValueString()
        filterNames = append(filterNames, "open_stack_cloud_id = "+fmt.Sprintf("%q", data.OpenStackCloudId.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }
    if !data.IsArchived.IsNull() && !data.IsArchived.IsUnknown() {
        filters["isArchived"] = data.IsArchived.ValueBool()
        filterNames = append(filterNames, "is_archived = "+fmt.Sprintf("%t", data.IsArchived.ValueBool()))
    }
    if !data.ArchivedByUserId.IsNull() && !data.ArchivedByUserId.IsUnknown() {
        filters["archivedByUserId"] = data.ArchivedByUserId.ValueString()
        filterNames = append(filterNames, "archived_by_user_id = "+fmt.Sprintf("%q", data.ArchivedByUserId.ValueString()))
    }
    if !data.RetainTelemetryDataForDays.IsNull() && !data.RetainTelemetryDataForDays.IsUnknown() {
        filters["retainTelemetryDataForDays"] = LookupNumber(data.RetainTelemetryDataForDays)
        filterNames = append(filterNames, "retain_telemetry_data_for_days = "+data.RetainTelemetryDataForDays.ValueBigFloat().String())
    }
    if !data.DeploymentEnvironment.IsNull() && !data.DeploymentEnvironment.IsUnknown() {
        filters["deploymentEnvironment"] = data.DeploymentEnvironment.ValueString()
        filterNames = append(filterNames, "deployment_environment = "+fmt.Sprintf("%q", data.DeploymentEnvironment.ValueString()))
    }
    if !data.RuntimeName.IsNull() && !data.RuntimeName.IsUnknown() {
        filters["runtimeName"] = data.RuntimeName.ValueString()
        filterNames = append(filterNames, "runtime_name = "+fmt.Sprintf("%q", data.RuntimeName.ValueString()))
    }
    if !data.RuntimeVersion.IsNull() && !data.RuntimeVersion.IsUnknown() {
        filters["runtimeVersion"] = data.RuntimeVersion.ValueString()
        filterNames = append(filterNames, "runtime_version = "+fmt.Sprintf("%q", data.RuntimeVersion.ValueString()))
    }
    if !data.CloudProvider.IsNull() && !data.CloudProvider.IsUnknown() {
        filters["cloudProvider"] = data.CloudProvider.ValueString()
        filterNames = append(filterNames, "cloud_provider = "+fmt.Sprintf("%q", data.CloudProvider.ValueString()))
    }
    if !data.CloudPlatform.IsNull() && !data.CloudPlatform.IsUnknown() {
        filters["cloudPlatform"] = data.CloudPlatform.ValueString()
        filterNames = append(filterNames, "cloud_platform = "+fmt.Sprintf("%q", data.CloudPlatform.ValueString()))
    }
    if !data.CloudRegion.IsNull() && !data.CloudRegion.IsUnknown() {
        filters["cloudRegion"] = data.CloudRegion.ValueString()
        filterNames = append(filterNames, "cloud_region = "+fmt.Sprintf("%q", data.CloudRegion.ValueString()))
    }
    if !data.CloudAccountId.IsNull() && !data.CloudAccountId.IsUnknown() {
        filters["cloudAccountId"] = data.CloudAccountId.ValueString()
        filterNames = append(filterNames, "cloud_account_id = "+fmt.Sprintf("%q", data.CloudAccountId.ValueString()))
    }
    if !data.IsAiInvestigationEnabled.IsNull() && !data.IsAiInvestigationEnabled.IsUnknown() {
        filters["isAiInvestigationEnabled"] = data.IsAiInvestigationEnabled.ValueBool()
        filterNames = append(filterNames, "is_ai_investigation_enabled = "+fmt.Sprintf("%t", data.IsAiInvestigationEnabled.ValueBool()))
    }
    if !data.AiRemediationMode.IsNull() && !data.AiRemediationMode.IsUnknown() {
        filters["aiRemediationMode"] = data.AiRemediationMode.ValueString()
        filterNames = append(filterNames, "ai_remediation_mode = "+fmt.Sprintf("%q", data.AiRemediationMode.ValueString()))
    }
    if !data.AiAccessLastError.IsNull() && !data.AiAccessLastError.IsUnknown() {
        filters["aiAccessLastError"] = data.AiAccessLastError.ValueString()
        filterNames = append(filterNames, "ai_access_last_error = "+fmt.Sprintf("%q", data.AiAccessLastError.ValueString()))
    }
    if !data.CollectorInstanceUid.IsNull() && !data.CollectorInstanceUid.IsUnknown() {
        filters["collectorInstanceUid"] = data.CollectorInstanceUid.ValueString()
        filterNames = append(filterNames, "collector_instance_uid = "+fmt.Sprintf("%q", data.CollectorInstanceUid.ValueString()))
    }
    if !data.CollectorConfigId.IsNull() && !data.CollectorConfigId.IsUnknown() {
        filters["collectorConfigId"] = data.CollectorConfigId.ValueString()
        filterNames = append(filterNames, "collector_config_id = "+fmt.Sprintf("%q", data.CollectorConfigId.ValueString()))
    }
    if !data.IsCollectorConfigPinned.IsNull() && !data.IsCollectorConfigPinned.IsUnknown() {
        filters["isCollectorConfigPinned"] = data.IsCollectorConfigPinned.ValueBool()
        filterNames = append(filterNames, "is_collector_config_pinned = "+fmt.Sprintf("%t", data.IsCollectorConfigPinned.ValueBool()))
    }
    if !data.CollectorConfigVersionId.IsNull() && !data.CollectorConfigVersionId.IsUnknown() {
        filters["collectorConfigVersionId"] = data.CollectorConfigVersionId.ValueString()
        filterNames = append(filterNames, "collector_config_version_id = "+fmt.Sprintf("%q", data.CollectorConfigVersionId.ValueString()))
    }
    if !data.CollectorConfigHash.IsNull() && !data.CollectorConfigHash.IsUnknown() {
        filters["collectorConfigHash"] = data.CollectorConfigHash.ValueString()
        filterNames = append(filterNames, "collector_config_hash = "+fmt.Sprintf("%q", data.CollectorConfigHash.ValueString()))
    }
    if !data.CollectorConfigStatus.IsNull() && !data.CollectorConfigStatus.IsUnknown() {
        filters["collectorConfigStatus"] = data.CollectorConfigStatus.ValueString()
        filterNames = append(filterNames, "collector_config_status = "+fmt.Sprintf("%q", data.CollectorConfigStatus.ValueString()))
    }
    if !data.CollectorConfigError.IsNull() && !data.CollectorConfigError.IsUnknown() {
        filters["collectorConfigError"] = data.CollectorConfigError.ValueString()
        filterNames = append(filterNames, "collector_config_error = "+fmt.Sprintf("%q", data.CollectorConfigError.ValueString()))
    }
    if !data.CollectorFailedConfigHash.IsNull() && !data.CollectorFailedConfigHash.IsUnknown() {
        filters["collectorFailedConfigHash"] = data.CollectorFailedConfigHash.ValueString()
        filterNames = append(filterNames, "collector_failed_config_hash = "+fmt.Sprintf("%q", data.CollectorFailedConfigHash.ValueString()))
    }
    if !data.IsCollectorHealthy.IsNull() && !data.IsCollectorHealthy.IsUnknown() {
        filters["isCollectorHealthy"] = data.IsCollectorHealthy.ValueBool()
        filterNames = append(filterNames, "is_collector_healthy = "+fmt.Sprintf("%t", data.IsCollectorHealthy.ValueBool()))
    }
    if !data.CollectorHealthError.IsNull() && !data.CollectorHealthError.IsUnknown() {
        filters["collectorHealthError"] = data.CollectorHealthError.ValueString()
        filterNames = append(filterNames, "collector_health_error = "+fmt.Sprintf("%q", data.CollectorHealthError.ValueString()))
    }
    if !data.CollectorHostFeatures.IsNull() && !data.CollectorHostFeatures.IsUnknown() {
        filters["collectorHostFeatures"] = data.CollectorHostFeatures.ValueString()
        filterNames = append(filterNames, "collector_host_features = "+fmt.Sprintf("%q", data.CollectorHostFeatures.ValueString()))
    }
    if !data.LatestCpuPercent.IsNull() && !data.LatestCpuPercent.IsUnknown() {
        filters["latestCpuPercent"] = LookupNumber(data.LatestCpuPercent)
        filterNames = append(filterNames, "latest_cpu_percent = "+data.LatestCpuPercent.ValueBigFloat().String())
    }
    if !data.LatestMemoryPercent.IsNull() && !data.LatestMemoryPercent.IsUnknown() {
        filters["latestMemoryPercent"] = LookupNumber(data.LatestMemoryPercent)
        filterNames = append(filterNames, "latest_memory_percent = "+data.LatestMemoryPercent.ValueBigFloat().String())
    }
    if !data.LatestSwapPercent.IsNull() && !data.LatestSwapPercent.IsUnknown() {
        filters["latestSwapPercent"] = LookupNumber(data.LatestSwapPercent)
        filterNames = append(filterNames, "latest_swap_percent = "+data.LatestSwapPercent.ValueBigFloat().String())
    }
    if !data.LatestDiskPercent.IsNull() && !data.LatestDiskPercent.IsUnknown() {
        filters["latestDiskPercent"] = LookupNumber(data.LatestDiskPercent)
        filterNames = append(filterNames, "latest_disk_percent = "+data.LatestDiskPercent.ValueBigFloat().String())
    }
    if !data.LatestDiskMountpoint.IsNull() && !data.LatestDiskMountpoint.IsUnknown() {
        filters["latestDiskMountpoint"] = data.LatestDiskMountpoint.ValueString()
        filterNames = append(filterNames, "latest_disk_mountpoint = "+fmt.Sprintf("%q", data.LatestDiskMountpoint.ValueString()))
    }
    if !data.LatestInodesPercent.IsNull() && !data.LatestInodesPercent.IsUnknown() {
        filters["latestInodesPercent"] = LookupNumber(data.LatestInodesPercent)
        filterNames = append(filterNames, "latest_inodes_percent = "+data.LatestInodesPercent.ValueBigFloat().String())
    }
    if !data.LatestInodesMountpoint.IsNull() && !data.LatestInodesMountpoint.IsUnknown() {
        filters["latestInodesMountpoint"] = data.LatestInodesMountpoint.ValueString()
        filterNames = append(filterNames, "latest_inodes_mountpoint = "+fmt.Sprintf("%q", data.LatestInodesMountpoint.ValueString()))
    }
    if !data.LatestLoadAverage15m.IsNull() && !data.LatestLoadAverage15m.IsUnknown() {
        filters["latestLoadAverage15m"] = LookupNumber(data.LatestLoadAverage15m)
        filterNames = append(filterNames, "latest_load_average15m = "+data.LatestLoadAverage15m.ValueBigFloat().String())
    }
    if !data.FailedSystemdUnitCount.IsNull() && !data.FailedSystemdUnitCount.IsUnknown() {
        filters["failedSystemdUnitCount"] = LookupNumber(data.FailedSystemdUnitCount)
        filterNames = append(filterNames, "failed_systemd_unit_count = "+data.FailedSystemdUnitCount.ValueBigFloat().String())
    }
    if !data.CollectionMethod.IsNull() && !data.CollectionMethod.IsUnknown() {
        filters["collectionMethod"] = data.CollectionMethod.ValueString()
        filterNames = append(filterNames, "collection_method = "+fmt.Sprintf("%q", data.CollectionMethod.ValueString()))
    }
    if !data.CollectionProtocol.IsNull() && !data.CollectionProtocol.IsUnknown() {
        filters["collectionProtocol"] = data.CollectionProtocol.ValueString()
        filterNames = append(filterNames, "collection_protocol = "+fmt.Sprintf("%q", data.CollectionProtocol.ValueString()))
    }
    if !data.CollectionAddress.IsNull() && !data.CollectionAddress.IsUnknown() {
        filters["collectionAddress"] = data.CollectionAddress.ValueString()
        filterNames = append(filterNames, "collection_address = "+fmt.Sprintf("%q", data.CollectionAddress.ValueString()))
    }
    if !data.CollectionPort.IsNull() && !data.CollectionPort.IsUnknown() {
        filters["collectionPort"] = LookupNumber(data.CollectionPort)
        filterNames = append(filterNames, "collection_port = "+data.CollectionPort.ValueBigFloat().String())
    }
    if !data.CollectionUseTls.IsNull() && !data.CollectionUseTls.IsUnknown() {
        filters["collectionUseTls"] = data.CollectionUseTls.ValueBool()
        filterNames = append(filterNames, "collection_use_tls = "+fmt.Sprintf("%t", data.CollectionUseTls.ValueBool()))
    }
    if !data.CollectionProbeId.IsNull() && !data.CollectionProbeId.IsUnknown() {
        filters["collectionProbeId"] = data.CollectionProbeId.ValueString()
        filterNames = append(filterNames, "collection_probe_id = "+fmt.Sprintf("%q", data.CollectionProbeId.ValueString()))
    }
    if !data.HostCredentialProfileId.IsNull() && !data.HostCredentialProfileId.IsUnknown() {
        filters["hostCredentialProfileId"] = data.HostCredentialProfileId.ValueString()
        filterNames = append(filterNames, "host_credential_profile_id = "+fmt.Sprintf("%q", data.HostCredentialProfileId.ValueString()))
    }
    if !data.TrustedIdentityFingerprint.IsNull() && !data.TrustedIdentityFingerprint.IsUnknown() {
        filters["trustedIdentityFingerprint"] = data.TrustedIdentityFingerprint.ValueString()
        filterNames = append(filterNames, "trusted_identity_fingerprint = "+fmt.Sprintf("%q", data.TrustedIdentityFingerprint.ValueString()))
    }
    if !data.CollectionIntervalInMinutes.IsNull() && !data.CollectionIntervalInMinutes.IsUnknown() {
        filters["collectionIntervalInMinutes"] = LookupNumber(data.CollectionIntervalInMinutes)
        filterNames = append(filterNames, "collection_interval_in_minutes = "+data.CollectionIntervalInMinutes.ValueBigFloat().String())
    }
    if !data.CollectionStatus.IsNull() && !data.CollectionStatus.IsUnknown() {
        filters["collectionStatus"] = data.CollectionStatus.ValueString()
        filterNames = append(filterNames, "collection_status = "+fmt.Sprintf("%q", data.CollectionStatus.ValueString()))
    }
    if !data.CollectionErrorCode.IsNull() && !data.CollectionErrorCode.IsUnknown() {
        filters["collectionErrorCode"] = data.CollectionErrorCode.ValueString()
        filterNames = append(filterNames, "collection_error_code = "+fmt.Sprintf("%q", data.CollectionErrorCode.ValueString()))
    }
    if !data.CollectionErrorMessage.IsNull() && !data.CollectionErrorMessage.IsUnknown() {
        filters["collectionErrorMessage"] = data.CollectionErrorMessage.ValueString()
        filterNames = append(filterNames, "collection_error_message = "+fmt.Sprintf("%q", data.CollectionErrorMessage.ValueString()))
    }
    if !data.CollectionSettingsVersion.IsNull() && !data.CollectionSettingsVersion.IsUnknown() {
        filters["collectionSettingsVersion"] = LookupNumber(data.CollectionSettingsVersion)
        filterNames = append(filterNames, "collection_settings_version = "+data.CollectionSettingsVersion.ValueBigFloat().String())
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the host up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the host up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "createdAt": true,
        "updatedAt": true,
        "createdByActorType": true,
        "createdByActorId": true,
        "lastModifiedAt": true,
        "lastModifiedByActorType": true,
        "lastModifiedByActorId": true,
        "lastModifiedByUserId": true,
        "projectId": true,
        "name": true,
        "slug": true,
        "description": true,
        "hostIdentifier": true,
        "otelCollectorStatus": true,
        "agentVersion": true,
        "lastSeenAt": true,
        "osType": true,
        "osVersion": true,
        "hostId": true,
        "hostArch": true,
        "hostType": true,
        "hostIpAddresses": true,
        "cpuCores": true,
        "totalMemoryBytes": true,
        "processCount": true,
        "containerRuntime": true,
        "dockerHostId": true,
        "kubernetesClusterId": true,
        "proxmoxClusterId": true,
        "openStackCloudId": true,
        "createdByUserId": true,
        "isArchived": true,
        "archivedAt": true,
        "archivedByUserId": true,
        "labels": true,
        "retainTelemetryDataForDays": true,
        "telemetryRetentionConfig": true,
        "deploymentEnvironment": true,
        "runtimeName": true,
        "runtimeVersion": true,
        "cloudProvider": true,
        "cloudPlatform": true,
        "cloudRegion": true,
        "cloudAccountId": true,
        "isAiInvestigationEnabled": true,
        "aiRemediationMode": true,
        "aiCommandAllowlist": true,
        "aiAccessLastVerifiedAt": true,
        "aiAccessLastError": true,
        "aiAccessConfiguredAt": true,
        "aiAgentResetAt": true,
        "collectorInstanceUid": true,
        "collectorLastContactAt": true,
        "collectorRegisteredAt": true,
        "collectorConfigId": true,
        "isCollectorConfigPinned": true,
        "collectorConfigVersionId": true,
        "collectorConfigHash": true,
        "collectorConfigStatus": true,
        "collectorConfigError": true,
        "collectorFailedConfigHash": true,
        "isCollectorHealthy": true,
        "collectorHealthError": true,
        "collectorHostFeatures": true,
        "latestCpuPercent": true,
        "latestMemoryPercent": true,
        "latestSwapPercent": true,
        "latestDiskPercent": true,
        "latestDiskMountpoint": true,
        "latestInodesPercent": true,
        "latestInodesMountpoint": true,
        "latestLoadAverage15m": true,
        "bootedAt": true,
        "failedSystemdUnitCount": true,
        "failedSystemdUnits": true,
        "readingsUpdatedAt": true,
        "collectionMethod": true,
        "collectionProtocol": true,
        "collectionAddress": true,
        "collectionPort": true,
        "collectionUseTls": true,
        "collectionProbeId": true,
        "hostCredentialProfileId": true,
        "trustedIdentityFingerprint": true,
        "presentedIdentity": true,
        "collectionIntervalInMinutes": true,
        "collectionOptions": true,
        "collectionStatus": true,
        "collectionErrorCode": true,
        "collectionErrorMessage": true,
        "collectionSummary": true,
        "collectionSettingsVersion": true,
        "nextCollectionAt": true,
        "lastCollectionAt": true,
        "lastSuccessfulCollectionAt": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/host/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read host, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No host found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read host: %s", err))
            return
        }
        if wrapper, ok := itemResponse["data"].(map[string]interface{}); ok {
            item = wrapper
        } else {
            item = itemResponse
        }
    }
    if !hasId {
        listBody := map[string]interface{}{
            "query":  filters,
            "select": selectParam,
            // limit 2 is enough to detect ambiguity without paging.
            "limit": 2,
        }
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/host/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list host, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list host: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No host matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one host matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for host.")
            return
        }
        item = first
    }

    // Update the model with response data
    if obj, ok := item["_id"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Id = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Id = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Id = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Id = types.StringValue(string(jsonBytes))
        } else {
            data.Id = types.StringNull()
        }
    } else if arr, ok := item["_id"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Id = types.StringValue(string(jsonBytes))
        } else {
            data.Id = types.StringNull()
        }
    } else if val, ok := item["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    if obj, ok := item["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedAt = types.StringNull()
        }
    } else if arr, ok := item["createdAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedAt = types.StringNull()
        }
    } else if val, ok := item["createdAt"].(string); ok {
        data.CreatedAt = types.StringValue(val)
    } else {
        data.CreatedAt = types.StringNull()
    }
    if obj, ok := item["updatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UpdatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UpdatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UpdatedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UpdatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.UpdatedAt = types.StringNull()
        }
    } else if arr, ok := item["updatedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UpdatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.UpdatedAt = types.StringNull()
        }
    } else if val, ok := item["updatedAt"].(string); ok {
        data.UpdatedAt = types.StringValue(val)
    } else {
        data.UpdatedAt = types.StringNull()
    }
    if obj, ok := item["createdByActorType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := item["createdByActorType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := item["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := item["createdByActorId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := item["createdByActorId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := item["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := item["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedAt = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedAt = types.StringNull()
        }
    } else if val, ok := item["lastModifiedAt"].(string); ok {
        data.LastModifiedAt = types.StringValue(val)
    } else {
        data.LastModifiedAt = types.StringNull()
    }
    if obj, ok := item["lastModifiedByActorType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := item["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := item["lastModifiedByActorId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := item["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := item["lastModifiedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := item["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if obj, ok := item["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProjectId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProjectId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProjectId = types.StringValue(string(jsonBytes))
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if arr, ok := item["projectId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProjectId = types.StringValue(string(jsonBytes))
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := item["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    if obj, ok := item["name"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Name = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if arr, ok := item["name"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if val, ok := item["name"].(string); ok {
        data.Name = types.StringValue(val)
    } else {
        data.Name = types.StringNull()
    }
    if obj, ok := item["slug"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Slug = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if arr, ok := item["slug"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if val, ok := item["slug"].(string); ok {
        data.Slug = types.StringValue(val)
    } else {
        data.Slug = types.StringNull()
    }
    if obj, ok := item["description"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Description = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if arr, ok := item["description"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if val, ok := item["description"].(string); ok {
        data.Description = types.StringValue(val)
    } else {
        data.Description = types.StringNull()
    }
    if obj, ok := item["hostIdentifier"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HostIdentifier = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HostIdentifier = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HostIdentifier = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HostIdentifier = types.StringValue(string(jsonBytes))
        } else {
            data.HostIdentifier = types.StringNull()
        }
    } else if arr, ok := item["hostIdentifier"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HostIdentifier = types.StringValue(string(jsonBytes))
        } else {
            data.HostIdentifier = types.StringNull()
        }
    } else if val, ok := item["hostIdentifier"].(string); ok {
        data.HostIdentifier = types.StringValue(val)
    } else {
        data.HostIdentifier = types.StringNull()
    }
    if obj, ok := item["otelCollectorStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OtelCollectorStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OtelCollectorStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OtelCollectorStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OtelCollectorStatus = types.StringValue(string(jsonBytes))
        } else {
            data.OtelCollectorStatus = types.StringNull()
        }
    } else if arr, ok := item["otelCollectorStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OtelCollectorStatus = types.StringValue(string(jsonBytes))
        } else {
            data.OtelCollectorStatus = types.StringNull()
        }
    } else if val, ok := item["otelCollectorStatus"].(string); ok {
        data.OtelCollectorStatus = types.StringValue(val)
    } else {
        data.OtelCollectorStatus = types.StringNull()
    }
    if obj, ok := item["agentVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AgentVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AgentVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AgentVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AgentVersion = types.StringValue(string(jsonBytes))
        } else {
            data.AgentVersion = types.StringNull()
        }
    } else if arr, ok := item["agentVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AgentVersion = types.StringValue(string(jsonBytes))
        } else {
            data.AgentVersion = types.StringNull()
        }
    } else if val, ok := item["agentVersion"].(string); ok {
        data.AgentVersion = types.StringValue(val)
    } else {
        data.AgentVersion = types.StringNull()
    }
    if obj, ok := item["lastSeenAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastSeenAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSeenAt = types.StringNull()
        }
    } else if arr, ok := item["lastSeenAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSeenAt = types.StringNull()
        }
    } else if val, ok := item["lastSeenAt"].(string); ok {
        data.LastSeenAt = types.StringValue(val)
    } else {
        data.LastSeenAt = types.StringNull()
    }
    if obj, ok := item["osType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OsType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OsType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OsType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OsType = types.StringValue(string(jsonBytes))
        } else {
            data.OsType = types.StringNull()
        }
    } else if arr, ok := item["osType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OsType = types.StringValue(string(jsonBytes))
        } else {
            data.OsType = types.StringNull()
        }
    } else if val, ok := item["osType"].(string); ok {
        data.OsType = types.StringValue(val)
    } else {
        data.OsType = types.StringNull()
    }
    if obj, ok := item["osVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OsVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OsVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OsVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OsVersion = types.StringValue(string(jsonBytes))
        } else {
            data.OsVersion = types.StringNull()
        }
    } else if arr, ok := item["osVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OsVersion = types.StringValue(string(jsonBytes))
        } else {
            data.OsVersion = types.StringNull()
        }
    } else if val, ok := item["osVersion"].(string); ok {
        data.OsVersion = types.StringValue(val)
    } else {
        data.OsVersion = types.StringNull()
    }
    if obj, ok := item["hostId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HostId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HostId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HostId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HostId = types.StringValue(string(jsonBytes))
        } else {
            data.HostId = types.StringNull()
        }
    } else if arr, ok := item["hostId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HostId = types.StringValue(string(jsonBytes))
        } else {
            data.HostId = types.StringNull()
        }
    } else if val, ok := item["hostId"].(string); ok {
        data.HostId = types.StringValue(val)
    } else {
        data.HostId = types.StringNull()
    }
    if obj, ok := item["hostArch"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HostArch = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HostArch = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HostArch = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HostArch = types.StringValue(string(jsonBytes))
        } else {
            data.HostArch = types.StringNull()
        }
    } else if arr, ok := item["hostArch"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HostArch = types.StringValue(string(jsonBytes))
        } else {
            data.HostArch = types.StringNull()
        }
    } else if val, ok := item["hostArch"].(string); ok {
        data.HostArch = types.StringValue(val)
    } else {
        data.HostArch = types.StringNull()
    }
    if obj, ok := item["hostType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HostType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HostType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HostType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HostType = types.StringValue(string(jsonBytes))
        } else {
            data.HostType = types.StringNull()
        }
    } else if arr, ok := item["hostType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HostType = types.StringValue(string(jsonBytes))
        } else {
            data.HostType = types.StringNull()
        }
    } else if val, ok := item["hostType"].(string); ok {
        data.HostType = types.StringValue(val)
    } else {
        data.HostType = types.StringNull()
    }
    if obj, ok := item["hostIpAddresses"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HostIpAddresses = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HostIpAddresses = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HostIpAddresses = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HostIpAddresses = types.StringValue(string(jsonBytes))
        } else {
            data.HostIpAddresses = types.StringNull()
        }
    } else if arr, ok := item["hostIpAddresses"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HostIpAddresses = types.StringValue(string(jsonBytes))
        } else {
            data.HostIpAddresses = types.StringNull()
        }
    } else if val, ok := item["hostIpAddresses"].(string); ok {
        data.HostIpAddresses = types.StringValue(val)
    } else {
        data.HostIpAddresses = types.StringNull()
    }
    data.CpuCores = NumberFromAPI(data.CpuCores, item["cpuCores"])
    data.TotalMemoryBytes = NumberFromAPI(data.TotalMemoryBytes, item["totalMemoryBytes"])
    data.ProcessCount = NumberFromAPI(data.ProcessCount, item["processCount"])
    if obj, ok := item["containerRuntime"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ContainerRuntime = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ContainerRuntime = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ContainerRuntime = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ContainerRuntime = types.StringValue(string(jsonBytes))
        } else {
            data.ContainerRuntime = types.StringNull()
        }
    } else if arr, ok := item["containerRuntime"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ContainerRuntime = types.StringValue(string(jsonBytes))
        } else {
            data.ContainerRuntime = types.StringNull()
        }
    } else if val, ok := item["containerRuntime"].(string); ok {
        data.ContainerRuntime = types.StringValue(val)
    } else {
        data.ContainerRuntime = types.StringNull()
    }
    if obj, ok := item["dockerHostId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DockerHostId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DockerHostId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DockerHostId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DockerHostId = types.StringValue(string(jsonBytes))
        } else {
            data.DockerHostId = types.StringNull()
        }
    } else if arr, ok := item["dockerHostId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DockerHostId = types.StringValue(string(jsonBytes))
        } else {
            data.DockerHostId = types.StringNull()
        }
    } else if val, ok := item["dockerHostId"].(string); ok {
        data.DockerHostId = types.StringValue(val)
    } else {
        data.DockerHostId = types.StringNull()
    }
    if obj, ok := item["kubernetesClusterId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.KubernetesClusterId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.KubernetesClusterId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.KubernetesClusterId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.KubernetesClusterId = types.StringValue(string(jsonBytes))
        } else {
            data.KubernetesClusterId = types.StringNull()
        }
    } else if arr, ok := item["kubernetesClusterId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.KubernetesClusterId = types.StringValue(string(jsonBytes))
        } else {
            data.KubernetesClusterId = types.StringNull()
        }
    } else if val, ok := item["kubernetesClusterId"].(string); ok {
        data.KubernetesClusterId = types.StringValue(val)
    } else {
        data.KubernetesClusterId = types.StringNull()
    }
    if obj, ok := item["proxmoxClusterId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProxmoxClusterId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProxmoxClusterId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProxmoxClusterId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProxmoxClusterId = types.StringValue(string(jsonBytes))
        } else {
            data.ProxmoxClusterId = types.StringNull()
        }
    } else if arr, ok := item["proxmoxClusterId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProxmoxClusterId = types.StringValue(string(jsonBytes))
        } else {
            data.ProxmoxClusterId = types.StringNull()
        }
    } else if val, ok := item["proxmoxClusterId"].(string); ok {
        data.ProxmoxClusterId = types.StringValue(val)
    } else {
        data.ProxmoxClusterId = types.StringNull()
    }
    if obj, ok := item["openStackCloudId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OpenStackCloudId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OpenStackCloudId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OpenStackCloudId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OpenStackCloudId = types.StringValue(string(jsonBytes))
        } else {
            data.OpenStackCloudId = types.StringNull()
        }
    } else if arr, ok := item["openStackCloudId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OpenStackCloudId = types.StringValue(string(jsonBytes))
        } else {
            data.OpenStackCloudId = types.StringNull()
        }
    } else if val, ok := item["openStackCloudId"].(string); ok {
        data.OpenStackCloudId = types.StringValue(val)
    } else {
        data.OpenStackCloudId = types.StringNull()
    }
    if obj, ok := item["createdByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if arr, ok := item["createdByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if val, ok := item["createdByUserId"].(string); ok {
        data.CreatedByUserId = types.StringValue(val)
    } else {
        data.CreatedByUserId = types.StringNull()
    }
    if val, ok := item["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    } else {
        data.IsArchived = types.BoolNull()
    }
    if obj, ok := item["archivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ArchivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ArchivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ArchivedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ArchivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedAt = types.StringNull()
        }
    } else if arr, ok := item["archivedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ArchivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedAt = types.StringNull()
        }
    } else if val, ok := item["archivedAt"].(string); ok {
        data.ArchivedAt = types.StringValue(val)
    } else {
        data.ArchivedAt = types.StringNull()
    }
    if obj, ok := item["archivedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if arr, ok := item["archivedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if val, ok := item["archivedByUserId"].(string); ok {
        data.ArchivedByUserId = types.StringValue(val)
    } else {
        data.ArchivedByUserId = types.StringNull()
    }
    if val, ok := item["labels"].([]interface{}); ok {
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if jsonBytes, err := json.Marshal(itemMap); err == nil {
                    setItems = append(setItems, types.StringValue(string(jsonBytes)))
                }
            } else if str, ok := item.(string); ok {
                setItems = append(setItems, types.StringValue(str))
            } else {
                setItems = append(setItems, types.StringValue(fmt.Sprintf("%v", item)))
            }
        }
        sort.Slice(setItems, func(i, j int) bool {
            return setItems[i].(types.String).ValueString() < setItems[j].(types.String).ValueString()
        })
        data.Labels = types.SetValueMust(types.StringType, setItems)
    } else {
        data.Labels = types.SetNull(types.StringType)
    }
    data.RetainTelemetryDataForDays = NumberFromAPI(data.RetainTelemetryDataForDays, item["retainTelemetryDataForDays"])
    if obj, ok := item["telemetryRetentionConfig"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryRetentionConfig = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TelemetryRetentionConfig = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TelemetryRetentionConfig = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TelemetryRetentionConfig = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = types.StringNull()
        }
    } else if arr, ok := item["telemetryRetentionConfig"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TelemetryRetentionConfig = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = types.StringNull()
        }
    } else if val, ok := item["telemetryRetentionConfig"].(string); ok {
        data.TelemetryRetentionConfig = types.StringValue(val)
    } else {
        data.TelemetryRetentionConfig = types.StringNull()
    }
    if obj, ok := item["deploymentEnvironment"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeploymentEnvironment = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeploymentEnvironment = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeploymentEnvironment = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeploymentEnvironment = types.StringValue(string(jsonBytes))
        } else {
            data.DeploymentEnvironment = types.StringNull()
        }
    } else if arr, ok := item["deploymentEnvironment"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeploymentEnvironment = types.StringValue(string(jsonBytes))
        } else {
            data.DeploymentEnvironment = types.StringNull()
        }
    } else if val, ok := item["deploymentEnvironment"].(string); ok {
        data.DeploymentEnvironment = types.StringValue(val)
    } else {
        data.DeploymentEnvironment = types.StringNull()
    }
    if obj, ok := item["runtimeName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RuntimeName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RuntimeName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RuntimeName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RuntimeName = types.StringValue(string(jsonBytes))
        } else {
            data.RuntimeName = types.StringNull()
        }
    } else if arr, ok := item["runtimeName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RuntimeName = types.StringValue(string(jsonBytes))
        } else {
            data.RuntimeName = types.StringNull()
        }
    } else if val, ok := item["runtimeName"].(string); ok {
        data.RuntimeName = types.StringValue(val)
    } else {
        data.RuntimeName = types.StringNull()
    }
    if obj, ok := item["runtimeVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RuntimeVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RuntimeVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RuntimeVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RuntimeVersion = types.StringValue(string(jsonBytes))
        } else {
            data.RuntimeVersion = types.StringNull()
        }
    } else if arr, ok := item["runtimeVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RuntimeVersion = types.StringValue(string(jsonBytes))
        } else {
            data.RuntimeVersion = types.StringNull()
        }
    } else if val, ok := item["runtimeVersion"].(string); ok {
        data.RuntimeVersion = types.StringValue(val)
    } else {
        data.RuntimeVersion = types.StringNull()
    }
    if obj, ok := item["cloudProvider"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudProvider = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudProvider = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudProvider = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudProvider = types.StringValue(string(jsonBytes))
        } else {
            data.CloudProvider = types.StringNull()
        }
    } else if arr, ok := item["cloudProvider"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudProvider = types.StringValue(string(jsonBytes))
        } else {
            data.CloudProvider = types.StringNull()
        }
    } else if val, ok := item["cloudProvider"].(string); ok {
        data.CloudProvider = types.StringValue(val)
    } else {
        data.CloudProvider = types.StringNull()
    }
    if obj, ok := item["cloudPlatform"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudPlatform = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudPlatform = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudPlatform = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudPlatform = types.StringValue(string(jsonBytes))
        } else {
            data.CloudPlatform = types.StringNull()
        }
    } else if arr, ok := item["cloudPlatform"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudPlatform = types.StringValue(string(jsonBytes))
        } else {
            data.CloudPlatform = types.StringNull()
        }
    } else if val, ok := item["cloudPlatform"].(string); ok {
        data.CloudPlatform = types.StringValue(val)
    } else {
        data.CloudPlatform = types.StringNull()
    }
    if obj, ok := item["cloudRegion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudRegion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudRegion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudRegion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudRegion = types.StringValue(string(jsonBytes))
        } else {
            data.CloudRegion = types.StringNull()
        }
    } else if arr, ok := item["cloudRegion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudRegion = types.StringValue(string(jsonBytes))
        } else {
            data.CloudRegion = types.StringNull()
        }
    } else if val, ok := item["cloudRegion"].(string); ok {
        data.CloudRegion = types.StringValue(val)
    } else {
        data.CloudRegion = types.StringNull()
    }
    if obj, ok := item["cloudAccountId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudAccountId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudAccountId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudAccountId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudAccountId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudAccountId = types.StringNull()
        }
    } else if arr, ok := item["cloudAccountId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudAccountId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudAccountId = types.StringNull()
        }
    } else if val, ok := item["cloudAccountId"].(string); ok {
        data.CloudAccountId = types.StringValue(val)
    } else {
        data.CloudAccountId = types.StringNull()
    }
    if val, ok := item["isAiInvestigationEnabled"].(bool); ok {
        data.IsAiInvestigationEnabled = types.BoolValue(val)
    } else {
        data.IsAiInvestigationEnabled = types.BoolNull()
    }
    if obj, ok := item["aiRemediationMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiRemediationMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiRemediationMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiRemediationMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiRemediationMode = types.StringValue(string(jsonBytes))
        } else {
            data.AiRemediationMode = types.StringNull()
        }
    } else if arr, ok := item["aiRemediationMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiRemediationMode = types.StringValue(string(jsonBytes))
        } else {
            data.AiRemediationMode = types.StringNull()
        }
    } else if val, ok := item["aiRemediationMode"].(string); ok {
        data.AiRemediationMode = types.StringValue(val)
    } else {
        data.AiRemediationMode = types.StringNull()
    }
    if obj, ok := item["aiCommandAllowlist"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiCommandAllowlist = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiCommandAllowlist = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiCommandAllowlist = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiCommandAllowlist = types.StringValue(string(jsonBytes))
        } else {
            data.AiCommandAllowlist = types.StringNull()
        }
    } else if arr, ok := item["aiCommandAllowlist"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiCommandAllowlist = types.StringValue(string(jsonBytes))
        } else {
            data.AiCommandAllowlist = types.StringNull()
        }
    } else if val, ok := item["aiCommandAllowlist"].(string); ok {
        data.AiCommandAllowlist = types.StringValue(val)
    } else {
        data.AiCommandAllowlist = types.StringNull()
    }
    if obj, ok := item["aiAccessLastVerifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiAccessLastVerifiedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiAccessLastVerifiedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiAccessLastVerifiedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiAccessLastVerifiedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AiAccessLastVerifiedAt = types.StringNull()
        }
    } else if arr, ok := item["aiAccessLastVerifiedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiAccessLastVerifiedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AiAccessLastVerifiedAt = types.StringNull()
        }
    } else if val, ok := item["aiAccessLastVerifiedAt"].(string); ok {
        data.AiAccessLastVerifiedAt = types.StringValue(val)
    } else {
        data.AiAccessLastVerifiedAt = types.StringNull()
    }
    if obj, ok := item["aiAccessLastError"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiAccessLastError = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiAccessLastError = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiAccessLastError = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiAccessLastError = types.StringValue(string(jsonBytes))
        } else {
            data.AiAccessLastError = types.StringNull()
        }
    } else if arr, ok := item["aiAccessLastError"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiAccessLastError = types.StringValue(string(jsonBytes))
        } else {
            data.AiAccessLastError = types.StringNull()
        }
    } else if val, ok := item["aiAccessLastError"].(string); ok {
        data.AiAccessLastError = types.StringValue(val)
    } else {
        data.AiAccessLastError = types.StringNull()
    }
    if obj, ok := item["aiAccessConfiguredAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiAccessConfiguredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiAccessConfiguredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiAccessConfiguredAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiAccessConfiguredAt = types.StringValue(string(jsonBytes))
        } else {
            data.AiAccessConfiguredAt = types.StringNull()
        }
    } else if arr, ok := item["aiAccessConfiguredAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiAccessConfiguredAt = types.StringValue(string(jsonBytes))
        } else {
            data.AiAccessConfiguredAt = types.StringNull()
        }
    } else if val, ok := item["aiAccessConfiguredAt"].(string); ok {
        data.AiAccessConfiguredAt = types.StringValue(val)
    } else {
        data.AiAccessConfiguredAt = types.StringNull()
    }
    if obj, ok := item["aiAgentResetAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiAgentResetAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiAgentResetAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiAgentResetAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiAgentResetAt = types.StringValue(string(jsonBytes))
        } else {
            data.AiAgentResetAt = types.StringNull()
        }
    } else if arr, ok := item["aiAgentResetAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiAgentResetAt = types.StringValue(string(jsonBytes))
        } else {
            data.AiAgentResetAt = types.StringNull()
        }
    } else if val, ok := item["aiAgentResetAt"].(string); ok {
        data.AiAgentResetAt = types.StringValue(val)
    } else {
        data.AiAgentResetAt = types.StringNull()
    }
    if obj, ok := item["collectorInstanceUid"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorInstanceUid = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorInstanceUid = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorInstanceUid = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorInstanceUid = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorInstanceUid = types.StringNull()
        }
    } else if arr, ok := item["collectorInstanceUid"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorInstanceUid = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorInstanceUid = types.StringNull()
        }
    } else if val, ok := item["collectorInstanceUid"].(string); ok {
        data.CollectorInstanceUid = types.StringValue(val)
    } else {
        data.CollectorInstanceUid = types.StringNull()
    }
    if obj, ok := item["collectorLastContactAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorLastContactAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorLastContactAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorLastContactAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorLastContactAt = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorLastContactAt = types.StringNull()
        }
    } else if arr, ok := item["collectorLastContactAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorLastContactAt = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorLastContactAt = types.StringNull()
        }
    } else if val, ok := item["collectorLastContactAt"].(string); ok {
        data.CollectorLastContactAt = types.StringValue(val)
    } else {
        data.CollectorLastContactAt = types.StringNull()
    }
    if obj, ok := item["collectorRegisteredAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorRegisteredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorRegisteredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorRegisteredAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorRegisteredAt = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorRegisteredAt = types.StringNull()
        }
    } else if arr, ok := item["collectorRegisteredAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorRegisteredAt = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorRegisteredAt = types.StringNull()
        }
    } else if val, ok := item["collectorRegisteredAt"].(string); ok {
        data.CollectorRegisteredAt = types.StringValue(val)
    } else {
        data.CollectorRegisteredAt = types.StringNull()
    }
    if obj, ok := item["collectorConfigId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigId = types.StringNull()
        }
    } else if arr, ok := item["collectorConfigId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigId = types.StringNull()
        }
    } else if val, ok := item["collectorConfigId"].(string); ok {
        data.CollectorConfigId = types.StringValue(val)
    } else {
        data.CollectorConfigId = types.StringNull()
    }
    if val, ok := item["isCollectorConfigPinned"].(bool); ok {
        data.IsCollectorConfigPinned = types.BoolValue(val)
    } else {
        data.IsCollectorConfigPinned = types.BoolNull()
    }
    if obj, ok := item["collectorConfigVersionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorConfigVersionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorConfigVersionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorConfigVersionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorConfigVersionId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigVersionId = types.StringNull()
        }
    } else if arr, ok := item["collectorConfigVersionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorConfigVersionId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigVersionId = types.StringNull()
        }
    } else if val, ok := item["collectorConfigVersionId"].(string); ok {
        data.CollectorConfigVersionId = types.StringValue(val)
    } else {
        data.CollectorConfigVersionId = types.StringNull()
    }
    if obj, ok := item["collectorConfigHash"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorConfigHash = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorConfigHash = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorConfigHash = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorConfigHash = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigHash = types.StringNull()
        }
    } else if arr, ok := item["collectorConfigHash"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorConfigHash = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigHash = types.StringNull()
        }
    } else if val, ok := item["collectorConfigHash"].(string); ok {
        data.CollectorConfigHash = types.StringValue(val)
    } else {
        data.CollectorConfigHash = types.StringNull()
    }
    if obj, ok := item["collectorConfigStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorConfigStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorConfigStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorConfigStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorConfigStatus = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigStatus = types.StringNull()
        }
    } else if arr, ok := item["collectorConfigStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorConfigStatus = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigStatus = types.StringNull()
        }
    } else if val, ok := item["collectorConfigStatus"].(string); ok {
        data.CollectorConfigStatus = types.StringValue(val)
    } else {
        data.CollectorConfigStatus = types.StringNull()
    }
    if obj, ok := item["collectorConfigError"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorConfigError = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorConfigError = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorConfigError = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorConfigError = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigError = types.StringNull()
        }
    } else if arr, ok := item["collectorConfigError"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorConfigError = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorConfigError = types.StringNull()
        }
    } else if val, ok := item["collectorConfigError"].(string); ok {
        data.CollectorConfigError = types.StringValue(val)
    } else {
        data.CollectorConfigError = types.StringNull()
    }
    if obj, ok := item["collectorFailedConfigHash"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorFailedConfigHash = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorFailedConfigHash = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorFailedConfigHash = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorFailedConfigHash = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorFailedConfigHash = types.StringNull()
        }
    } else if arr, ok := item["collectorFailedConfigHash"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorFailedConfigHash = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorFailedConfigHash = types.StringNull()
        }
    } else if val, ok := item["collectorFailedConfigHash"].(string); ok {
        data.CollectorFailedConfigHash = types.StringValue(val)
    } else {
        data.CollectorFailedConfigHash = types.StringNull()
    }
    if val, ok := item["isCollectorHealthy"].(bool); ok {
        data.IsCollectorHealthy = types.BoolValue(val)
    } else {
        data.IsCollectorHealthy = types.BoolNull()
    }
    if obj, ok := item["collectorHealthError"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorHealthError = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorHealthError = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorHealthError = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorHealthError = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorHealthError = types.StringNull()
        }
    } else if arr, ok := item["collectorHealthError"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorHealthError = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorHealthError = types.StringNull()
        }
    } else if val, ok := item["collectorHealthError"].(string); ok {
        data.CollectorHealthError = types.StringValue(val)
    } else {
        data.CollectorHealthError = types.StringNull()
    }
    if obj, ok := item["collectorHostFeatures"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectorHostFeatures = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectorHostFeatures = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectorHostFeatures = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectorHostFeatures = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorHostFeatures = types.StringNull()
        }
    } else if arr, ok := item["collectorHostFeatures"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectorHostFeatures = types.StringValue(string(jsonBytes))
        } else {
            data.CollectorHostFeatures = types.StringNull()
        }
    } else if val, ok := item["collectorHostFeatures"].(string); ok {
        data.CollectorHostFeatures = types.StringValue(val)
    } else {
        data.CollectorHostFeatures = types.StringNull()
    }
    data.LatestCpuPercent = NumberFromAPI(data.LatestCpuPercent, item["latestCpuPercent"])
    data.LatestMemoryPercent = NumberFromAPI(data.LatestMemoryPercent, item["latestMemoryPercent"])
    data.LatestSwapPercent = NumberFromAPI(data.LatestSwapPercent, item["latestSwapPercent"])
    data.LatestDiskPercent = NumberFromAPI(data.LatestDiskPercent, item["latestDiskPercent"])
    if obj, ok := item["latestDiskMountpoint"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LatestDiskMountpoint = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LatestDiskMountpoint = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LatestDiskMountpoint = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LatestDiskMountpoint = types.StringValue(string(jsonBytes))
        } else {
            data.LatestDiskMountpoint = types.StringNull()
        }
    } else if arr, ok := item["latestDiskMountpoint"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LatestDiskMountpoint = types.StringValue(string(jsonBytes))
        } else {
            data.LatestDiskMountpoint = types.StringNull()
        }
    } else if val, ok := item["latestDiskMountpoint"].(string); ok {
        data.LatestDiskMountpoint = types.StringValue(val)
    } else {
        data.LatestDiskMountpoint = types.StringNull()
    }
    data.LatestInodesPercent = NumberFromAPI(data.LatestInodesPercent, item["latestInodesPercent"])
    if obj, ok := item["latestInodesMountpoint"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LatestInodesMountpoint = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LatestInodesMountpoint = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LatestInodesMountpoint = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LatestInodesMountpoint = types.StringValue(string(jsonBytes))
        } else {
            data.LatestInodesMountpoint = types.StringNull()
        }
    } else if arr, ok := item["latestInodesMountpoint"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LatestInodesMountpoint = types.StringValue(string(jsonBytes))
        } else {
            data.LatestInodesMountpoint = types.StringNull()
        }
    } else if val, ok := item["latestInodesMountpoint"].(string); ok {
        data.LatestInodesMountpoint = types.StringValue(val)
    } else {
        data.LatestInodesMountpoint = types.StringNull()
    }
    data.LatestLoadAverage15m = NumberFromAPI(data.LatestLoadAverage15m, item["latestLoadAverage15m"])
    if obj, ok := item["bootedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BootedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BootedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BootedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BootedAt = types.StringValue(string(jsonBytes))
        } else {
            data.BootedAt = types.StringNull()
        }
    } else if arr, ok := item["bootedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BootedAt = types.StringValue(string(jsonBytes))
        } else {
            data.BootedAt = types.StringNull()
        }
    } else if val, ok := item["bootedAt"].(string); ok {
        data.BootedAt = types.StringValue(val)
    } else {
        data.BootedAt = types.StringNull()
    }
    data.FailedSystemdUnitCount = NumberFromAPI(data.FailedSystemdUnitCount, item["failedSystemdUnitCount"])
    if obj, ok := item["failedSystemdUnits"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FailedSystemdUnits = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FailedSystemdUnits = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FailedSystemdUnits = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FailedSystemdUnits = types.StringValue(string(jsonBytes))
        } else {
            data.FailedSystemdUnits = types.StringNull()
        }
    } else if arr, ok := item["failedSystemdUnits"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FailedSystemdUnits = types.StringValue(string(jsonBytes))
        } else {
            data.FailedSystemdUnits = types.StringNull()
        }
    } else if val, ok := item["failedSystemdUnits"].(string); ok {
        data.FailedSystemdUnits = types.StringValue(val)
    } else {
        data.FailedSystemdUnits = types.StringNull()
    }
    if obj, ok := item["readingsUpdatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReadingsUpdatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ReadingsUpdatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ReadingsUpdatedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ReadingsUpdatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ReadingsUpdatedAt = types.StringNull()
        }
    } else if arr, ok := item["readingsUpdatedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ReadingsUpdatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ReadingsUpdatedAt = types.StringNull()
        }
    } else if val, ok := item["readingsUpdatedAt"].(string); ok {
        data.ReadingsUpdatedAt = types.StringValue(val)
    } else {
        data.ReadingsUpdatedAt = types.StringNull()
    }
    if obj, ok := item["collectionMethod"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionMethod = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionMethod = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionMethod = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionMethod = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionMethod = types.StringNull()
        }
    } else if arr, ok := item["collectionMethod"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionMethod = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionMethod = types.StringNull()
        }
    } else if val, ok := item["collectionMethod"].(string); ok {
        data.CollectionMethod = types.StringValue(val)
    } else {
        data.CollectionMethod = types.StringNull()
    }
    if obj, ok := item["collectionProtocol"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionProtocol = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionProtocol = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionProtocol = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionProtocol = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionProtocol = types.StringNull()
        }
    } else if arr, ok := item["collectionProtocol"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionProtocol = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionProtocol = types.StringNull()
        }
    } else if val, ok := item["collectionProtocol"].(string); ok {
        data.CollectionProtocol = types.StringValue(val)
    } else {
        data.CollectionProtocol = types.StringNull()
    }
    if obj, ok := item["collectionAddress"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionAddress = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionAddress = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionAddress = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionAddress = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionAddress = types.StringNull()
        }
    } else if arr, ok := item["collectionAddress"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionAddress = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionAddress = types.StringNull()
        }
    } else if val, ok := item["collectionAddress"].(string); ok {
        data.CollectionAddress = types.StringValue(val)
    } else {
        data.CollectionAddress = types.StringNull()
    }
    data.CollectionPort = NumberFromAPI(data.CollectionPort, item["collectionPort"])
    if val, ok := item["collectionUseTls"].(bool); ok {
        data.CollectionUseTls = types.BoolValue(val)
    } else {
        data.CollectionUseTls = types.BoolNull()
    }
    if obj, ok := item["collectionProbeId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionProbeId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionProbeId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionProbeId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionProbeId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionProbeId = types.StringNull()
        }
    } else if arr, ok := item["collectionProbeId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionProbeId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionProbeId = types.StringNull()
        }
    } else if val, ok := item["collectionProbeId"].(string); ok {
        data.CollectionProbeId = types.StringValue(val)
    } else {
        data.CollectionProbeId = types.StringNull()
    }
    if obj, ok := item["hostCredentialProfileId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HostCredentialProfileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HostCredentialProfileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HostCredentialProfileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HostCredentialProfileId = types.StringValue(string(jsonBytes))
        } else {
            data.HostCredentialProfileId = types.StringNull()
        }
    } else if arr, ok := item["hostCredentialProfileId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HostCredentialProfileId = types.StringValue(string(jsonBytes))
        } else {
            data.HostCredentialProfileId = types.StringNull()
        }
    } else if val, ok := item["hostCredentialProfileId"].(string); ok {
        data.HostCredentialProfileId = types.StringValue(val)
    } else {
        data.HostCredentialProfileId = types.StringNull()
    }
    if obj, ok := item["trustedIdentityFingerprint"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TrustedIdentityFingerprint = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TrustedIdentityFingerprint = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TrustedIdentityFingerprint = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TrustedIdentityFingerprint = types.StringValue(string(jsonBytes))
        } else {
            data.TrustedIdentityFingerprint = types.StringNull()
        }
    } else if arr, ok := item["trustedIdentityFingerprint"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TrustedIdentityFingerprint = types.StringValue(string(jsonBytes))
        } else {
            data.TrustedIdentityFingerprint = types.StringNull()
        }
    } else if val, ok := item["trustedIdentityFingerprint"].(string); ok {
        data.TrustedIdentityFingerprint = types.StringValue(val)
    } else {
        data.TrustedIdentityFingerprint = types.StringNull()
    }
    if obj, ok := item["presentedIdentity"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PresentedIdentity = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PresentedIdentity = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PresentedIdentity = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PresentedIdentity = types.StringValue(string(jsonBytes))
        } else {
            data.PresentedIdentity = types.StringNull()
        }
    } else if arr, ok := item["presentedIdentity"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PresentedIdentity = types.StringValue(string(jsonBytes))
        } else {
            data.PresentedIdentity = types.StringNull()
        }
    } else if val, ok := item["presentedIdentity"].(string); ok {
        data.PresentedIdentity = types.StringValue(val)
    } else {
        data.PresentedIdentity = types.StringNull()
    }
    data.CollectionIntervalInMinutes = NumberFromAPI(data.CollectionIntervalInMinutes, item["collectionIntervalInMinutes"])
    if obj, ok := item["collectionOptions"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionOptions = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionOptions = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionOptions = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionOptions = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionOptions = types.StringNull()
        }
    } else if arr, ok := item["collectionOptions"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionOptions = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionOptions = types.StringNull()
        }
    } else if val, ok := item["collectionOptions"].(string); ok {
        data.CollectionOptions = types.StringValue(val)
    } else {
        data.CollectionOptions = types.StringNull()
    }
    if obj, ok := item["collectionStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionStatus = types.StringNull()
        }
    } else if arr, ok := item["collectionStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionStatus = types.StringNull()
        }
    } else if val, ok := item["collectionStatus"].(string); ok {
        data.CollectionStatus = types.StringValue(val)
    } else {
        data.CollectionStatus = types.StringNull()
    }
    if obj, ok := item["collectionErrorCode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionErrorCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionErrorCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionErrorCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionErrorCode = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionErrorCode = types.StringNull()
        }
    } else if arr, ok := item["collectionErrorCode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionErrorCode = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionErrorCode = types.StringNull()
        }
    } else if val, ok := item["collectionErrorCode"].(string); ok {
        data.CollectionErrorCode = types.StringValue(val)
    } else {
        data.CollectionErrorCode = types.StringNull()
    }
    if obj, ok := item["collectionErrorMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionErrorMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionErrorMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionErrorMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionErrorMessage = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionErrorMessage = types.StringNull()
        }
    } else if arr, ok := item["collectionErrorMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionErrorMessage = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionErrorMessage = types.StringNull()
        }
    } else if val, ok := item["collectionErrorMessage"].(string); ok {
        data.CollectionErrorMessage = types.StringValue(val)
    } else {
        data.CollectionErrorMessage = types.StringNull()
    }
    if obj, ok := item["collectionSummary"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionSummary = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionSummary = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionSummary = types.StringNull()
        }
    } else if arr, ok := item["collectionSummary"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionSummary = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionSummary = types.StringNull()
        }
    } else if val, ok := item["collectionSummary"].(string); ok {
        data.CollectionSummary = types.StringValue(val)
    } else {
        data.CollectionSummary = types.StringNull()
    }
    data.CollectionSettingsVersion = NumberFromAPI(data.CollectionSettingsVersion, item["collectionSettingsVersion"])
    if obj, ok := item["nextCollectionAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextCollectionAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextCollectionAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextCollectionAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextCollectionAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextCollectionAt = types.StringNull()
        }
    } else if arr, ok := item["nextCollectionAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextCollectionAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextCollectionAt = types.StringNull()
        }
    } else if val, ok := item["nextCollectionAt"].(string); ok {
        data.NextCollectionAt = types.StringValue(val)
    } else {
        data.NextCollectionAt = types.StringNull()
    }
    if obj, ok := item["lastCollectionAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastCollectionAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastCollectionAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastCollectionAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastCollectionAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastCollectionAt = types.StringNull()
        }
    } else if arr, ok := item["lastCollectionAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastCollectionAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastCollectionAt = types.StringNull()
        }
    } else if val, ok := item["lastCollectionAt"].(string); ok {
        data.LastCollectionAt = types.StringValue(val)
    } else {
        data.LastCollectionAt = types.StringNull()
    }
    if obj, ok := item["lastSuccessfulCollectionAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastSuccessfulCollectionAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastSuccessfulCollectionAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastSuccessfulCollectionAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastSuccessfulCollectionAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSuccessfulCollectionAt = types.StringNull()
        }
    } else if arr, ok := item["lastSuccessfulCollectionAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastSuccessfulCollectionAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSuccessfulCollectionAt = types.StringNull()
        }
    } else if val, ok := item["lastSuccessfulCollectionAt"].(string); ok {
        data.LastSuccessfulCollectionAt = types.StringValue(val)
    } else {
        data.LastSuccessfulCollectionAt = types.StringNull()
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
