package shard22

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
var _ datasource.DataSource = &XcpNgPoolDataSource{}

func NewXcpNgPoolDataSource() datasource.DataSource {
    return &XcpNgPoolDataSource{}
}

// XcpNgPoolDataSource defines the data source implementation.
type XcpNgPoolDataSource struct {
    client *Client
}

// XcpNgPoolDataSourceModel describes the data source data model.
type XcpNgPoolDataSourceModel struct {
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
    PoolIdentifier types.String `tfsdk:"pool_identifier"`
    ReportedName types.String `tfsdk:"reported_name"`
    XenOrchestraName types.String `tfsdk:"xen_orchestra_name"`
    CollectionMethod types.String `tfsdk:"collection_method"`
    XcpNgConnectionId types.String `tfsdk:"xcp_ng_connection_id"`
    OtelCollectorStatus types.String `tfsdk:"otel_collector_status"`
    AgentVersion types.String `tfsdk:"agent_version"`
    LastSeenAt types.String `tfsdk:"last_seen_at"`
    AgentLastSeenAt types.String `tfsdk:"agent_last_seen_at"`
    HostCount types.Number `tfsdk:"host_count"`
    RunningHostCount types.Number `tfsdk:"running_host_count"`
    DisabledHostCount types.Number `tfsdk:"disabled_host_count"`
    VmCount types.Number `tfsdk:"vm_count"`
    RunningVmCount types.Number `tfsdk:"running_vm_count"`
    StorageRepositoryCount types.Number `tfsdk:"storage_repository_count"`
    VdiCount types.Number `tfsdk:"vdi_count"`
    StorageCapacityBytes types.Number `tfsdk:"storage_capacity_bytes"`
    StorageUsedBytes types.Number `tfsdk:"storage_used_bytes"`
    IsHaEnabled types.Bool `tfsdk:"is_ha_enabled"`
    HaHostFailuresToTolerate types.Number `tfsdk:"ha_host_failures_to_tolerate"`
    HaPlanExistsFor types.Number `tfsdk:"ha_plan_exists_for"`
    IsHaOvercommitted types.Bool `tfsdk:"is_ha_overcommitted"`
    MasterHostExternalId types.String `tfsdk:"master_host_external_id"`
    EventsReadAt types.String `tfsdk:"events_read_at"`
    BackupsReadAt types.String `tfsdk:"backups_read_at"`
    PatchesCheckedAt types.String `tfsdk:"patches_checked_at"`
    EventReadStatus types.String `tfsdk:"event_read_status"`
    BackupJobs types.String `tfsdk:"backup_jobs"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    IsArchived types.Bool `tfsdk:"is_archived"`
    ArchivedAt types.String `tfsdk:"archived_at"`
    ArchivedByUserId types.String `tfsdk:"archived_by_user_id"`
    Labels types.Set `tfsdk:"labels"`
    RetainTelemetryDataForDays types.Number `tfsdk:"retain_telemetry_data_for_days"`
    TelemetryRetentionConfig types.String `tfsdk:"telemetry_retention_config"`
    IsAiInvestigationEnabled types.Bool `tfsdk:"is_ai_investigation_enabled"`
    AiRemediationMode types.String `tfsdk:"ai_remediation_mode"`
    AiCommandAllowlist types.String `tfsdk:"ai_command_allowlist"`
    AiAccessLastVerifiedAt types.String `tfsdk:"ai_access_last_verified_at"`
    AiAccessLastError types.String `tfsdk:"ai_access_last_error"`
    AiAccessConfiguredAt types.String `tfsdk:"ai_access_configured_at"`
    AiAgentResetAt types.String `tfsdk:"ai_agent_reset_at"`
}

func (d *XcpNgPoolDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_xcp_ng_pool"
}

func (d *XcpNgPoolDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "XCP-ng pools that are being monitored in this project, read from Xen Orchestra. Each pool is added on its own when the OneUptime XCP-ng Agent first reports it, one per pool the Xen Orchestra manages, or can be added ahead by its UUID. Look up an existing xcp ng pool by `id`, or by any of its other arguments (`name`, `agent_version`, `ai_access_last_error`, ...): each one set must match, and exactly one xcp ng pool may match them all.",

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
                MarkdownDescription: "Name of this XCP-ng pool in OneUptime. Taken from its name in Xen Orchestra when it is first seen, and kept in step with it until someone renames it here. The pool's telemetry is matched on its UUID, so a rename splits nothing.",
                Optional: true,
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description for this XCP-ng pool.",
                Optional: true,
                Computed: true,
            },
            "pool_identifier": schema.StringAttribute{
                MarkdownDescription: "The pool's XAPI UUID, as Xen Orchestra reports it in the pool_id label. OneUptime matches the pool's telemetry on it, so renaming the pool in Xen Orchestra or here never splits its history.",
                Optional: true,
                Computed: true,
            },
            "reported_name": schema.StringAttribute{
                MarkdownDescription: "The pool's name as Xen Orchestra last reported it (pool_name). Empty when the pool has no name in XAPI. The pool's own name follows it until someone renames the pool here.",
                Optional: true,
                Computed: true,
            },
            "xen_orchestra_name": schema.StringAttribute{
                MarkdownDescription: "The Xen Orchestra this pool is read from, by the name the XCP-ng Agent was given (XO_NAME). One Xen Orchestra can report many pools.",
                Optional: true,
                Computed: true,
            },
            "collection_method": schema.StringAttribute{
                MarkdownDescription: "How this pool's data reaches OneUptime. Agent: the OneUptime XCP-ng Agent, beside its Xen Orchestra, sends it. Probe: one of your probes reads it through the XCP-ng connection named here, with nothing to install. Switching to Agent drops the probe's data for this pool.",
                Optional: true,
                Computed: true,
            },
            "xcp_ng_connection_id": schema.StringAttribute{
                MarkdownDescription: "ID of the XCP-ng connection a probe reads this pool through. Empty for a pool the XCP-ng Agent reads.",
                Optional: true,
                Computed: true,
            },
            "otel_collector_status": schema.StringAttribute{
                MarkdownDescription: "Whether the pool is being read: connected while Xen Orchestra reported it in the last 15 minutes, disconnected once it has not.",
                Optional: true,
                Computed: true,
            },
            "agent_version": schema.StringAttribute{
                MarkdownDescription: "Version of the OneUptime XCP-ng Agent reporting this pool, as it reports itself in the oneuptime.agent.version resource attribute.",
                Optional: true,
                Computed: true,
            },
            "last_seen_at": schema.StringAttribute{
                MarkdownDescription: "When the pool was last read: when Xen Orchestra last reported its hosts, VMs, storage repositories or its connection.",
                Computed: true,
            },
            "agent_last_seen_at": schema.StringAttribute{
                MarkdownDescription: "When the OneUptime XCP-ng Agent last sent anything for this pool.",
                Computed: true,
            },
            "host_count": schema.NumberAttribute{
                MarkdownDescription: "How many hosts the pool has, as Xen Orchestra last reported them.",
                Optional: true,
                Computed: true,
            },
            "running_host_count": schema.NumberAttribute{
                MarkdownDescription: "How many of the pool's hosts Xen Orchestra last reported Running. Shown as 'Hosts X/Y running' beside hostCount.",
                Optional: true,
                Computed: true,
            },
            "disabled_host_count": schema.NumberAttribute{
                MarkdownDescription: "How many of the pool's hosts are disabled: in maintenance mode or being evacuated.",
                Optional: true,
                Computed: true,
            },
            "vm_count": schema.NumberAttribute{
                MarkdownDescription: "How many VMs the pool has, control domains (dom0) and templates left out.",
                Optional: true,
                Computed: true,
            },
            "running_vm_count": schema.NumberAttribute{
                MarkdownDescription: "How many of the pool's VMs are Running.",
                Optional: true,
                Computed: true,
            },
            "storage_repository_count": schema.NumberAttribute{
                MarkdownDescription: "How many storage repositories the pool has, shared and local.",
                Optional: true,
                Computed: true,
            },
            "vdi_count": schema.NumberAttribute{
                MarkdownDescription: "How many virtual disks (VDIs) the pool's storage repositories hold, snapshots left out.",
                Optional: true,
                Computed: true,
            },
            "storage_capacity_bytes": schema.NumberAttribute{
                MarkdownDescription: "The physical size of the pool's storage repositories that hold VM disks, added up (xcp_sr_physical_size_bytes; ISO libraries left out). Stored as bigint.",
                Optional: true,
                Computed: true,
            },
            "storage_used_bytes": schema.NumberAttribute{
                MarkdownDescription: "The space used on those storage repositories, added up (xcp_sr_physical_usage_bytes). Stored as bigint.",
                Optional: true,
                Computed: true,
            },
            "is_ha_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether the pool's high availability is on, as a probe last read it from Xen Orchestra or XAPI. Empty until read.",
                Optional: true,
                Computed: true,
            },
            "ha_host_failures_to_tolerate": schema.NumberAttribute{
                MarkdownDescription: "How many host failures HA is set to tolerate (ha_host_failures_to_tolerate). Read straight from XAPI only: Xen Orchestra's REST API does not report it.",
                Optional: true,
                Computed: true,
            },
            "ha_plan_exists_for": schema.NumberAttribute{
                MarkdownDescription: "How many host failures HA's current plan can still survive with every protected VM restarted (ha_plan_exists_for). Read straight from XAPI only.",
                Optional: true,
                Computed: true,
            },
            "is_ha_overcommitted": schema.BoolAttribute{
                MarkdownDescription: "Whether HA can no longer guarantee to restart the protected VMs after the host failures it is set to tolerate (ha_overcommitted). Read straight from XAPI only.",
                Optional: true,
                Computed: true,
            },
            "master_host_external_id": schema.StringAttribute{
                MarkdownDescription: "The XAPI UUID of the host that is the pool master, as a probe last read it. A change of master lands on the pool's feed.",
                Optional: true,
                Computed: true,
            },
            "events_read_at": schema.StringAttribute{
                MarkdownDescription: "When a probe last read the pool's alarms, HA and master. Empty while nothing reads them (the XCP-ng Agent cannot).",
                Computed: true,
            },
            "backups_read_at": schema.StringAttribute{
                MarkdownDescription: "When a probe last read Xen Orchestra's backup logs for the pool. Empty while nothing reads them: XAPI knows nothing of Xen Orchestra's backups.",
                Computed: true,
            },
            "patches_checked_at": schema.StringAttribute{
                MarkdownDescription: "When a probe last asked Xen Orchestra which patches the pool's hosts miss, every six hours.",
                Computed: true,
            },
            "event_read_status": schema.StringAttribute{
                MarkdownDescription: "How the pool's alarms and backups are read (Xen Orchestra or XAPI) and what the last read could not read, in words. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "backup_jobs": schema.StringAttribute{
                MarkdownDescription: "Each Xen Orchestra backup job that backs up this pool's VMs, with how often it runs and its last runs for this pool: succeeded, failed, skipped or interrupted, and the VMs that failed and why. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "is_archived": schema.BoolAttribute{
                MarkdownDescription: "Is this XCP-ng pool archived? Archived XCP-ng pools are hidden from lists but keep collecting telemetry.",
                Optional: true,
                Computed: true,
            },
            "archived_at": schema.StringAttribute{
                MarkdownDescription: "When was this XCP-ng pool archived?",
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
                MarkdownDescription: "Number of days to retain telemetry data for this XCP-ng pool. Leave blank to use the project-wide default.",
                Optional: true,
                Computed: true,
            },
            "telemetry_retention_config": schema.StringAttribute{
                MarkdownDescription: "Per-pillar retention overrides for this XCP-ng pool (logs by severity, traces by status, metrics, profiles). Unset fields fall back to the XCP-ng pool default, then the project's retention settings. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "is_ai_investigation_enabled": schema.BoolAttribute{
                MarkdownDescription: "When on, OneUptime AI runs read-only commands (xo-cli rest get on the pool's hosts, VMs, storage repositories, alarms, tasks and backup logs) on this XCP-ng pool, through its XCP-ng AI agent and Xen Orchestra, while investigating incidents and alerts linked to it, and uses their output, with secret values redacted, as evidence. Nothing is ever changed by an investigation. On by default. Anyone who may edit the XCP-ng pool can turn it on or off.",
                Optional: true,
                Computed: true,
            },
            "ai_remediation_mode": schema.StringAttribute{
                MarkdownDescription: "Disabled: AI never proposes or runs a change on this XCP-ng pool. RequireApproval: AI composes a command plan and a human approves it with one click before anything runs. Automatic: safe changes (SafeWrite) run without a human; a riskier change is proposed for approval unless the XCP-ng pool's allowlist names its exact shape. BypassApproval: every change the policy allows — safe AND riskier — runs on its own, except what always needs a human. In EVERY mode: Denied commands never run, commands the policy marks requiresHuman always ask, and the agent itself refuses every write unless it was started with ONEUPTIME_AI_ALLOW_WRITES=true (and then only on the targets ONEUPTIME_AI_WRITE_TARGETS allows, never its protected targets). The XCP-ng AI agent also makes changes only with a Xen Orchestra token of its own for them (ONEUPTIME_AI_XO_WRITE_TOKEN). Anyone who may edit the XCP-ng pool can lower the mode; raising it needs Project Owner, Project Admin or Edit AI Rule.",
                Optional: true,
                Computed: true,
            },
            "ai_command_allowlist": schema.StringAttribute{
                MarkdownDescription: "Optional JSON array of command patterns that Automatic mode may run on this XCP-ng pool without approval even though they are riskier changes. Each pattern is one command line for this XCP-ng pool's agent (xo-cli rest post) and is compared with the command word by word: * stands for exactly one word (a path, a value), never for extra words, and every name=value the command uses must be written out in the pattern. At most 50 patterns of at most 500 characters each; a pattern that is not one valid write command for this XCP-ng pool is refused, and so is one for a change that always needs a human. Destructive commands (Denied tier) never run regardless. Adding a pattern needs Project Owner, Project Admin or Edit AI Rule; anyone who may edit the XCP-ng pool can remove patterns or clear the list. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "ai_access_last_verified_at": schema.StringAttribute{
                MarkdownDescription: "When a command from OneUptime AI last succeeded on this XCP-ng pool through its XCP-ng AI agent. Set by the server.",
                Computed: true,
            },
            "ai_access_last_error": schema.StringAttribute{
                MarkdownDescription: "The most recent failure OneUptime AI hit while running a command on this XCP-ng pool, kept until the next successful command. Set by the server.",
                Optional: true,
                Computed: true,
            },
            "ai_access_configured_at": schema.StringAttribute{
                MarkdownDescription: "When OneUptime AI access to this XCP-ng pool was first configured by anyone saving an AI access setting. Set by the server; never cleared, so an XCP-ng AI agent that registers later never overwrites a setting an operator chose.",
                Computed: true,
            },
            "ai_agent_reset_at": schema.StringAttribute{
                MarkdownDescription: "When this XCP-ng pool's AI agent was last reset: its key stopped working at once, and it registers again by itself. Set by the server.",
                Computed: true,
            },
        },
    }
}

func (d *XcpNgPoolDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *XcpNgPoolDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data XcpNgPoolDataSourceModel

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
    if !data.PoolIdentifier.IsNull() && !data.PoolIdentifier.IsUnknown() {
        filters["poolIdentifier"] = data.PoolIdentifier.ValueString()
        filterNames = append(filterNames, "pool_identifier = "+fmt.Sprintf("%q", data.PoolIdentifier.ValueString()))
    }
    if !data.ReportedName.IsNull() && !data.ReportedName.IsUnknown() {
        filters["reportedName"] = data.ReportedName.ValueString()
        filterNames = append(filterNames, "reported_name = "+fmt.Sprintf("%q", data.ReportedName.ValueString()))
    }
    if !data.XenOrchestraName.IsNull() && !data.XenOrchestraName.IsUnknown() {
        filters["xenOrchestraName"] = data.XenOrchestraName.ValueString()
        filterNames = append(filterNames, "xen_orchestra_name = "+fmt.Sprintf("%q", data.XenOrchestraName.ValueString()))
    }
    if !data.CollectionMethod.IsNull() && !data.CollectionMethod.IsUnknown() {
        filters["collectionMethod"] = data.CollectionMethod.ValueString()
        filterNames = append(filterNames, "collection_method = "+fmt.Sprintf("%q", data.CollectionMethod.ValueString()))
    }
    if !data.XcpNgConnectionId.IsNull() && !data.XcpNgConnectionId.IsUnknown() {
        filters["xcpNgConnectionId"] = data.XcpNgConnectionId.ValueString()
        filterNames = append(filterNames, "xcp_ng_connection_id = "+fmt.Sprintf("%q", data.XcpNgConnectionId.ValueString()))
    }
    if !data.OtelCollectorStatus.IsNull() && !data.OtelCollectorStatus.IsUnknown() {
        filters["otelCollectorStatus"] = data.OtelCollectorStatus.ValueString()
        filterNames = append(filterNames, "otel_collector_status = "+fmt.Sprintf("%q", data.OtelCollectorStatus.ValueString()))
    }
    if !data.AgentVersion.IsNull() && !data.AgentVersion.IsUnknown() {
        filters["agentVersion"] = data.AgentVersion.ValueString()
        filterNames = append(filterNames, "agent_version = "+fmt.Sprintf("%q", data.AgentVersion.ValueString()))
    }
    if !data.HostCount.IsNull() && !data.HostCount.IsUnknown() {
        filters["hostCount"] = LookupNumber(data.HostCount)
        filterNames = append(filterNames, "host_count = "+data.HostCount.ValueBigFloat().String())
    }
    if !data.RunningHostCount.IsNull() && !data.RunningHostCount.IsUnknown() {
        filters["runningHostCount"] = LookupNumber(data.RunningHostCount)
        filterNames = append(filterNames, "running_host_count = "+data.RunningHostCount.ValueBigFloat().String())
    }
    if !data.DisabledHostCount.IsNull() && !data.DisabledHostCount.IsUnknown() {
        filters["disabledHostCount"] = LookupNumber(data.DisabledHostCount)
        filterNames = append(filterNames, "disabled_host_count = "+data.DisabledHostCount.ValueBigFloat().String())
    }
    if !data.VmCount.IsNull() && !data.VmCount.IsUnknown() {
        filters["vmCount"] = LookupNumber(data.VmCount)
        filterNames = append(filterNames, "vm_count = "+data.VmCount.ValueBigFloat().String())
    }
    if !data.RunningVmCount.IsNull() && !data.RunningVmCount.IsUnknown() {
        filters["runningVmCount"] = LookupNumber(data.RunningVmCount)
        filterNames = append(filterNames, "running_vm_count = "+data.RunningVmCount.ValueBigFloat().String())
    }
    if !data.StorageRepositoryCount.IsNull() && !data.StorageRepositoryCount.IsUnknown() {
        filters["storageRepositoryCount"] = LookupNumber(data.StorageRepositoryCount)
        filterNames = append(filterNames, "storage_repository_count = "+data.StorageRepositoryCount.ValueBigFloat().String())
    }
    if !data.VdiCount.IsNull() && !data.VdiCount.IsUnknown() {
        filters["vdiCount"] = LookupNumber(data.VdiCount)
        filterNames = append(filterNames, "vdi_count = "+data.VdiCount.ValueBigFloat().String())
    }
    if !data.StorageCapacityBytes.IsNull() && !data.StorageCapacityBytes.IsUnknown() {
        filters["storageCapacityBytes"] = LookupNumber(data.StorageCapacityBytes)
        filterNames = append(filterNames, "storage_capacity_bytes = "+data.StorageCapacityBytes.ValueBigFloat().String())
    }
    if !data.StorageUsedBytes.IsNull() && !data.StorageUsedBytes.IsUnknown() {
        filters["storageUsedBytes"] = LookupNumber(data.StorageUsedBytes)
        filterNames = append(filterNames, "storage_used_bytes = "+data.StorageUsedBytes.ValueBigFloat().String())
    }
    if !data.IsHaEnabled.IsNull() && !data.IsHaEnabled.IsUnknown() {
        filters["isHaEnabled"] = data.IsHaEnabled.ValueBool()
        filterNames = append(filterNames, "is_ha_enabled = "+fmt.Sprintf("%t", data.IsHaEnabled.ValueBool()))
    }
    if !data.HaHostFailuresToTolerate.IsNull() && !data.HaHostFailuresToTolerate.IsUnknown() {
        filters["haHostFailuresToTolerate"] = LookupNumber(data.HaHostFailuresToTolerate)
        filterNames = append(filterNames, "ha_host_failures_to_tolerate = "+data.HaHostFailuresToTolerate.ValueBigFloat().String())
    }
    if !data.HaPlanExistsFor.IsNull() && !data.HaPlanExistsFor.IsUnknown() {
        filters["haPlanExistsFor"] = LookupNumber(data.HaPlanExistsFor)
        filterNames = append(filterNames, "ha_plan_exists_for = "+data.HaPlanExistsFor.ValueBigFloat().String())
    }
    if !data.IsHaOvercommitted.IsNull() && !data.IsHaOvercommitted.IsUnknown() {
        filters["isHaOvercommitted"] = data.IsHaOvercommitted.ValueBool()
        filterNames = append(filterNames, "is_ha_overcommitted = "+fmt.Sprintf("%t", data.IsHaOvercommitted.ValueBool()))
    }
    if !data.MasterHostExternalId.IsNull() && !data.MasterHostExternalId.IsUnknown() {
        filters["masterHostExternalId"] = data.MasterHostExternalId.ValueString()
        filterNames = append(filterNames, "master_host_external_id = "+fmt.Sprintf("%q", data.MasterHostExternalId.ValueString()))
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

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the xcp ng pool up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the xcp ng pool up by.",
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
        "poolIdentifier": true,
        "reportedName": true,
        "xenOrchestraName": true,
        "collectionMethod": true,
        "xcpNgConnectionId": true,
        "otelCollectorStatus": true,
        "agentVersion": true,
        "lastSeenAt": true,
        "agentLastSeenAt": true,
        "hostCount": true,
        "runningHostCount": true,
        "disabledHostCount": true,
        "vmCount": true,
        "runningVmCount": true,
        "storageRepositoryCount": true,
        "vdiCount": true,
        "storageCapacityBytes": true,
        "storageUsedBytes": true,
        "isHaEnabled": true,
        "haHostFailuresToTolerate": true,
        "haPlanExistsFor": true,
        "isHaOvercommitted": true,
        "masterHostExternalId": true,
        "eventsReadAt": true,
        "backupsReadAt": true,
        "patchesCheckedAt": true,
        "eventReadStatus": true,
        "backupJobs": true,
        "createdByUserId": true,
        "isArchived": true,
        "archivedAt": true,
        "archivedByUserId": true,
        "labels": true,
        "retainTelemetryDataForDays": true,
        "telemetryRetentionConfig": true,
        "isAiInvestigationEnabled": true,
        "aiRemediationMode": true,
        "aiCommandAllowlist": true,
        "aiAccessLastVerifiedAt": true,
        "aiAccessLastError": true,
        "aiAccessConfiguredAt": true,
        "aiAgentResetAt": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/xcp-ng-pool/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read xcp_ng_pool, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No xcp ng pool found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read xcp_ng_pool: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/xcp-ng-pool/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list xcp_ng_pool, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list xcp_ng_pool: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No xcp ng pool matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one xcp ng pool matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for xcp_ng_pool.")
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
    if obj, ok := item["poolIdentifier"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PoolIdentifier = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PoolIdentifier = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PoolIdentifier = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PoolIdentifier = types.StringValue(string(jsonBytes))
        } else {
            data.PoolIdentifier = types.StringNull()
        }
    } else if arr, ok := item["poolIdentifier"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PoolIdentifier = types.StringValue(string(jsonBytes))
        } else {
            data.PoolIdentifier = types.StringNull()
        }
    } else if val, ok := item["poolIdentifier"].(string); ok {
        data.PoolIdentifier = types.StringValue(val)
    } else {
        data.PoolIdentifier = types.StringNull()
    }
    if obj, ok := item["reportedName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportedName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ReportedName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ReportedName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ReportedName = types.StringValue(string(jsonBytes))
        } else {
            data.ReportedName = types.StringNull()
        }
    } else if arr, ok := item["reportedName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ReportedName = types.StringValue(string(jsonBytes))
        } else {
            data.ReportedName = types.StringNull()
        }
    } else if val, ok := item["reportedName"].(string); ok {
        data.ReportedName = types.StringValue(val)
    } else {
        data.ReportedName = types.StringNull()
    }
    if obj, ok := item["xenOrchestraName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.XenOrchestraName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.XenOrchestraName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.XenOrchestraName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.XenOrchestraName = types.StringValue(string(jsonBytes))
        } else {
            data.XenOrchestraName = types.StringNull()
        }
    } else if arr, ok := item["xenOrchestraName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.XenOrchestraName = types.StringValue(string(jsonBytes))
        } else {
            data.XenOrchestraName = types.StringNull()
        }
    } else if val, ok := item["xenOrchestraName"].(string); ok {
        data.XenOrchestraName = types.StringValue(val)
    } else {
        data.XenOrchestraName = types.StringNull()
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
    if obj, ok := item["xcpNgConnectionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.XcpNgConnectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.XcpNgConnectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.XcpNgConnectionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.XcpNgConnectionId = types.StringValue(string(jsonBytes))
        } else {
            data.XcpNgConnectionId = types.StringNull()
        }
    } else if arr, ok := item["xcpNgConnectionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.XcpNgConnectionId = types.StringValue(string(jsonBytes))
        } else {
            data.XcpNgConnectionId = types.StringNull()
        }
    } else if val, ok := item["xcpNgConnectionId"].(string); ok {
        data.XcpNgConnectionId = types.StringValue(val)
    } else {
        data.XcpNgConnectionId = types.StringNull()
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
    if obj, ok := item["agentLastSeenAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AgentLastSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AgentLastSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AgentLastSeenAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AgentLastSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.AgentLastSeenAt = types.StringNull()
        }
    } else if arr, ok := item["agentLastSeenAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AgentLastSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.AgentLastSeenAt = types.StringNull()
        }
    } else if val, ok := item["agentLastSeenAt"].(string); ok {
        data.AgentLastSeenAt = types.StringValue(val)
    } else {
        data.AgentLastSeenAt = types.StringNull()
    }
    data.HostCount = NumberFromAPI(data.HostCount, item["hostCount"])
    data.RunningHostCount = NumberFromAPI(data.RunningHostCount, item["runningHostCount"])
    data.DisabledHostCount = NumberFromAPI(data.DisabledHostCount, item["disabledHostCount"])
    data.VmCount = NumberFromAPI(data.VmCount, item["vmCount"])
    data.RunningVmCount = NumberFromAPI(data.RunningVmCount, item["runningVmCount"])
    data.StorageRepositoryCount = NumberFromAPI(data.StorageRepositoryCount, item["storageRepositoryCount"])
    data.VdiCount = NumberFromAPI(data.VdiCount, item["vdiCount"])
    data.StorageCapacityBytes = NumberFromAPI(data.StorageCapacityBytes, item["storageCapacityBytes"])
    data.StorageUsedBytes = NumberFromAPI(data.StorageUsedBytes, item["storageUsedBytes"])
    if val, ok := item["isHaEnabled"].(bool); ok {
        data.IsHaEnabled = types.BoolValue(val)
    } else {
        data.IsHaEnabled = types.BoolNull()
    }
    data.HaHostFailuresToTolerate = NumberFromAPI(data.HaHostFailuresToTolerate, item["haHostFailuresToTolerate"])
    data.HaPlanExistsFor = NumberFromAPI(data.HaPlanExistsFor, item["haPlanExistsFor"])
    if val, ok := item["isHaOvercommitted"].(bool); ok {
        data.IsHaOvercommitted = types.BoolValue(val)
    } else {
        data.IsHaOvercommitted = types.BoolNull()
    }
    if obj, ok := item["masterHostExternalId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MasterHostExternalId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MasterHostExternalId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MasterHostExternalId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MasterHostExternalId = types.StringValue(string(jsonBytes))
        } else {
            data.MasterHostExternalId = types.StringNull()
        }
    } else if arr, ok := item["masterHostExternalId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MasterHostExternalId = types.StringValue(string(jsonBytes))
        } else {
            data.MasterHostExternalId = types.StringNull()
        }
    } else if val, ok := item["masterHostExternalId"].(string); ok {
        data.MasterHostExternalId = types.StringValue(val)
    } else {
        data.MasterHostExternalId = types.StringNull()
    }
    if obj, ok := item["eventsReadAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EventsReadAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EventsReadAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EventsReadAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EventsReadAt = types.StringValue(string(jsonBytes))
        } else {
            data.EventsReadAt = types.StringNull()
        }
    } else if arr, ok := item["eventsReadAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EventsReadAt = types.StringValue(string(jsonBytes))
        } else {
            data.EventsReadAt = types.StringNull()
        }
    } else if val, ok := item["eventsReadAt"].(string); ok {
        data.EventsReadAt = types.StringValue(val)
    } else {
        data.EventsReadAt = types.StringNull()
    }
    if obj, ok := item["backupsReadAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BackupsReadAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BackupsReadAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BackupsReadAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BackupsReadAt = types.StringValue(string(jsonBytes))
        } else {
            data.BackupsReadAt = types.StringNull()
        }
    } else if arr, ok := item["backupsReadAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BackupsReadAt = types.StringValue(string(jsonBytes))
        } else {
            data.BackupsReadAt = types.StringNull()
        }
    } else if val, ok := item["backupsReadAt"].(string); ok {
        data.BackupsReadAt = types.StringValue(val)
    } else {
        data.BackupsReadAt = types.StringNull()
    }
    if obj, ok := item["patchesCheckedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PatchesCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PatchesCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PatchesCheckedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PatchesCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.PatchesCheckedAt = types.StringNull()
        }
    } else if arr, ok := item["patchesCheckedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PatchesCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.PatchesCheckedAt = types.StringNull()
        }
    } else if val, ok := item["patchesCheckedAt"].(string); ok {
        data.PatchesCheckedAt = types.StringValue(val)
    } else {
        data.PatchesCheckedAt = types.StringNull()
    }
    if obj, ok := item["eventReadStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EventReadStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EventReadStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EventReadStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EventReadStatus = types.StringValue(string(jsonBytes))
        } else {
            data.EventReadStatus = types.StringNull()
        }
    } else if arr, ok := item["eventReadStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EventReadStatus = types.StringValue(string(jsonBytes))
        } else {
            data.EventReadStatus = types.StringNull()
        }
    } else if val, ok := item["eventReadStatus"].(string); ok {
        data.EventReadStatus = types.StringValue(val)
    } else {
        data.EventReadStatus = types.StringNull()
    }
    if obj, ok := item["backupJobs"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BackupJobs = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BackupJobs = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BackupJobs = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BackupJobs = types.StringValue(string(jsonBytes))
        } else {
            data.BackupJobs = types.StringNull()
        }
    } else if arr, ok := item["backupJobs"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BackupJobs = types.StringValue(string(jsonBytes))
        } else {
            data.BackupJobs = types.StringNull()
        }
    } else if val, ok := item["backupJobs"].(string); ok {
        data.BackupJobs = types.StringValue(val)
    } else {
        data.BackupJobs = types.StringNull()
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

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
