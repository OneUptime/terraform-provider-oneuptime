package shard11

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
var _ datasource.DataSource = &AlertGroupingRuleDataSource{}

func NewAlertGroupingRuleDataSource() datasource.DataSource {
    return &AlertGroupingRuleDataSource{}
}

// AlertGroupingRuleDataSource defines the data source implementation.
type AlertGroupingRuleDataSource struct {
    client *Client
}

// AlertGroupingRuleDataSourceModel describes the data source data model.
type AlertGroupingRuleDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    AlertDescriptionPattern types.String `tfsdk:"alert_description_pattern"`
    AlertLabels types.Set `tfsdk:"alert_labels"`
    AlertSeverities types.Set `tfsdk:"alert_severities"`
    AlertTitlePattern types.String `tfsdk:"alert_title_pattern"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    Criteria types.String `tfsdk:"criteria"`
    DefaultAssignToTeamId types.String `tfsdk:"default_assign_to_team_id"`
    DefaultAssignToUserId types.String `tfsdk:"default_assign_to_user_id"`
    Description types.String `tfsdk:"description"`
    EmptiedLimits types.String `tfsdk:"emptied_limits"`
    EnableFlappingDetection types.Bool `tfsdk:"enable_flapping_detection"`
    EnableInactivityTimeout types.Bool `tfsdk:"enable_inactivity_timeout"`
    EnableMinimumAlertCount types.Bool `tfsdk:"enable_minimum_alert_count"`
    EnableReopenWindow types.Bool `tfsdk:"enable_reopen_window"`
    EnableResolveDelay types.Bool `tfsdk:"enable_resolve_delay"`
    EnableTimeWindow types.Bool `tfsdk:"enable_time_window"`
    EpisodeDescriptionTemplate types.String `tfsdk:"episode_description_template"`
    EpisodeLabels types.Set `tfsdk:"episode_labels"`
    EpisodeOwnerTeams types.Set `tfsdk:"episode_owner_teams"`
    EpisodeOwnerUsers types.Set `tfsdk:"episode_owner_users"`
    EpisodeTitleTemplate types.String `tfsdk:"episode_title_template"`
    FlappingAlertCountThreshold types.Number `tfsdk:"flapping_alert_count_threshold"`
    FlappingCooldownMinutes types.Number `tfsdk:"flapping_cooldown_minutes"`
    FlappingWindowMinutes types.Number `tfsdk:"flapping_window_minutes"`
    GroupByAffectedResource types.Bool `tfsdk:"group_by_affected_resource"`
    GroupByAlertLabels types.Bool `tfsdk:"group_by_alert_labels"`
    GroupByAlertTitle types.Bool `tfsdk:"group_by_alert_title"`
    GroupByConnectedServices types.Bool `tfsdk:"group_by_connected_services"`
    GroupByFields types.String `tfsdk:"group_by_fields"`
    GroupByMonitor types.Bool `tfsdk:"group_by_monitor"`
    GroupByMonitorLabels types.Bool `tfsdk:"group_by_monitor_labels"`
    GroupBySeriesFingerprint types.Bool `tfsdk:"group_by_series_fingerprint"`
    GroupBySeverity types.Bool `tfsdk:"group_by_severity"`
    InactivityTimeoutMinutes types.Number `tfsdk:"inactivity_timeout_minutes"`
    IsEnabled types.Bool `tfsdk:"is_enabled"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    MatchCriteria types.String `tfsdk:"match_criteria"`
    MinimumAlertCount types.Number `tfsdk:"minimum_alert_count"`
    MonitorDescriptionPattern types.String `tfsdk:"monitor_description_pattern"`
    MonitorLabels types.Set `tfsdk:"monitor_labels"`
    MonitorNamePattern types.String `tfsdk:"monitor_name_pattern"`
    MonitorType types.String `tfsdk:"monitor_type"`
    Monitors types.Set `tfsdk:"monitors"`
    Name types.String `tfsdk:"name"`
    OnCallDutyPolicies types.Set `tfsdk:"on_call_duty_policies"`
    Priority types.Number `tfsdk:"priority"`
    ProjectId types.String `tfsdk:"project_id"`
    ReopenWindowMinutes types.Number `tfsdk:"reopen_window_minutes"`
    ResolveDelayMinutes types.Number `tfsdk:"resolve_delay_minutes"`
    SuppressAlertNotifications types.Bool `tfsdk:"suppress_alert_notifications"`
    TimeWindowMinutes types.Number `tfsdk:"time_window_minutes"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    DefaultAssignToUserEmail types.String `tfsdk:"default_assign_to_user_email"`
}

func (d *AlertGroupingRuleDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_alert_grouping_rule"
}

func (d *AlertGroupingRuleDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Configure rules for automatically grouping related alerts into episodes Look up an existing alert grouping rule by `id`, or by any of its other arguments (`name`, `alert_description_pattern`, `alert_title_pattern`, ...): each one set must match, and exactly one alert grouping rule may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "alert_description_pattern": schema.StringAttribute{
                MarkdownDescription: "Regular expression pattern to match alert descriptions. Leave empty to match any description. A rule that has criteria goes by them until a setting like this one is written: see criteria.",
                Optional: true,
                Computed: true,
            },
            "alert_labels": schema.SetAttribute{
                MarkdownDescription: "Only group alerts that have at least one of these labels. Leave empty to match alerts regardless of alert labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "alert_severities": schema.SetAttribute{
                MarkdownDescription: "Only group alerts with these severities. Leave empty to match alerts of any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_alert_severity` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "alert_title_pattern": schema.StringAttribute{
                MarkdownDescription: "Regular expression pattern to match alert titles. Leave empty to match any title. Example: 'CPU.*high' matches titles containing 'CPU' followed by 'high'. A rule that has criteria goes by them until a setting like this one is written: see criteria.",
                Optional: true,
                Computed: true,
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                Computed: true,
            },
            "created_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.",
                Optional: true,
                Computed: true,
            },
            "created_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.",
                Optional: true,
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "criteria": schema.StringAttribute{
                MarkdownDescription: "The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "default_assign_to_team_id": schema.StringAttribute{
                MarkdownDescription: "ID of defaultAssignToTeam. Kept for API compatibility: OneUptime does not show it anywhere. To make a team responsible for the episodes this rule opens, use episodeOwnerTeams. The ID of a `oneuptime_team`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_team"),
            },
            "default_assign_to_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of defaultAssignToUser. Kept for API compatibility: OneUptime does not show it anywhere. To make someone responsible for the episodes this rule opens, use episodeOwnerUsers. The ID of a `oneuptime_user` (see the data source). Or look them up by email address, in `default_assign_to_user_email`.",
                Optional: true,
                Computed: true,
                Validators: PersonIDValidators("default_assign_to_user_email", false),
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Description of this alert grouping rule.",
                Optional: true,
                Computed: true,
            },
            "emptied_limits": schema.StringAttribute{
                MarkdownDescription: "The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "enable_flapping_detection": schema.BoolAttribute{
                MarkdownDescription: "Detect repeated alert and recovery cycles on an episode, mark it as Flapping, dampen repeat notifications, and hold resolution until stable.",
                Optional: true,
                Computed: true,
            },
            "enable_inactivity_timeout": schema.BoolAttribute{
                MarkdownDescription: "Enable auto-resolving episodes after a period of inactivity. Helps automatically close episodes when no new alerts arrive.",
                Optional: true,
                Computed: true,
            },
            "enable_minimum_alert_count": schema.BoolAttribute{
                MarkdownDescription: "Wait for more alerts before opening an episode. When enabled, a matching alert with no open episode to join stays on its own until Minimum Alert Count matching alerts of the same group are ongoing - and, with the time window enabled, arrived within it of each other. The episode then opens with all of them. Until then, each alert runs only its own on-call policies. When disabled, the first matching alert opens an episode.",
                Optional: true,
                Computed: true,
            },
            "enable_reopen_window": schema.BoolAttribute{
                MarkdownDescription: "Enable reopening recently resolved episodes instead of creating new ones. Useful when related issues recur shortly after resolution.",
                Optional: true,
                Computed: true,
            },
            "enable_resolve_delay": schema.BoolAttribute{
                MarkdownDescription: "Enable grace period before auto-resolving episode after all alerts resolve. Helps prevent rapid state changes during alert flapping.",
                Optional: true,
                Computed: true,
            },
            "enable_time_window": schema.BoolAttribute{
                MarkdownDescription: "Enable time-based grouping. When enabled, alerts are grouped within the specified time window. When disabled, all matching alerts are grouped into a single ongoing episode regardless of time.",
                Optional: true,
                Computed: true,
            },
            "episode_description_template": schema.StringAttribute{
                MarkdownDescription: "Template for generating episode descriptions. Supports placeholders like {{alertSeverity}}, {{monitorName}}, {{alertTitle}}, {{alertDescription}}.",
                Optional: true,
                Computed: true,
            },
            "episode_labels": schema.SetAttribute{
                MarkdownDescription: "Labels to automatically apply to episodes created by this rule. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "episode_owner_teams": schema.SetAttribute{
                MarkdownDescription: "Teams added as owners of every episode this rule opens, and notified like any owner. Each must be a team of the project. IDs of `oneuptime_team` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "episode_owner_users": schema.SetAttribute{
                MarkdownDescription: "Users added as owners of every episode this rule opens, and notified like any owner. Each must be a member of the project. IDs of `oneuptime_user` records.",
                Computed: true,
                ElementType: types.StringType,
            },
            "episode_title_template": schema.StringAttribute{
                MarkdownDescription: "Template for generating episode titles. Supports placeholders like {{alertSeverity}}, {{monitorName}}, {{alertTitle}}, {{alertDescription}}.",
                Optional: true,
                Computed: true,
            },
            "flapping_alert_count_threshold": schema.NumberAttribute{
                MarkdownDescription: "Number of alerts added to an episode within the flapping window before marking the episode as Flapping (2 to 100).",
                Optional: true,
                Computed: true,
            },
            "flapping_cooldown_minutes": schema.NumberAttribute{
                MarkdownDescription: "How long all alerts in a flapping episode must stay resolved before the episode clears its Flapping status and auto-resolves.",
                Optional: true,
                Computed: true,
            },
            "flapping_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Rolling time window in minutes to count repeated alerts when detecting flapping.",
                Optional: true,
                Computed: true,
            },
            "group_by_affected_resource": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts affecting the same resources (such as a network device, host, cluster or service) are grouped into the same episode, even when raised by different monitors. Alerts with no affected resources are grouped by monitor.",
                Optional: true,
                Computed: true,
            },
            "group_by_alert_labels": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts with different sets of labels will be grouped into separate episodes (exact set match). When disabled, alert labels are ignored for grouping.",
                Optional: true,
                Computed: true,
            },
            "group_by_alert_title": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts with different titles will be grouped into separate episodes. When disabled, alerts with any title can be grouped together.",
                Optional: true,
                Computed: true,
            },
            "group_by_connected_services": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts on services that call each other on the Service Map are grouped into the same episode, and alerts on unconnected services into separate ones. Alerts on no service are grouped by monitor.",
                Optional: true,
                Computed: true,
            },
            "group_by_fields": schema.StringAttribute{
                MarkdownDescription: "Kept for API compatibility: OneUptime does not read it, so it does not change how alerts are grouped. To choose that, use the Group By settings, such as groupByMonitor and groupBySeverity. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "group_by_monitor": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts from different monitors will be grouped into separate episodes. When disabled, alerts from any monitor can be grouped together.",
                Optional: true,
                Computed: true,
            },
            "group_by_monitor_labels": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts whose monitors have different sets of labels will be grouped into separate episodes (exact set match). When disabled, monitor labels are ignored for grouping.",
                Optional: true,
                Computed: true,
            },
            "group_by_series_fingerprint": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts from different series or sub-resources on the same monitor (such as different switch ports, disks, pods, or webhook keys) go into separate episodes.",
                Optional: true,
                Computed: true,
            },
            "group_by_severity": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts with different severities will be grouped into separate episodes. When disabled, alerts of any severity can be grouped together.",
                Optional: true,
                Computed: true,
            },
            "inactivity_timeout_minutes": schema.NumberAttribute{
                MarkdownDescription: "Time in minutes after which an inactive episode will be auto-resolved.",
                Optional: true,
                Computed: true,
            },
            "is_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether this rule is enabled.",
                Optional: true,
                Computed: true,
            },
            "last_modified_at": schema.StringAttribute{
                MarkdownDescription: "When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.",
                Computed: true,
            },
            "last_modified_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "match_criteria": schema.StringAttribute{
                MarkdownDescription: "Kept for API compatibility: OneUptime does not read it, so it does not change which alerts this rule matches. To choose them, use criteria, or single settings such as monitors and alertTitlePattern. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "minimum_alert_count": schema.NumberAttribute{
                MarkdownDescription: "How many matching alerts of the same group must be ongoing before the rule opens an episode for them, while Enable Minimum Alert Count is on. A whole number from 1 to 100; 1 opens an episode for the first matching alert.",
                Optional: true,
                Computed: true,
            },
            "monitor_description_pattern": schema.StringAttribute{
                MarkdownDescription: "Regular expression pattern to match monitor descriptions. Leave empty to match any monitor description. A rule that has criteria goes by them until a setting like this one is written: see criteria.",
                Optional: true,
                Computed: true,
            },
            "monitor_labels": schema.SetAttribute{
                MarkdownDescription: "Only group alerts from monitors that have at least one of these labels. Leave empty to match alerts regardless of monitor labels. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "monitor_name_pattern": schema.StringAttribute{
                MarkdownDescription: "Regular expression pattern to match monitor names. Leave empty to match any monitor name. Example: 'prod-.*' matches monitors starting with 'prod-'. A rule that has criteria goes by them until a setting like this one is written: see criteria.",
                Optional: true,
                Computed: true,
            },
            "monitor_type": schema.StringAttribute{
                MarkdownDescription: "Only match alerts from monitors of this type (for example, Network Device or Ping). Leave empty to match alerts from any monitor type. A rule that has criteria goes by them until a setting like this one is written: see criteria.",
                Optional: true,
                Computed: true,
            },
            "monitors": schema.SetAttribute{
                MarkdownDescription: "Only group alerts from these monitors. Leave empty to match alerts from any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Name of this alert grouping rule.",
                Optional: true,
                Computed: true,
            },
            "on_call_duty_policies": schema.SetAttribute{
                MarkdownDescription: "List of on-call policies to execute for episodes created by this rule. IDs of `oneuptime_on_call_policy` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "priority": schema.NumberAttribute{
                MarkdownDescription: "Where this rule sits in the list. Rules are evaluated from the top of the list down, lowest number first. A new rule is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them.",
                Optional: true,
                Computed: true,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "reopen_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Time window in minutes to reopen a recently resolved episode instead of creating a new one.",
                Optional: true,
                Computed: true,
            },
            "resolve_delay_minutes": schema.NumberAttribute{
                MarkdownDescription: "Grace period in minutes before auto-resolving an episode after all alerts are resolved.",
                Optional: true,
                Computed: true,
            },
            "suppress_alert_notifications": schema.BoolAttribute{
                MarkdownDescription: "When enabled, alerts grouped by this rule skip their own on-call policies, owner creation emails, and workspace chat posts so your team is notified on the episode instead of on every duplicate alert.",
                Optional: true,
                Computed: true,
            },
            "time_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Rolling time window in minutes. Alerts are grouped if they arrive within this gap from the last alert.",
                Optional: true,
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "default_assign_to_user_email": schema.StringAttribute{
                MarkdownDescription: "Look it up by the email address of the person in `default_assign_to_user_id`, instead of their ID: someone in this project, or invited to it. Give one of the two.",
                Optional: true,
                Computed: true,
                Validators: PersonEmailValidators(),
            },
        },
    }
}

