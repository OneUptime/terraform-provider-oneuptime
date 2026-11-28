package shard02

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
var _ datasource.DataSource = &CloudCostReportDataSource{}

func NewCloudCostReportDataSource() datasource.DataSource {
    return &CloudCostReportDataSource{}
}

// CloudCostReportDataSource defines the data source implementation.
type CloudCostReportDataSource struct {
    client *Client
}

// CloudCostReportDataSourceModel describes the data source data model.
type CloudCostReportDataSourceModel struct {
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
    IsEnabled types.Bool `tfsdk:"is_enabled"`
    Scope types.String `tfsdk:"scope"`
    CloudAccountId types.String `tfsdk:"cloud_account_id"`
    CloudCostViewId types.String `tfsdk:"cloud_cost_view_id"`
    CloudCostGroupId types.String `tfsdk:"cloud_cost_group_id"`
    Period types.String `tfsdk:"period"`
    CostBasis types.String `tfsdk:"cost_basis"`
    IsSentToGroupTeams types.Bool `tfsdk:"is_sent_to_group_teams"`
    RecipientUsers types.Set `tfsdk:"recipient_users"`
    RecipientTeams types.Set `tfsdk:"recipient_teams"`
    EmailAddresses types.String `tfsdk:"email_addresses"`
    SlackChannelNames types.String `tfsdk:"slack_channel_names"`
    MicrosoftTeamsChannelNames types.String `tfsdk:"microsoft_teams_channel_names"`
    MicrosoftTeamsTeamName types.String `tfsdk:"microsoft_teams_team_name"`
    OutsideRecipientsSetByUserId types.String `tfsdk:"outside_recipients_set_by_user_id"`
    RecurringInterval types.String `tfsdk:"recurring_interval"`
    SendFirstReportAt types.String `tfsdk:"send_first_report_at"`
    Timezone types.String `tfsdk:"timezone"`
    NextSendAt types.String `tfsdk:"next_send_at"`
    LastSentAt types.String `tfsdk:"last_sent_at"`
    LastSendResult types.String `tfsdk:"last_send_result"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
}

func (d *CloudCostReportDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_cloud_cost_report"
}

func (d *CloudCostReportDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "What your clouds cost, sent weekly or monthly by email to people, teams and addresses, and to Slack and Microsoft Teams channels: every account, one account, a cost group or a cost view with a section for each group's team. Look up an existing cloud cost report by `id`, or by any of its other arguments (`name`, `cloud_account_id`, `cloud_cost_group_id`, ...): each one set must match, and exactly one cloud cost report may match them all.",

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
                MarkdownDescription: "ID of the project this report belongs to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "What the report is called: its emails' subject. One of its kind in the project.",
                Optional: true,
                Computed: true,
            },
            "is_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether the report goes out on its schedule.",
                Optional: true,
                Computed: true,
            },
            "scope": schema.StringAttribute{
                MarkdownDescription: "What the report covers: AllAccounts, Account (its cloudAccountId), CostGroup (its cloudCostGroupId) or CostView (its cloudCostViewId, with all its groups).",
                Optional: true,
                Computed: true,
            },
            "cloud_account_id": schema.StringAttribute{
                MarkdownDescription: "ID of the account a report of one account covers (scope Account). The ID of a `oneuptime_cloud_account`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_account"),
            },
            "cloud_cost_view_id": schema.StringAttribute{
                MarkdownDescription: "ID of the cost view a report of a view covers (scope CostView). The ID of a `oneuptime_cloud_cost_view`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_cost_view"),
            },
            "cloud_cost_group_id": schema.StringAttribute{
                MarkdownDescription: "ID of the cost group a report of one group covers (scope CostGroup). The ID of a `oneuptime_cloud_cost_group`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_cloud_cost_group"),
            },
            "period": schema.StringAttribute{
                MarkdownDescription: "The days each report covers: LastWeek (Monday to Sunday), LastMonth, or MonthToDate.",
                Optional: true,
                Computed: true,
            },
            "cost_basis": schema.StringAttribute{
                MarkdownDescription: "The cost basis the report's figures are on: billed, amortized or net. Empty: the project's cost basis.",
                Optional: true,
                Computed: true,
            },
            "is_sent_to_group_teams": schema.BoolAttribute{
                MarkdownDescription: "For a report of a cost view: each group that has a team gets its own section, by email to that team's members.",
                Optional: true,
                Computed: true,
            },
            "recipient_users": schema.SetAttribute{
                MarkdownDescription: "The project's members the report is emailed to, each through their own notification settings and as they may read the costs. IDs of `oneuptime_user` records.",
                Computed: true,
                ElementType: types.StringType,
            },
            "recipient_teams": schema.SetAttribute{
                MarkdownDescription: "The teams whose members the report is emailed to, each as they may read the costs. IDs of `oneuptime_team` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "email_addresses": schema.StringAttribute{
                MarkdownDescription: "Addresses outside the project the report is emailed to, such as an accountant's: a list of up to 25. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "slack_channel_names": schema.StringAttribute{
                MarkdownDescription: "The Slack channels a short summary is posted to, by name, such as #finops. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "microsoft_teams_channel_names": schema.StringAttribute{
                MarkdownDescription: "The Microsoft Teams channels a short summary is posted to, by name. Setting them takes Cloud Admin, Project Admin or Project Owner. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "microsoft_teams_team_name": schema.StringAttribute{
                MarkdownDescription: "The Microsoft Teams team its channels are in, by name or ID. Empty: the connection's team.",
                Optional: true,
                Computed: true,
            },
            "outside_recipients_set_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Cloud admin who last set the report's addresses and channels. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "recurring_interval": schema.StringAttribute{
                MarkdownDescription: "How often the report goes out: {\"_type\": \"Recurring\", \"value\": {\"intervalType\": \"Week\", \"intervalCount\": 1}}, Week or Month. Every week when left out. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "send_first_report_at": schema.StringAttribute{
                MarkdownDescription: "When the first report goes out: the day of the week (or of the month) and the time of day every report after it keeps. Next Monday (or the 1st) at 09:00 in the report's time zone when left out.",
                Computed: true,
            },
            "timezone": schema.StringAttribute{
                MarkdownDescription: "The IANA time zone the schedule is read in, such as Europe/Berlin: the report goes out at the same time of day there all year. Left out, the time zone in the creator's profile, or UTC.",
                Optional: true,
                Computed: true,
            },
            "next_send_at": schema.StringAttribute{
                MarkdownDescription: "When the report goes out next.",
                Computed: true,
            },
            "last_sent_at": schema.StringAttribute{
                MarkdownDescription: "When the report last went out to anyone.",
                Computed: true,
            },
            "last_send_result": schema.StringAttribute{
                MarkdownDescription: "What the last send did: who it reached, and who it left out and why. Written by OneUptime only. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the user who created this report. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
        },
    }
}

func (d *CloudCostReportDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *CloudCostReportDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data CloudCostReportDataSourceModel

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
    if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
        filters["isEnabled"] = data.IsEnabled.ValueBool()
        filterNames = append(filterNames, "is_enabled = "+fmt.Sprintf("%t", data.IsEnabled.ValueBool()))
    }
    if !data.Scope.IsNull() && !data.Scope.IsUnknown() {
        filters["scope"] = data.Scope.ValueString()
        filterNames = append(filterNames, "scope = "+fmt.Sprintf("%q", data.Scope.ValueString()))
    }
    if !data.CloudAccountId.IsNull() && !data.CloudAccountId.IsUnknown() {
        filters["cloudAccountId"] = data.CloudAccountId.ValueString()
        filterNames = append(filterNames, "cloud_account_id = "+fmt.Sprintf("%q", data.CloudAccountId.ValueString()))
    }
    if !data.CloudCostViewId.IsNull() && !data.CloudCostViewId.IsUnknown() {
        filters["cloudCostViewId"] = data.CloudCostViewId.ValueString()
        filterNames = append(filterNames, "cloud_cost_view_id = "+fmt.Sprintf("%q", data.CloudCostViewId.ValueString()))
    }
    if !data.CloudCostGroupId.IsNull() && !data.CloudCostGroupId.IsUnknown() {
        filters["cloudCostGroupId"] = data.CloudCostGroupId.ValueString()
        filterNames = append(filterNames, "cloud_cost_group_id = "+fmt.Sprintf("%q", data.CloudCostGroupId.ValueString()))
    }
    if !data.Period.IsNull() && !data.Period.IsUnknown() {
        filters["period"] = data.Period.ValueString()
        filterNames = append(filterNames, "period = "+fmt.Sprintf("%q", data.Period.ValueString()))
    }
    if !data.CostBasis.IsNull() && !data.CostBasis.IsUnknown() {
        filters["costBasis"] = data.CostBasis.ValueString()
        filterNames = append(filterNames, "cost_basis = "+fmt.Sprintf("%q", data.CostBasis.ValueString()))
    }
    if !data.IsSentToGroupTeams.IsNull() && !data.IsSentToGroupTeams.IsUnknown() {
        filters["isSentToGroupTeams"] = data.IsSentToGroupTeams.ValueBool()
        filterNames = append(filterNames, "is_sent_to_group_teams = "+fmt.Sprintf("%t", data.IsSentToGroupTeams.ValueBool()))
    }
    if !data.MicrosoftTeamsTeamName.IsNull() && !data.MicrosoftTeamsTeamName.IsUnknown() {
        filters["microsoftTeamsTeamName"] = data.MicrosoftTeamsTeamName.ValueString()
        filterNames = append(filterNames, "microsoft_teams_team_name = "+fmt.Sprintf("%q", data.MicrosoftTeamsTeamName.ValueString()))
    }
    if !data.OutsideRecipientsSetByUserId.IsNull() && !data.OutsideRecipientsSetByUserId.IsUnknown() {
        filters["outsideRecipientsSetByUserId"] = data.OutsideRecipientsSetByUserId.ValueString()
        filterNames = append(filterNames, "outside_recipients_set_by_user_id = "+fmt.Sprintf("%q", data.OutsideRecipientsSetByUserId.ValueString()))
    }
    if !data.Timezone.IsNull() && !data.Timezone.IsUnknown() {
        filters["timezone"] = data.Timezone.ValueString()
        filterNames = append(filterNames, "timezone = "+fmt.Sprintf("%q", data.Timezone.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the cloud cost report up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the cloud cost report up by.",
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
        "isEnabled": true,
        "scope": true,
        "cloudAccountId": true,
        "cloudCostViewId": true,
        "cloudCostGroupId": true,
        "period": true,
        "costBasis": true,
        "isSentToGroupTeams": true,
        "recipientUsers": true,
        "recipientTeams": true,
        "emailAddresses": true,
        "slackChannelNames": true,
        "microsoftTeamsChannelNames": true,
        "microsoftTeamsTeamName": true,
        "outsideRecipientsSetByUserId": true,
        "recurringInterval": true,
        "sendFirstReportAt": true,
        "timezone": true,
        "nextSendAt": true,
        "lastSentAt": true,
        "lastSendResult": true,
        "createdByUserId": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/cloud-cost-report/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read cloud_cost_report, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No cloud cost report found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read cloud_cost_report: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/cloud-cost-report/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list cloud_cost_report, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list cloud_cost_report: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No cloud cost report matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one cloud cost report matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for cloud_cost_report.")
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
    if val, ok := item["isEnabled"].(bool); ok {
        data.IsEnabled = types.BoolValue(val)
    } else {
        data.IsEnabled = types.BoolNull()
    }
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
    if obj, ok := item["cloudCostViewId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CloudCostViewId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CloudCostViewId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CloudCostViewId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CloudCostViewId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudCostViewId = types.StringNull()
        }
    } else if arr, ok := item["cloudCostViewId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CloudCostViewId = types.StringValue(string(jsonBytes))
        } else {
            data.CloudCostViewId = types.StringNull()
        }
    } else if val, ok := item["cloudCostViewId"].(string); ok {
        data.CloudCostViewId = types.StringValue(val)
    } else {
        data.CloudCostViewId = types.StringNull()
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
    if val, ok := item["isSentToGroupTeams"].(bool); ok {
        data.IsSentToGroupTeams = types.BoolValue(val)
    } else {
        data.IsSentToGroupTeams = types.BoolNull()
    }
    if val, ok := item["recipientUsers"].([]interface{}); ok {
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
        data.RecipientUsers = types.SetValueMust(types.StringType, setItems)
    } else {
        data.RecipientUsers = types.SetNull(types.StringType)
    }
    if val, ok := item["recipientTeams"].([]interface{}); ok {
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
        data.RecipientTeams = types.SetValueMust(types.StringType, setItems)
    } else {
        data.RecipientTeams = types.SetNull(types.StringType)
    }
    if obj, ok := item["emailAddresses"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EmailAddresses = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.EmailAddresses = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.EmailAddresses = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.EmailAddresses = types.StringValue(string(jsonBytes))
        } else {
            data.EmailAddresses = types.StringNull()
        }
    } else if arr, ok := item["emailAddresses"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.EmailAddresses = types.StringValue(string(jsonBytes))
        } else {
            data.EmailAddresses = types.StringNull()
        }
    } else if val, ok := item["emailAddresses"].(string); ok {
        data.EmailAddresses = types.StringValue(val)
    } else {
        data.EmailAddresses = types.StringNull()
    }
    if obj, ok := item["slackChannelNames"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SlackChannelNames = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SlackChannelNames = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SlackChannelNames = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SlackChannelNames = types.StringValue(string(jsonBytes))
        } else {
            data.SlackChannelNames = types.StringNull()
        }
    } else if arr, ok := item["slackChannelNames"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SlackChannelNames = types.StringValue(string(jsonBytes))
        } else {
            data.SlackChannelNames = types.StringNull()
        }
    } else if val, ok := item["slackChannelNames"].(string); ok {
        data.SlackChannelNames = types.StringValue(val)
    } else {
        data.SlackChannelNames = types.StringNull()
    }
    if obj, ok := item["microsoftTeamsChannelNames"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MicrosoftTeamsChannelNames = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MicrosoftTeamsChannelNames = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MicrosoftTeamsChannelNames = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MicrosoftTeamsChannelNames = types.StringValue(string(jsonBytes))
        } else {
            data.MicrosoftTeamsChannelNames = types.StringNull()
        }
    } else if arr, ok := item["microsoftTeamsChannelNames"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MicrosoftTeamsChannelNames = types.StringValue(string(jsonBytes))
        } else {
            data.MicrosoftTeamsChannelNames = types.StringNull()
        }
    } else if val, ok := item["microsoftTeamsChannelNames"].(string); ok {
        data.MicrosoftTeamsChannelNames = types.StringValue(val)
    } else {
        data.MicrosoftTeamsChannelNames = types.StringNull()
    }
    if obj, ok := item["microsoftTeamsTeamName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MicrosoftTeamsTeamName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MicrosoftTeamsTeamName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MicrosoftTeamsTeamName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MicrosoftTeamsTeamName = types.StringValue(string(jsonBytes))
        } else {
            data.MicrosoftTeamsTeamName = types.StringNull()
        }
    } else if arr, ok := item["microsoftTeamsTeamName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MicrosoftTeamsTeamName = types.StringValue(string(jsonBytes))
        } else {
            data.MicrosoftTeamsTeamName = types.StringNull()
        }
    } else if val, ok := item["microsoftTeamsTeamName"].(string); ok {
        data.MicrosoftTeamsTeamName = types.StringValue(val)
    } else {
        data.MicrosoftTeamsTeamName = types.StringNull()
    }
    if obj, ok := item["outsideRecipientsSetByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OutsideRecipientsSetByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OutsideRecipientsSetByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OutsideRecipientsSetByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OutsideRecipientsSetByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.OutsideRecipientsSetByUserId = types.StringNull()
        }
    } else if arr, ok := item["outsideRecipientsSetByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OutsideRecipientsSetByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.OutsideRecipientsSetByUserId = types.StringNull()
        }
    } else if val, ok := item["outsideRecipientsSetByUserId"].(string); ok {
        data.OutsideRecipientsSetByUserId = types.StringValue(val)
    } else {
        data.OutsideRecipientsSetByUserId = types.StringNull()
    }
    if obj, ok := item["recurringInterval"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RecurringInterval = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RecurringInterval = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RecurringInterval = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RecurringInterval = types.StringValue(string(jsonBytes))
        } else {
            data.RecurringInterval = types.StringNull()
        }
    } else if arr, ok := item["recurringInterval"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RecurringInterval = types.StringValue(string(jsonBytes))
        } else {
            data.RecurringInterval = types.StringNull()
        }
    } else if val, ok := item["recurringInterval"].(string); ok {
        data.RecurringInterval = types.StringValue(val)
    } else {
        data.RecurringInterval = types.StringNull()
    }
    if obj, ok := item["sendFirstReportAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SendFirstReportAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SendFirstReportAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SendFirstReportAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SendFirstReportAt = types.StringValue(string(jsonBytes))
        } else {
            data.SendFirstReportAt = types.StringNull()
        }
    } else if arr, ok := item["sendFirstReportAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SendFirstReportAt = types.StringValue(string(jsonBytes))
        } else {
            data.SendFirstReportAt = types.StringNull()
        }
    } else if val, ok := item["sendFirstReportAt"].(string); ok {
        data.SendFirstReportAt = types.StringValue(val)
    } else {
        data.SendFirstReportAt = types.StringNull()
    }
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
    if obj, ok := item["nextSendAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextSendAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextSendAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextSendAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextSendAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextSendAt = types.StringNull()
        }
    } else if arr, ok := item["nextSendAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextSendAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextSendAt = types.StringNull()
        }
    } else if val, ok := item["nextSendAt"].(string); ok {
        data.NextSendAt = types.StringValue(val)
    } else {
        data.NextSendAt = types.StringNull()
    }
    if obj, ok := item["lastSentAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastSentAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastSentAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastSentAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastSentAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSentAt = types.StringNull()
        }
    } else if arr, ok := item["lastSentAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastSentAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSentAt = types.StringNull()
        }
    } else if val, ok := item["lastSentAt"].(string); ok {
        data.LastSentAt = types.StringValue(val)
    } else {
        data.LastSentAt = types.StringNull()
    }
    if obj, ok := item["lastSendResult"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastSendResult = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastSendResult = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastSendResult = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastSendResult = types.StringValue(string(jsonBytes))
        } else {
            data.LastSendResult = types.StringNull()
        }
    } else if arr, ok := item["lastSendResult"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastSendResult = types.StringValue(string(jsonBytes))
        } else {
            data.LastSendResult = types.StringNull()
        }
    } else if val, ok := item["lastSendResult"].(string); ok {
        data.LastSendResult = types.StringValue(val)
    } else {
        data.LastSendResult = types.StringNull()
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
