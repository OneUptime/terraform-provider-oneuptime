package shard09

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
var _ datasource.DataSource = &CloudBudgetDataSource{}

func NewCloudBudgetDataSource() datasource.DataSource {
    return &CloudBudgetDataSource{}
}

// CloudBudgetDataSource defines the data source implementation.
type CloudBudgetDataSource struct {
    client *Client
}

// CloudBudgetDataSourceModel describes the data source data model.
type CloudBudgetDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    AlertOnAnomaly types.Bool `tfsdk:"alert_on_anomaly"`
    AlertOnProjection types.Bool `tfsdk:"alert_on_projection"`
    AlertSeverityId types.String `tfsdk:"alert_severity_id"`
    AlertState types.String `tfsdk:"alert_state"`
    AlertThresholds types.String `tfsdk:"alert_thresholds"`
    CloudAccountId types.String `tfsdk:"cloud_account_id"`
    CloudCostGroupId types.String `tfsdk:"cloud_cost_group_id"`
    CostBasis types.String `tfsdk:"cost_basis"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    Currency types.String `tfsdk:"currency"`
    Description types.String `tfsdk:"description"`
    FilterRules types.String `tfsdk:"filter_rules"`
    FiscalYearStartMonth types.Number `tfsdk:"fiscal_year_start_month"`
    IsEnabled types.Bool `tfsdk:"is_enabled"`
    LastCheckedAt types.String `tfsdk:"last_checked_at"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    MonthlyAmount types.Number `tfsdk:"monthly_amount"`
    MonthlyPlan types.String `tfsdk:"monthly_plan"`
    Name types.String `tfsdk:"name"`
    NotifyCostGroupTeam types.Bool `tfsdk:"notify_cost_group_team"`
    NotifyTeams types.Set `tfsdk:"notify_teams"`
    NotifyUsers types.Set `tfsdk:"notify_users"`
    OnCallDutyPolicies types.Set `tfsdk:"on_call_duty_policies"`
    Period types.String `tfsdk:"period"`
    PlanSplit types.String `tfsdk:"plan_split"`
    ProjectId types.String `tfsdk:"project_id"`
    ProjectedThisMonth types.Number `tfsdk:"projected_this_month"`
    ProjectedThisPeriod types.Number `tfsdk:"projected_this_period"`
    Scope types.String `tfsdk:"scope"`
    SpentThisMonth types.Number `tfsdk:"spent_this_month"`
    SpentThisPeriod types.Number `tfsdk:"spent_this_period"`
    UnusualDayThreshold types.Number `tfsdk:"unusual_day_threshold"`
    UnusualDayThresholdUnit types.String `tfsdk:"unusual_day_threshold_unit"`
    UpdatedAt types.String `tfsdk:"updated_at"`
}

func (d *CloudBudgetDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_cloud_budget"
}

