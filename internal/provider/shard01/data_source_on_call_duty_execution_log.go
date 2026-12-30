package shard01

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
    "context"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
    "github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &OnCallDutyExecutionLogDataSource{}

func NewOnCallDutyExecutionLogDataSource() datasource.DataSource {
    return &OnCallDutyExecutionLogDataSource{}
}

// OnCallDutyExecutionLogDataSource defines the data source implementation.
type OnCallDutyExecutionLogDataSource struct {
    client *Client
}

// OnCallDutyExecutionLogDataSourceModel describes the data source data model.
type OnCallDutyExecutionLogDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    AcknowledgedAt types.String `tfsdk:"acknowledged_at"`
    AcknowledgedByTeamId types.String `tfsdk:"acknowledged_by_team_id"`
    AcknowledgedByUserId types.String `tfsdk:"acknowledged_by_user_id"`
    AcknowledgementTimeoutStartedAt types.String `tfsdk:"acknowledgement_timeout_started_at"`
    AiHoldOutcome types.String `tfsdk:"ai_hold_outcome"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    IsObserverPage types.Bool `tfsdk:"is_observer_page"`
    LastExecutedEscalationRuleId types.String `tfsdk:"last_executed_escalation_rule_id"`
    LastExecutedEscalationRuleOrder types.Number `tfsdk:"last_executed_escalation_rule_order"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    OnCallDutyPolicyId types.String `tfsdk:"on_call_duty_policy_id"`
    OnCallPolicyExecutionRepeatCount types.Number `tfsdk:"on_call_policy_execution_repeat_count"`
    PageAgainNumber types.Number `tfsdk:"page_again_number"`
    PageMessage types.String `tfsdk:"page_message"`
    PagingStartedEarlyReason types.String `tfsdk:"paging_started_early_reason"`
    PagingStartsAt types.String `tfsdk:"paging_starts_at"`
    ProjectId types.String `tfsdk:"project_id"`
    ScheduleGapRetryCount types.Number `tfsdk:"schedule_gap_retry_count"`
    Status types.String `tfsdk:"status"`
    StatusMessage types.String `tfsdk:"status_message"`
    TestPageFireDrillFailure types.String `tfsdk:"test_page_fire_drill_failure"`
    TestPageFireDrillId types.String `tfsdk:"test_page_fire_drill_id"`
    TestPageFireDrillMonitorId types.String `tfsdk:"test_page_fire_drill_monitor_id"`
    TestPageRecordKind types.String `tfsdk:"test_page_record_kind"`
    TestPageSeverityId types.String `tfsdk:"test_page_severity_id"`
    TestPageWalksEscalation types.Bool `tfsdk:"test_page_walks_escalation"`
    TriggeredByAlertEpisodeId types.String `tfsdk:"triggered_by_alert_episode_id"`
    TriggeredByAlertId types.String `tfsdk:"triggered_by_alert_id"`
    TriggeredByIncidentEpisodeId types.String `tfsdk:"triggered_by_incident_episode_id"`
    TriggeredByIncidentId types.String `tfsdk:"triggered_by_incident_id"`
    TriggeredByUserId types.String `tfsdk:"triggered_by_user_id"`
    TriggeredByWorkflowId types.String `tfsdk:"triggered_by_workflow_id"`
    TriggeredByWorkflowName types.String `tfsdk:"triggered_by_workflow_name"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    UserNotificationEventType types.String `tfsdk:"user_notification_event_type"`
}

func (d *OnCallDutyExecutionLogDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_on_call_duty_execution_log"
}

func (d *OnCallDutyExecutionLogDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Each time an on-call policy runs: what started it, how far it got, and who it paged. Look up an existing on call duty execution log by `id`, or by any of its other arguments (`acknowledged_by_team_id`, `acknowledged_by_user_id`, `ai_hold_outcome`, ...): each one set must match, and exactly one on call duty execution log may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "acknowledged_at": schema.StringAttribute{
                MarkdownDescription: "When was this policy execution acknowledged?",
                Computed: true,
            },
            "acknowledged_by_team_id": schema.StringAttribute{
                MarkdownDescription: "Team ID who acknowledged this object (if this object was acknowledged by a Team). The ID of a `oneuptime_team`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_team"),
            },
            "acknowledged_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who acknowledged this object (if this object was acknowledged by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "acknowledgement_timeout_started_at": schema.StringAttribute{
                MarkdownDescription: "When the acknowledgement timeout started counting for this run's record: its last acknowledgement. Empty when it is not counting.",
                Computed: true,
            },
            "ai_hold_outcome": schema.StringAttribute{
                MarkdownDescription: "For a run OneUptime AI held while it investigated and fixed: Holding while it waits, then how the hold ended - Resolved by AI, Recovered on its own, Handled by a person, Handed off, Hold time ran out or Page now pressed. Empty for every other run.",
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
            "is_observer_page": schema.BoolAttribute{
                MarkdownDescription: "Whether this run pages its people as observers: they are kept informed, and acknowledging their page only says they have seen it - the incident or alert is not acknowledged, and nobody else's page stops.",
                Optional: true,
                Computed: true,
            },
            "last_executed_escalation_rule_id": schema.StringAttribute{
                MarkdownDescription: "ID of your On-Call Policy Last Executed Escalation Rule. The ID of a `oneuptime_escalation_rule`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_escalation_rule"),
            },
            "last_executed_escalation_rule_order": schema.NumberAttribute{
                MarkdownDescription: "Which escalation rule was executed?",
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
            "on_call_duty_policy_id": schema.StringAttribute{
                MarkdownDescription: "ID of the On-Call Policy this execution log is a run of. Required when you create one. Empty for a direct page: people, a team or an on-call schedule paged without an on-call policy. The ID of a `oneuptime_on_call_policy`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_on_call_policy"),
            },
            "on_call_policy_execution_repeat_count": schema.NumberAttribute{
                MarkdownDescription: "How many times did we execute this on-call policy?",
                Optional: true,
                Computed: true,
            },
            "page_again_number": schema.NumberAttribute{
                MarkdownDescription: "For a run that pages again because its record stayed acknowledged without being resolved: which time, from 1. Empty for every other run.",
                Optional: true,
                Computed: true,
            },
            "page_message": schema.StringAttribute{
                MarkdownDescription: "What the person who paged from Slack or Microsoft Teams wrote to the people this page reaches.",
                Optional: true,
                Computed: true,
            },
            "paging_started_early_reason": schema.StringAttribute{
                MarkdownDescription: "Why this run started paging before the working hours it waited for began: its record came to match an on-call rule that pages right away. Empty for every other run.",
                Optional: true,
                Computed: true,
            },
            "paging_starts_at": schema.StringAttribute{
                MarkdownDescription: "When this run starts paging, when it waited to: an on-call rule that pages only during working hours held it until they began. Empty when it paged straight away.",
                Computed: true,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "schedule_gap_retry_count": schema.NumberAttribute{
                MarkdownDescription: "How many times the current escalation rule has been re-sampled because its target schedule(s) momentarily had no on-call user.",
                Optional: true,
                Computed: true,
            },
            "status": schema.StringAttribute{
                MarkdownDescription: "Status of this execution.",
                Optional: true,
                Computed: true,
            },
            "status_message": schema.StringAttribute{
                MarkdownDescription: "Status message of this execution.",
                Optional: true,
                Computed: true,
            },
            "test_page_fire_drill_failure": schema.StringAttribute{
                MarkdownDescription: "For a test started by a monitor's fire drill: the failure the drill rehearsed, as its dialog named it - the criteria's name, and how long an alert stays open before an alert incident rule declares the incident tested. Empty for every other run. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "test_page_fire_drill_id": schema.StringAttribute{
                MarkdownDescription: "For a test started by a monitor's fire drill: the drill, the same on the test of every on-call policy it started. Empty for every other run.",
                Optional: true,
                Computed: true,
            },
            "test_page_fire_drill_monitor_id": schema.StringAttribute{
                MarkdownDescription: "For a test started by a monitor's fire drill: ID of the monitor whose failure the drill rehearsed. Empty for every other run, and once the monitor is deleted. The ID of a `oneuptime_monitor`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_monitor"),
            },
            "test_page_record_kind": schema.StringAttribute{
                MarkdownDescription: "For a test page: the kind of record it stands in for - Incident, IncidentEpisode, Alert or AlertEpisode - whose On-Call Rules it runs. Empty for every other run.",
                Optional: true,
                Computed: true,
            },
            "test_page_severity_id": schema.StringAttribute{
                MarkdownDescription: "For a test page: the incident or alert severity whose On-Call Rules it runs. Empty for every other run.",
                Optional: true,
                Computed: true,
            },
            "test_page_walks_escalation": schema.BoolAttribute{
                MarkdownDescription: "For a test of an on-call policy: whether it walks every escalation level, each after a short wait, rather than paging the first level only.",
                Optional: true,
                Computed: true,
            },
            "triggered_by_alert_episode_id": schema.StringAttribute{
                MarkdownDescription: "ID of the alert episode which triggered this on-call escalation policy. The ID of a `oneuptime_alert_episode`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_alert_episode"),
            },
            "triggered_by_alert_id": schema.StringAttribute{
                MarkdownDescription: "ID of the incident which triggered this on-call escalation policy. The ID of a `oneuptime_alert`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_alert"),
            },
            "triggered_by_incident_episode_id": schema.StringAttribute{
                MarkdownDescription: "ID of the incident episode which triggered this on-call escalation policy. The ID of a `oneuptime_incident_episode`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_incident_episode"),
            },
            "triggered_by_incident_id": schema.StringAttribute{
                MarkdownDescription: "ID of the incident which triggered this on-call escalation policy. The ID of a `oneuptime_incident`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_incident"),
            },
            "triggered_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who triggered this on-call policy. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "triggered_by_workflow_id": schema.StringAttribute{
                MarkdownDescription: "ID of the workflow whose step started this page, when a workflow did.",
                Optional: true,
                Computed: true,
            },
            "triggered_by_workflow_name": schema.StringAttribute{
                MarkdownDescription: "Name of the workflow whose step started this page, as it was then.",
                Optional: true,
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "user_notification_event_type": schema.StringAttribute{
                MarkdownDescription: "Type of event that triggered this on-call policy.",
                Optional: true,
                Computed: true,
            },
        },
    }
}

func (d *OnCallDutyExecutionLogDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *OnCallDutyExecutionLogDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data OnCallDutyExecutionLogDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.AcknowledgedByTeamId.IsNull() && !data.AcknowledgedByTeamId.IsUnknown() {
        filters["acknowledgedByTeamId"] = data.AcknowledgedByTeamId.ValueString()
        filterNames = append(filterNames, "acknowledged_by_team_id = "+fmt.Sprintf("%q", data.AcknowledgedByTeamId.ValueString()))
    }
    if !data.AcknowledgedByUserId.IsNull() && !data.AcknowledgedByUserId.IsUnknown() {
        filters["acknowledgedByUserId"] = data.AcknowledgedByUserId.ValueString()
        filterNames = append(filterNames, "acknowledged_by_user_id = "+fmt.Sprintf("%q", data.AcknowledgedByUserId.ValueString()))
    }
    if !data.AiHoldOutcome.IsNull() && !data.AiHoldOutcome.IsUnknown() {
        filters["aiHoldOutcome"] = data.AiHoldOutcome.ValueString()
        filterNames = append(filterNames, "ai_hold_outcome = "+fmt.Sprintf("%q", data.AiHoldOutcome.ValueString()))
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
    if !data.IsObserverPage.IsNull() && !data.IsObserverPage.IsUnknown() {
        filters["isObserverPage"] = data.IsObserverPage.ValueBool()
        filterNames = append(filterNames, "is_observer_page = "+fmt.Sprintf("%t", data.IsObserverPage.ValueBool()))
    }
    if !data.LastExecutedEscalationRuleId.IsNull() && !data.LastExecutedEscalationRuleId.IsUnknown() {
        filters["lastExecutedEscalationRuleId"] = data.LastExecutedEscalationRuleId.ValueString()
        filterNames = append(filterNames, "last_executed_escalation_rule_id = "+fmt.Sprintf("%q", data.LastExecutedEscalationRuleId.ValueString()))
    }
    if !data.LastExecutedEscalationRuleOrder.IsNull() && !data.LastExecutedEscalationRuleOrder.IsUnknown() {
        filters["lastExecutedEscalationRuleOrder"] = LookupNumber(data.LastExecutedEscalationRuleOrder)
        filterNames = append(filterNames, "last_executed_escalation_rule_order = "+data.LastExecutedEscalationRuleOrder.ValueBigFloat().String())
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
    if !data.OnCallDutyPolicyId.IsNull() && !data.OnCallDutyPolicyId.IsUnknown() {
        filters["onCallDutyPolicyId"] = data.OnCallDutyPolicyId.ValueString()
        filterNames = append(filterNames, "on_call_duty_policy_id = "+fmt.Sprintf("%q", data.OnCallDutyPolicyId.ValueString()))
    }
    if !data.OnCallPolicyExecutionRepeatCount.IsNull() && !data.OnCallPolicyExecutionRepeatCount.IsUnknown() {
        filters["onCallPolicyExecutionRepeatCount"] = LookupNumber(data.OnCallPolicyExecutionRepeatCount)
        filterNames = append(filterNames, "on_call_policy_execution_repeat_count = "+data.OnCallPolicyExecutionRepeatCount.ValueBigFloat().String())
    }
    if !data.PageAgainNumber.IsNull() && !data.PageAgainNumber.IsUnknown() {
        filters["pageAgainNumber"] = LookupNumber(data.PageAgainNumber)
        filterNames = append(filterNames, "page_again_number = "+data.PageAgainNumber.ValueBigFloat().String())
    }
    if !data.PageMessage.IsNull() && !data.PageMessage.IsUnknown() {
        filters["pageMessage"] = data.PageMessage.ValueString()
        filterNames = append(filterNames, "page_message = "+fmt.Sprintf("%q", data.PageMessage.ValueString()))
    }
    if !data.PagingStartedEarlyReason.IsNull() && !data.PagingStartedEarlyReason.IsUnknown() {
        filters["pagingStartedEarlyReason"] = data.PagingStartedEarlyReason.ValueString()
        filterNames = append(filterNames, "paging_started_early_reason = "+fmt.Sprintf("%q", data.PagingStartedEarlyReason.ValueString()))
    }
    if !data.ScheduleGapRetryCount.IsNull() && !data.ScheduleGapRetryCount.IsUnknown() {
        filters["scheduleGapRetryCount"] = LookupNumber(data.ScheduleGapRetryCount)
        filterNames = append(filterNames, "schedule_gap_retry_count = "+data.ScheduleGapRetryCount.ValueBigFloat().String())
    }
    if !data.Status.IsNull() && !data.Status.IsUnknown() {
        filters["status"] = data.Status.ValueString()
        filterNames = append(filterNames, "status = "+fmt.Sprintf("%q", data.Status.ValueString()))
    }
    if !data.StatusMessage.IsNull() && !data.StatusMessage.IsUnknown() {
        filters["statusMessage"] = data.StatusMessage.ValueString()
        filterNames = append(filterNames, "status_message = "+fmt.Sprintf("%q", data.StatusMessage.ValueString()))
    }
    if !data.TestPageFireDrillId.IsNull() && !data.TestPageFireDrillId.IsUnknown() {
        filters["testPageFireDrillId"] = data.TestPageFireDrillId.ValueString()
        filterNames = append(filterNames, "test_page_fire_drill_id = "+fmt.Sprintf("%q", data.TestPageFireDrillId.ValueString()))
    }
    if !data.TestPageFireDrillMonitorId.IsNull() && !data.TestPageFireDrillMonitorId.IsUnknown() {
        filters["testPageFireDrillMonitorId"] = data.TestPageFireDrillMonitorId.ValueString()
        filterNames = append(filterNames, "test_page_fire_drill_monitor_id = "+fmt.Sprintf("%q", data.TestPageFireDrillMonitorId.ValueString()))
    }
    if !data.TestPageRecordKind.IsNull() && !data.TestPageRecordKind.IsUnknown() {
        filters["testPageRecordKind"] = data.TestPageRecordKind.ValueString()
        filterNames = append(filterNames, "test_page_record_kind = "+fmt.Sprintf("%q", data.TestPageRecordKind.ValueString()))
    }
    if !data.TestPageSeverityId.IsNull() && !data.TestPageSeverityId.IsUnknown() {
        filters["testPageSeverityId"] = data.TestPageSeverityId.ValueString()
        filterNames = append(filterNames, "test_page_severity_id = "+fmt.Sprintf("%q", data.TestPageSeverityId.ValueString()))
    }
    if !data.TestPageWalksEscalation.IsNull() && !data.TestPageWalksEscalation.IsUnknown() {
        filters["testPageWalksEscalation"] = data.TestPageWalksEscalation.ValueBool()
        filterNames = append(filterNames, "test_page_walks_escalation = "+fmt.Sprintf("%t", data.TestPageWalksEscalation.ValueBool()))
    }
    if !data.TriggeredByAlertEpisodeId.IsNull() && !data.TriggeredByAlertEpisodeId.IsUnknown() {
        filters["triggeredByAlertEpisodeId"] = data.TriggeredByAlertEpisodeId.ValueString()
        filterNames = append(filterNames, "triggered_by_alert_episode_id = "+fmt.Sprintf("%q", data.TriggeredByAlertEpisodeId.ValueString()))
    }
    if !data.TriggeredByAlertId.IsNull() && !data.TriggeredByAlertId.IsUnknown() {
        filters["triggeredByAlertId"] = data.TriggeredByAlertId.ValueString()
        filterNames = append(filterNames, "triggered_by_alert_id = "+fmt.Sprintf("%q", data.TriggeredByAlertId.ValueString()))
    }
    if !data.TriggeredByIncidentEpisodeId.IsNull() && !data.TriggeredByIncidentEpisodeId.IsUnknown() {
        filters["triggeredByIncidentEpisodeId"] = data.TriggeredByIncidentEpisodeId.ValueString()
        filterNames = append(filterNames, "triggered_by_incident_episode_id = "+fmt.Sprintf("%q", data.TriggeredByIncidentEpisodeId.ValueString()))
    }
    if !data.TriggeredByIncidentId.IsNull() && !data.TriggeredByIncidentId.IsUnknown() {
        filters["triggeredByIncidentId"] = data.TriggeredByIncidentId.ValueString()
        filterNames = append(filterNames, "triggered_by_incident_id = "+fmt.Sprintf("%q", data.TriggeredByIncidentId.ValueString()))
    }
    if !data.TriggeredByUserId.IsNull() && !data.TriggeredByUserId.IsUnknown() {
        filters["triggeredByUserId"] = data.TriggeredByUserId.ValueString()
        filterNames = append(filterNames, "triggered_by_user_id = "+fmt.Sprintf("%q", data.TriggeredByUserId.ValueString()))
    }
    if !data.TriggeredByWorkflowId.IsNull() && !data.TriggeredByWorkflowId.IsUnknown() {
        filters["triggeredByWorkflowId"] = data.TriggeredByWorkflowId.ValueString()
        filterNames = append(filterNames, "triggered_by_workflow_id = "+fmt.Sprintf("%q", data.TriggeredByWorkflowId.ValueString()))
    }
    if !data.TriggeredByWorkflowName.IsNull() && !data.TriggeredByWorkflowName.IsUnknown() {
        filters["triggeredByWorkflowName"] = data.TriggeredByWorkflowName.ValueString()
        filterNames = append(filterNames, "triggered_by_workflow_name = "+fmt.Sprintf("%q", data.TriggeredByWorkflowName.ValueString()))
    }
    if !data.UserNotificationEventType.IsNull() && !data.UserNotificationEventType.IsUnknown() {
        filters["userNotificationEventType"] = data.UserNotificationEventType.ValueString()
        filterNames = append(filterNames, "user_notification_event_type = "+fmt.Sprintf("%q", data.UserNotificationEventType.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the on call duty execution log up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the on call duty execution log up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "acknowledgedAt": true,
        "acknowledgedByTeamId": true,
        "acknowledgedByUserId": true,
        "acknowledgementTimeoutStartedAt": true,
        "aiHoldOutcome": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "isObserverPage": true,
        "lastExecutedEscalationRuleId": true,
        "lastExecutedEscalationRuleOrder": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "onCallDutyPolicyId": true,
        "onCallPolicyExecutionRepeatCount": true,
        "pageAgainNumber": true,
        "pageMessage": true,
        "pagingStartedEarlyReason": true,
        "pagingStartsAt": true,
        "projectId": true,
        "scheduleGapRetryCount": true,
        "status": true,
        "statusMessage": true,
        "testPageFireDrillFailure": true,
        "testPageFireDrillId": true,
        "testPageFireDrillMonitorId": true,
        "testPageRecordKind": true,
        "testPageSeverityId": true,
        "testPageWalksEscalation": true,
        "triggeredByAlertEpisodeId": true,
        "triggeredByAlertId": true,
        "triggeredByIncidentEpisodeId": true,
        "triggeredByIncidentId": true,
        "triggeredByUserId": true,
        "triggeredByWorkflowId": true,
        "triggeredByWorkflowName": true,
        "updatedAt": true,
        "userNotificationEventType": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/on-call-duty-policy-execution-log/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read on_call_duty_execution_log, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No on call duty execution log found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read on_call_duty_execution_log: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/on-call-duty-policy-execution-log/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list on_call_duty_execution_log, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list on_call_duty_execution_log: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No on call duty execution log matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one on call duty execution log matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for on_call_duty_execution_log.")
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
    if obj, ok := item["acknowledgedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AcknowledgedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AcknowledgedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AcknowledgedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AcknowledgedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgedAt = types.StringNull()
        }
    } else if arr, ok := item["acknowledgedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AcknowledgedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgedAt = types.StringNull()
        }
    } else if val, ok := item["acknowledgedAt"].(string); ok {
        data.AcknowledgedAt = types.StringValue(val)
    } else {
        data.AcknowledgedAt = types.StringNull()
    }
    if obj, ok := item["acknowledgedByTeamId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AcknowledgedByTeamId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AcknowledgedByTeamId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AcknowledgedByTeamId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AcknowledgedByTeamId = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgedByTeamId = types.StringNull()
        }
    } else if arr, ok := item["acknowledgedByTeamId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AcknowledgedByTeamId = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgedByTeamId = types.StringNull()
        }
    } else if val, ok := item["acknowledgedByTeamId"].(string); ok {
        data.AcknowledgedByTeamId = types.StringValue(val)
    } else {
        data.AcknowledgedByTeamId = types.StringNull()
    }
    if obj, ok := item["acknowledgedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AcknowledgedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AcknowledgedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AcknowledgedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AcknowledgedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgedByUserId = types.StringNull()
        }
    } else if arr, ok := item["acknowledgedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AcknowledgedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgedByUserId = types.StringNull()
        }
    } else if val, ok := item["acknowledgedByUserId"].(string); ok {
        data.AcknowledgedByUserId = types.StringValue(val)
    } else {
        data.AcknowledgedByUserId = types.StringNull()
    }
    if obj, ok := item["acknowledgementTimeoutStartedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AcknowledgementTimeoutStartedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AcknowledgementTimeoutStartedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AcknowledgementTimeoutStartedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AcknowledgementTimeoutStartedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgementTimeoutStartedAt = types.StringNull()
        }
    } else if arr, ok := item["acknowledgementTimeoutStartedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AcknowledgementTimeoutStartedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AcknowledgementTimeoutStartedAt = types.StringNull()
        }
    } else if val, ok := item["acknowledgementTimeoutStartedAt"].(string); ok {
        data.AcknowledgementTimeoutStartedAt = types.StringValue(val)
    } else {
        data.AcknowledgementTimeoutStartedAt = types.StringNull()
    }
    if obj, ok := item["aiHoldOutcome"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiHoldOutcome = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiHoldOutcome = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiHoldOutcome = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiHoldOutcome = types.StringValue(string(jsonBytes))
        } else {
            data.AiHoldOutcome = types.StringNull()
        }
    } else if arr, ok := item["aiHoldOutcome"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiHoldOutcome = types.StringValue(string(jsonBytes))
        } else {
            data.AiHoldOutcome = types.StringNull()
        }
    } else if val, ok := item["aiHoldOutcome"].(string); ok {
        data.AiHoldOutcome = types.StringValue(val)
    } else {
        data.AiHoldOutcome = types.StringNull()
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
    if val, ok := item["isObserverPage"].(bool); ok {
        data.IsObserverPage = types.BoolValue(val)
    } else {
        data.IsObserverPage = types.BoolNull()
    }
    if obj, ok := item["lastExecutedEscalationRuleId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastExecutedEscalationRuleId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastExecutedEscalationRuleId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastExecutedEscalationRuleId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastExecutedEscalationRuleId = types.StringValue(string(jsonBytes))
        } else {
            data.LastExecutedEscalationRuleId = types.StringNull()
        }
    } else if arr, ok := item["lastExecutedEscalationRuleId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastExecutedEscalationRuleId = types.StringValue(string(jsonBytes))
        } else {
            data.LastExecutedEscalationRuleId = types.StringNull()
        }
    } else if val, ok := item["lastExecutedEscalationRuleId"].(string); ok {
        data.LastExecutedEscalationRuleId = types.StringValue(val)
    } else {
        data.LastExecutedEscalationRuleId = types.StringNull()
    }
    data.LastExecutedEscalationRuleOrder = NumberFromAPI(data.LastExecutedEscalationRuleOrder, item["lastExecutedEscalationRuleOrder"])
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
    if obj, ok := item["onCallDutyPolicyId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OnCallDutyPolicyId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OnCallDutyPolicyId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OnCallDutyPolicyId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OnCallDutyPolicyId = types.StringValue(string(jsonBytes))
        } else {
            data.OnCallDutyPolicyId = types.StringNull()
        }
    } else if arr, ok := item["onCallDutyPolicyId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OnCallDutyPolicyId = types.StringValue(string(jsonBytes))
        } else {
            data.OnCallDutyPolicyId = types.StringNull()
        }
    } else if val, ok := item["onCallDutyPolicyId"].(string); ok {
        data.OnCallDutyPolicyId = types.StringValue(val)
    } else {
        data.OnCallDutyPolicyId = types.StringNull()
    }
    data.OnCallPolicyExecutionRepeatCount = NumberFromAPI(data.OnCallPolicyExecutionRepeatCount, item["onCallPolicyExecutionRepeatCount"])
    data.PageAgainNumber = NumberFromAPI(data.PageAgainNumber, item["pageAgainNumber"])
    if obj, ok := item["pageMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PageMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PageMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PageMessage = types.StringValue(string(jsonBytes))
        } else {
            data.PageMessage = types.StringNull()
        }
    } else if arr, ok := item["pageMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PageMessage = types.StringValue(string(jsonBytes))
        } else {
            data.PageMessage = types.StringNull()
        }
    } else if val, ok := item["pageMessage"].(string); ok {
        data.PageMessage = types.StringValue(val)
    } else {
        data.PageMessage = types.StringNull()
    }
    if obj, ok := item["pagingStartedEarlyReason"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PagingStartedEarlyReason = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PagingStartedEarlyReason = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PagingStartedEarlyReason = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PagingStartedEarlyReason = types.StringValue(string(jsonBytes))
        } else {
            data.PagingStartedEarlyReason = types.StringNull()
        }
    } else if arr, ok := item["pagingStartedEarlyReason"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PagingStartedEarlyReason = types.StringValue(string(jsonBytes))
        } else {
            data.PagingStartedEarlyReason = types.StringNull()
        }
    } else if val, ok := item["pagingStartedEarlyReason"].(string); ok {
        data.PagingStartedEarlyReason = types.StringValue(val)
    } else {
        data.PagingStartedEarlyReason = types.StringNull()
    }
    if obj, ok := item["pagingStartsAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PagingStartsAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PagingStartsAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PagingStartsAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PagingStartsAt = types.StringValue(string(jsonBytes))
        } else {
            data.PagingStartsAt = types.StringNull()
        }
    } else if arr, ok := item["pagingStartsAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PagingStartsAt = types.StringValue(string(jsonBytes))
        } else {
            data.PagingStartsAt = types.StringNull()
        }
    } else if val, ok := item["pagingStartsAt"].(string); ok {
        data.PagingStartsAt = types.StringValue(val)
    } else {
        data.PagingStartsAt = types.StringNull()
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
    data.ScheduleGapRetryCount = NumberFromAPI(data.ScheduleGapRetryCount, item["scheduleGapRetryCount"])
    if obj, ok := item["status"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Status = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Status = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Status = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Status = types.StringValue(string(jsonBytes))
        } else {
            data.Status = types.StringNull()
        }
    } else if arr, ok := item["status"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Status = types.StringValue(string(jsonBytes))
        } else {
            data.Status = types.StringNull()
        }
    } else if val, ok := item["status"].(string); ok {
        data.Status = types.StringValue(val)
    } else {
        data.Status = types.StringNull()
    }
    if obj, ok := item["statusMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.StatusMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.StatusMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.StatusMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.StatusMessage = types.StringValue(string(jsonBytes))
        } else {
            data.StatusMessage = types.StringNull()
        }
    } else if arr, ok := item["statusMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.StatusMessage = types.StringValue(string(jsonBytes))
        } else {
            data.StatusMessage = types.StringNull()
        }
    } else if val, ok := item["statusMessage"].(string); ok {
        data.StatusMessage = types.StringValue(val)
    } else {
        data.StatusMessage = types.StringNull()
    }
    if obj, ok := item["testPageFireDrillFailure"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TestPageFireDrillFailure = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TestPageFireDrillFailure = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TestPageFireDrillFailure = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TestPageFireDrillFailure = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageFireDrillFailure = types.StringNull()
        }
    } else if arr, ok := item["testPageFireDrillFailure"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TestPageFireDrillFailure = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageFireDrillFailure = types.StringNull()
        }
    } else if val, ok := item["testPageFireDrillFailure"].(string); ok {
        data.TestPageFireDrillFailure = types.StringValue(val)
    } else {
        data.TestPageFireDrillFailure = types.StringNull()
    }
    if obj, ok := item["testPageFireDrillId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TestPageFireDrillId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TestPageFireDrillId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TestPageFireDrillId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TestPageFireDrillId = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageFireDrillId = types.StringNull()
        }
    } else if arr, ok := item["testPageFireDrillId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TestPageFireDrillId = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageFireDrillId = types.StringNull()
        }
    } else if val, ok := item["testPageFireDrillId"].(string); ok {
        data.TestPageFireDrillId = types.StringValue(val)
    } else {
        data.TestPageFireDrillId = types.StringNull()
    }
    if obj, ok := item["testPageFireDrillMonitorId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TestPageFireDrillMonitorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TestPageFireDrillMonitorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TestPageFireDrillMonitorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TestPageFireDrillMonitorId = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageFireDrillMonitorId = types.StringNull()
        }
    } else if arr, ok := item["testPageFireDrillMonitorId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TestPageFireDrillMonitorId = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageFireDrillMonitorId = types.StringNull()
        }
    } else if val, ok := item["testPageFireDrillMonitorId"].(string); ok {
        data.TestPageFireDrillMonitorId = types.StringValue(val)
    } else {
        data.TestPageFireDrillMonitorId = types.StringNull()
    }
    if obj, ok := item["testPageRecordKind"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TestPageRecordKind = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TestPageRecordKind = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TestPageRecordKind = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TestPageRecordKind = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageRecordKind = types.StringNull()
        }
    } else if arr, ok := item["testPageRecordKind"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TestPageRecordKind = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageRecordKind = types.StringNull()
        }
    } else if val, ok := item["testPageRecordKind"].(string); ok {
        data.TestPageRecordKind = types.StringValue(val)
    } else {
        data.TestPageRecordKind = types.StringNull()
    }
    if obj, ok := item["testPageSeverityId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TestPageSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TestPageSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TestPageSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TestPageSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageSeverityId = types.StringNull()
        }
    } else if arr, ok := item["testPageSeverityId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TestPageSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.TestPageSeverityId = types.StringNull()
        }
    } else if val, ok := item["testPageSeverityId"].(string); ok {
        data.TestPageSeverityId = types.StringValue(val)
    } else {
        data.TestPageSeverityId = types.StringNull()
    }
    if val, ok := item["testPageWalksEscalation"].(bool); ok {
        data.TestPageWalksEscalation = types.BoolValue(val)
    } else {
        data.TestPageWalksEscalation = types.BoolNull()
    }
    if obj, ok := item["triggeredByAlertEpisodeId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByAlertEpisodeId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByAlertEpisodeId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByAlertEpisodeId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByAlertEpisodeId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByAlertEpisodeId = types.StringNull()
        }
    } else if arr, ok := item["triggeredByAlertEpisodeId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByAlertEpisodeId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByAlertEpisodeId = types.StringNull()
        }
    } else if val, ok := item["triggeredByAlertEpisodeId"].(string); ok {
        data.TriggeredByAlertEpisodeId = types.StringValue(val)
    } else {
        data.TriggeredByAlertEpisodeId = types.StringNull()
    }
    if obj, ok := item["triggeredByAlertId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByAlertId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByAlertId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByAlertId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByAlertId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByAlertId = types.StringNull()
        }
    } else if arr, ok := item["triggeredByAlertId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByAlertId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByAlertId = types.StringNull()
        }
    } else if val, ok := item["triggeredByAlertId"].(string); ok {
        data.TriggeredByAlertId = types.StringValue(val)
    } else {
        data.TriggeredByAlertId = types.StringNull()
    }
    if obj, ok := item["triggeredByIncidentEpisodeId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByIncidentEpisodeId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByIncidentEpisodeId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByIncidentEpisodeId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByIncidentEpisodeId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByIncidentEpisodeId = types.StringNull()
        }
    } else if arr, ok := item["triggeredByIncidentEpisodeId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByIncidentEpisodeId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByIncidentEpisodeId = types.StringNull()
        }
    } else if val, ok := item["triggeredByIncidentEpisodeId"].(string); ok {
        data.TriggeredByIncidentEpisodeId = types.StringValue(val)
    } else {
        data.TriggeredByIncidentEpisodeId = types.StringNull()
    }
    if obj, ok := item["triggeredByIncidentId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByIncidentId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByIncidentId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByIncidentId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByIncidentId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByIncidentId = types.StringNull()
        }
    } else if arr, ok := item["triggeredByIncidentId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByIncidentId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByIncidentId = types.StringNull()
        }
    } else if val, ok := item["triggeredByIncidentId"].(string); ok {
        data.TriggeredByIncidentId = types.StringValue(val)
    } else {
        data.TriggeredByIncidentId = types.StringNull()
    }
    if obj, ok := item["triggeredByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByUserId = types.StringNull()
        }
    } else if arr, ok := item["triggeredByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByUserId = types.StringNull()
        }
    } else if val, ok := item["triggeredByUserId"].(string); ok {
        data.TriggeredByUserId = types.StringValue(val)
    } else {
        data.TriggeredByUserId = types.StringNull()
    }
    if obj, ok := item["triggeredByWorkflowId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByWorkflowId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByWorkflowId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByWorkflowId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByWorkflowId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByWorkflowId = types.StringNull()
        }
    } else if arr, ok := item["triggeredByWorkflowId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByWorkflowId = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByWorkflowId = types.StringNull()
        }
    } else if val, ok := item["triggeredByWorkflowId"].(string); ok {
        data.TriggeredByWorkflowId = types.StringValue(val)
    } else {
        data.TriggeredByWorkflowId = types.StringNull()
    }
    if obj, ok := item["triggeredByWorkflowName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriggeredByWorkflowName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriggeredByWorkflowName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriggeredByWorkflowName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriggeredByWorkflowName = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByWorkflowName = types.StringNull()
        }
    } else if arr, ok := item["triggeredByWorkflowName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriggeredByWorkflowName = types.StringValue(string(jsonBytes))
        } else {
            data.TriggeredByWorkflowName = types.StringNull()
        }
    } else if val, ok := item["triggeredByWorkflowName"].(string); ok {
        data.TriggeredByWorkflowName = types.StringValue(val)
    } else {
        data.TriggeredByWorkflowName = types.StringNull()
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
    if obj, ok := item["userNotificationEventType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UserNotificationEventType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UserNotificationEventType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UserNotificationEventType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UserNotificationEventType = types.StringValue(string(jsonBytes))
        } else {
            data.UserNotificationEventType = types.StringNull()
        }
    } else if arr, ok := item["userNotificationEventType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UserNotificationEventType = types.StringValue(string(jsonBytes))
        } else {
            data.UserNotificationEventType = types.StringNull()
        }
    } else if val, ok := item["userNotificationEventType"].(string); ok {
        data.UserNotificationEventType = types.StringValue(val)
    } else {
        data.UserNotificationEventType = types.StringNull()
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
