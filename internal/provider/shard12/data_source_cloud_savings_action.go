package shard12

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
var _ datasource.DataSource = &CloudSavingsActionDataSource{}

func NewCloudSavingsActionDataSource() datasource.DataSource {
    return &CloudSavingsActionDataSource{}
}

// CloudSavingsActionDataSource defines the data source implementation.
type CloudSavingsActionDataSource struct {
    client *Client
}

// CloudSavingsActionDataSourceModel describes the data source data model.
type CloudSavingsActionDataSourceModel struct {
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
    CloudAccountId types.String `tfsdk:"cloud_account_id"`
    CloudConnectionId types.String `tfsdk:"cloud_connection_id"`
    CloudResourceId types.String `tfsdk:"cloud_resource_id"`
    CloudOffHoursScheduleId types.String `tfsdk:"cloud_off_hours_schedule_id"`
    RecommendationId types.String `tfsdk:"recommendation_id"`
    ProviderValue types.String `tfsdk:"provider_value"`
    Kind types.String `tfsdk:"kind"`
    Status types.String `tfsdk:"status"`
    Origin types.String `tfsdk:"origin"`
    Environment types.String `tfsdk:"environment"`
    ResourceId types.String `tfsdk:"resource_id"`
    ResourceName types.String `tfsdk:"resource_name"`
    ResourceType types.String `tfsdk:"resource_type"`
    Region types.String `tfsdk:"region"`
    FromConfiguration types.String `tfsdk:"from_configuration"`
    ToConfiguration types.String `tfsdk:"to_configuration"`
    FinalSnapshot types.Bool `tfsdk:"final_snapshot"`
    Undo types.String `tfsdk:"undo"`
    MonthlySavings types.Number `tfsdk:"monthly_savings"`
    Currency types.String `tfsdk:"currency"`
    Target types.String `tfsdk:"target"`
    Progress types.String `tfsdk:"progress"`
    UndoProgress types.String `tfsdk:"undo_progress"`
    Summary types.String `tfsdk:"summary"`
    FailureMessage types.String `tfsdk:"failure_message"`
    NextStepAt types.String `tfsdk:"next_step_at"`
    RequestedByUserId types.String `tfsdk:"requested_by_user_id"`
    FirstApprovedByUserId types.String `tfsdk:"first_approved_by_user_id"`
    FirstApprovedAt types.String `tfsdk:"first_approved_at"`
    ApprovedByUserId types.String `tfsdk:"approved_by_user_id"`
    ApprovedAt types.String `tfsdk:"approved_at"`
    AutoRemediationRuleId types.String `tfsdk:"auto_remediation_rule_id"`
    AutoRemediationRuleName types.String `tfsdk:"auto_remediation_rule_name"`
    AppliedAt types.String `tfsdk:"applied_at"`
    FailedAt types.String `tfsdk:"failed_at"`
    DismissedByUserId types.String `tfsdk:"dismissed_by_user_id"`
    DismissedAt types.String `tfsdk:"dismissed_at"`
    DismissReason types.String `tfsdk:"dismiss_reason"`
    UndoneByUserId types.String `tfsdk:"undone_by_user_id"`
    UndoneAt types.String `tfsdk:"undone_at"`
    ExpiredAt types.String `tfsdk:"expired_at"`
    EndedAt types.String `tfsdk:"ended_at"`
    SavedHours types.Number `tfsdk:"saved_hours"`
    Measurement types.String `tfsdk:"measurement"`
    CostBeforeDaily types.Number `tfsdk:"cost_before_daily"`
    CostAfterDaily types.Number `tfsdk:"cost_after_daily"`
    RealisedMonthlySavings types.Number `tfsdk:"realised_monthly_savings"`
    MeasuredAt types.String `tfsdk:"measured_at"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
}

func (d *CloudSavingsActionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_cloud_savings_action"
}

func (d *CloudSavingsActionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Changes OneUptime proposes or makes in your connected clouds to act on a saving - stop an idle instance, delete an unattached disk, release an idle address, resize - with who approved each, whether it can be undone, and what the bill showed it saved. Written by OneUptime; not user-editable. Look up an existing cloud savings action by `id`, or by any of its other arguments (`approved_by_user_id`, `auto_remediation_rule_id`, `auto_remediation_rule_name`, ...): each one set must match, and exactly one cloud savings action may match them all.",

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
                MarkdownDescription: "ID of the project this change belongs to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "cloud_account_id": schema.StringAttribute{
                MarkdownDescription: "ID of the account the resource is in. The ID of a `oneuptime_cloud_account`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_account"),
            },
            "cloud_connection_id": schema.StringAttribute{
                MarkdownDescription: "ID of the connection the change is made through. The ID of a `oneuptime_cloud_connection`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_connection"),
            },
            "cloud_resource_id": schema.StringAttribute{
                MarkdownDescription: "ID of the resource the change is made to, when OneUptime holds it. The ID of a `oneuptime_cloud_resource`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_resource"),
            },
            "cloud_off_hours_schedule_id": schema.StringAttribute{
                MarkdownDescription: "ID of the off-hours schedule that stopped the resource, for a schedule's stop. The ID of a `oneuptime_off_hours_schedule`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_off_hours_schedule"),
            },
            "recommendation_id": schema.StringAttribute{
                MarkdownDescription: "The recommender's own id of the saving the change acts on, kept after the saving is gone from the recommender.",
                Optional: true,
                Computed: true,
            },
            "provider_value": schema.StringAttribute{
                MarkdownDescription: "Which cloud the resource is in: 'aws', 'azure' or 'gcp'.",
                Optional: true,
                Computed: true,
            },
            "kind": schema.StringAttribute{
                MarkdownDescription: "What the change does: StopInstance, StopDatabase, ChangeVolumeType, DeleteVolume, DeleteSnapshot, DeleteImage, ReleaseAddress, ResizeInstance or ResizeDatabase.",
                Optional: true,
                Computed: true,
            },
            "status": schema.StringAttribute{
                MarkdownDescription: "Where the change is: Proposed (waiting for an owner), Applying, Applied, AppliedWithoutAsking, Failed, Dismissed, Undoing, Undone, Expired, or Ended (an off-hours stop the schedule started again).",
                Optional: true,
                Computed: true,
            },
            "origin": schema.StringAttribute{
                MarkdownDescription: "Who started it: a Person who pressed Apply, an AI Rule, or an off-hours Schedule.",
                Optional: true,
                Computed: true,
            },
            "environment": schema.StringAttribute{
                MarkdownDescription: "Whether the resource was Production, NonProduction or Unknown when the change was proposed, from its tags, its account and its labels.",
                Optional: true,
                Computed: true,
            },
            "resource_id": schema.StringAttribute{
                MarkdownDescription: "The resource as its cloud names it: an ARN, an ARM id, a full resource name.",
                Optional: true,
                Computed: true,
            },
            "resource_name": schema.StringAttribute{
                MarkdownDescription: "What the resource is called.",
                Optional: true,
                Computed: true,
            },
            "resource_type": schema.StringAttribute{
                MarkdownDescription: "What kind of resource it is, in its cloud's words.",
                Optional: true,
                Computed: true,
            },
            "region": schema.StringAttribute{
                MarkdownDescription: "The Region or zone the resource is in; empty when none.",
                Optional: true,
                Computed: true,
            },
            "from_configuration": schema.StringAttribute{
                MarkdownDescription: "What the resource is before the change: a size, a class, a volume type.",
                Optional: true,
                Computed: true,
            },
            "to_configuration": schema.StringAttribute{
                MarkdownDescription: "What the change makes it: a size, a class, a volume type.",
                Optional: true,
                Computed: true,
            },
            "final_snapshot": schema.BoolAttribute{
                MarkdownDescription: "For a deleted disk: whether a final snapshot is taken first, which the disk can be made again from.",
                Optional: true,
                Computed: true,
            },
            "undo": schema.StringAttribute{
                MarkdownDescription: "Whether it can be undone: Undoable, FromSnapshot (made again from its final snapshot) or Never.",
                Optional: true,
                Computed: true,
            },
            "monthly_savings": schema.NumberAttribute{
                MarkdownDescription: "What the saving promised a month, in its currency.",
                Optional: true,
                Computed: true,
            },
            "currency": schema.StringAttribute{
                MarkdownDescription: "The currency the figures are in.",
                Optional: true,
                Computed: true,
            },
            "target": schema.StringAttribute{
                MarkdownDescription: "The resource as the change addresses it in its cloud: its id, Region or zone, and account. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "progress": schema.StringAttribute{
                MarkdownDescription: "Where the change is in its steps, and what it did: what undo puts back. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "undo_progress": schema.StringAttribute{
                MarkdownDescription: "Where taking the change back is in its steps. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "summary": schema.StringAttribute{
                MarkdownDescription: "What was done, in a sentence: what the timeline shows.",
                Optional: true,
                Computed: true,
            },
            "failure_message": schema.StringAttribute{
                MarkdownDescription: "Why the change, or its undo, failed, and what was done before it did.",
                Optional: true,
                Computed: true,
            },
            "next_step_at": schema.StringAttribute{
                MarkdownDescription: "When the change's next step is taken, while it is applying or being undone.",
                Computed: true,
            },
            "requested_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who pressed Apply. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "first_approved_by_user_id": schema.StringAttribute{
                MarkdownDescription: "For a change that needs two approvals: ID of the first person who approved it. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "first_approved_at": schema.StringAttribute{
                MarkdownDescription: "When the first of two approvals was given.",
                Computed: true,
            },
            "approved_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person whose approval made the change, and who it ran as. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "approved_at": schema.StringAttribute{
                MarkdownDescription: "When the change was approved.",
                Computed: true,
            },
            "auto_remediation_rule_id": schema.StringAttribute{
                MarkdownDescription: "ID of the AI rule for savings that proposed or made the change.",
                Optional: true,
                Computed: true,
            },
            "auto_remediation_rule_name": schema.StringAttribute{
                MarkdownDescription: "The name of the AI rule for savings that proposed or made the change, as it was then.",
                Optional: true,
                Computed: true,
            },
            "applied_at": schema.StringAttribute{
                MarkdownDescription: "When the change was made in the cloud.",
                Computed: true,
            },
            "failed_at": schema.StringAttribute{
                MarkdownDescription: "When the change failed.",
                Computed: true,
            },
            "dismissed_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who said no. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "dismissed_at": schema.StringAttribute{
                MarkdownDescription: "When the change was dismissed.",
                Computed: true,
            },
            "dismiss_reason": schema.StringAttribute{
                MarkdownDescription: "Why the change was dismissed.",
                Optional: true,
                Computed: true,
            },
            "undone_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who took the change back. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "undone_at": schema.StringAttribute{
                MarkdownDescription: "When the change was taken back.",
                Computed: true,
            },
            "expired_at": schema.StringAttribute{
                MarkdownDescription: "When a waiting change was no longer needed.",
                Computed: true,
            },
            "ended_at": schema.StringAttribute{
                MarkdownDescription: "For an off-hours stop: when the schedule started the resource again.",
                Computed: true,
            },
            "saved_hours": schema.NumberAttribute{
                MarkdownDescription: "For an off-hours stop: the hours the resource did not run.",
                Optional: true,
                Computed: true,
            },
            "measurement": schema.StringAttribute{
                MarkdownDescription: "What the bill says of the change: Measuring, Realised, NotSeen or CannotMeasure.",
                Optional: true,
                Computed: true,
            },
            "cost_before_daily": schema.NumberAttribute{
                MarkdownDescription: "What the resource cost a day over the days before the change, from its cloud's bill.",
                Optional: true,
                Computed: true,
            },
            "cost_after_daily": schema.NumberAttribute{
                MarkdownDescription: "What the resource cost a day over the days read after the change, from its cloud's bill.",
                Optional: true,
                Computed: true,
            },
            "realised_monthly_savings": schema.NumberAttribute{
                MarkdownDescription: "What the change saves a month as the bill shows it: the cost a day before less the cost a day after, made a month.",
                Optional: true,
                Computed: true,
            },
            "measured_at": schema.StringAttribute{
                MarkdownDescription: "When the bill was last read for the change.",
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the user who created this row (OneUptime writes it as root).",
                Optional: true,
                Computed: true,
            },
        },
    }
}

func (d *CloudSavingsActionDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *CloudSavingsActionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data CloudSavingsActionDataSourceModel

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
    if !data.CloudAccountId.IsNull() && !data.CloudAccountId.IsUnknown() {
        filters["cloudAccountId"] = data.CloudAccountId.ValueString()
        filterNames = append(filterNames, "cloud_account_id = "+fmt.Sprintf("%q", data.CloudAccountId.ValueString()))
    }
    if !data.CloudConnectionId.IsNull() && !data.CloudConnectionId.IsUnknown() {
        filters["cloudConnectionId"] = data.CloudConnectionId.ValueString()
        filterNames = append(filterNames, "cloud_connection_id = "+fmt.Sprintf("%q", data.CloudConnectionId.ValueString()))
    }
    if !data.CloudResourceId.IsNull() && !data.CloudResourceId.IsUnknown() {
        filters["cloudResourceId"] = data.CloudResourceId.ValueString()
        filterNames = append(filterNames, "cloud_resource_id = "+fmt.Sprintf("%q", data.CloudResourceId.ValueString()))
    }
    if !data.CloudOffHoursScheduleId.IsNull() && !data.CloudOffHoursScheduleId.IsUnknown() {
        filters["cloudOffHoursScheduleId"] = data.CloudOffHoursScheduleId.ValueString()
        filterNames = append(filterNames, "cloud_off_hours_schedule_id = "+fmt.Sprintf("%q", data.CloudOffHoursScheduleId.ValueString()))
    }
    if !data.RecommendationId.IsNull() && !data.RecommendationId.IsUnknown() {
        filters["recommendationId"] = data.RecommendationId.ValueString()
        filterNames = append(filterNames, "recommendation_id = "+fmt.Sprintf("%q", data.RecommendationId.ValueString()))
    }
    if !data.ProviderValue.IsNull() && !data.ProviderValue.IsUnknown() {
        filters["provider"] = data.ProviderValue.ValueString()
        filterNames = append(filterNames, "provider_value = "+fmt.Sprintf("%q", data.ProviderValue.ValueString()))
    }
    if !data.Kind.IsNull() && !data.Kind.IsUnknown() {
        filters["kind"] = data.Kind.ValueString()
        filterNames = append(filterNames, "kind = "+fmt.Sprintf("%q", data.Kind.ValueString()))
    }
    if !data.Status.IsNull() && !data.Status.IsUnknown() {
        filters["status"] = data.Status.ValueString()
        filterNames = append(filterNames, "status = "+fmt.Sprintf("%q", data.Status.ValueString()))
    }
    if !data.Origin.IsNull() && !data.Origin.IsUnknown() {
        filters["origin"] = data.Origin.ValueString()
        filterNames = append(filterNames, "origin = "+fmt.Sprintf("%q", data.Origin.ValueString()))
    }
    if !data.Environment.IsNull() && !data.Environment.IsUnknown() {
        filters["environment"] = data.Environment.ValueString()
        filterNames = append(filterNames, "environment = "+fmt.Sprintf("%q", data.Environment.ValueString()))
    }
    if !data.ResourceId.IsNull() && !data.ResourceId.IsUnknown() {
        filters["resourceId"] = data.ResourceId.ValueString()
        filterNames = append(filterNames, "resource_id = "+fmt.Sprintf("%q", data.ResourceId.ValueString()))
    }
    if !data.ResourceName.IsNull() && !data.ResourceName.IsUnknown() {
        filters["resourceName"] = data.ResourceName.ValueString()
        filterNames = append(filterNames, "resource_name = "+fmt.Sprintf("%q", data.ResourceName.ValueString()))
    }
    if !data.ResourceType.IsNull() && !data.ResourceType.IsUnknown() {
        filters["resourceType"] = data.ResourceType.ValueString()
        filterNames = append(filterNames, "resource_type = "+fmt.Sprintf("%q", data.ResourceType.ValueString()))
    }
    if !data.Region.IsNull() && !data.Region.IsUnknown() {
        filters["region"] = data.Region.ValueString()
        filterNames = append(filterNames, "region = "+fmt.Sprintf("%q", data.Region.ValueString()))
    }
    if !data.FromConfiguration.IsNull() && !data.FromConfiguration.IsUnknown() {
        filters["fromConfiguration"] = data.FromConfiguration.ValueString()
        filterNames = append(filterNames, "from_configuration = "+fmt.Sprintf("%q", data.FromConfiguration.ValueString()))
    }
    if !data.ToConfiguration.IsNull() && !data.ToConfiguration.IsUnknown() {
        filters["toConfiguration"] = data.ToConfiguration.ValueString()
        filterNames = append(filterNames, "to_configuration = "+fmt.Sprintf("%q", data.ToConfiguration.ValueString()))
    }
    if !data.FinalSnapshot.IsNull() && !data.FinalSnapshot.IsUnknown() {
        filters["finalSnapshot"] = data.FinalSnapshot.ValueBool()
        filterNames = append(filterNames, "final_snapshot = "+fmt.Sprintf("%t", data.FinalSnapshot.ValueBool()))
    }
    if !data.Undo.IsNull() && !data.Undo.IsUnknown() {
        filters["undo"] = data.Undo.ValueString()
        filterNames = append(filterNames, "undo = "+fmt.Sprintf("%q", data.Undo.ValueString()))
    }
    if !data.MonthlySavings.IsNull() && !data.MonthlySavings.IsUnknown() {
        filters["monthlySavings"] = LookupNumber(data.MonthlySavings)
        filterNames = append(filterNames, "monthly_savings = "+data.MonthlySavings.ValueBigFloat().String())
    }
    if !data.Currency.IsNull() && !data.Currency.IsUnknown() {
        filters["currency"] = data.Currency.ValueString()
        filterNames = append(filterNames, "currency = "+fmt.Sprintf("%q", data.Currency.ValueString()))
    }
    if !data.Summary.IsNull() && !data.Summary.IsUnknown() {
        filters["summary"] = data.Summary.ValueString()
        filterNames = append(filterNames, "summary = "+fmt.Sprintf("%q", data.Summary.ValueString()))
    }
    if !data.FailureMessage.IsNull() && !data.FailureMessage.IsUnknown() {
        filters["failureMessage"] = data.FailureMessage.ValueString()
        filterNames = append(filterNames, "failure_message = "+fmt.Sprintf("%q", data.FailureMessage.ValueString()))
    }
    if !data.RequestedByUserId.IsNull() && !data.RequestedByUserId.IsUnknown() {
        filters["requestedByUserId"] = data.RequestedByUserId.ValueString()
        filterNames = append(filterNames, "requested_by_user_id = "+fmt.Sprintf("%q", data.RequestedByUserId.ValueString()))
    }
    if !data.FirstApprovedByUserId.IsNull() && !data.FirstApprovedByUserId.IsUnknown() {
        filters["firstApprovedByUserId"] = data.FirstApprovedByUserId.ValueString()
        filterNames = append(filterNames, "first_approved_by_user_id = "+fmt.Sprintf("%q", data.FirstApprovedByUserId.ValueString()))
    }
    if !data.ApprovedByUserId.IsNull() && !data.ApprovedByUserId.IsUnknown() {
        filters["approvedByUserId"] = data.ApprovedByUserId.ValueString()
        filterNames = append(filterNames, "approved_by_user_id = "+fmt.Sprintf("%q", data.ApprovedByUserId.ValueString()))
    }
    if !data.AutoRemediationRuleId.IsNull() && !data.AutoRemediationRuleId.IsUnknown() {
        filters["autoRemediationRuleId"] = data.AutoRemediationRuleId.ValueString()
        filterNames = append(filterNames, "auto_remediation_rule_id = "+fmt.Sprintf("%q", data.AutoRemediationRuleId.ValueString()))
    }
    if !data.AutoRemediationRuleName.IsNull() && !data.AutoRemediationRuleName.IsUnknown() {
        filters["autoRemediationRuleName"] = data.AutoRemediationRuleName.ValueString()
        filterNames = append(filterNames, "auto_remediation_rule_name = "+fmt.Sprintf("%q", data.AutoRemediationRuleName.ValueString()))
    }
    if !data.DismissedByUserId.IsNull() && !data.DismissedByUserId.IsUnknown() {
        filters["dismissedByUserId"] = data.DismissedByUserId.ValueString()
        filterNames = append(filterNames, "dismissed_by_user_id = "+fmt.Sprintf("%q", data.DismissedByUserId.ValueString()))
    }
    if !data.DismissReason.IsNull() && !data.DismissReason.IsUnknown() {
        filters["dismissReason"] = data.DismissReason.ValueString()
        filterNames = append(filterNames, "dismiss_reason = "+fmt.Sprintf("%q", data.DismissReason.ValueString()))
    }
    if !data.UndoneByUserId.IsNull() && !data.UndoneByUserId.IsUnknown() {
        filters["undoneByUserId"] = data.UndoneByUserId.ValueString()
        filterNames = append(filterNames, "undone_by_user_id = "+fmt.Sprintf("%q", data.UndoneByUserId.ValueString()))
    }
    if !data.SavedHours.IsNull() && !data.SavedHours.IsUnknown() {
        filters["savedHours"] = LookupNumber(data.SavedHours)
        filterNames = append(filterNames, "saved_hours = "+data.SavedHours.ValueBigFloat().String())
    }
    if !data.Measurement.IsNull() && !data.Measurement.IsUnknown() {
        filters["measurement"] = data.Measurement.ValueString()
        filterNames = append(filterNames, "measurement = "+fmt.Sprintf("%q", data.Measurement.ValueString()))
    }
    if !data.CostBeforeDaily.IsNull() && !data.CostBeforeDaily.IsUnknown() {
        filters["costBeforeDaily"] = LookupNumber(data.CostBeforeDaily)
        filterNames = append(filterNames, "cost_before_daily = "+data.CostBeforeDaily.ValueBigFloat().String())
    }
    if !data.CostAfterDaily.IsNull() && !data.CostAfterDaily.IsUnknown() {
        filters["costAfterDaily"] = LookupNumber(data.CostAfterDaily)
        filterNames = append(filterNames, "cost_after_daily = "+data.CostAfterDaily.ValueBigFloat().String())
    }
    if !data.RealisedMonthlySavings.IsNull() && !data.RealisedMonthlySavings.IsUnknown() {
        filters["realisedMonthlySavings"] = LookupNumber(data.RealisedMonthlySavings)
        filterNames = append(filterNames, "realised_monthly_savings = "+data.RealisedMonthlySavings.ValueBigFloat().String())
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the cloud savings action up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the cloud savings action up by.",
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
        "cloudAccountId": true,
        "cloudConnectionId": true,
        "cloudResourceId": true,
        "cloudOffHoursScheduleId": true,
        "recommendationId": true,
        "provider": true,
        "kind": true,
        "status": true,
        "origin": true,
        "environment": true,
        "resourceId": true,
        "resourceName": true,
        "resourceType": true,
        "region": true,
        "fromConfiguration": true,
        "toConfiguration": true,
        "finalSnapshot": true,
        "undo": true,
        "monthlySavings": true,
        "currency": true,
        "target": true,
        "progress": true,
        "undoProgress": true,
        "summary": true,
        "failureMessage": true,
        "nextStepAt": true,
        "requestedByUserId": true,
        "firstApprovedByUserId": true,
        "firstApprovedAt": true,
        "approvedByUserId": true,
        "approvedAt": true,
        "autoRemediationRuleId": true,
        "autoRemediationRuleName": true,
        "appliedAt": true,
        "failedAt": true,
        "dismissedByUserId": true,
        "dismissedAt": true,
        "dismissReason": true,
        "undoneByUserId": true,
        "undoneAt": true,
        "expiredAt": true,
        "endedAt": true,
        "savedHours": true,
        "measurement": true,
        "costBeforeDaily": true,
        "costAfterDaily": true,
        "realisedMonthlySavings": true,
        "measuredAt": true,
        "createdByUserId": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/cloud-savings-action/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read cloud_savings_action, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No cloud savings action found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read cloud_savings_action: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/cloud-savings-action/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list cloud_savings_action, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list cloud_savings_action: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No cloud savings action matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one cloud savings action matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for cloud_savings_action.")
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
    if obj, ok := item["cloudConnectionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudConnectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudConnectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudConnectionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudConnectionId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudConnectionId = types.StringNull()
        }
    } else if arr, ok := item["cloudConnectionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudConnectionId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudConnectionId = types.StringNull()
        }
    } else if val, ok := item["cloudConnectionId"].(string); ok {
        data.CloudConnectionId = types.StringValue(val)
    } else {
        data.CloudConnectionId = types.StringNull()
    }
    if obj, ok := item["cloudResourceId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudResourceId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudResourceId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudResourceId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudResourceId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudResourceId = types.StringNull()
        }
    } else if arr, ok := item["cloudResourceId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudResourceId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudResourceId = types.StringNull()
        }
    } else if val, ok := item["cloudResourceId"].(string); ok {
        data.CloudResourceId = types.StringValue(val)
    } else {
        data.CloudResourceId = types.StringNull()
    }
    if obj, ok := item["cloudOffHoursScheduleId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudOffHoursScheduleId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudOffHoursScheduleId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudOffHoursScheduleId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudOffHoursScheduleId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudOffHoursScheduleId = types.StringNull()
        }
    } else if arr, ok := item["cloudOffHoursScheduleId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudOffHoursScheduleId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudOffHoursScheduleId = types.StringNull()
        }
    } else if val, ok := item["cloudOffHoursScheduleId"].(string); ok {
        data.CloudOffHoursScheduleId = types.StringValue(val)
    } else {
        data.CloudOffHoursScheduleId = types.StringNull()
    }
    if obj, ok := item["recommendationId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RecommendationId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RecommendationId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RecommendationId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RecommendationId = types.StringValue(string(jsonBytes))
        } else {
            data.RecommendationId = types.StringNull()
        }
    } else if arr, ok := item["recommendationId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RecommendationId = types.StringValue(string(jsonBytes))
        } else {
            data.RecommendationId = types.StringNull()
        }
    } else if val, ok := item["recommendationId"].(string); ok {
        data.RecommendationId = types.StringValue(val)
    } else {
        data.RecommendationId = types.StringNull()
    }
    if obj, ok := item["provider"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProviderValue = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProviderValue = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProviderValue = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProviderValue = types.StringValue(string(jsonBytes))
        } else {
            data.ProviderValue = types.StringNull()
        }
    } else if arr, ok := item["provider"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProviderValue = types.StringValue(string(jsonBytes))
        } else {
            data.ProviderValue = types.StringNull()
        }
    } else if val, ok := item["provider"].(string); ok {
        data.ProviderValue = types.StringValue(val)
    } else {
        data.ProviderValue = types.StringNull()
    }
    if obj, ok := item["kind"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Kind = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Kind = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Kind = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Kind = types.StringValue(string(jsonBytes))
        } else {
            data.Kind = types.StringNull()
        }
    } else if arr, ok := item["kind"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Kind = types.StringValue(string(jsonBytes))
        } else {
            data.Kind = types.StringNull()
        }
    } else if val, ok := item["kind"].(string); ok {
        data.Kind = types.StringValue(val)
    } else {
        data.Kind = types.StringNull()
    }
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
    if obj, ok := item["origin"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Origin = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Origin = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Origin = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Origin = types.StringValue(string(jsonBytes))
        } else {
            data.Origin = types.StringNull()
        }
    } else if arr, ok := item["origin"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Origin = types.StringValue(string(jsonBytes))
        } else {
            data.Origin = types.StringNull()
        }
    } else if val, ok := item["origin"].(string); ok {
        data.Origin = types.StringValue(val)
    } else {
        data.Origin = types.StringNull()
    }
    if obj, ok := item["environment"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Environment = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Environment = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Environment = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Environment = types.StringValue(string(jsonBytes))
        } else {
            data.Environment = types.StringNull()
        }
    } else if arr, ok := item["environment"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Environment = types.StringValue(string(jsonBytes))
        } else {
            data.Environment = types.StringNull()
        }
    } else if val, ok := item["environment"].(string); ok {
        data.Environment = types.StringValue(val)
    } else {
        data.Environment = types.StringNull()
    }
    if obj, ok := item["resourceId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResourceId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ResourceId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ResourceId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ResourceId = types.StringValue(string(jsonBytes))
        } else {
            data.ResourceId = types.StringNull()
        }
    } else if arr, ok := item["resourceId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ResourceId = types.StringValue(string(jsonBytes))
        } else {
            data.ResourceId = types.StringNull()
        }
    } else if val, ok := item["resourceId"].(string); ok {
        data.ResourceId = types.StringValue(val)
    } else {
        data.ResourceId = types.StringNull()
    }
    if obj, ok := item["resourceName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResourceName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ResourceName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ResourceName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ResourceName = types.StringValue(string(jsonBytes))
        } else {
            data.ResourceName = types.StringNull()
        }
    } else if arr, ok := item["resourceName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ResourceName = types.StringValue(string(jsonBytes))
        } else {
            data.ResourceName = types.StringNull()
        }
    } else if val, ok := item["resourceName"].(string); ok {
        data.ResourceName = types.StringValue(val)
    } else {
        data.ResourceName = types.StringNull()
    }
    if obj, ok := item["resourceType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResourceType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ResourceType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ResourceType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ResourceType = types.StringValue(string(jsonBytes))
        } else {
            data.ResourceType = types.StringNull()
        }
    } else if arr, ok := item["resourceType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ResourceType = types.StringValue(string(jsonBytes))
        } else {
            data.ResourceType = types.StringNull()
        }
    } else if val, ok := item["resourceType"].(string); ok {
        data.ResourceType = types.StringValue(val)
    } else {
        data.ResourceType = types.StringNull()
    }
    if obj, ok := item["region"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Region = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Region = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Region = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Region = types.StringValue(string(jsonBytes))
        } else {
            data.Region = types.StringNull()
        }
    } else if arr, ok := item["region"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Region = types.StringValue(string(jsonBytes))
        } else {
            data.Region = types.StringNull()
        }
    } else if val, ok := item["region"].(string); ok {
        data.Region = types.StringValue(val)
    } else {
        data.Region = types.StringNull()
    }
    if obj, ok := item["fromConfiguration"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FromConfiguration = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FromConfiguration = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FromConfiguration = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FromConfiguration = types.StringValue(string(jsonBytes))
        } else {
            data.FromConfiguration = types.StringNull()
        }
    } else if arr, ok := item["fromConfiguration"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FromConfiguration = types.StringValue(string(jsonBytes))
        } else {
            data.FromConfiguration = types.StringNull()
        }
    } else if val, ok := item["fromConfiguration"].(string); ok {
        data.FromConfiguration = types.StringValue(val)
    } else {
        data.FromConfiguration = types.StringNull()
    }
    if obj, ok := item["toConfiguration"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ToConfiguration = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ToConfiguration = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ToConfiguration = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ToConfiguration = types.StringValue(string(jsonBytes))
        } else {
            data.ToConfiguration = types.StringNull()
        }
    } else if arr, ok := item["toConfiguration"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ToConfiguration = types.StringValue(string(jsonBytes))
        } else {
            data.ToConfiguration = types.StringNull()
        }
    } else if val, ok := item["toConfiguration"].(string); ok {
        data.ToConfiguration = types.StringValue(val)
    } else {
        data.ToConfiguration = types.StringNull()
    }
    if val, ok := item["finalSnapshot"].(bool); ok {
        data.FinalSnapshot = types.BoolValue(val)
    } else {
        data.FinalSnapshot = types.BoolNull()
    }
    if obj, ok := item["undo"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Undo = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Undo = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Undo = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Undo = types.StringValue(string(jsonBytes))
        } else {
            data.Undo = types.StringNull()
        }
    } else if arr, ok := item["undo"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Undo = types.StringValue(string(jsonBytes))
        } else {
            data.Undo = types.StringNull()
        }
    } else if val, ok := item["undo"].(string); ok {
        data.Undo = types.StringValue(val)
    } else {
        data.Undo = types.StringNull()
    }
    data.MonthlySavings = NumberFromAPI(data.MonthlySavings, item["monthlySavings"])
    if obj, ok := item["currency"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Currency = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Currency = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Currency = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Currency = types.StringValue(string(jsonBytes))
        } else {
            data.Currency = types.StringNull()
        }
    } else if arr, ok := item["currency"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Currency = types.StringValue(string(jsonBytes))
        } else {
            data.Currency = types.StringNull()
        }
    } else if val, ok := item["currency"].(string); ok {
        data.Currency = types.StringValue(val)
    } else {
        data.Currency = types.StringNull()
    }
    if obj, ok := item["target"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Target = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Target = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Target = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Target = types.StringValue(string(jsonBytes))
        } else {
            data.Target = types.StringNull()
        }
    } else if arr, ok := item["target"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Target = types.StringValue(string(jsonBytes))
        } else {
            data.Target = types.StringNull()
        }
    } else if val, ok := item["target"].(string); ok {
        data.Target = types.StringValue(val)
    } else {
        data.Target = types.StringNull()
    }
    if obj, ok := item["progress"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Progress = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Progress = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Progress = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Progress = types.StringValue(string(jsonBytes))
        } else {
            data.Progress = types.StringNull()
        }
    } else if arr, ok := item["progress"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Progress = types.StringValue(string(jsonBytes))
        } else {
            data.Progress = types.StringNull()
        }
    } else if val, ok := item["progress"].(string); ok {
        data.Progress = types.StringValue(val)
    } else {
        data.Progress = types.StringNull()
    }
    if obj, ok := item["undoProgress"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UndoProgress = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UndoProgress = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UndoProgress = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UndoProgress = types.StringValue(string(jsonBytes))
        } else {
            data.UndoProgress = types.StringNull()
        }
    } else if arr, ok := item["undoProgress"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UndoProgress = types.StringValue(string(jsonBytes))
        } else {
            data.UndoProgress = types.StringNull()
        }
    } else if val, ok := item["undoProgress"].(string); ok {
        data.UndoProgress = types.StringValue(val)
    } else {
        data.UndoProgress = types.StringNull()
    }
    if obj, ok := item["summary"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Summary = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Summary = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Summary = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Summary = types.StringValue(string(jsonBytes))
        } else {
            data.Summary = types.StringNull()
        }
    } else if arr, ok := item["summary"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Summary = types.StringValue(string(jsonBytes))
        } else {
            data.Summary = types.StringNull()
        }
    } else if val, ok := item["summary"].(string); ok {
        data.Summary = types.StringValue(val)
    } else {
        data.Summary = types.StringNull()
    }
    if obj, ok := item["failureMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FailureMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FailureMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FailureMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FailureMessage = types.StringValue(string(jsonBytes))
        } else {
            data.FailureMessage = types.StringNull()
        }
    } else if arr, ok := item["failureMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FailureMessage = types.StringValue(string(jsonBytes))
        } else {
            data.FailureMessage = types.StringNull()
        }
    } else if val, ok := item["failureMessage"].(string); ok {
        data.FailureMessage = types.StringValue(val)
    } else {
        data.FailureMessage = types.StringNull()
    }
    if obj, ok := item["nextStepAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextStepAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextStepAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextStepAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextStepAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextStepAt = types.StringNull()
        }
    } else if arr, ok := item["nextStepAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextStepAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextStepAt = types.StringNull()
        }
    } else if val, ok := item["nextStepAt"].(string); ok {
        data.NextStepAt = types.StringValue(val)
    } else {
        data.NextStepAt = types.StringNull()
    }
    if obj, ok := item["requestedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RequestedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RequestedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RequestedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RequestedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.RequestedByUserId = types.StringNull()
        }
    } else if arr, ok := item["requestedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RequestedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.RequestedByUserId = types.StringNull()
        }
    } else if val, ok := item["requestedByUserId"].(string); ok {
        data.RequestedByUserId = types.StringValue(val)
    } else {
        data.RequestedByUserId = types.StringNull()
    }
    if obj, ok := item["firstApprovedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FirstApprovedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FirstApprovedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FirstApprovedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FirstApprovedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.FirstApprovedByUserId = types.StringNull()
        }
    } else if arr, ok := item["firstApprovedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FirstApprovedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.FirstApprovedByUserId = types.StringNull()
        }
    } else if val, ok := item["firstApprovedByUserId"].(string); ok {
        data.FirstApprovedByUserId = types.StringValue(val)
    } else {
        data.FirstApprovedByUserId = types.StringNull()
    }
    if obj, ok := item["firstApprovedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FirstApprovedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FirstApprovedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FirstApprovedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FirstApprovedAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstApprovedAt = types.StringNull()
        }
    } else if arr, ok := item["firstApprovedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FirstApprovedAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstApprovedAt = types.StringNull()
        }
    } else if val, ok := item["firstApprovedAt"].(string); ok {
        data.FirstApprovedAt = types.StringValue(val)
    } else {
        data.FirstApprovedAt = types.StringNull()
    }
    if obj, ok := item["approvedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ApprovedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ApprovedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ApprovedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ApprovedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ApprovedByUserId = types.StringNull()
        }
    } else if arr, ok := item["approvedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ApprovedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ApprovedByUserId = types.StringNull()
        }
    } else if val, ok := item["approvedByUserId"].(string); ok {
        data.ApprovedByUserId = types.StringValue(val)
    } else {
        data.ApprovedByUserId = types.StringNull()
    }
    if obj, ok := item["approvedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ApprovedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ApprovedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ApprovedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ApprovedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ApprovedAt = types.StringNull()
        }
    } else if arr, ok := item["approvedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ApprovedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ApprovedAt = types.StringNull()
        }
    } else if val, ok := item["approvedAt"].(string); ok {
        data.ApprovedAt = types.StringValue(val)
    } else {
        data.ApprovedAt = types.StringNull()
    }
    if obj, ok := item["autoRemediationRuleId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AutoRemediationRuleId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AutoRemediationRuleId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AutoRemediationRuleId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AutoRemediationRuleId = types.StringValue(string(jsonBytes))
        } else {
            data.AutoRemediationRuleId = types.StringNull()
        }
    } else if arr, ok := item["autoRemediationRuleId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AutoRemediationRuleId = types.StringValue(string(jsonBytes))
        } else {
            data.AutoRemediationRuleId = types.StringNull()
        }
    } else if val, ok := item["autoRemediationRuleId"].(string); ok {
        data.AutoRemediationRuleId = types.StringValue(val)
    } else {
        data.AutoRemediationRuleId = types.StringNull()
    }
    if obj, ok := item["autoRemediationRuleName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AutoRemediationRuleName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AutoRemediationRuleName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AutoRemediationRuleName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AutoRemediationRuleName = types.StringValue(string(jsonBytes))
        } else {
            data.AutoRemediationRuleName = types.StringNull()
        }
    } else if arr, ok := item["autoRemediationRuleName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AutoRemediationRuleName = types.StringValue(string(jsonBytes))
        } else {
            data.AutoRemediationRuleName = types.StringNull()
        }
    } else if val, ok := item["autoRemediationRuleName"].(string); ok {
        data.AutoRemediationRuleName = types.StringValue(val)
    } else {
        data.AutoRemediationRuleName = types.StringNull()
    }
    if obj, ok := item["appliedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AppliedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AppliedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AppliedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AppliedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AppliedAt = types.StringNull()
        }
    } else if arr, ok := item["appliedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AppliedAt = types.StringValue(string(jsonBytes))
        } else {
            data.AppliedAt = types.StringNull()
        }
    } else if val, ok := item["appliedAt"].(string); ok {
        data.AppliedAt = types.StringValue(val)
    } else {
        data.AppliedAt = types.StringNull()
    }
    if obj, ok := item["failedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FailedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FailedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FailedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FailedAt = types.StringValue(string(jsonBytes))
        } else {
            data.FailedAt = types.StringNull()
        }
    } else if arr, ok := item["failedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FailedAt = types.StringValue(string(jsonBytes))
        } else {
            data.FailedAt = types.StringNull()
        }
    } else if val, ok := item["failedAt"].(string); ok {
        data.FailedAt = types.StringValue(val)
    } else {
        data.FailedAt = types.StringNull()
    }
    if obj, ok := item["dismissedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DismissedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DismissedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DismissedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DismissedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.DismissedByUserId = types.StringNull()
        }
    } else if arr, ok := item["dismissedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DismissedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.DismissedByUserId = types.StringNull()
        }
    } else if val, ok := item["dismissedByUserId"].(string); ok {
        data.DismissedByUserId = types.StringValue(val)
    } else {
        data.DismissedByUserId = types.StringNull()
    }
    if obj, ok := item["dismissedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DismissedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DismissedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DismissedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DismissedAt = types.StringValue(string(jsonBytes))
        } else {
            data.DismissedAt = types.StringNull()
        }
    } else if arr, ok := item["dismissedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DismissedAt = types.StringValue(string(jsonBytes))
        } else {
            data.DismissedAt = types.StringNull()
        }
    } else if val, ok := item["dismissedAt"].(string); ok {
        data.DismissedAt = types.StringValue(val)
    } else {
        data.DismissedAt = types.StringNull()
    }
    if obj, ok := item["dismissReason"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DismissReason = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DismissReason = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DismissReason = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DismissReason = types.StringValue(string(jsonBytes))
        } else {
            data.DismissReason = types.StringNull()
        }
    } else if arr, ok := item["dismissReason"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DismissReason = types.StringValue(string(jsonBytes))
        } else {
            data.DismissReason = types.StringNull()
        }
    } else if val, ok := item["dismissReason"].(string); ok {
        data.DismissReason = types.StringValue(val)
    } else {
        data.DismissReason = types.StringNull()
    }
    if obj, ok := item["undoneByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UndoneByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UndoneByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UndoneByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UndoneByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.UndoneByUserId = types.StringNull()
        }
    } else if arr, ok := item["undoneByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UndoneByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.UndoneByUserId = types.StringNull()
        }
    } else if val, ok := item["undoneByUserId"].(string); ok {
        data.UndoneByUserId = types.StringValue(val)
    } else {
        data.UndoneByUserId = types.StringNull()
    }
    if obj, ok := item["undoneAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UndoneAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UndoneAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UndoneAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UndoneAt = types.StringValue(string(jsonBytes))
        } else {
            data.UndoneAt = types.StringNull()
        }
    } else if arr, ok := item["undoneAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UndoneAt = types.StringValue(string(jsonBytes))
        } else {
            data.UndoneAt = types.StringNull()
        }
    } else if val, ok := item["undoneAt"].(string); ok {
        data.UndoneAt = types.StringValue(val)
    } else {
        data.UndoneAt = types.StringNull()
    }
    if obj, ok := item["expiredAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ExpiredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ExpiredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ExpiredAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ExpiredAt = types.StringValue(string(jsonBytes))
        } else {
            data.ExpiredAt = types.StringNull()
        }
    } else if arr, ok := item["expiredAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ExpiredAt = types.StringValue(string(jsonBytes))
        } else {
            data.ExpiredAt = types.StringNull()
        }
    } else if val, ok := item["expiredAt"].(string); ok {
        data.ExpiredAt = types.StringValue(val)
    } else {
        data.ExpiredAt = types.StringNull()
    }
    if obj, ok := item["endedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EndedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EndedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EndedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EndedAt = types.StringValue(string(jsonBytes))
        } else {
            data.EndedAt = types.StringNull()
        }
    } else if arr, ok := item["endedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EndedAt = types.StringValue(string(jsonBytes))
        } else {
            data.EndedAt = types.StringNull()
        }
    } else if val, ok := item["endedAt"].(string); ok {
        data.EndedAt = types.StringValue(val)
    } else {
        data.EndedAt = types.StringNull()
    }
    data.SavedHours = NumberFromAPI(data.SavedHours, item["savedHours"])
    if obj, ok := item["measurement"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Measurement = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Measurement = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Measurement = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Measurement = types.StringValue(string(jsonBytes))
        } else {
            data.Measurement = types.StringNull()
        }
    } else if arr, ok := item["measurement"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Measurement = types.StringValue(string(jsonBytes))
        } else {
            data.Measurement = types.StringNull()
        }
    } else if val, ok := item["measurement"].(string); ok {
        data.Measurement = types.StringValue(val)
    } else {
        data.Measurement = types.StringNull()
    }
    data.CostBeforeDaily = NumberFromAPI(data.CostBeforeDaily, item["costBeforeDaily"])
    data.CostAfterDaily = NumberFromAPI(data.CostAfterDaily, item["costAfterDaily"])
    data.RealisedMonthlySavings = NumberFromAPI(data.RealisedMonthlySavings, item["realisedMonthlySavings"])
    if obj, ok := item["measuredAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MeasuredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MeasuredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MeasuredAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MeasuredAt = types.StringValue(string(jsonBytes))
        } else {
            data.MeasuredAt = types.StringNull()
        }
    } else if arr, ok := item["measuredAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MeasuredAt = types.StringValue(string(jsonBytes))
        } else {
            data.MeasuredAt = types.StringNull()
        }
    } else if val, ok := item["measuredAt"].(string); ok {
        data.MeasuredAt = types.StringValue(val)
    } else {
        data.MeasuredAt = types.StringNull()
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

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