func (d *CloudBudgetDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Budgets for what your connected clouds cost: for every account, one account, a cost group or a filter of services, Regions and tags, each month, quarter or year. OneUptime tells the budget's people as the spend passes each threshold, and alerts at the budget and when the period is on course to pass it. Look up an existing cloud budget by `id`, or by any of its other arguments (`name`, `alert_on_anomaly`, `alert_on_projection`, ...): each one set must match, and exactly one cloud budget may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "alert_on_anomaly": schema.BoolAttribute{
                MarkdownDescription: "Also alert when a day costs far more than usual: a service at twice its usual day, or the whole account at one and a half times.",
                Optional: true,
                Computed: true,
            },
            "alert_on_projection": schema.BoolAttribute{
                MarkdownDescription: "Also alert when the period is on course to pass the budget - the rest of this month at the pace of the last full week, the months after it as forecast - before the money is spent.",
                Optional: true,
                Computed: true,
            },
            "alert_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the severity of the alerts the budget raises. Empty: the project's least severe. The ID of a `oneuptime_alert_severity`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_alert_severity"),
            },
            "alert_state": schema.StringAttribute{
                MarkdownDescription: "Which of this period's alerts the budget raised: the period, the thresholds its spend passed, whether its projection alerted, the unusual days alerted and the alerts raised. Written by OneUptime as it checks the budget. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "alert_thresholds": schema.StringAttribute{
                MarkdownDescription: "The shares of the budget, in percent, comma separated, that tell someone the first time in a period the spend passes each: below 100 the budget's people, with no alert when it names any; from 100, an alert.",
                Optional: true,
                Computed: true,
            },
            "cloud_account_id": schema.StringAttribute{
                MarkdownDescription: "ID of the account the budget is for. Empty: every account of the project. The ID of a `oneuptime_cloud_account`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_account"),
            },
            "cloud_cost_group_id": schema.StringAttribute{
                MarkdownDescription: "ID of the cost group the budget is for, when its scope is costGroup. The ID of a `oneuptime_cloud_cost_group`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_cost_group"),
            },
            "cost_basis": schema.StringAttribute{
                MarkdownDescription: "The cost the budget watches: billed, amortized or net. Empty follows the project's cost basis, set in Cloud settings.",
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
                MarkdownDescription: "ID of the user who created this budget. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "currency": schema.StringAttribute{
                MarkdownDescription: "The currency of the amount, as the clouds bill the accounts: an account billed in another is not counted.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "What the budget is for, in your team's words.",
                Optional: true,
                Computed: true,
            },
            "filter_rules": schema.StringAttribute{
                MarkdownDescription: "The costs a filter budget counts, as a cost group's rules are written: a list of rules, any of which matches. A rule is {\"conditions\": [...]}, all of which must match; a condition is {\"field\", \"operator\", \"values\"} and, for a tag, \"key\". Fields: account, provider, service, region, resource, tag, ownerTeam, label, environment, app, kubernetesCluster, kubernetesNamespace. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "fiscal_year_start_month": schema.NumberAttribute{
                MarkdownDescription: "The month a quarterly or yearly budget's year starts in, 1 (January) to 12 (December): 4 for a fiscal year from April.",
                Optional: true,
                Computed: true,
            },
            "is_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether the budget is watched and raises alerts.",
                Optional: true,
                Computed: true,
            },
            "last_checked_at": schema.StringAttribute{
                MarkdownDescription: "When the budget was last compared with what the accounts cost.",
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
            "monthly_amount": schema.NumberAttribute{
                MarkdownDescription: "What each period may cost, in its currency. A year split by month: the year's total.",
                Optional: true,
                Computed: true,
            },
            "monthly_plan": schema.StringAttribute{
                MarkdownDescription: "A yearly budget's twelve monthly amounts, in its currency, from the fiscal year's first month on, when its Plan is byMonth. Their total is the budget's amount. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "What the budget is called.",
                Optional: true,
                Computed: true,
            },
            "notify_cost_group_team": schema.BoolAttribute{
                MarkdownDescription: "For a cost group's budget: whether the group's team is notified, with the Notify Users and Notify Teams.",
                Optional: true,
                Computed: true,
            },
            "notify_teams": schema.SetAttribute{
                MarkdownDescription: "The teams whose members are told as the spend passes each threshold, each through their own notification settings. Below 100% they are told with no alert; from 100% they own the alert. IDs of `oneuptime_team` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "notify_users": schema.SetAttribute{
                MarkdownDescription: "The people told as the spend passes each threshold, each through their own notification settings. Below 100% they are told with no alert; from 100% they own the alert. IDs of `oneuptime_user` records.",
                Computed: true,
                ElementType: types.StringType,
            },
            "on_call_duty_policies": schema.SetAttribute{
                MarkdownDescription: "The on-call policies the budget's alerts page. IDs of `oneuptime_on_call_policy` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "period": schema.StringAttribute{
                MarkdownDescription: "How long the amount is for: month (a calendar month), quarter or year. Quarters and years start in the Fiscal Year Start Month. All in UTC, as the clouds bill.",
                Optional: true,
                Computed: true,
            },
            "plan_split": schema.StringAttribute{
                MarkdownDescription: "How a yearly budget's amount is spread: none (the whole year), equal (twelve equal months) or byMonth (the Monthly Plan's amounts). A split budget is checked month by month against each month's share.",
                Optional: true,
                Computed: true,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of the project this budget belongs to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "projected_this_month": schema.NumberAttribute{
                MarkdownDescription: "What the accounts are on course to cost this month, at the pace of the last full week, when last checked.",
                Optional: true,
                Computed: true,
            },
            "projected_this_period": schema.NumberAttribute{
                MarkdownDescription: "What the budget's scope is on course to cost by the end of its period, when last checked: the rest of this month at the pace of the last full week, and the period's later months as forecast.",
                Optional: true,
                Computed: true,
            },
            "scope": schema.StringAttribute{
                MarkdownDescription: "What the budget counts: allAccounts (every account), account (the Cloud Account ID's), costGroup (the Cloud Cost Group ID's, as its rules sort the spend now) or filter (the costs the Filter's rules match). When a write leaves it out, what the write gives the budget decides: a cost group, else a filter, else an account. An update that gives none of them leaves it as it is.",
                Optional: true,
                Computed: true,
            },
            "spent_this_month": schema.NumberAttribute{
                MarkdownDescription: "What the accounts cost this month so far, when last checked.",
                Optional: true,
                Computed: true,
            },
            "spent_this_period": schema.NumberAttribute{
                MarkdownDescription: "What the budget's scope cost in its current period so far (its month, quarter or year), when last checked.",
                Optional: true,
                Computed: true,
            },
            "unusual_day_threshold": schema.NumberAttribute{
                MarkdownDescription: "How far above its usual a day of the budget's scope must cost to be unusual, in the Unusual Day Threshold Unit. Empty: the project-wide rule (a service at twice its usual day, the scope at one and a half times). Changed on its own, it stays in the unit it is in. Emptied, it takes the unit along.",
                Optional: true,
                Computed: true,
            },
            "unusual_day_threshold_unit": schema.StringAttribute{
                MarkdownDescription: "What the Unusual Day Threshold is: amount (in the budget's currency) or percent (of the usual day, up to 1000, with at least 10 more than usual). When a write leaves it out, the threshold keeps the unit it has, and a new one is an amount. A budget without a threshold has no unit.",
                Optional: true,
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
        },
    }
}