func (d *AlertGroupingRuleDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *AlertGroupingRuleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data AlertGroupingRuleDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.AlertDescriptionPattern.IsNull() && !data.AlertDescriptionPattern.IsUnknown() {
        filters["alertDescriptionPattern"] = data.AlertDescriptionPattern.ValueString()
        filterNames = append(filterNames, "alert_description_pattern = "+fmt.Sprintf("%q", data.AlertDescriptionPattern.ValueString()))
    }
    if !data.AlertTitlePattern.IsNull() && !data.AlertTitlePattern.IsUnknown() {
        filters["alertTitlePattern"] = data.AlertTitlePattern.ValueString()
        filterNames = append(filterNames, "alert_title_pattern = "+fmt.Sprintf("%q", data.AlertTitlePattern.ValueString()))
    }
    if !data.CreatedByActorId.IsNull() && !data.CreatedByActorId.IsUnknown() {
        filters["createdByActorId"] = data.CreatedByActorId.ValueString()
        filterNames = append(filterNames, "created_by_actor_id = "+fmt.Sprintf("%q", data.CreatedByActorId.ValueString()))
    }
    if !data.CreatedByActorType.IsNull() && !data.CreatedByActorType.IsUnknown() {
        filters["createdByActorType"] = data.CreatedByActorType.ValueString()
        filterNames = append(filterNames, "created_by_actor_type = "+fmt.Sprintf("%q", data.CreatedByActorType.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }
    if !data.DefaultAssignToTeamId.IsNull() && !data.DefaultAssignToTeamId.IsUnknown() {
        filters["defaultAssignToTeamId"] = data.DefaultAssignToTeamId.ValueString()
        filterNames = append(filterNames, "default_assign_to_team_id = "+fmt.Sprintf("%q", data.DefaultAssignToTeamId.ValueString()))
    }
    if !data.DefaultAssignToUserId.IsNull() && !data.DefaultAssignToUserId.IsUnknown() {
        filters["defaultAssignToUserId"] = data.DefaultAssignToUserId.ValueString()
        filterNames = append(filterNames, "default_assign_to_user_id = "+fmt.Sprintf("%q", data.DefaultAssignToUserId.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.EnableFlappingDetection.IsNull() && !data.EnableFlappingDetection.IsUnknown() {
        filters["enableFlappingDetection"] = data.EnableFlappingDetection.ValueBool()
        filterNames = append(filterNames, "enable_flapping_detection = "+fmt.Sprintf("%t", data.EnableFlappingDetection.ValueBool()))
    }
    if !data.EnableInactivityTimeout.IsNull() && !data.EnableInactivityTimeout.IsUnknown() {
        filters["enableInactivityTimeout"] = data.EnableInactivityTimeout.ValueBool()
        filterNames = append(filterNames, "enable_inactivity_timeout = "+fmt.Sprintf("%t", data.EnableInactivityTimeout.ValueBool()))
    }
    if !data.EnableMinimumAlertCount.IsNull() && !data.EnableMinimumAlertCount.IsUnknown() {
        filters["enableMinimumAlertCount"] = data.EnableMinimumAlertCount.ValueBool()
        filterNames = append(filterNames, "enable_minimum_alert_count = "+fmt.Sprintf("%t", data.EnableMinimumAlertCount.ValueBool()))
    }
    if !data.EnableReopenWindow.IsNull() && !data.EnableReopenWindow.IsUnknown() {
        filters["enableReopenWindow"] = data.EnableReopenWindow.ValueBool()
        filterNames = append(filterNames, "enable_reopen_window = "+fmt.Sprintf("%t", data.EnableReopenWindow.ValueBool()))
    }
    if !data.EnableResolveDelay.IsNull() && !data.EnableResolveDelay.IsUnknown() {
        filters["enableResolveDelay"] = data.EnableResolveDelay.ValueBool()
        filterNames = append(filterNames, "enable_resolve_delay = "+fmt.Sprintf("%t", data.EnableResolveDelay.ValueBool()))
    }
    if !data.EnableTimeWindow.IsNull() && !data.EnableTimeWindow.IsUnknown() {
        filters["enableTimeWindow"] = data.EnableTimeWindow.ValueBool()
        filterNames = append(filterNames, "enable_time_window = "+fmt.Sprintf("%t", data.EnableTimeWindow.ValueBool()))
    }
    if !data.EpisodeDescriptionTemplate.IsNull() && !data.EpisodeDescriptionTemplate.IsUnknown() {
        filters["episodeDescriptionTemplate"] = data.EpisodeDescriptionTemplate.ValueString()
        filterNames = append(filterNames, "episode_description_template = "+fmt.Sprintf("%q", data.EpisodeDescriptionTemplate.ValueString()))
    }
    if !data.EpisodeTitleTemplate.IsNull() && !data.EpisodeTitleTemplate.IsUnknown() {
        filters["episodeTitleTemplate"] = data.EpisodeTitleTemplate.ValueString()
        filterNames = append(filterNames, "episode_title_template = "+fmt.Sprintf("%q", data.EpisodeTitleTemplate.ValueString()))
    }
    if !data.FlappingAlertCountThreshold.IsNull() && !data.FlappingAlertCountThreshold.IsUnknown() {
        filters["flappingAlertCountThreshold"] = LookupNumber(data.FlappingAlertCountThreshold)
        filterNames = append(filterNames, "flapping_alert_count_threshold = "+data.FlappingAlertCountThreshold.ValueBigFloat().String())
    }
    if !data.FlappingCooldownMinutes.IsNull() && !data.FlappingCooldownMinutes.IsUnknown() {
        filters["flappingCooldownMinutes"] = LookupNumber(data.FlappingCooldownMinutes)
        filterNames = append(filterNames, "flapping_cooldown_minutes = "+data.FlappingCooldownMinutes.ValueBigFloat().String())
    }
    if !data.FlappingWindowMinutes.IsNull() && !data.FlappingWindowMinutes.IsUnknown() {
        filters["flappingWindowMinutes"] = LookupNumber(data.FlappingWindowMinutes)
        filterNames = append(filterNames, "flapping_window_minutes = "+data.FlappingWindowMinutes.ValueBigFloat().String())
    }
    if !data.GroupByAffectedResource.IsNull() && !data.GroupByAffectedResource.IsUnknown() {
        filters["groupByAffectedResource"] = data.GroupByAffectedResource.ValueBool()
        filterNames = append(filterNames, "group_by_affected_resource = "+fmt.Sprintf("%t", data.GroupByAffectedResource.ValueBool()))
    }
    if !data.GroupByAlertLabels.IsNull() && !data.GroupByAlertLabels.IsUnknown() {
        filters["groupByAlertLabels"] = data.GroupByAlertLabels.ValueBool()
        filterNames = append(filterNames, "group_by_alert_labels = "+fmt.Sprintf("%t", data.GroupByAlertLabels.ValueBool()))
    }
    if !data.GroupByAlertTitle.IsNull() && !data.GroupByAlertTitle.IsUnknown() {
        filters["groupByAlertTitle"] = data.GroupByAlertTitle.ValueBool()
        filterNames = append(filterNames, "group_by_alert_title = "+fmt.Sprintf("%t", data.GroupByAlertTitle.ValueBool()))
    }
    if !data.GroupByConnectedServices.IsNull() && !data.GroupByConnectedServices.IsUnknown() {
        filters["groupByConnectedServices"] = data.GroupByConnectedServices.ValueBool()
        filterNames = append(filterNames, "group_by_connected_services = "+fmt.Sprintf("%t", data.GroupByConnectedServices.ValueBool()))
    }
    if !data.GroupByMonitor.IsNull() && !data.GroupByMonitor.IsUnknown() {
        filters["groupByMonitor"] = data.GroupByMonitor.ValueBool()
        filterNames = append(filterNames, "group_by_monitor = "+fmt.Sprintf("%t", data.GroupByMonitor.ValueBool()))
    }
    if !data.GroupByMonitorLabels.IsNull() && !data.GroupByMonitorLabels.IsUnknown() {
        filters["groupByMonitorLabels"] = data.GroupByMonitorLabels.ValueBool()
        filterNames = append(filterNames, "group_by_monitor_labels = "+fmt.Sprintf("%t", data.GroupByMonitorLabels.ValueBool()))
    }
    if !data.GroupBySeriesFingerprint.IsNull() && !data.GroupBySeriesFingerprint.IsUnknown() {
        filters["groupBySeriesFingerprint"] = data.GroupBySeriesFingerprint.ValueBool()
        filterNames = append(filterNames, "group_by_series_fingerprint = "+fmt.Sprintf("%t", data.GroupBySeriesFingerprint.ValueBool()))
    }
    if !data.GroupBySeverity.IsNull() && !data.GroupBySeverity.IsUnknown() {
        filters["groupBySeverity"] = data.GroupBySeverity.ValueBool()
        filterNames = append(filterNames, "group_by_severity = "+fmt.Sprintf("%t", data.GroupBySeverity.ValueBool()))
    }
    if !data.InactivityTimeoutMinutes.IsNull() && !data.InactivityTimeoutMinutes.IsUnknown() {
        filters["inactivityTimeoutMinutes"] = LookupNumber(data.InactivityTimeoutMinutes)
        filterNames = append(filterNames, "inactivity_timeout_minutes = "+data.InactivityTimeoutMinutes.ValueBigFloat().String())
    }
    if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
        filters["isEnabled"] = data.IsEnabled.ValueBool()
        filterNames = append(filterNames, "is_enabled = "+fmt.Sprintf("%t", data.IsEnabled.ValueBool()))
    }
    if !data.LastModifiedByActorId.IsNull() && !data.LastModifiedByActorId.IsUnknown() {
        filters["lastModifiedByActorId"] = data.LastModifiedByActorId.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_id = "+fmt.Sprintf("%q", data.LastModifiedByActorId.ValueString()))
    }
    if !data.LastModifiedByActorType.IsNull() && !data.LastModifiedByActorType.IsUnknown() {
        filters["lastModifiedByActorType"] = data.LastModifiedByActorType.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_type = "+fmt.Sprintf("%q", data.LastModifiedByActorType.ValueString()))
    }
    if !data.LastModifiedByUserId.IsNull() && !data.LastModifiedByUserId.IsUnknown() {
        filters["lastModifiedByUserId"] = data.LastModifiedByUserId.ValueString()
        filterNames = append(filterNames, "last_modified_by_user_id = "+fmt.Sprintf("%q", data.LastModifiedByUserId.ValueString()))
    }
    if !data.MinimumAlertCount.IsNull() && !data.MinimumAlertCount.IsUnknown() {
        filters["minimumAlertCount"] = LookupNumber(data.MinimumAlertCount)
        filterNames = append(filterNames, "minimum_alert_count = "+data.MinimumAlertCount.ValueBigFloat().String())
    }
    if !data.MonitorDescriptionPattern.IsNull() && !data.MonitorDescriptionPattern.IsUnknown() {
        filters["monitorDescriptionPattern"] = data.MonitorDescriptionPattern.ValueString()
        filterNames = append(filterNames, "monitor_description_pattern = "+fmt.Sprintf("%q", data.MonitorDescriptionPattern.ValueString()))
    }
    if !data.MonitorNamePattern.IsNull() && !data.MonitorNamePattern.IsUnknown() {
        filters["monitorNamePattern"] = data.MonitorNamePattern.ValueString()
        filterNames = append(filterNames, "monitor_name_pattern = "+fmt.Sprintf("%q", data.MonitorNamePattern.ValueString()))
    }
    if !data.MonitorType.IsNull() && !data.MonitorType.IsUnknown() {
        filters["monitorType"] = data.MonitorType.ValueString()
        filterNames = append(filterNames, "monitor_type = "+fmt.Sprintf("%q", data.MonitorType.ValueString()))
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.Priority.IsNull() && !data.Priority.IsUnknown() {
        filters["priority"] = LookupNumber(data.Priority)
        filterNames = append(filterNames, "priority = "+data.Priority.ValueBigFloat().String())
    }
    if !data.ReopenWindowMinutes.IsNull() && !data.ReopenWindowMinutes.IsUnknown() {
        filters["reopenWindowMinutes"] = LookupNumber(data.ReopenWindowMinutes)
        filterNames = append(filterNames, "reopen_window_minutes = "+data.ReopenWindowMinutes.ValueBigFloat().String())
    }
    if !data.ResolveDelayMinutes.IsNull() && !data.ResolveDelayMinutes.IsUnknown() {
        filters["resolveDelayMinutes"] = LookupNumber(data.ResolveDelayMinutes)
        filterNames = append(filterNames, "resolve_delay_minutes = "+data.ResolveDelayMinutes.ValueBigFloat().String())
    }
    if !data.SuppressAlertNotifications.IsNull() && !data.SuppressAlertNotifications.IsUnknown() {
        filters["suppressAlertNotifications"] = data.SuppressAlertNotifications.ValueBool()
        filterNames = append(filterNames, "suppress_alert_notifications = "+fmt.Sprintf("%t", data.SuppressAlertNotifications.ValueBool()))
    }
    if !data.TimeWindowMinutes.IsNull() && !data.TimeWindowMinutes.IsUnknown() {
        filters["timeWindowMinutes"] = LookupNumber(data.TimeWindowMinutes)
        filterNames = append(filterNames, "time_window_minutes = "+data.TimeWindowMinutes.ValueBigFloat().String())
    }
    if !data.DefaultAssignToUserEmail.IsNull() && !data.DefaultAssignToUserEmail.IsUnknown() {
        personID, ok := PersonIDForLookup(ctx, d.client, data.DefaultAssignToUserEmail.ValueString(), "default_assign_to_user_email", &resp.Diagnostics)
        if !ok {
            return
        }
        filters["defaultAssignToUserId"] = personID
        filterNames = append(filterNames, "default_assign_to_user_email = "+fmt.Sprintf("%q", data.DefaultAssignToUserEmail.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the alert grouping rule up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the alert grouping rule up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "alertDescriptionPattern": true,
        "alertLabels": true,
        "alertSeverities": true,
        "alertTitlePattern": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "criteria": true,
        "defaultAssignToTeamId": true,
        "defaultAssignToUserId": true,
        "description": true,
        "emptiedLimits": true,
        "enableFlappingDetection": true,
        "enableInactivityTimeout": true,
        "enableMinimumAlertCount": true,
        "enableReopenWindow": true,
        "enableResolveDelay": true,
        "enableTimeWindow": true,
        "episodeDescriptionTemplate": true,
        "episodeLabels": true,
        "episodeOwnerTeams": true,
        "episodeOwnerUsers": true,
        "episodeTitleTemplate": true,
        "flappingAlertCountThreshold": true,
        "flappingCooldownMinutes": true,
        "flappingWindowMinutes": true,
        "groupByAffectedResource": true,
        "groupByAlertLabels": true,
        "groupByAlertTitle": true,
        "groupByConnectedServices": true,
        "groupByFields": true,
        "groupByMonitor": true,
        "groupByMonitorLabels": true,
        "groupBySeriesFingerprint": true,
        "groupBySeverity": true,
        "inactivityTimeoutMinutes": true,
        "isEnabled": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "matchCriteria": true,
        "minimumAlertCount": true,
        "monitorDescriptionPattern": true,
        "monitorLabels": true,
        "monitorNamePattern": true,
        "monitorType": true,
        "monitors": true,
        "name": true,
        "onCallDutyPolicies": true,
        "priority": true,
        "projectId": true,
        "reopenWindowMinutes": true,
        "resolveDelayMinutes": true,
        "suppressAlertNotifications": true,
        "timeWindowMinutes": true,
        "updatedAt": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/alert-grouping-rule/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read alert_grouping_rule, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No alert grouping rule found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read alert_grouping_rule: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/alert-grouping-rule/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list alert_grouping_rule, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list alert_grouping_rule: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No alert grouping rule matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one alert grouping rule matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for alert_grouping_rule.")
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
    if obj, ok := item["alertDescriptionPattern"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertDescriptionPattern = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertDescriptionPattern = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertDescriptionPattern = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertDescriptionPattern = types.StringValue(string(jsonBytes))
        } else {
            data.AlertDescriptionPattern = types.StringNull()
        }
    } else if arr, ok := item["alertDescriptionPattern"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertDescriptionPattern = types.StringValue(string(jsonBytes))
        } else {
            data.AlertDescriptionPattern = types.StringNull()
        }
    } else if val, ok := item["alertDescriptionPattern"].(string); ok {
        data.AlertDescriptionPattern = types.StringValue(val)
    } else {
        data.AlertDescriptionPattern = types.StringNull()
    }
    if val, ok := item["alertLabels"].([]interface{}); ok {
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
        data.AlertLabels = types.SetValueMust(types.StringType, setItems)
    } else {
        data.AlertLabels = types.SetNull(types.StringType)
    }
    if val, ok := item["alertSeverities"].([]interface{}); ok {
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
        data.AlertSeverities = types.SetValueMust(types.StringType, setItems)
    } else {
        data.AlertSeverities = types.SetNull(types.StringType)
    }
    if obj, ok := item["alertTitlePattern"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertTitlePattern = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertTitlePattern = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertTitlePattern = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertTitlePattern = types.StringValue(string(jsonBytes))
        } else {
            data.AlertTitlePattern = types.StringNull()
        }
    } else if arr, ok := item["alertTitlePattern"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertTitlePattern = types.StringValue(string(jsonBytes))
        } else {
            data.AlertTitlePattern = types.StringNull()
        }
    } else if val, ok := item["alertTitlePattern"].(string); ok {
        data.AlertTitlePattern = types.StringValue(val)
    } else {
        data.AlertTitlePattern = types.StringNull()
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
    if obj, ok := item["criteria"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Criteria = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Criteria = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Criteria = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Criteria = types.StringValue(string(jsonBytes))
        } else {
            data.Criteria = types.StringNull()
        }
    } else if arr, ok := item["criteria"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Criteria = types.StringValue(string(jsonBytes))
        } else {
            data.Criteria = types.StringNull()
        }
    } else if val, ok := item["criteria"].(string); ok {
        data.Criteria = types.StringValue(val)
    } else {
        data.Criteria = types.StringNull()
    }
    if obj, ok := item["defaultAssignToTeamId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultAssignToTeamId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DefaultAssignToTeamId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DefaultAssignToTeamId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DefaultAssignToTeamId = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultAssignToTeamId = types.StringNull()
        }
    } else if arr, ok := item["defaultAssignToTeamId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DefaultAssignToTeamId = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultAssignToTeamId = types.StringNull()
        }
    } else if val, ok := item["defaultAssignToTeamId"].(string); ok {
        data.DefaultAssignToTeamId = types.StringValue(val)
    } else {
        data.DefaultAssignToTeamId = types.StringNull()
    }
    if obj, ok := item["defaultAssignToUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultAssignToUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DefaultAssignToUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DefaultAssignToUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DefaultAssignToUserId = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultAssignToUserId = types.StringNull()
        }
    } else if arr, ok := item["defaultAssignToUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DefaultAssignToUserId = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultAssignToUserId = types.StringNull()
        }
    } else if val, ok := item["defaultAssignToUserId"].(string); ok {
        data.DefaultAssignToUserId = types.StringValue(val)
    } else {
        data.DefaultAssignToUserId = types.StringNull()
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
    if obj, ok := item["emptiedLimits"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EmptiedLimits = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EmptiedLimits = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EmptiedLimits = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EmptiedLimits = types.StringValue(string(jsonBytes))
        } else {
            data.EmptiedLimits = types.StringNull()
        }
    } else if arr, ok := item["emptiedLimits"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EmptiedLimits = types.StringValue(string(jsonBytes))
        } else {
            data.EmptiedLimits = types.StringNull()
        }
    } else if val, ok := item["emptiedLimits"].(string); ok {
        data.EmptiedLimits = types.StringValue(val)
    } else {
        data.EmptiedLimits = types.StringNull()
    }
    if val, ok := item["enableFlappingDetection"].(bool); ok {
        data.EnableFlappingDetection = types.BoolValue(val)
    } else {
        data.EnableFlappingDetection = types.BoolNull()
    }
    if val, ok := item["enableInactivityTimeout"].(bool); ok {
        data.EnableInactivityTimeout = types.BoolValue(val)
    } else {
        data.EnableInactivityTimeout = types.BoolNull()
    }
    if val, ok := item["enableMinimumAlertCount"].(bool); ok {
        data.EnableMinimumAlertCount = types.BoolValue(val)
    } else {
        data.EnableMinimumAlertCount = types.BoolNull()
    }
    if val, ok := item["enableReopenWindow"].(bool); ok {
        data.EnableReopenWindow = types.BoolValue(val)
    } else {
        data.EnableReopenWindow = types.BoolNull()
    }
    if val, ok := item["enableResolveDelay"].(bool); ok {
        data.EnableResolveDelay = types.BoolValue(val)
    } else {
        data.EnableResolveDelay = types.BoolNull()
    }
    if val, ok := item["enableTimeWindow"].(bool); ok {
        data.EnableTimeWindow = types.BoolValue(val)
    } else {
        data.EnableTimeWindow = types.BoolNull()
    }
    if obj, ok := item["episodeDescriptionTemplate"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EpisodeDescriptionTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EpisodeDescriptionTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EpisodeDescriptionTemplate = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EpisodeDescriptionTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.EpisodeDescriptionTemplate = types.StringNull()
        }
    } else if arr, ok := item["episodeDescriptionTemplate"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EpisodeDescriptionTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.EpisodeDescriptionTemplate = types.StringNull()
        }
    } else if val, ok := item["episodeDescriptionTemplate"].(string); ok {
        data.EpisodeDescriptionTemplate = types.StringValue(val)
    } else {
        data.EpisodeDescriptionTemplate = types.StringNull()
    }
    if val, ok := item["episodeLabels"].([]interface{}); ok {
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
        data.EpisodeLabels = types.SetValueMust(types.StringType, setItems)
    } else {
        data.EpisodeLabels = types.SetNull(types.StringType)
    }
    if val, ok := item["episodeOwnerTeams"].([]interface{}); ok {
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
        data.EpisodeOwnerTeams = types.SetValueMust(types.StringType, setItems)
    } else {
        data.EpisodeOwnerTeams = types.SetNull(types.StringType)
    }
    if val, ok := item["episodeOwnerUsers"].([]interface{}); ok {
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
        data.EpisodeOwnerUsers = types.SetValueMust(types.StringType, setItems)
    } else {
        data.EpisodeOwnerUsers = types.SetNull(types.StringType)
    }
    if obj, ok := item["episodeTitleTemplate"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EpisodeTitleTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EpisodeTitleTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EpisodeTitleTemplate = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EpisodeTitleTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.EpisodeTitleTemplate = types.StringNull()
        }
    } else if arr, ok := item["episodeTitleTemplate"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EpisodeTitleTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.EpisodeTitleTemplate = types.StringNull()
        }
    } else if val, ok := item["episodeTitleTemplate"].(string); ok {
        data.EpisodeTitleTemplate = types.StringValue(val)
    } else {
        data.EpisodeTitleTemplate = types.StringNull()
    }
    data.FlappingAlertCountThreshold = NumberFromAPI(data.FlappingAlertCountThreshold, item["flappingAlertCountThreshold"])
    data.FlappingCooldownMinutes = NumberFromAPI(data.FlappingCooldownMinutes, item["flappingCooldownMinutes"])
    data.FlappingWindowMinutes = NumberFromAPI(data.FlappingWindowMinutes, item["flappingWindowMinutes"])
    if val, ok := item["groupByAffectedResource"].(bool); ok {
        data.GroupByAffectedResource = types.BoolValue(val)
    } else {
        data.GroupByAffectedResource = types.BoolNull()
    }
    if val, ok := item["groupByAlertLabels"].(bool); ok {
        data.GroupByAlertLabels = types.BoolValue(val)
    } else {
        data.GroupByAlertLabels = types.BoolNull()
    }
    if val, ok := item["groupByAlertTitle"].(bool); ok {
        data.GroupByAlertTitle = types.BoolValue(val)
    } else {
        data.GroupByAlertTitle = types.BoolNull()
    }
    if val, ok := item["groupByConnectedServices"].(bool); ok {
        data.GroupByConnectedServices = types.BoolValue(val)
    } else {
        data.GroupByConnectedServices = types.BoolNull()
    }
    if obj, ok := item["groupByFields"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GroupByFields = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.GroupByFields = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.GroupByFields = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.GroupByFields = types.StringValue(string(jsonBytes))
        } else {
            data.GroupByFields = types.StringNull()
        }
    } else if arr, ok := item["groupByFields"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.GroupByFields = types.StringValue(string(jsonBytes))
        } else {
            data.GroupByFields = types.StringNull()
        }
    } else if val, ok := item["groupByFields"].(string); ok {
        data.GroupByFields = types.StringValue(val)
    } else {
        data.GroupByFields = types.StringNull()
    }
    if val, ok := item["groupByMonitor"].(bool); ok {
        data.GroupByMonitor = types.BoolValue(val)
    } else {
        data.GroupByMonitor = types.BoolNull()
    }
    if val, ok := item["groupByMonitorLabels"].(bool); ok {
        data.GroupByMonitorLabels = types.BoolValue(val)
    } else {
        data.GroupByMonitorLabels = types.BoolNull()
    }
    if val, ok := item["groupBySeriesFingerprint"].(bool); ok {
        data.GroupBySeriesFingerprint = types.BoolValue(val)
    } else {
        data.GroupBySeriesFingerprint = types.BoolNull()
    }
    if val, ok := item["groupBySeverity"].(bool); ok {
        data.GroupBySeverity = types.BoolValue(val)
    } else {
        data.GroupBySeverity = types.BoolNull()
    }
    data.InactivityTimeoutMinutes = NumberFromAPI(data.InactivityTimeoutMinutes, item["inactivityTimeoutMinutes"])
    if val, ok := item["isEnabled"].(bool); ok {
        data.IsEnabled = types.BoolValue(val)
    } else {
        data.IsEnabled = types.BoolNull()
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
    if obj, ok := item["matchCriteria"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MatchCriteria = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MatchCriteria = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MatchCriteria = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MatchCriteria = types.StringValue(string(jsonBytes))
        } else {
            data.MatchCriteria = types.StringNull()
        }
    } else if arr, ok := item["matchCriteria"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MatchCriteria = types.StringValue(string(jsonBytes))
        } else {
            data.MatchCriteria = types.StringNull()
        }
    } else if val, ok := item["matchCriteria"].(string); ok {
        data.MatchCriteria = types.StringValue(val)
    } else {
        data.MatchCriteria = types.StringNull()
    }
    data.MinimumAlertCount = NumberFromAPI(data.MinimumAlertCount, item["minimumAlertCount"])
    if obj, ok := item["monitorDescriptionPattern"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorDescriptionPattern = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorDescriptionPattern = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorDescriptionPattern = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorDescriptionPattern = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorDescriptionPattern = types.StringNull()
        }
    } else if arr, ok := item["monitorDescriptionPattern"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorDescriptionPattern = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorDescriptionPattern = types.StringNull()
        }
    } else if val, ok := item["monitorDescriptionPattern"].(string); ok {
        data.MonitorDescriptionPattern = types.StringValue(val)
    } else {
        data.MonitorDescriptionPattern = types.StringNull()
    }
    if val, ok := item["monitorLabels"].([]interface{}); ok {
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
        data.MonitorLabels = types.SetValueMust(types.StringType, setItems)
    } else {
        data.MonitorLabels = types.SetNull(types.StringType)
    }
    if obj, ok := item["monitorNamePattern"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorNamePattern = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorNamePattern = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorNamePattern = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorNamePattern = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorNamePattern = types.StringNull()
        }
    } else if arr, ok := item["monitorNamePattern"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorNamePattern = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorNamePattern = types.StringNull()
        }
    } else if val, ok := item["monitorNamePattern"].(string); ok {
        data.MonitorNamePattern = types.StringValue(val)
    } else {
        data.MonitorNamePattern = types.StringNull()
    }
    if obj, ok := item["monitorType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorType = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorType = types.StringNull()
        }
    } else if arr, ok := item["monitorType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorType = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorType = types.StringNull()
        }
    } else if val, ok := item["monitorType"].(string); ok {
        data.MonitorType = types.StringValue(val)
    } else {
        data.MonitorType = types.StringNull()
    }
    if val, ok := item["monitors"].([]interface{}); ok {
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
        data.Monitors = types.SetValueMust(types.StringType, setItems)
    } else {
        data.Monitors = types.SetNull(types.StringType)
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
    if val, ok := item["onCallDutyPolicies"].([]interface{}); ok {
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
        data.OnCallDutyPolicies = types.SetValueMust(types.StringType, setItems)
    } else {
        data.OnCallDutyPolicies = types.SetNull(types.StringType)
    }
    data.Priority = NumberFromAPI(data.Priority, item["priority"])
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
    data.ReopenWindowMinutes = NumberFromAPI(data.ReopenWindowMinutes, item["reopenWindowMinutes"])
    data.ResolveDelayMinutes = NumberFromAPI(data.ResolveDelayMinutes, item["resolveDelayMinutes"])
    if val, ok := item["suppressAlertNotifications"].(bool); ok {
        data.SuppressAlertNotifications = types.BoolValue(val)
    } else {
        data.SuppressAlertNotifications = types.BoolNull()
    }
    data.TimeWindowMinutes = NumberFromAPI(data.TimeWindowMinutes, item["timeWindowMinutes"])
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
    data.DefaultAssignToUserEmail = PersonEmailAfterLookup(ctx, d.client, data.DefaultAssignToUserId, data.DefaultAssignToUserEmail)

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
