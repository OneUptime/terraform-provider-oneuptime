package shard30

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
var _ datasource.DataSource = &ServiceLevelObjectiveDataSource{}

func NewServiceLevelObjectiveDataSource() datasource.DataSource {
    return &ServiceLevelObjectiveDataSource{}
}

// ServiceLevelObjectiveDataSource defines the data source implementation.
type ServiceLevelObjectiveDataSource struct {
    client *Client
}

// ServiceLevelObjectiveDataSourceModel describes the data source data model.
type ServiceLevelObjectiveDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    ArchivedAt types.String `tfsdk:"archived_at"`
    ArchivedByUserId types.String `tfsdk:"archived_by_user_id"`
    AtRiskThresholdPercentage types.Number `tfsdk:"at_risk_threshold_percentage"`
    AutoAddedMonitors types.Set `tfsdk:"auto_added_monitors"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    CurrentBurnRate types.Number `tfsdk:"current_burn_rate"`
    CurrentErrorBudgetPolicyTierEnteredAt types.String `tfsdk:"current_error_budget_policy_tier_entered_at"`
    CurrentErrorBudgetPolicyTierId types.String `tfsdk:"current_error_budget_policy_tier_id"`
    CurrentErrorBudgetPolicyTierName types.String `tfsdk:"current_error_budget_policy_tier_name"`
    CurrentSliPercentage types.Number `tfsdk:"current_sli_percentage"`
    DeploymentsAllowed types.Bool `tfsdk:"deployments_allowed"`
    DeploymentsFrozenAt types.String `tfsdk:"deployments_frozen_at"`
    Description types.String `tfsdk:"description"`
    DowntimeMonitorStatuses types.Set `tfsdk:"downtime_monitor_statuses"`
    ErrorBudgetRemainingEvents types.Number `tfsdk:"error_budget_remaining_events"`
    ErrorBudgetRemainingPercentage types.Number `tfsdk:"error_budget_remaining_percentage"`
    ErrorBudgetRemainingSeconds types.Number `tfsdk:"error_budget_remaining_seconds"`
    ErrorBudgetTotalEvents types.Number `tfsdk:"error_budget_total_events"`
    ErrorBudgetTotalSeconds types.Number `tfsdk:"error_budget_total_seconds"`
    FirstAccumulatedBucketStartAt types.String `tfsdk:"first_accumulated_bucket_start_at"`
    GoodEventCount types.Number `tfsdk:"good_event_count"`
    IsArchived types.Bool `tfsdk:"is_archived"`
    IsEnabled types.Bool `tfsdk:"is_enabled"`
    Labels types.Set `tfsdk:"labels"`
    LastAccumulatedBucketEndAt types.String `tfsdk:"last_accumulated_bucket_end_at"`
    LastEvaluatedAt types.String `tfsdk:"last_evaluated_at"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    LatencyThresholdInMilliseconds types.Number `tfsdk:"latency_threshold_in_milliseconds"`
    MetricQueryConfig types.String `tfsdk:"metric_query_config"`
    MonitorLabels types.Set `tfsdk:"monitor_labels"`
    Monitors types.Set `tfsdk:"monitors"`
    MultiMonitorMode types.String `tfsdk:"multi_monitor_mode"`
    Name types.String `tfsdk:"name"`
    NextEvaluationAt types.String `tfsdk:"next_evaluation_at"`
    ProjectId types.String `tfsdk:"project_id"`
    RequestFilter types.String `tfsdk:"request_filter"`
    ServiceHours types.String `tfsdk:"service_hours"`
    ServiceHoursHolidayCalendarId types.String `tfsdk:"service_hours_holiday_calendar_id"`
    ServiceHoursTimezone types.String `tfsdk:"service_hours_timezone"`
    Services types.Set `tfsdk:"services"`
    SliType types.String `tfsdk:"sli_type"`
    SloStatus types.String `tfsdk:"slo_status"`
    Slug types.String `tfsdk:"slug"`
    StatusChangeNotificationSentAt types.String `tfsdk:"status_change_notification_sent_at"`
    TargetPercentage types.Number `tfsdk:"target_percentage"`
    Timezone types.String `tfsdk:"timezone"`
    TotalEventCount types.Number `tfsdk:"total_event_count"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    WindowDays types.Number `tfsdk:"window_days"`
    WindowType types.String `tfsdk:"window_type"`
}

func (d *ServiceLevelObjectiveDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_service_level_objective"
}

func (d *ServiceLevelObjectiveDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Define Service Level Objectives (SLOs) with targets, compliance windows and error budgets, and track how much error budget remains. Look up an existing service level objective by `id`, or by any of its other arguments (`name`, `archived_by_user_id`, `at_risk_threshold_percentage`, ...): each one set must match, and exactly one service level objective may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "archived_at": schema.StringAttribute{
                MarkdownDescription: "When this Service Level Objective was archived.",
                Computed: true,
            },
            "archived_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "at_risk_threshold_percentage": schema.NumberAttribute{
                MarkdownDescription: "Percentage of remaining error budget at which the SLO status changes to At Risk. For example, 20 means the status becomes At Risk when 20% of the error budget or less remains.",
                Optional: true,
                Computed: true,
            },
            "auto_added_monitors": schema.SetAttribute{
                MarkdownDescription: "Monitors that were attached to this SLO by its monitor rules rather than by hand. Maintained by the server. IDs of `oneuptime_monitor` resources.",
                Computed: true,
                ElementType: types.StringType,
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
            "current_burn_rate": schema.NumberAttribute{
                MarkdownDescription: "Rate at which the error budget is currently being consumed. A burn rate of 1 exhausts the budget exactly at the end of the window. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "current_error_budget_policy_tier_entered_at": schema.StringAttribute{
                MarkdownDescription: "When this Service Level Objective entered the error budget policy tier it is in. Empty while it is in no tier. Computed by the worker.",
                Computed: true,
            },
            "current_error_budget_policy_tier_id": schema.StringAttribute{
                MarkdownDescription: "ID of the error budget policy tier this Service Level Objective is in. Empty while its error budget is above every tier, or when it has no error budget policy. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "current_error_budget_policy_tier_name": schema.StringAttribute{
                MarkdownDescription: "Name of the error budget policy tier this Service Level Objective is in. Empty while its error budget is above every tier, or when it has no error budget policy. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "current_sli_percentage": schema.NumberAttribute{
                MarkdownDescription: "Current Service Level Indicator over the compliance window, as a percentage. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "deployments_allowed": schema.BoolAttribute{
                MarkdownDescription: "False while this Service Level Objective is in a tier of its error budget policy that freezes deployments, and true otherwise, so a CI/CD pipeline can check it before it releases. Kept as it is while the SLO is not measured. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "deployments_frozen_at": schema.StringAttribute{
                MarkdownDescription: "When deployments of this Service Level Objective were frozen: when it entered a tier of its error budget policy that freezes deployments, or the tier it is in started freezing them. Empty while deployments are allowed. Computed by the worker.",
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Description of this Service Level Objective.",
                Optional: true,
                Computed: true,
            },
            "downtime_monitor_statuses": schema.SetAttribute{
                MarkdownDescription: "List of monitor statuses that are considered as \"down\" for this Service Level Objective. IDs of `oneuptime_monitor_status` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "error_budget_remaining_events": schema.NumberAttribute{
                MarkdownDescription: "For request SLIs: how many more bad requests the target allows in the compliance window. Negative when the budget is exhausted. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "error_budget_remaining_percentage": schema.NumberAttribute{
                MarkdownDescription: "Percentage of the error budget that remains. Can be negative when the budget is exhausted. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "error_budget_remaining_seconds": schema.NumberAttribute{
                MarkdownDescription: "Seconds of error budget that remain. Can be negative when the budget is exhausted. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "error_budget_total_events": schema.NumberAttribute{
                MarkdownDescription: "For request SLIs: how many bad requests the target allows in the compliance window. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "error_budget_total_seconds": schema.NumberAttribute{
                MarkdownDescription: "Total seconds of error budget for the compliance window. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "first_accumulated_bucket_start_at": schema.StringAttribute{
                MarkdownDescription: "For request SLIs: the start of the oldest 5-minute step whose good and total requests were counted, so the time this objective's numbers cover. Computed by the worker.",
                Computed: true,
            },
            "good_event_count": schema.NumberAttribute{
                MarkdownDescription: "For request SLIs: the requests in the compliance window that counted as good (did not fail, or were fast enough). Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "is_archived": schema.BoolAttribute{
                MarkdownDescription: "Archived SLOs are hidden from lists and are not evaluated.",
                Optional: true,
                Computed: true,
            },
            "is_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether this Service Level Objective is enabled. Disabled SLOs are not evaluated.",
                Optional: true,
                Computed: true,
            },
            "labels": schema.SetAttribute{
                MarkdownDescription: "Labels to group and filter by. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "last_accumulated_bucket_end_at": schema.StringAttribute{
                MarkdownDescription: "For request SLIs: the end of the newest 5-minute step whose good and total requests were counted. Computed by the worker.",
                Computed: true,
            },
            "last_evaluated_at": schema.StringAttribute{
                MarkdownDescription: "The last time this Service Level Objective was evaluated. Computed by the worker.",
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
            "latency_threshold_in_milliseconds": schema.NumberAttribute{
                MarkdownDescription: "For the Request Latency SLI type: a request served in this many milliseconds or less counts as good. A whole number from 1 to 3600000.",
                Optional: true,
                Computed: true,
            },
            "metric_query_config": schema.StringAttribute{
                MarkdownDescription: "Query configuration for Metric SLIs: metric name, good-event predicate and optional attribute filters. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "monitor_labels": schema.SetAttribute{
                MarkdownDescription: "Deprecated: superseded by SLO Monitor Rules and no longer read by the SLO engine. Existing labels were migrated into a monitor rule named \"Auto-add monitors with labels\". Kept only for compatibility during upgrades: labels written here to an SLO with no monitor rules are turned into that rule, and are ignored once the SLO has monitor rules. Use SLO Monitor Rules instead. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "monitors": schema.SetAttribute{
                MarkdownDescription: "Monitors whose uptime is measured by this Service Level Objective (for Monitor Uptime SLIs). IDs of `oneuptime_monitor` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "multi_monitor_mode": schema.StringAttribute{
                MarkdownDescription: "How downtime is counted when multiple monitors are attached. 'Any Monitor Down' counts time when any monitor is down. 'Monitor Seconds Average' averages downtime across monitors.",
                Optional: true,
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Name of this Service Level Objective.",
                Optional: true,
                Computed: true,
            },
            "next_evaluation_at": schema.StringAttribute{
                MarkdownDescription: "When this Service Level Objective is next due for evaluation. Computed by the worker.",
                Computed: true,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "request_filter": schema.StringAttribute{
                MarkdownDescription: "For request SLI types: count only the requests that match this traces search of span attributes and the span's name, such as @http.route:/checkout* -@http.route:/health. Empty counts every request of the SLO's services.",
                Optional: true,
                Computed: true,
            },
            "service_hours": schema.StringAttribute{
                MarkdownDescription: "When the service this objective is about is promised to work: daily or weekly windows, in the same form as an on-call schedule layer's restriction times, read in the time zone of the service hours. Only this time counts for the SLI, the error budget, the burn rates and the monthly report: an outage outside it costs nothing, and a night without one earns nothing. Checks, incidents and alerts go on around the clock. Empty: around the clock. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "service_hours_holiday_calendar_id": schema.StringAttribute{
                MarkdownDescription: "The ID of a holiday calendar whose holidays are outside the service hours: nothing on them counts. Empty: the service hours of every day count. The ID of a `oneuptime_holiday_calendar`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_holiday_calendar"),
            },
            "service_hours_timezone": schema.StringAttribute{
                MarkdownDescription: "The IANA time zone the service hours are in: Europe/London. Written without the service hours, a new zone keeps them on its clock: 09:00 to 17:00 stays 09:00 to 17:00, on the same days.",
                Optional: true,
                Computed: true,
            },
            "services": schema.SetAttribute{
                MarkdownDescription: "Services whose requests this Service Level Objective measures, for the Request Success and Request Latency SLI types. Their requests are counted from their traces. IDs of `oneuptime_service` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "sli_type": schema.StringAttribute{
                MarkdownDescription: "What this objective measures: Monitor Uptime (the share of time its monitors are up), Request Success (the share of its services' requests that did not fail), Request Latency (the share of its services' requests served within the latency threshold) or Metric (the share of the events in a counter or a histogram its services send that were good).",
                Optional: true,
                Computed: true,
            },
            "slo_status": schema.StringAttribute{
                MarkdownDescription: "Current status of this Service Level Objective (Healthy, At Risk, Budget Exhausted, Misconfigured, Paused). Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "status_change_notification_sent_at": schema.StringAttribute{
                MarkdownDescription: "The last time a status-change notification was sent to owners. Computed by the worker.",
                Computed: true,
            },
            "target_percentage": schema.NumberAttribute{
                MarkdownDescription: "Target of this Service Level Objective as a percentage (e.g. 99.9). Must be greater than 0 and at most 99.999.",
                Optional: true,
                Computed: true,
            },
            "timezone": schema.StringAttribute{
                MarkdownDescription: "IANA timezone (e.g. America/New_York) used for Calendar Month window boundaries. Defaults to UTC when not set.",
                Optional: true,
                Computed: true,
            },
            "total_event_count": schema.NumberAttribute{
                MarkdownDescription: "For request SLIs: every request in the compliance window that this Service Level Objective measures. Computed by the worker.",
                Optional: true,
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "window_days": schema.NumberAttribute{
                MarkdownDescription: "Length of the rolling compliance window in days (e.g. 7, 28, 30 or 90). Ignored for Calendar Month windows.",
                Optional: true,
                Computed: true,
            },
            "window_type": schema.StringAttribute{
                MarkdownDescription: "Type of compliance window for this objective (Rolling or Calendar Month).",
                Optional: true,
                Computed: true,
            },
        },
    }
}

func (d *ServiceLevelObjectiveDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ServiceLevelObjectiveDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data ServiceLevelObjectiveDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.ArchivedByUserId.IsNull() && !data.ArchivedByUserId.IsUnknown() {
        filters["archivedByUserId"] = data.ArchivedByUserId.ValueString()
        filterNames = append(filterNames, "archived_by_user_id = "+fmt.Sprintf("%q", data.ArchivedByUserId.ValueString()))
    }
    if !data.AtRiskThresholdPercentage.IsNull() && !data.AtRiskThresholdPercentage.IsUnknown() {
        filters["atRiskThresholdPercentage"] = LookupNumber(data.AtRiskThresholdPercentage)
        filterNames = append(filterNames, "at_risk_threshold_percentage = "+data.AtRiskThresholdPercentage.ValueBigFloat().String())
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
    if !data.CurrentBurnRate.IsNull() && !data.CurrentBurnRate.IsUnknown() {
        filters["currentBurnRate"] = LookupNumber(data.CurrentBurnRate)
        filterNames = append(filterNames, "current_burn_rate = "+data.CurrentBurnRate.ValueBigFloat().String())
    }
    if !data.CurrentErrorBudgetPolicyTierId.IsNull() && !data.CurrentErrorBudgetPolicyTierId.IsUnknown() {
        filters["currentErrorBudgetPolicyTierId"] = data.CurrentErrorBudgetPolicyTierId.ValueString()
        filterNames = append(filterNames, "current_error_budget_policy_tier_id = "+fmt.Sprintf("%q", data.CurrentErrorBudgetPolicyTierId.ValueString()))
    }
    if !data.CurrentErrorBudgetPolicyTierName.IsNull() && !data.CurrentErrorBudgetPolicyTierName.IsUnknown() {
        filters["currentErrorBudgetPolicyTierName"] = data.CurrentErrorBudgetPolicyTierName.ValueString()
        filterNames = append(filterNames, "current_error_budget_policy_tier_name = "+fmt.Sprintf("%q", data.CurrentErrorBudgetPolicyTierName.ValueString()))
    }
    if !data.CurrentSliPercentage.IsNull() && !data.CurrentSliPercentage.IsUnknown() {
        filters["currentSliPercentage"] = LookupNumber(data.CurrentSliPercentage)
        filterNames = append(filterNames, "current_sli_percentage = "+data.CurrentSliPercentage.ValueBigFloat().String())
    }
    if !data.DeploymentsAllowed.IsNull() && !data.DeploymentsAllowed.IsUnknown() {
        filters["deploymentsAllowed"] = data.DeploymentsAllowed.ValueBool()
        filterNames = append(filterNames, "deployments_allowed = "+fmt.Sprintf("%t", data.DeploymentsAllowed.ValueBool()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.ErrorBudgetRemainingEvents.IsNull() && !data.ErrorBudgetRemainingEvents.IsUnknown() {
        filters["errorBudgetRemainingEvents"] = LookupNumber(data.ErrorBudgetRemainingEvents)
        filterNames = append(filterNames, "error_budget_remaining_events = "+data.ErrorBudgetRemainingEvents.ValueBigFloat().String())
    }
    if !data.ErrorBudgetRemainingPercentage.IsNull() && !data.ErrorBudgetRemainingPercentage.IsUnknown() {
        filters["errorBudgetRemainingPercentage"] = LookupNumber(data.ErrorBudgetRemainingPercentage)
        filterNames = append(filterNames, "error_budget_remaining_percentage = "+data.ErrorBudgetRemainingPercentage.ValueBigFloat().String())
    }
    if !data.ErrorBudgetRemainingSeconds.IsNull() && !data.ErrorBudgetRemainingSeconds.IsUnknown() {
        filters["errorBudgetRemainingSeconds"] = LookupNumber(data.ErrorBudgetRemainingSeconds)
        filterNames = append(filterNames, "error_budget_remaining_seconds = "+data.ErrorBudgetRemainingSeconds.ValueBigFloat().String())
    }
    if !data.ErrorBudgetTotalEvents.IsNull() && !data.ErrorBudgetTotalEvents.IsUnknown() {
        filters["errorBudgetTotalEvents"] = LookupNumber(data.ErrorBudgetTotalEvents)
        filterNames = append(filterNames, "error_budget_total_events = "+data.ErrorBudgetTotalEvents.ValueBigFloat().String())
    }
    if !data.ErrorBudgetTotalSeconds.IsNull() && !data.ErrorBudgetTotalSeconds.IsUnknown() {
        filters["errorBudgetTotalSeconds"] = LookupNumber(data.ErrorBudgetTotalSeconds)
        filterNames = append(filterNames, "error_budget_total_seconds = "+data.ErrorBudgetTotalSeconds.ValueBigFloat().String())
    }
    if !data.GoodEventCount.IsNull() && !data.GoodEventCount.IsUnknown() {
        filters["goodEventCount"] = LookupNumber(data.GoodEventCount)
        filterNames = append(filterNames, "good_event_count = "+data.GoodEventCount.ValueBigFloat().String())
    }
    if !data.IsArchived.IsNull() && !data.IsArchived.IsUnknown() {
        filters["isArchived"] = data.IsArchived.ValueBool()
        filterNames = append(filterNames, "is_archived = "+fmt.Sprintf("%t", data.IsArchived.ValueBool()))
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
    if !data.LatencyThresholdInMilliseconds.IsNull() && !data.LatencyThresholdInMilliseconds.IsUnknown() {
        filters["latencyThresholdInMilliseconds"] = LookupNumber(data.LatencyThresholdInMilliseconds)
        filterNames = append(filterNames, "latency_threshold_in_milliseconds = "+data.LatencyThresholdInMilliseconds.ValueBigFloat().String())
    }
    if !data.MultiMonitorMode.IsNull() && !data.MultiMonitorMode.IsUnknown() {
        filters["multiMonitorMode"] = data.MultiMonitorMode.ValueString()
        filterNames = append(filterNames, "multi_monitor_mode = "+fmt.Sprintf("%q", data.MultiMonitorMode.ValueString()))
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.RequestFilter.IsNull() && !data.RequestFilter.IsUnknown() {
        filters["requestFilter"] = data.RequestFilter.ValueString()
        filterNames = append(filterNames, "request_filter = "+fmt.Sprintf("%q", data.RequestFilter.ValueString()))
    }
    if !data.ServiceHoursHolidayCalendarId.IsNull() && !data.ServiceHoursHolidayCalendarId.IsUnknown() {
        filters["serviceHoursHolidayCalendarId"] = data.ServiceHoursHolidayCalendarId.ValueString()
        filterNames = append(filterNames, "service_hours_holiday_calendar_id = "+fmt.Sprintf("%q", data.ServiceHoursHolidayCalendarId.ValueString()))
    }
    if !data.ServiceHoursTimezone.IsNull() && !data.ServiceHoursTimezone.IsUnknown() {
        filters["serviceHoursTimezone"] = data.ServiceHoursTimezone.ValueString()
        filterNames = append(filterNames, "service_hours_timezone = "+fmt.Sprintf("%q", data.ServiceHoursTimezone.ValueString()))
    }
    if !data.SliType.IsNull() && !data.SliType.IsUnknown() {
        filters["sliType"] = data.SliType.ValueString()
        filterNames = append(filterNames, "sli_type = "+fmt.Sprintf("%q", data.SliType.ValueString()))
    }
    if !data.SloStatus.IsNull() && !data.SloStatus.IsUnknown() {
        filters["sloStatus"] = data.SloStatus.ValueString()
        filterNames = append(filterNames, "slo_status = "+fmt.Sprintf("%q", data.SloStatus.ValueString()))
    }
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }
    if !data.TargetPercentage.IsNull() && !data.TargetPercentage.IsUnknown() {
        filters["targetPercentage"] = LookupNumber(data.TargetPercentage)
        filterNames = append(filterNames, "target_percentage = "+data.TargetPercentage.ValueBigFloat().String())
    }
    if !data.Timezone.IsNull() && !data.Timezone.IsUnknown() {
        filters["timezone"] = data.Timezone.ValueString()
        filterNames = append(filterNames, "timezone = "+fmt.Sprintf("%q", data.Timezone.ValueString()))
    }
    if !data.TotalEventCount.IsNull() && !data.TotalEventCount.IsUnknown() {
        filters["totalEventCount"] = LookupNumber(data.TotalEventCount)
        filterNames = append(filterNames, "total_event_count = "+data.TotalEventCount.ValueBigFloat().String())
    }
    if !data.WindowDays.IsNull() && !data.WindowDays.IsUnknown() {
        filters["windowDays"] = LookupNumber(data.WindowDays)
        filterNames = append(filterNames, "window_days = "+data.WindowDays.ValueBigFloat().String())
    }
    if !data.WindowType.IsNull() && !data.WindowType.IsUnknown() {
        filters["windowType"] = data.WindowType.ValueString()
        filterNames = append(filterNames, "window_type = "+fmt.Sprintf("%q", data.WindowType.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the service level objective up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the service level objective up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "archivedAt": true,
        "archivedByUserId": true,
        "atRiskThresholdPercentage": true,
        "autoAddedMonitors": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "currentBurnRate": true,
        "currentErrorBudgetPolicyTierEnteredAt": true,
        "currentErrorBudgetPolicyTierId": true,
        "currentErrorBudgetPolicyTierName": true,
        "currentSliPercentage": true,
        "deploymentsAllowed": true,
        "deploymentsFrozenAt": true,
        "description": true,
        "downtimeMonitorStatuses": true,
        "errorBudgetRemainingEvents": true,
        "errorBudgetRemainingPercentage": true,
        "errorBudgetRemainingSeconds": true,
        "errorBudgetTotalEvents": true,
        "errorBudgetTotalSeconds": true,
        "firstAccumulatedBucketStartAt": true,
        "goodEventCount": true,
        "isArchived": true,
        "isEnabled": true,
        "labels": true,
        "lastAccumulatedBucketEndAt": true,
        "lastEvaluatedAt": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "latencyThresholdInMilliseconds": true,
        "metricQueryConfig": true,
        "monitorLabels": true,
        "monitors": true,
        "multiMonitorMode": true,
        "name": true,
        "nextEvaluationAt": true,
        "projectId": true,
        "requestFilter": true,
        "serviceHours": true,
        "serviceHoursHolidayCalendarId": true,
        "serviceHoursTimezone": true,
        "services": true,
        "sliType": true,
        "sloStatus": true,
        "slug": true,
        "statusChangeNotificationSentAt": true,
        "targetPercentage": true,
        "timezone": true,
        "totalEventCount": true,
        "updatedAt": true,
        "windowDays": true,
        "windowType": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/service-level-objective/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read service_level_objective, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No service level objective found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read service_level_objective: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/service-level-objective/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list service_level_objective, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list service_level_objective: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No service level objective matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one service level objective matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for service_level_objective.")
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
    data.AtRiskThresholdPercentage = NumberFromAPI(data.AtRiskThresholdPercentage, item["atRiskThresholdPercentage"])
    if val, ok := item["autoAddedMonitors"].([]interface{}); ok {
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
        data.AutoAddedMonitors = types.SetValueMust(types.StringType, setItems)
    } else {
        data.AutoAddedMonitors = types.SetNull(types.StringType)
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
    data.CurrentBurnRate = NumberFromAPI(data.CurrentBurnRate, item["currentBurnRate"])
    if obj, ok := item["currentErrorBudgetPolicyTierEnteredAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringNull()
        }
    } else if arr, ok := item["currentErrorBudgetPolicyTierEnteredAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringNull()
        }
    } else if val, ok := item["currentErrorBudgetPolicyTierEnteredAt"].(string); ok {
        data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringValue(val)
    } else {
        data.CurrentErrorBudgetPolicyTierEnteredAt = types.StringNull()
    }
    if obj, ok := item["currentErrorBudgetPolicyTierId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CurrentErrorBudgetPolicyTierId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CurrentErrorBudgetPolicyTierId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CurrentErrorBudgetPolicyTierId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CurrentErrorBudgetPolicyTierId = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentErrorBudgetPolicyTierId = types.StringNull()
        }
    } else if arr, ok := item["currentErrorBudgetPolicyTierId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CurrentErrorBudgetPolicyTierId = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentErrorBudgetPolicyTierId = types.StringNull()
        }
    } else if val, ok := item["currentErrorBudgetPolicyTierId"].(string); ok {
        data.CurrentErrorBudgetPolicyTierId = types.StringValue(val)
    } else {
        data.CurrentErrorBudgetPolicyTierId = types.StringNull()
    }
    if obj, ok := item["currentErrorBudgetPolicyTierName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CurrentErrorBudgetPolicyTierName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CurrentErrorBudgetPolicyTierName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CurrentErrorBudgetPolicyTierName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CurrentErrorBudgetPolicyTierName = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentErrorBudgetPolicyTierName = types.StringNull()
        }
    } else if arr, ok := item["currentErrorBudgetPolicyTierName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CurrentErrorBudgetPolicyTierName = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentErrorBudgetPolicyTierName = types.StringNull()
        }
    } else if val, ok := item["currentErrorBudgetPolicyTierName"].(string); ok {
        data.CurrentErrorBudgetPolicyTierName = types.StringValue(val)
    } else {
        data.CurrentErrorBudgetPolicyTierName = types.StringNull()
    }
    data.CurrentSliPercentage = NumberFromAPI(data.CurrentSliPercentage, item["currentSliPercentage"])
    if val, ok := item["deploymentsAllowed"].(bool); ok {
        data.DeploymentsAllowed = types.BoolValue(val)
    } else {
        data.DeploymentsAllowed = types.BoolNull()
    }
    if obj, ok := item["deploymentsFrozenAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeploymentsFrozenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeploymentsFrozenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeploymentsFrozenAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeploymentsFrozenAt = types.StringValue(string(jsonBytes))
        } else {
            data.DeploymentsFrozenAt = types.StringNull()
        }
    } else if arr, ok := item["deploymentsFrozenAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeploymentsFrozenAt = types.StringValue(string(jsonBytes))
        } else {
            data.DeploymentsFrozenAt = types.StringNull()
        }
    } else if val, ok := item["deploymentsFrozenAt"].(string); ok {
        data.DeploymentsFrozenAt = types.StringValue(val)
    } else {
        data.DeploymentsFrozenAt = types.StringNull()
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
    if val, ok := item["downtimeMonitorStatuses"].([]interface{}); ok {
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
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, setItems)
    } else {
        data.DowntimeMonitorStatuses = types.SetNull(types.StringType)
    }
    data.ErrorBudgetRemainingEvents = NumberFromAPI(data.ErrorBudgetRemainingEvents, item["errorBudgetRemainingEvents"])
    data.ErrorBudgetRemainingPercentage = NumberFromAPI(data.ErrorBudgetRemainingPercentage, item["errorBudgetRemainingPercentage"])
    data.ErrorBudgetRemainingSeconds = NumberFromAPI(data.ErrorBudgetRemainingSeconds, item["errorBudgetRemainingSeconds"])
    data.ErrorBudgetTotalEvents = NumberFromAPI(data.ErrorBudgetTotalEvents, item["errorBudgetTotalEvents"])
    data.ErrorBudgetTotalSeconds = NumberFromAPI(data.ErrorBudgetTotalSeconds, item["errorBudgetTotalSeconds"])
    if obj, ok := item["firstAccumulatedBucketStartAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FirstAccumulatedBucketStartAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FirstAccumulatedBucketStartAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FirstAccumulatedBucketStartAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FirstAccumulatedBucketStartAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstAccumulatedBucketStartAt = types.StringNull()
        }
    } else if arr, ok := item["firstAccumulatedBucketStartAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FirstAccumulatedBucketStartAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstAccumulatedBucketStartAt = types.StringNull()
        }
    } else if val, ok := item["firstAccumulatedBucketStartAt"].(string); ok {
        data.FirstAccumulatedBucketStartAt = types.StringValue(val)
    } else {
        data.FirstAccumulatedBucketStartAt = types.StringNull()
    }
    data.GoodEventCount = NumberFromAPI(data.GoodEventCount, item["goodEventCount"])
    if val, ok := item["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    } else {
        data.IsArchived = types.BoolNull()
    }
    if val, ok := item["isEnabled"].(bool); ok {
        data.IsEnabled = types.BoolValue(val)
    } else {
        data.IsEnabled = types.BoolNull()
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
    if obj, ok := item["lastAccumulatedBucketEndAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastAccumulatedBucketEndAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastAccumulatedBucketEndAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastAccumulatedBucketEndAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastAccumulatedBucketEndAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastAccumulatedBucketEndAt = types.StringNull()
        }
    } else if arr, ok := item["lastAccumulatedBucketEndAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastAccumulatedBucketEndAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastAccumulatedBucketEndAt = types.StringNull()
        }
    } else if val, ok := item["lastAccumulatedBucketEndAt"].(string); ok {
        data.LastAccumulatedBucketEndAt = types.StringValue(val)
    } else {
        data.LastAccumulatedBucketEndAt = types.StringNull()
    }
    if obj, ok := item["lastEvaluatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastEvaluatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastEvaluatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastEvaluatedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastEvaluatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastEvaluatedAt = types.StringNull()
        }
    } else if arr, ok := item["lastEvaluatedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastEvaluatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastEvaluatedAt = types.StringNull()
        }
    } else if val, ok := item["lastEvaluatedAt"].(string); ok {
        data.LastEvaluatedAt = types.StringValue(val)
    } else {
        data.LastEvaluatedAt = types.StringNull()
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
    data.LatencyThresholdInMilliseconds = NumberFromAPI(data.LatencyThresholdInMilliseconds, item["latencyThresholdInMilliseconds"])
    if obj, ok := item["metricQueryConfig"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MetricQueryConfig = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MetricQueryConfig = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MetricQueryConfig = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MetricQueryConfig = types.StringValue(string(jsonBytes))
        } else {
            data.MetricQueryConfig = types.StringNull()
        }
    } else if arr, ok := item["metricQueryConfig"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MetricQueryConfig = types.StringValue(string(jsonBytes))
        } else {
            data.MetricQueryConfig = types.StringNull()
        }
    } else if val, ok := item["metricQueryConfig"].(string); ok {
        data.MetricQueryConfig = types.StringValue(val)
    } else {
        data.MetricQueryConfig = types.StringNull()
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
    if obj, ok := item["multiMonitorMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MultiMonitorMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MultiMonitorMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MultiMonitorMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MultiMonitorMode = types.StringValue(string(jsonBytes))
        } else {
            data.MultiMonitorMode = types.StringNull()
        }
    } else if arr, ok := item["multiMonitorMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MultiMonitorMode = types.StringValue(string(jsonBytes))
        } else {
            data.MultiMonitorMode = types.StringNull()
        }
    } else if val, ok := item["multiMonitorMode"].(string); ok {
        data.MultiMonitorMode = types.StringValue(val)
    } else {
        data.MultiMonitorMode = types.StringNull()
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
    if obj, ok := item["nextEvaluationAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextEvaluationAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextEvaluationAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextEvaluationAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextEvaluationAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextEvaluationAt = types.StringNull()
        }
    } else if arr, ok := item["nextEvaluationAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextEvaluationAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextEvaluationAt = types.StringNull()
        }
    } else if val, ok := item["nextEvaluationAt"].(string); ok {
        data.NextEvaluationAt = types.StringValue(val)
    } else {
        data.NextEvaluationAt = types.StringNull()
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
    if obj, ok := item["requestFilter"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RequestFilter = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RequestFilter = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RequestFilter = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RequestFilter = types.StringValue(string(jsonBytes))
        } else {
            data.RequestFilter = types.StringNull()
        }
    } else if arr, ok := item["requestFilter"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RequestFilter = types.StringValue(string(jsonBytes))
        } else {
            data.RequestFilter = types.StringNull()
        }
    } else if val, ok := item["requestFilter"].(string); ok {
        data.RequestFilter = types.StringValue(val)
    } else {
        data.RequestFilter = types.StringNull()
    }
    if obj, ok := item["serviceHours"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHours = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServiceHours = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServiceHours = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServiceHours = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHours = types.StringNull()
        }
    } else if arr, ok := item["serviceHours"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServiceHours = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHours = types.StringNull()
        }
    } else if val, ok := item["serviceHours"].(string); ok {
        data.ServiceHours = types.StringValue(val)
    } else {
        data.ServiceHours = types.StringNull()
    }
    if obj, ok := item["serviceHoursHolidayCalendarId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if arr, ok := item["serviceHoursHolidayCalendarId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if val, ok := item["serviceHoursHolidayCalendarId"].(string); ok {
        data.ServiceHoursHolidayCalendarId = types.StringValue(val)
    } else {
        data.ServiceHoursHolidayCalendarId = types.StringNull()
    }
    if obj, ok := item["serviceHoursTimezone"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if arr, ok := item["serviceHoursTimezone"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if val, ok := item["serviceHoursTimezone"].(string); ok {
        data.ServiceHoursTimezone = types.StringValue(val)
    } else {
        data.ServiceHoursTimezone = types.StringNull()
    }
    if val, ok := item["services"].([]interface{}); ok {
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
        data.Services = types.SetValueMust(types.StringType, setItems)
    } else {
        data.Services = types.SetNull(types.StringType)
    }
    if obj, ok := item["sliType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SliType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SliType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SliType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SliType = types.StringValue(string(jsonBytes))
        } else {
            data.SliType = types.StringNull()
        }
    } else if arr, ok := item["sliType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SliType = types.StringValue(string(jsonBytes))
        } else {
            data.SliType = types.StringNull()
        }
    } else if val, ok := item["sliType"].(string); ok {
        data.SliType = types.StringValue(val)
    } else {
        data.SliType = types.StringNull()
    }
    if obj, ok := item["sloStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SloStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SloStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SloStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SloStatus = types.StringValue(string(jsonBytes))
        } else {
            data.SloStatus = types.StringNull()
        }
    } else if arr, ok := item["sloStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SloStatus = types.StringValue(string(jsonBytes))
        } else {
            data.SloStatus = types.StringNull()
        }
    } else if val, ok := item["sloStatus"].(string); ok {
        data.SloStatus = types.StringValue(val)
    } else {
        data.SloStatus = types.StringNull()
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
    if obj, ok := item["statusChangeNotificationSentAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.StatusChangeNotificationSentAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.StatusChangeNotificationSentAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.StatusChangeNotificationSentAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.StatusChangeNotificationSentAt = types.StringValue(string(jsonBytes))
        } else {
            data.StatusChangeNotificationSentAt = types.StringNull()
        }
    } else if arr, ok := item["statusChangeNotificationSentAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.StatusChangeNotificationSentAt = types.StringValue(string(jsonBytes))
        } else {
            data.StatusChangeNotificationSentAt = types.StringNull()
        }
    } else if val, ok := item["statusChangeNotificationSentAt"].(string); ok {
        data.StatusChangeNotificationSentAt = types.StringValue(val)
    } else {
        data.StatusChangeNotificationSentAt = types.StringNull()
    }
    data.TargetPercentage = NumberFromAPI(data.TargetPercentage, item["targetPercentage"])
    if obj, ok := item["timezone"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Timezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Timezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Timezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Timezone = types.StringValue(string(jsonBytes))
        } else {
            data.Timezone = types.StringNull()
        }
    } else if arr, ok := item["timezone"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Timezone = types.StringValue(string(jsonBytes))
        } else {
            data.Timezone = types.StringNull()
        }
    } else if val, ok := item["timezone"].(string); ok {
        data.Timezone = types.StringValue(val)
    } else {
        data.Timezone = types.StringNull()
    }
    data.TotalEventCount = NumberFromAPI(data.TotalEventCount, item["totalEventCount"])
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
    data.WindowDays = NumberFromAPI(data.WindowDays, item["windowDays"])
    if obj, ok := item["windowType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.WindowType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.WindowType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.WindowType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.WindowType = types.StringValue(string(jsonBytes))
        } else {
            data.WindowType = types.StringNull()
        }
    } else if arr, ok := item["windowType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.WindowType = types.StringValue(string(jsonBytes))
        } else {
            data.WindowType = types.StringNull()
        }
    } else if val, ok := item["windowType"].(string); ok {
        data.WindowType = types.StringValue(val)
    } else {
        data.WindowType = types.StringNull()
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
