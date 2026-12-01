package shard08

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
var _ datasource.DataSource = &ThreatIntelFeedDataSource{}

func NewThreatIntelFeedDataSource() datasource.DataSource {
    return &ThreatIntelFeedDataSource{}
}

// ThreatIntelFeedDataSource defines the data source implementation.
type ThreatIntelFeedDataSource struct {
    client *Client
}

// ThreatIntelFeedDataSourceModel describes the data source data model.
type ThreatIntelFeedDataSourceModel struct {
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
    Description types.String `tfsdk:"description"`
    FeedType types.String `tfsdk:"feed_type"`
    ApiRootUrl types.String `tfsdk:"api_root_url"`
    ListUrl types.String `tfsdk:"list_url"`
    IndicatorConfidence types.Number `tfsdk:"indicator_confidence"`
    SecurityEventConnectionId types.String `tfsdk:"security_event_connection_id"`
    CollectionId types.String `tfsdk:"collection_id"`
    BasicAuthUsername types.String `tfsdk:"basic_auth_username"`
    IsEnabled types.Bool `tfsdk:"is_enabled"`
    PollIntervalInMinutes types.Number `tfsdk:"poll_interval_in_minutes"`
    MinimumConfidence types.Number `tfsdk:"minimum_confidence"`
    ShouldCreateAlert types.Bool `tfsdk:"should_create_alert"`
    ShouldWriteDetectionFinding types.Bool `tfsdk:"should_write_detection_finding"`
    ShouldCreateIncident types.Bool `tfsdk:"should_create_incident"`
    ShouldCreateCase types.Bool `tfsdk:"should_create_case"`
    AlertSeverityId types.String `tfsdk:"alert_severity_id"`
    IncidentSeverityId types.String `tfsdk:"incident_severity_id"`
    LastPolledAt types.String `tfsdk:"last_polled_at"`
    Cursor types.String `tfsdk:"cursor"`
    NextPageToken types.String `tfsdk:"next_page_token"`
    LastPollSummary types.String `tfsdk:"last_poll_summary"`
    LastError types.String `tfsdk:"last_error"`
    LastEvaluatedAt types.String `tfsdk:"last_evaluated_at"`
    LastMatchAt types.String `tfsdk:"last_match_at"`
    LastMatchError types.String `tfsdk:"last_match_error"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
}

func (d *ThreatIntelFeedDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_threat_intel_feed"
}

func (d *ThreatIntelFeedDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Threat-intelligence feeds: TAXII 2.1 collections, lists of indicators and Google SecOps. Indicators are polled and matched against security events. Look up an existing threat intel feed by `id`, or by any of its other arguments (`name`, `alert_severity_id`, `api_root_url`, ...): each one set must match, and exactly one threat intel feed may match them all.",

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
                MarkdownDescription: "ID of the project this feed belongs to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Friendly name for this feed, e.g. 'Corporate MISP'.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "What this feed carries and why it is subscribed.",
                Optional: true,
                Computed: true,
            },
            "feed_type": schema.StringAttribute{
                MarkdownDescription: "Where the indicators come from: a TAXII 2.1 collection (taxii), a list at an https address (list), Google SecOps (google-secops) or the decisions of a CrowdSec Local API (crowdsec).",
                Optional: true,
                Computed: true,
            },
            "api_root_url": schema.StringAttribute{
                MarkdownDescription: "The TAXII 2.1 API root, e.g. https://taxii.example.com/api1/. Collections are addressed beneath it. For a CrowdSec feed: the Local API's URL, as a bouncer's api_url, e.g. http://127.0.0.1:8080.",
                Optional: true,
                Computed: true,
            },
            "list_url": schema.StringAttribute{
                MarkdownDescription: "For a list feed: the https address of the list, one IP address, domain, URL or file hash a line.",
                Optional: true,
                Computed: true,
            },
            "indicator_confidence": schema.NumberAttribute{
                MarkdownDescription: "For a list or a CrowdSec feed: how sure its source is, 1 to 100, given to each of its indicators. It sets the severity of a match.",
                Optional: true,
                Computed: true,
            },
            "security_event_connection_id": schema.StringAttribute{
                MarkdownDescription: "For a Google SecOps feed: the ID of the connection whose key reads Google SecOps's indicator matches. The ID of a `oneuptime_security_event_connection`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_security_event_connection"),
            },
            "collection_id": schema.StringAttribute{
                MarkdownDescription: "ID of the TAXII collection to poll for indicator objects.",
                Optional: true,
                Computed: true,
            },
            "basic_auth_username": schema.StringAttribute{
                MarkdownDescription: "Username for a basic-auth collection, or a list behind a sign-in. Leave empty for anonymous or token-authenticated feeds.",
                Optional: true,
                Computed: true,
            },
            "is_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether this feed is polled and matched.",
                Optional: true,
                Computed: true,
            },
            "poll_interval_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How often the collection is polled for new indicators.",
                Optional: true,
                Computed: true,
            },
            "minimum_confidence": schema.NumberAttribute{
                MarkdownDescription: "Skip indicators whose STIX confidence is below this (0-100). 0 ingests everything; indicators that carry no confidence always pass.",
                Optional: true,
                Computed: true,
            },
            "should_create_alert": schema.BoolAttribute{
                MarkdownDescription: "Whether indicator matches open OneUptime alerts.",
                Optional: true,
                Computed: true,
            },
            "should_write_detection_finding": schema.BoolAttribute{
                MarkdownDescription: "Whether matches also write a Detection Finding security event back into the events table.",
                Optional: true,
                Computed: true,
            },
            "should_create_incident": schema.BoolAttribute{
                MarkdownDescription: "Whether matches also open OneUptime incidents. Off by default: incidents drive on-call, SLAs and status pages, so opt in per feed.",
                Optional: true,
                Computed: true,
            },
            "should_create_case": schema.BoolAttribute{
                MarkdownDescription: "Whether matches open security cases (or join the open case about the same entity), where the security team works them and playbooks respond.",
                Optional: true,
                Computed: true,
            },
            "alert_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the alert severity for alerts opened by this feed. The ID of a `oneuptime_alert_severity`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_alert_severity"),
            },
            "incident_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the incident severity for incidents opened by this feed. The ID of a `oneuptime_incident_severity`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_incident_severity"),
            },
            "last_polled_at": schema.StringAttribute{
                MarkdownDescription: "When this feed was last polled. Null means it has never run.",
                Computed: true,
            },
            "cursor": schema.StringAttribute{
                MarkdownDescription: "Poll cursor: for a TAXII feed the added_after timestamp already ingested, for a list feed the hash of the list last written and when, for a Google SecOps feed the end of the window last read.",
                Optional: true,
                Computed: true,
            },
            "next_page_token": schema.StringAttribute{
                MarkdownDescription: "Resume token for a poll that ended mid-pagination on a server that sends no X-TAXII-Date-Added-Last header. Cleared once the collection drains or the cursor advances.",
                Optional: true,
                Computed: true,
            },
            "last_poll_summary": schema.StringAttribute{
                MarkdownDescription: "What the most recent successful poll did: objects fetched, indicators ingested, unsupported patterns skipped.",
                Optional: true,
                Computed: true,
            },
            "last_error": schema.StringAttribute{
                MarkdownDescription: "The most recent poll error, if any. Cleared on the next successful poll.",
                Optional: true,
                Computed: true,
            },
            "last_evaluated_at": schema.StringAttribute{
                MarkdownDescription: "When the matcher last evaluated security events against this feed's indicators. Null means it has never run.",
                Computed: true,
            },
            "last_match_at": schema.StringAttribute{
                MarkdownDescription: "When this feed's indicators most recently matched security events. Null means they never have.",
                Computed: true,
            },
            "last_match_error": schema.StringAttribute{
                MarkdownDescription: "The most recent matcher error, if any. Cleared on the next successful evaluation.",
                Optional: true,
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the user who created this feed. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
        },
    }
}

func (d *ThreatIntelFeedDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ThreatIntelFeedDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data ThreatIntelFeedDataSourceModel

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
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.FeedType.IsNull() && !data.FeedType.IsUnknown() {
        filters["feedType"] = data.FeedType.ValueString()
        filterNames = append(filterNames, "feed_type = "+fmt.Sprintf("%q", data.FeedType.ValueString()))
    }
    if !data.ApiRootUrl.IsNull() && !data.ApiRootUrl.IsUnknown() {
        filters["apiRootUrl"] = data.ApiRootUrl.ValueString()
        filterNames = append(filterNames, "api_root_url = "+fmt.Sprintf("%q", data.ApiRootUrl.ValueString()))
    }
    if !data.ListUrl.IsNull() && !data.ListUrl.IsUnknown() {
        filters["listUrl"] = data.ListUrl.ValueString()
        filterNames = append(filterNames, "list_url = "+fmt.Sprintf("%q", data.ListUrl.ValueString()))
    }
    if !data.IndicatorConfidence.IsNull() && !data.IndicatorConfidence.IsUnknown() {
        filters["indicatorConfidence"] = LookupNumber(data.IndicatorConfidence)
        filterNames = append(filterNames, "indicator_confidence = "+data.IndicatorConfidence.ValueBigFloat().String())
    }
    if !data.SecurityEventConnectionId.IsNull() && !data.SecurityEventConnectionId.IsUnknown() {
        filters["securityEventConnectionId"] = data.SecurityEventConnectionId.ValueString()
        filterNames = append(filterNames, "security_event_connection_id = "+fmt.Sprintf("%q", data.SecurityEventConnectionId.ValueString()))
    }
    if !data.CollectionId.IsNull() && !data.CollectionId.IsUnknown() {
        filters["collectionId"] = data.CollectionId.ValueString()
        filterNames = append(filterNames, "collection_id = "+fmt.Sprintf("%q", data.CollectionId.ValueString()))
    }
    if !data.BasicAuthUsername.IsNull() && !data.BasicAuthUsername.IsUnknown() {
        filters["basicAuthUsername"] = data.BasicAuthUsername.ValueString()
        filterNames = append(filterNames, "basic_auth_username = "+fmt.Sprintf("%q", data.BasicAuthUsername.ValueString()))
    }
    if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
        filters["isEnabled"] = data.IsEnabled.ValueBool()
        filterNames = append(filterNames, "is_enabled = "+fmt.Sprintf("%t", data.IsEnabled.ValueBool()))
    }
    if !data.PollIntervalInMinutes.IsNull() && !data.PollIntervalInMinutes.IsUnknown() {
        filters["pollIntervalInMinutes"] = LookupNumber(data.PollIntervalInMinutes)
        filterNames = append(filterNames, "poll_interval_in_minutes = "+data.PollIntervalInMinutes.ValueBigFloat().String())
    }
    if !data.MinimumConfidence.IsNull() && !data.MinimumConfidence.IsUnknown() {
        filters["minimumConfidence"] = LookupNumber(data.MinimumConfidence)
        filterNames = append(filterNames, "minimum_confidence = "+data.MinimumConfidence.ValueBigFloat().String())
    }
    if !data.ShouldCreateAlert.IsNull() && !data.ShouldCreateAlert.IsUnknown() {
        filters["shouldCreateAlert"] = data.ShouldCreateAlert.ValueBool()
        filterNames = append(filterNames, "should_create_alert = "+fmt.Sprintf("%t", data.ShouldCreateAlert.ValueBool()))
    }
    if !data.ShouldWriteDetectionFinding.IsNull() && !data.ShouldWriteDetectionFinding.IsUnknown() {
        filters["shouldWriteDetectionFinding"] = data.ShouldWriteDetectionFinding.ValueBool()
        filterNames = append(filterNames, "should_write_detection_finding = "+fmt.Sprintf("%t", data.ShouldWriteDetectionFinding.ValueBool()))
    }
    if !data.ShouldCreateIncident.IsNull() && !data.ShouldCreateIncident.IsUnknown() {
        filters["shouldCreateIncident"] = data.ShouldCreateIncident.ValueBool()
        filterNames = append(filterNames, "should_create_incident = "+fmt.Sprintf("%t", data.ShouldCreateIncident.ValueBool()))
    }
    if !data.ShouldCreateCase.IsNull() && !data.ShouldCreateCase.IsUnknown() {
        filters["shouldCreateCase"] = data.ShouldCreateCase.ValueBool()
        filterNames = append(filterNames, "should_create_case = "+fmt.Sprintf("%t", data.ShouldCreateCase.ValueBool()))
    }
    if !data.AlertSeverityId.IsNull() && !data.AlertSeverityId.IsUnknown() {
        filters["alertSeverityId"] = data.AlertSeverityId.ValueString()
        filterNames = append(filterNames, "alert_severity_id = "+fmt.Sprintf("%q", data.AlertSeverityId.ValueString()))
    }
    if !data.IncidentSeverityId.IsNull() && !data.IncidentSeverityId.IsUnknown() {
        filters["incidentSeverityId"] = data.IncidentSeverityId.ValueString()
        filterNames = append(filterNames, "incident_severity_id = "+fmt.Sprintf("%q", data.IncidentSeverityId.ValueString()))
    }
    if !data.Cursor.IsNull() && !data.Cursor.IsUnknown() {
        filters["cursor"] = data.Cursor.ValueString()
        filterNames = append(filterNames, "cursor = "+fmt.Sprintf("%q", data.Cursor.ValueString()))
    }
    if !data.NextPageToken.IsNull() && !data.NextPageToken.IsUnknown() {
        filters["nextPageToken"] = data.NextPageToken.ValueString()
        filterNames = append(filterNames, "next_page_token = "+fmt.Sprintf("%q", data.NextPageToken.ValueString()))
    }
    if !data.LastPollSummary.IsNull() && !data.LastPollSummary.IsUnknown() {
        filters["lastPollSummary"] = data.LastPollSummary.ValueString()
        filterNames = append(filterNames, "last_poll_summary = "+fmt.Sprintf("%q", data.LastPollSummary.ValueString()))
    }
    if !data.LastError.IsNull() && !data.LastError.IsUnknown() {
        filters["lastError"] = data.LastError.ValueString()
        filterNames = append(filterNames, "last_error = "+fmt.Sprintf("%q", data.LastError.ValueString()))
    }
    if !data.LastMatchError.IsNull() && !data.LastMatchError.IsUnknown() {
        filters["lastMatchError"] = data.LastMatchError.ValueString()
        filterNames = append(filterNames, "last_match_error = "+fmt.Sprintf("%q", data.LastMatchError.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the threat intel feed up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the threat intel feed up by.",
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
        "description": true,
        "feedType": true,
        "apiRootUrl": true,
        "listUrl": true,
        "indicatorConfidence": true,
        "securityEventConnectionId": true,
        "collectionId": true,
        "basicAuthUsername": true,
        "isEnabled": true,
        "pollIntervalInMinutes": true,
        "minimumConfidence": true,
        "shouldCreateAlert": true,
        "shouldWriteDetectionFinding": true,
        "shouldCreateIncident": true,
        "shouldCreateCase": true,
        "alertSeverityId": true,
        "incidentSeverityId": true,
        "lastPolledAt": true,
        "cursor": true,
        "nextPageToken": true,
        "lastPollSummary": true,
        "lastError": true,
        "lastEvaluatedAt": true,
        "lastMatchAt": true,
        "lastMatchError": true,
        "createdByUserId": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/threat-intel-feed/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read threat_intel_feed, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No threat intel feed found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read threat_intel_feed: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/threat-intel-feed/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list threat_intel_feed, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list threat_intel_feed: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No threat intel feed matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one threat intel feed matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for threat_intel_feed.")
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
    if obj, ok := item["feedType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FeedType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FeedType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FeedType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FeedType = types.StringValue(string(jsonBytes))
        } else {
            data.FeedType = types.StringNull()
        }
    } else if arr, ok := item["feedType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FeedType = types.StringValue(string(jsonBytes))
        } else {
            data.FeedType = types.StringNull()
        }
    } else if val, ok := item["feedType"].(string); ok {
        data.FeedType = types.StringValue(val)
    } else {
        data.FeedType = types.StringNull()
    }
    if obj, ok := item["apiRootUrl"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ApiRootUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ApiRootUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ApiRootUrl = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ApiRootUrl = types.StringValue(string(jsonBytes))
        } else {
            data.ApiRootUrl = types.StringNull()
        }
    } else if arr, ok := item["apiRootUrl"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ApiRootUrl = types.StringValue(string(jsonBytes))
        } else {
            data.ApiRootUrl = types.StringNull()
        }
    } else if val, ok := item["apiRootUrl"].(string); ok {
        data.ApiRootUrl = types.StringValue(val)
    } else {
        data.ApiRootUrl = types.StringNull()
    }
    if obj, ok := item["listUrl"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ListUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ListUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ListUrl = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ListUrl = types.StringValue(string(jsonBytes))
        } else {
            data.ListUrl = types.StringNull()
        }
    } else if arr, ok := item["listUrl"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ListUrl = types.StringValue(string(jsonBytes))
        } else {
            data.ListUrl = types.StringNull()
        }
    } else if val, ok := item["listUrl"].(string); ok {
        data.ListUrl = types.StringValue(val)
    } else {
        data.ListUrl = types.StringNull()
    }
    data.IndicatorConfidence = NumberFromAPI(data.IndicatorConfidence, item["indicatorConfidence"])
    if obj, ok := item["securityEventConnectionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityEventConnectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityEventConnectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityEventConnectionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityEventConnectionId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityEventConnectionId = types.StringNull()
        }
    } else if arr, ok := item["securityEventConnectionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityEventConnectionId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityEventConnectionId = types.StringNull()
        }
    } else if val, ok := item["securityEventConnectionId"].(string); ok {
        data.SecurityEventConnectionId = types.StringValue(val)
    } else {
        data.SecurityEventConnectionId = types.StringNull()
    }
    if obj, ok := item["collectionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CollectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CollectionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CollectionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CollectionId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionId = types.StringNull()
        }
    } else if arr, ok := item["collectionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CollectionId = types.StringValue(string(jsonBytes))
        } else {
            data.CollectionId = types.StringNull()
        }
    } else if val, ok := item["collectionId"].(string); ok {
        data.CollectionId = types.StringValue(val)
    } else {
        data.CollectionId = types.StringNull()
    }
    if obj, ok := item["basicAuthUsername"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BasicAuthUsername = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BasicAuthUsername = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BasicAuthUsername = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BasicAuthUsername = types.StringValue(string(jsonBytes))
        } else {
            data.BasicAuthUsername = types.StringNull()
        }
    } else if arr, ok := item["basicAuthUsername"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BasicAuthUsername = types.StringValue(string(jsonBytes))
        } else {
            data.BasicAuthUsername = types.StringNull()
        }
    } else if val, ok := item["basicAuthUsername"].(string); ok {
        data.BasicAuthUsername = types.StringValue(val)
    } else {
        data.BasicAuthUsername = types.StringNull()
    }
    if val, ok := item["isEnabled"].(bool); ok {
        data.IsEnabled = types.BoolValue(val)
    } else {
        data.IsEnabled = types.BoolNull()
    }
    data.PollIntervalInMinutes = NumberFromAPI(data.PollIntervalInMinutes, item["pollIntervalInMinutes"])
    data.MinimumConfidence = NumberFromAPI(data.MinimumConfidence, item["minimumConfidence"])
    if val, ok := item["shouldCreateAlert"].(bool); ok {
        data.ShouldCreateAlert = types.BoolValue(val)
    } else {
        data.ShouldCreateAlert = types.BoolNull()
    }
    if val, ok := item["shouldWriteDetectionFinding"].(bool); ok {
        data.ShouldWriteDetectionFinding = types.BoolValue(val)
    } else {
        data.ShouldWriteDetectionFinding = types.BoolNull()
    }
    if val, ok := item["shouldCreateIncident"].(bool); ok {
        data.ShouldCreateIncident = types.BoolValue(val)
    } else {
        data.ShouldCreateIncident = types.BoolNull()
    }
    if val, ok := item["shouldCreateCase"].(bool); ok {
        data.ShouldCreateCase = types.BoolValue(val)
    } else {
        data.ShouldCreateCase = types.BoolNull()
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
    if obj, ok := item["incidentSeverityId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncidentSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncidentSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncidentSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentSeverityId = types.StringNull()
        }
    } else if arr, ok := item["incidentSeverityId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncidentSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentSeverityId = types.StringNull()
        }
    } else if val, ok := item["incidentSeverityId"].(string); ok {
        data.IncidentSeverityId = types.StringValue(val)
    } else {
        data.IncidentSeverityId = types.StringNull()
    }
    if obj, ok := item["lastPolledAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastPolledAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastPolledAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastPolledAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastPolledAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastPolledAt = types.StringNull()
        }
    } else if arr, ok := item["lastPolledAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastPolledAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastPolledAt = types.StringNull()
        }
    } else if val, ok := item["lastPolledAt"].(string); ok {
        data.LastPolledAt = types.StringValue(val)
    } else {
        data.LastPolledAt = types.StringNull()
    }
    if obj, ok := item["cursor"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Cursor = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Cursor = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Cursor = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Cursor = types.StringValue(string(jsonBytes))
        } else {
            data.Cursor = types.StringNull()
        }
    } else if arr, ok := item["cursor"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Cursor = types.StringValue(string(jsonBytes))
        } else {
            data.Cursor = types.StringNull()
        }
    } else if val, ok := item["cursor"].(string); ok {
        data.Cursor = types.StringValue(val)
    } else {
        data.Cursor = types.StringNull()
    }
    if obj, ok := item["nextPageToken"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextPageToken = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextPageToken = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextPageToken = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextPageToken = types.StringValue(string(jsonBytes))
        } else {
            data.NextPageToken = types.StringNull()
        }
    } else if arr, ok := item["nextPageToken"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextPageToken = types.StringValue(string(jsonBytes))
        } else {
            data.NextPageToken = types.StringNull()
        }
    } else if val, ok := item["nextPageToken"].(string); ok {
        data.NextPageToken = types.StringValue(val)
    } else {
        data.NextPageToken = types.StringNull()
    }
    if obj, ok := item["lastPollSummary"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastPollSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastPollSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastPollSummary = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastPollSummary = types.StringValue(string(jsonBytes))
        } else {
            data.LastPollSummary = types.StringNull()
        }
    } else if arr, ok := item["lastPollSummary"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastPollSummary = types.StringValue(string(jsonBytes))
        } else {
            data.LastPollSummary = types.StringNull()
        }
    } else if val, ok := item["lastPollSummary"].(string); ok {
        data.LastPollSummary = types.StringValue(val)
    } else {
        data.LastPollSummary = types.StringNull()
    }
    if obj, ok := item["lastError"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastError = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastError = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastError = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastError = types.StringValue(string(jsonBytes))
        } else {
            data.LastError = types.StringNull()
        }
    } else if arr, ok := item["lastError"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastError = types.StringValue(string(jsonBytes))
        } else {
            data.LastError = types.StringNull()
        }
    } else if val, ok := item["lastError"].(string); ok {
        data.LastError = types.StringValue(val)
    } else {
        data.LastError = types.StringNull()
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
    if obj, ok := item["lastMatchAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastMatchAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastMatchAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastMatchAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastMatchAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastMatchAt = types.StringNull()
        }
    } else if arr, ok := item["lastMatchAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastMatchAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastMatchAt = types.StringNull()
        }
    } else if val, ok := item["lastMatchAt"].(string); ok {
        data.LastMatchAt = types.StringValue(val)
    } else {
        data.LastMatchAt = types.StringNull()
    }
    if obj, ok := item["lastMatchError"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastMatchError = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastMatchError = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastMatchError = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastMatchError = types.StringValue(string(jsonBytes))
        } else {
            data.LastMatchError = types.StringNull()
        }
    } else if arr, ok := item["lastMatchError"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastMatchError = types.StringValue(string(jsonBytes))
        } else {
            data.LastMatchError = types.StringNull()
        }
    } else if val, ok := item["lastMatchError"].(string); ok {
        data.LastMatchError = types.StringValue(val)
    } else {
        data.LastMatchError = types.StringNull()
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