func (d *CloudBudgetDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *CloudBudgetDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data CloudBudgetDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.AlertOnAnomaly.IsNull() && !data.AlertOnAnomaly.IsUnknown() {
        filters["alertOnAnomaly"] = data.AlertOnAnomaly.ValueBool()
        filterNames = append(filterNames, "alert_on_anomaly = "+fmt.Sprintf("%t", data.AlertOnAnomaly.ValueBool()))
    }
    if !data.AlertOnProjection.IsNull() && !data.AlertOnProjection.IsUnknown() {
        filters["alertOnProjection"] = data.AlertOnProjection.ValueBool()
        filterNames = append(filterNames, "alert_on_projection = "+fmt.Sprintf("%t", data.AlertOnProjection.ValueBool()))
    }
    if !data.AlertSeverityId.IsNull() && !data.AlertSeverityId.IsUnknown() {
        filters["alertSeverityId"] = data.AlertSeverityId.ValueString()
        filterNames = append(filterNames, "alert_severity_id = "+fmt.Sprintf("%q", data.AlertSeverityId.ValueString()))
    }
    if !data.AlertThresholds.IsNull() && !data.AlertThresholds.IsUnknown() {
        filters["alertThresholds"] = data.AlertThresholds.ValueString()
        filterNames = append(filterNames, "alert_thresholds = "+fmt.Sprintf("%q", data.AlertThresholds.ValueString()))
    }
    if !data.CloudAccountId.IsNull() && !data.CloudAccountId.IsUnknown() {
        filters["cloudAccountId"] = data.CloudAccountId.ValueString()
        filterNames = append(filterNames, "cloud_account_id = "+fmt.Sprintf("%q", data.CloudAccountId.ValueString()))
    }
    if !data.CloudCostGroupId.IsNull() && !data.CloudCostGroupId.IsUnknown() {
        filters["cloudCostGroupId"] = data.CloudCostGroupId.ValueString()
        filterNames = append(filterNames, "cloud_cost_group_id = "+fmt.Sprintf("%q", data.CloudCostGroupId.ValueString()))
    }
    if !data.CostBasis.IsNull() && !data.CostBasis.IsUnknown() {
        filters["costBasis"] = data.CostBasis.ValueString()
        filterNames = append(filterNames, "cost_basis = "+fmt.Sprintf("%q", data.CostBasis.ValueString()))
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
    if !data.Currency.IsNull() && !data.Currency.IsUnknown() {
        filters["currency"] = data.Currency.ValueString()
        filterNames = append(filterNames, "currency = "+fmt.Sprintf("%q", data.Currency.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.FiscalYearStartMonth.IsNull() && !data.FiscalYearStartMonth.IsUnknown() {
        filters["fiscalYearStartMonth"] = LookupNumber(data.FiscalYearStartMonth)
        filterNames = append(filterNames, "fiscal_year_start_month = "+data.FiscalYearStartMonth.ValueBigFloat().String())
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
    if !data.MonthlyAmount.IsNull() && !data.MonthlyAmount.IsUnknown() {
        filters["monthlyAmount"] = LookupNumber(data.MonthlyAmount)
        filterNames = append(filterNames, "monthly_amount = "+data.MonthlyAmount.ValueBigFloat().String())
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.NotifyCostGroupTeam.IsNull() && !data.NotifyCostGroupTeam.IsUnknown() {
        filters["notifyCostGroupTeam"] = data.NotifyCostGroupTeam.ValueBool()
        filterNames = append(filterNames, "notify_cost_group_team = "+fmt.Sprintf("%t", data.NotifyCostGroupTeam.ValueBool()))
    }
    if !data.Period.IsNull() && !data.Period.IsUnknown() {
        filters["period"] = data.Period.ValueString()
        filterNames = append(filterNames, "period = "+fmt.Sprintf("%q", data.Period.ValueString()))
    }
    if !data.PlanSplit.IsNull() && !data.PlanSplit.IsUnknown() {
        filters["planSplit"] = data.PlanSplit.ValueString()
        filterNames = append(filterNames, "plan_split = "+fmt.Sprintf("%q", data.PlanSplit.ValueString()))
    }
    if !data.ProjectedThisMonth.IsNull() && !data.ProjectedThisMonth.IsUnknown() {
        filters["projectedThisMonth"] = LookupNumber(data.ProjectedThisMonth)
        filterNames = append(filterNames, "projected_this_month = "+data.ProjectedThisMonth.ValueBigFloat().String())
    }
    if !data.ProjectedThisPeriod.IsNull() && !data.ProjectedThisPeriod.IsUnknown() {
        filters["projectedThisPeriod"] = LookupNumber(data.ProjectedThisPeriod)
        filterNames = append(filterNames, "projected_this_period = "+data.ProjectedThisPeriod.ValueBigFloat().String())
    }
    if !data.Scope.IsNull() && !data.Scope.IsUnknown() {
        filters["scope"] = data.Scope.ValueString()
        filterNames = append(filterNames, "scope = "+fmt.Sprintf("%q", data.Scope.ValueString()))
    }
    if !data.SpentThisMonth.IsNull() && !data.SpentThisMonth.IsUnknown() {
        filters["spentThisMonth"] = LookupNumber(data.SpentThisMonth)
        filterNames = append(filterNames, "spent_this_month = "+data.SpentThisMonth.ValueBigFloat().String())
    }
    if !data.SpentThisPeriod.IsNull() && !data.SpentThisPeriod.IsUnknown() {
        filters["spentThisPeriod"] = LookupNumber(data.SpentThisPeriod)
        filterNames = append(filterNames, "spent_this_period = "+data.SpentThisPeriod.ValueBigFloat().String())
    }
    if !data.UnusualDayThreshold.IsNull() && !data.UnusualDayThreshold.IsUnknown() {
        filters["unusualDayThreshold"] = LookupNumber(data.UnusualDayThreshold)
        filterNames = append(filterNames, "unusual_day_threshold = "+data.UnusualDayThreshold.ValueBigFloat().String())
    }
    if !data.UnusualDayThresholdUnit.IsNull() && !data.UnusualDayThresholdUnit.IsUnknown() {
        filters["unusualDayThresholdUnit"] = data.UnusualDayThresholdUnit.ValueString()
        filterNames = append(filterNames, "unusual_day_threshold_unit = "+fmt.Sprintf("%q", data.UnusualDayThresholdUnit.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the cloud budget up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the cloud budget up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "alertOnAnomaly": true,
        "alertOnProjection": true,
        "alertSeverityId": true,
        "alertState": true,
        "alertThresholds": true,
        "cloudAccountId": true,
        "cloudCostGroupId": true,
        "costBasis": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "currency": true,
        "description": true,
        "filterRules": true,
        "fiscalYearStartMonth": true,
        "isEnabled": true,
        "lastCheckedAt": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "monthlyAmount": true,
        "monthlyPlan": true,
        "name": true,
        "notifyCostGroupTeam": true,
        "notifyTeams": true,
        "notifyUsers": true,
        "onCallDutyPolicies": true,
        "period": true,
        "planSplit": true,
        "projectId": true,
        "projectedThisMonth": true,
        "projectedThisPeriod": true,
        "scope": true,
        "spentThisMonth": true,
        "spentThisPeriod": true,
        "unusualDayThreshold": true,
        "unusualDayThresholdUnit": true,
        "updatedAt": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/cloud-budget/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read cloud_budget, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No cloud budget found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read cloud_budget: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/cloud-budget/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list cloud_budget, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list cloud_budget: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No cloud budget matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one cloud budget matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for cloud_budget.")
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
    if val, ok := item["alertOnAnomaly"].(bool); ok {
        data.AlertOnAnomaly = types.BoolValue(val)
    } else {
        data.AlertOnAnomaly = types.BoolNull()
    }
    if val, ok := item["alertOnProjection"].(bool); ok {
        data.AlertOnProjection = types.BoolValue(val)
    } else {
        data.AlertOnProjection = types.BoolNull()
    }
    if obj, ok := item["alertSeverityId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertSeverityId = types.StringNull()
        }
    } else if arr, ok := item["alertSeverityId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertSeverityId = types.StringNull()
        }
    } else if val, ok := item["alertSeverityId"].(string); ok {
        data.AlertSeverityId = types.StringValue(val)
    } else {
        data.AlertSeverityId = types.StringNull()
    }
    if obj, ok := item["alertState"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertState = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertState = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertState = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertState = types.StringValue(string(jsonBytes))
        } else {
            data.AlertState = types.StringNull()
        }
    } else if arr, ok := item["alertState"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertState = types.StringValue(string(jsonBytes))
        } else {
            data.AlertState = types.StringNull()
        }
    } else if val, ok := item["alertState"].(string); ok {
        data.AlertState = types.StringValue(val)
    } else {
        data.AlertState = types.StringNull()
    }
    if obj, ok := item["alertThresholds"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertThresholds = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertThresholds = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertThresholds = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertThresholds = types.StringValue(string(jsonBytes))
        } else {
            data.AlertThresholds = types.StringNull()
        }
    } else if arr, ok := item["alertThresholds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertThresholds = types.StringValue(string(jsonBytes))
        } else {
            data.AlertThresholds = types.StringNull()
        }
    } else if val, ok := item["alertThresholds"].(string); ok {
        data.AlertThresholds = types.StringValue(val)
    } else {
        data.AlertThresholds = types.StringNull()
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
    if obj, ok := item["cloudCostGroupId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudCostGroupId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudCostGroupId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudCostGroupId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudCostGroupId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudCostGroupId = types.StringNull()
        }
    } else if arr, ok := item["cloudCostGroupId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudCostGroupId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudCostGroupId = types.StringNull()
        }
    } else if val, ok := item["cloudCostGroupId"].(string); ok {
        data.CloudCostGroupId = types.StringValue(val)
    } else {
        data.CloudCostGroupId = types.StringNull()
    }
    if obj, ok := item["costBasis"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CostBasis = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CostBasis = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CostBasis = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CostBasis = types.StringValue(string(jsonBytes))
        } else {
            data.CostBasis = types.StringNull()
        }
    } else if arr, ok := item["costBasis"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CostBasis = types.StringValue(string(jsonBytes))
        } else {
            data.CostBasis = types.StringNull()
        }
    } else if val, ok := item["costBasis"].(string); ok {
        data.CostBasis = types.StringValue(val)
    } else {
        data.CostBasis = types.StringNull()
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
    if obj, ok := item["filterRules"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FilterRules = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FilterRules = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FilterRules = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FilterRules = types.StringValue(string(jsonBytes))
        } else {
            data.FilterRules = types.StringNull()
        }
    } else if arr, ok := item["filterRules"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FilterRules = types.StringValue(string(jsonBytes))
        } else {
            data.FilterRules = types.StringNull()
        }
    } else if val, ok := item["filterRules"].(string); ok {
        data.FilterRules = types.StringValue(val)
    } else {
        data.FilterRules = types.StringNull()
    }
    data.FiscalYearStartMonth = NumberFromAPI(data.FiscalYearStartMonth, item["fiscalYearStartMonth"])
    if val, ok := item["isEnabled"].(bool); ok {
        data.IsEnabled = types.BoolValue(val)
    } else {
        data.IsEnabled = types.BoolNull()
    }
    if obj, ok := item["lastCheckedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastCheckedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastCheckedAt = types.StringNull()
        }
    } else if arr, ok := item["lastCheckedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastCheckedAt = types.StringNull()
        }
    } else if val, ok := item["lastCheckedAt"].(string); ok {
        data.LastCheckedAt = types.StringValue(val)
    } else {
        data.LastCheckedAt = types.StringNull()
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
    data.MonthlyAmount = NumberFromAPI(data.MonthlyAmount, item["monthlyAmount"])
    if obj, ok := item["monthlyPlan"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonthlyPlan = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonthlyPlan = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonthlyPlan = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonthlyPlan = types.StringValue(string(jsonBytes))
        } else {
            data.MonthlyPlan = types.StringNull()
        }
    } else if arr, ok := item["monthlyPlan"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonthlyPlan = types.StringValue(string(jsonBytes))
        } else {
            data.MonthlyPlan = types.StringNull()
        }
    } else if val, ok := item["monthlyPlan"].(string); ok {
        data.MonthlyPlan = types.StringValue(val)
    } else {
        data.MonthlyPlan = types.StringNull()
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
    if val, ok := item["notifyCostGroupTeam"].(bool); ok {
        data.NotifyCostGroupTeam = types.BoolValue(val)
    } else {
        data.NotifyCostGroupTeam = types.BoolNull()
    }
    if val, ok := item["notifyTeams"].([]interface{}); ok {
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
        data.NotifyTeams = types.SetValueMust(types.StringType, setItems)
    } else {
        data.NotifyTeams = types.SetNull(types.StringType)
    }
    if val, ok := item["notifyUsers"].([]interface{}); ok {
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
        data.NotifyUsers = types.SetValueMust(types.StringType, setItems)
    } else {
        data.NotifyUsers = types.SetNull(types.StringType)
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
    if obj, ok := item["period"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Period = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Period = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Period = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Period = types.StringValue(string(jsonBytes))
        } else {
            data.Period = types.StringNull()
        }
    } else if arr, ok := item["period"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Period = types.StringValue(string(jsonBytes))
        } else {
            data.Period = types.StringNull()
        }
    } else if val, ok := item["period"].(string); ok {
        data.Period = types.StringValue(val)
    } else {
        data.Period = types.StringNull()
    }
    if obj, ok := item["planSplit"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PlanSplit = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PlanSplit = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PlanSplit = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PlanSplit = types.StringValue(string(jsonBytes))
        } else {
            data.PlanSplit = types.StringNull()
        }
    } else if arr, ok := item["planSplit"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PlanSplit = types.StringValue(string(jsonBytes))
        } else {
            data.PlanSplit = types.StringNull()
        }
    } else if val, ok := item["planSplit"].(string); ok {
        data.PlanSplit = types.StringValue(val)
    } else {
        data.PlanSplit = types.StringNull()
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
    data.ProjectedThisMonth = NumberFromAPI(data.ProjectedThisMonth, item["projectedThisMonth"])
    data.ProjectedThisPeriod = NumberFromAPI(data.ProjectedThisPeriod, item["projectedThisPeriod"])
    if obj, ok := item["scope"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Scope = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Scope = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Scope = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Scope = types.StringValue(string(jsonBytes))
        } else {
            data.Scope = types.StringNull()
        }
    } else if arr, ok := item["scope"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Scope = types.StringValue(string(jsonBytes))
        } else {
            data.Scope = types.StringNull()
        }
    } else if val, ok := item["scope"].(string); ok {
        data.Scope = types.StringValue(val)
    } else {
        data.Scope = types.StringNull()
    }
    data.SpentThisMonth = NumberFromAPI(data.SpentThisMonth, item["spentThisMonth"])
    data.SpentThisPeriod = NumberFromAPI(data.SpentThisPeriod, item["spentThisPeriod"])
    data.UnusualDayThreshold = NumberFromAPI(data.UnusualDayThreshold, item["unusualDayThreshold"])
    if obj, ok := item["unusualDayThresholdUnit"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UnusualDayThresholdUnit = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UnusualDayThresholdUnit = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UnusualDayThresholdUnit = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UnusualDayThresholdUnit = types.StringValue(string(jsonBytes))
        } else {
            data.UnusualDayThresholdUnit = types.StringNull()
        }
    } else if arr, ok := item["unusualDayThresholdUnit"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UnusualDayThresholdUnit = types.StringValue(string(jsonBytes))
        } else {
            data.UnusualDayThresholdUnit = types.StringNull()
        }
    } else if val, ok := item["unusualDayThresholdUnit"].(string); ok {
        data.UnusualDayThresholdUnit = types.StringValue(val)
    } else {
        data.UnusualDayThresholdUnit = types.StringNull()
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

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
