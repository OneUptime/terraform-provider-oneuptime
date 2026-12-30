package shard15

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
var _ datasource.DataSource = &AiInsightDataSource{}

func NewAiInsightDataSource() datasource.DataSource {
    return &AiInsightDataSource{}
}

// AiInsightDataSource defines the data source implementation.
type AiInsightDataSource struct {
    client *Client
}

// AiInsightDataSourceModel describes the data source data model.
type AiInsightDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    Classification types.String `tfsdk:"classification"`
    CreatedAt types.String `tfsdk:"created_at"`
    DataStoreId types.String `tfsdk:"data_store_id"`
    DetailMarkdown types.String `tfsdk:"detail_markdown"`
    Evidence types.String `tfsdk:"evidence"`
    Fingerprint types.String `tfsdk:"fingerprint"`
    FirstSeenAt types.String `tfsdk:"first_seen_at"`
    FixAiRunId types.String `tfsdk:"fix_ai_run_id"`
    HumanVerdict types.String `tfsdk:"human_verdict"`
    HumanVerdictAt types.String `tfsdk:"human_verdict_at"`
    HumanVerdictByUserId types.String `tfsdk:"human_verdict_by_user_id"`
    InsightType types.String `tfsdk:"insight_type"`
    LastSeenAt types.String `tfsdk:"last_seen_at"`
    MetricName types.String `tfsdk:"metric_name"`
    OccurrenceCount types.Number `tfsdk:"occurrence_count"`
    ProjectId types.String `tfsdk:"project_id"`
    ResourceId types.String `tfsdk:"resource_id"`
    ResourceType types.String `tfsdk:"resource_type"`
    ServiceName types.String `tfsdk:"service_name"`
    Severity types.String `tfsdk:"severity"`
    Status types.String `tfsdk:"status"`
    TelemetryExceptionId types.String `tfsdk:"telemetry_exception_id"`
    TelemetryServiceId types.String `tfsdk:"telemetry_service_id"`
    Title types.String `tfsdk:"title"`
    TraceId types.String `tfsdk:"trace_id"`
    TriageAiRunId types.String `tfsdk:"triage_ai_run_id"`
    TriageCompletedAt types.String `tfsdk:"triage_completed_at"`
    TriageSummaryMarkdown types.String `tfsdk:"triage_summary_markdown"`
    UpdatedAt types.String `tfsdk:"updated_at"`
}

func (d *AiInsightDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_ai_insight"
}

func (d *AiInsightDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "A preventive finding from OneUptime AI's deterministic telemetry sensors — new or spiking exceptions, error-log spikes, trace-latency regressions and metric drift — surfaced in a quiet insights inbox that never pages and never opens incidents. Look up an existing ai insight by `id`, or by any of its other arguments (`classification`, `data_store_id`, `detail_markdown`, ...): each one set must match, and exactly one ai insight may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "classification": schema.StringAttribute{
                MarkdownDescription: "AI triage verdict: code-fault, user-error, expected-denial, infrastructure or unknown. Automatic fix pull requests are only opened for code-fault.",
                Optional: true,
                Computed: true,
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                Computed: true,
            },
            "data_store_id": schema.StringAttribute{
                MarkdownDescription: "ID of the data store that the table this insight is about is in.",
                Optional: true,
                Computed: true,
            },
            "detail_markdown": schema.StringAttribute{
                MarkdownDescription: "The deterministic evidence rendered as markdown: real counts, baselines and multipliers written by the detector at detect time.",
                Optional: true,
                Computed: true,
            },
            "evidence": schema.StringAttribute{
                MarkdownDescription: "The deterministic evidence computed at detect time: counts, baselines, multipliers and (for latency insights) span-tree findings. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "fingerprint": schema.StringAttribute{
                MarkdownDescription: "The detector's stable dedupe key for this finding. Recurring detections refresh the existing non-terminal insight with the same fingerprint.",
                Optional: true,
                Computed: true,
            },
            "first_seen_at": schema.StringAttribute{
                MarkdownDescription: "When this finding was first detected.",
                Computed: true,
            },
            "fix_ai_run_id": schema.StringAttribute{
                MarkdownDescription: "The AI agent fix task queued for this insight (a CodeFix AIRun that opens a pull request, ready for review).",
                Optional: true,
                Computed: true,
            },
            "human_verdict": schema.StringAttribute{
                MarkdownDescription: "The one-click human verdict on this insight (Confirmed or Dismissed). Null until a user weighs in.",
                Optional: true,
                Computed: true,
            },
            "human_verdict_at": schema.StringAttribute{
                MarkdownDescription: "When the human verdict was recorded or last changed, or when a person reopened the insight.",
                Computed: true,
            },
            "human_verdict_by_user_id": schema.StringAttribute{
                MarkdownDescription: "The user who recorded (or last changed) the human verdict.",
                Optional: true,
                Computed: true,
            },
            "insight_type": schema.StringAttribute{
                MarkdownDescription: "Which deterministic detector produced this insight: NewException, ExceptionSpike, ErrorLogSpike, TraceLatencyRegression or MetricDrift.",
                Optional: true,
                Computed: true,
            },
            "last_seen_at": schema.StringAttribute{
                MarkdownDescription: "When this finding was most recently re-detected by the scanner.",
                Computed: true,
            },
            "metric_name": schema.StringAttribute{
                MarkdownDescription: "The drifting metric's name (for MetricDrift insights).",
                Optional: true,
                Computed: true,
            },
            "occurrence_count": schema.NumberAttribute{
                MarkdownDescription: "How many scanner ticks have detected this finding. Incremented on each dedupe refresh.",
                Optional: true,
                Computed: true,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of the project this insight belongs to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "resource_id": schema.StringAttribute{
                MarkdownDescription: "ID of the resource this insight is about: a service, a host, a web application, a table and so on, or the project itself.",
                Optional: true,
                Computed: true,
            },
            "resource_type": schema.StringAttribute{
                MarkdownDescription: "The kind of the resource this insight is about, such as Service, Host, RumApplication or DataAsset, or Project for the project itself. Empty when that could not be told.",
                Optional: true,
                Computed: true,
            },
            "service_name": schema.StringAttribute{
                MarkdownDescription: "Name of what this insight is about: a service, a host, a cluster, a web application and so on.",
                Optional: true,
                Computed: true,
            },
            "severity": schema.StringAttribute{
                MarkdownDescription: "How urgent this insight is (High, Medium or Low), assigned deterministically by the detector.",
                Optional: true,
                Computed: true,
            },
            "status": schema.StringAttribute{
                MarkdownDescription: "Where the insight stands. Detected is only noted, ActionRequired needs attention and FixOpened has a fix on its way. Resolved and Dismissed are closed: a person closed it, or OneUptime resolved it because it is over.",
                Optional: true,
                Computed: true,
            },
            "telemetry_exception_id": schema.StringAttribute{
                MarkdownDescription: "The telemetry exception behind this insight (for NewException and ExceptionSpike insights).",
                Optional: true,
                Computed: true,
            },
            "telemetry_service_id": schema.StringAttribute{
                MarkdownDescription: "ID of the service this insight is about.",
                Optional: true,
                Computed: true,
            },
            "title": schema.StringAttribute{
                MarkdownDescription: "One-line human-readable summary of the finding.",
                Optional: true,
                Computed: true,
            },
            "trace_id": schema.StringAttribute{
                MarkdownDescription: "A representative slow trace (for TraceLatencyRegression insights).",
                Optional: true,
                Computed: true,
            },
            "triage_ai_run_id": schema.StringAttribute{
                MarkdownDescription: "The budgeted, read-only AI triage run enqueued for this insight (an Investigation AIRun).",
                Optional: true,
                Computed: true,
            },
            "triage_completed_at": schema.StringAttribute{
                MarkdownDescription: "When the AI triage analysis completed.",
                Computed: true,
            },
            "triage_summary_markdown": schema.StringAttribute{
                MarkdownDescription: "The AI triage analysis for this insight: probable root cause, blast radius and suggested action, with citations.",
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

func (d *AiInsightDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *AiInsightDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data AiInsightDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.Classification.IsNull() && !data.Classification.IsUnknown() {
        filters["classification"] = data.Classification.ValueString()
        filterNames = append(filterNames, "classification = "+fmt.Sprintf("%q", data.Classification.ValueString()))
    }
    if !data.DataStoreId.IsNull() && !data.DataStoreId.IsUnknown() {
        filters["dataStoreId"] = data.DataStoreId.ValueString()
        filterNames = append(filterNames, "data_store_id = "+fmt.Sprintf("%q", data.DataStoreId.ValueString()))
    }
    if !data.DetailMarkdown.IsNull() && !data.DetailMarkdown.IsUnknown() {
        filters["detailMarkdown"] = data.DetailMarkdown.ValueString()
        filterNames = append(filterNames, "detail_markdown = "+fmt.Sprintf("%q", data.DetailMarkdown.ValueString()))
    }
    if !data.Fingerprint.IsNull() && !data.Fingerprint.IsUnknown() {
        filters["fingerprint"] = data.Fingerprint.ValueString()
        filterNames = append(filterNames, "fingerprint = "+fmt.Sprintf("%q", data.Fingerprint.ValueString()))
    }
    if !data.FixAiRunId.IsNull() && !data.FixAiRunId.IsUnknown() {
        filters["fixAiRunId"] = data.FixAiRunId.ValueString()
        filterNames = append(filterNames, "fix_ai_run_id = "+fmt.Sprintf("%q", data.FixAiRunId.ValueString()))
    }
    if !data.HumanVerdict.IsNull() && !data.HumanVerdict.IsUnknown() {
        filters["humanVerdict"] = data.HumanVerdict.ValueString()
        filterNames = append(filterNames, "human_verdict = "+fmt.Sprintf("%q", data.HumanVerdict.ValueString()))
    }
    if !data.HumanVerdictByUserId.IsNull() && !data.HumanVerdictByUserId.IsUnknown() {
        filters["humanVerdictByUserId"] = data.HumanVerdictByUserId.ValueString()
        filterNames = append(filterNames, "human_verdict_by_user_id = "+fmt.Sprintf("%q", data.HumanVerdictByUserId.ValueString()))
    }
    if !data.InsightType.IsNull() && !data.InsightType.IsUnknown() {
        filters["insightType"] = data.InsightType.ValueString()
        filterNames = append(filterNames, "insight_type = "+fmt.Sprintf("%q", data.InsightType.ValueString()))
    }
    if !data.MetricName.IsNull() && !data.MetricName.IsUnknown() {
        filters["metricName"] = data.MetricName.ValueString()
        filterNames = append(filterNames, "metric_name = "+fmt.Sprintf("%q", data.MetricName.ValueString()))
    }
    if !data.OccurrenceCount.IsNull() && !data.OccurrenceCount.IsUnknown() {
        filters["occurrenceCount"] = LookupNumber(data.OccurrenceCount)
        filterNames = append(filterNames, "occurrence_count = "+data.OccurrenceCount.ValueBigFloat().String())
    }
    if !data.ResourceId.IsNull() && !data.ResourceId.IsUnknown() {
        filters["resourceId"] = data.ResourceId.ValueString()
        filterNames = append(filterNames, "resource_id = "+fmt.Sprintf("%q", data.ResourceId.ValueString()))
    }
    if !data.ResourceType.IsNull() && !data.ResourceType.IsUnknown() {
        filters["resourceType"] = data.ResourceType.ValueString()
        filterNames = append(filterNames, "resource_type = "+fmt.Sprintf("%q", data.ResourceType.ValueString()))
    }
    if !data.ServiceName.IsNull() && !data.ServiceName.IsUnknown() {
        filters["serviceName"] = data.ServiceName.ValueString()
        filterNames = append(filterNames, "service_name = "+fmt.Sprintf("%q", data.ServiceName.ValueString()))
    }
    if !data.Severity.IsNull() && !data.Severity.IsUnknown() {
        filters["severity"] = data.Severity.ValueString()
        filterNames = append(filterNames, "severity = "+fmt.Sprintf("%q", data.Severity.ValueString()))
    }
    if !data.Status.IsNull() && !data.Status.IsUnknown() {
        filters["status"] = data.Status.ValueString()
        filterNames = append(filterNames, "status = "+fmt.Sprintf("%q", data.Status.ValueString()))
    }
    if !data.TelemetryExceptionId.IsNull() && !data.TelemetryExceptionId.IsUnknown() {
        filters["telemetryExceptionId"] = data.TelemetryExceptionId.ValueString()
        filterNames = append(filterNames, "telemetry_exception_id = "+fmt.Sprintf("%q", data.TelemetryExceptionId.ValueString()))
    }
    if !data.TelemetryServiceId.IsNull() && !data.TelemetryServiceId.IsUnknown() {
        filters["telemetryServiceId"] = data.TelemetryServiceId.ValueString()
        filterNames = append(filterNames, "telemetry_service_id = "+fmt.Sprintf("%q", data.TelemetryServiceId.ValueString()))
    }
    if !data.Title.IsNull() && !data.Title.IsUnknown() {
        filters["title"] = data.Title.ValueString()
        filterNames = append(filterNames, "title = "+fmt.Sprintf("%q", data.Title.ValueString()))
    }
    if !data.TraceId.IsNull() && !data.TraceId.IsUnknown() {
        filters["traceId"] = data.TraceId.ValueString()
        filterNames = append(filterNames, "trace_id = "+fmt.Sprintf("%q", data.TraceId.ValueString()))
    }
    if !data.TriageAiRunId.IsNull() && !data.TriageAiRunId.IsUnknown() {
        filters["triageAiRunId"] = data.TriageAiRunId.ValueString()
        filterNames = append(filterNames, "triage_ai_run_id = "+fmt.Sprintf("%q", data.TriageAiRunId.ValueString()))
    }
    if !data.TriageSummaryMarkdown.IsNull() && !data.TriageSummaryMarkdown.IsUnknown() {
        filters["triageSummaryMarkdown"] = data.TriageSummaryMarkdown.ValueString()
        filterNames = append(filterNames, "triage_summary_markdown = "+fmt.Sprintf("%q", data.TriageSummaryMarkdown.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the ai insight up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the ai insight up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "classification": true,
        "createdAt": true,
        "dataStoreId": true,
        "detailMarkdown": true,
        "evidence": true,
        "fingerprint": true,
        "firstSeenAt": true,
        "fixAiRunId": true,
        "humanVerdict": true,
        "humanVerdictAt": true,
        "humanVerdictByUserId": true,
        "insightType": true,
        "lastSeenAt": true,
        "metricName": true,
        "occurrenceCount": true,
        "projectId": true,
        "resourceId": true,
        "resourceType": true,
        "serviceName": true,
        "severity": true,
        "status": true,
        "telemetryExceptionId": true,
        "telemetryServiceId": true,
        "title": true,
        "traceId": true,
        "triageAiRunId": true,
        "triageCompletedAt": true,
        "triageSummaryMarkdown": true,
        "updatedAt": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/ai-insight/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read ai_insight, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No ai insight found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read ai_insight: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/ai-insight/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list ai_insight, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list ai_insight: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No ai insight matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one ai insight matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for ai_insight.")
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
    if obj, ok := item["classification"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Classification = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Classification = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Classification = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Classification = types.StringValue(string(jsonBytes))
        } else {
            data.Classification = types.StringNull()
        }
    } else if arr, ok := item["classification"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Classification = types.StringValue(string(jsonBytes))
        } else {
            data.Classification = types.StringNull()
        }
    } else if val, ok := item["classification"].(string); ok {
        data.Classification = types.StringValue(val)
    } else {
        data.Classification = types.StringNull()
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
    if obj, ok := item["dataStoreId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DataStoreId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DataStoreId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DataStoreId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DataStoreId = types.StringValue(string(jsonBytes))
        } else {
            data.DataStoreId = types.StringNull()
        }
    } else if arr, ok := item["dataStoreId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DataStoreId = types.StringValue(string(jsonBytes))
        } else {
            data.DataStoreId = types.StringNull()
        }
    } else if val, ok := item["dataStoreId"].(string); ok {
        data.DataStoreId = types.StringValue(val)
    } else {
        data.DataStoreId = types.StringNull()
    }
    if obj, ok := item["detailMarkdown"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DetailMarkdown = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DetailMarkdown = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DetailMarkdown = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DetailMarkdown = types.StringValue(string(jsonBytes))
        } else {
            data.DetailMarkdown = types.StringNull()
        }
    } else if arr, ok := item["detailMarkdown"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DetailMarkdown = types.StringValue(string(jsonBytes))
        } else {
            data.DetailMarkdown = types.StringNull()
        }
    } else if val, ok := item["detailMarkdown"].(string); ok {
        data.DetailMarkdown = types.StringValue(val)
    } else {
        data.DetailMarkdown = types.StringNull()
    }
    if obj, ok := item["evidence"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Evidence = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Evidence = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Evidence = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Evidence = types.StringValue(string(jsonBytes))
        } else {
            data.Evidence = types.StringNull()
        }
    } else if arr, ok := item["evidence"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Evidence = types.StringValue(string(jsonBytes))
        } else {
            data.Evidence = types.StringNull()
        }
    } else if val, ok := item["evidence"].(string); ok {
        data.Evidence = types.StringValue(val)
    } else {
        data.Evidence = types.StringNull()
    }
    if obj, ok := item["fingerprint"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Fingerprint = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Fingerprint = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Fingerprint = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Fingerprint = types.StringValue(string(jsonBytes))
        } else {
            data.Fingerprint = types.StringNull()
        }
    } else if arr, ok := item["fingerprint"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Fingerprint = types.StringValue(string(jsonBytes))
        } else {
            data.Fingerprint = types.StringNull()
        }
    } else if val, ok := item["fingerprint"].(string); ok {
        data.Fingerprint = types.StringValue(val)
    } else {
        data.Fingerprint = types.StringNull()
    }
    if obj, ok := item["firstSeenAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FirstSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FirstSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FirstSeenAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FirstSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstSeenAt = types.StringNull()
        }
    } else if arr, ok := item["firstSeenAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FirstSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstSeenAt = types.StringNull()
        }
    } else if val, ok := item["firstSeenAt"].(string); ok {
        data.FirstSeenAt = types.StringValue(val)
    } else {
        data.FirstSeenAt = types.StringNull()
    }
    if obj, ok := item["fixAiRunId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FixAiRunId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FixAiRunId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FixAiRunId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FixAiRunId = types.StringValue(string(jsonBytes))
        } else {
            data.FixAiRunId = types.StringNull()
        }
    } else if arr, ok := item["fixAiRunId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FixAiRunId = types.StringValue(string(jsonBytes))
        } else {
            data.FixAiRunId = types.StringNull()
        }
    } else if val, ok := item["fixAiRunId"].(string); ok {
        data.FixAiRunId = types.StringValue(val)
    } else {
        data.FixAiRunId = types.StringNull()
    }
    if obj, ok := item["humanVerdict"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HumanVerdict = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HumanVerdict = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HumanVerdict = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HumanVerdict = types.StringValue(string(jsonBytes))
        } else {
            data.HumanVerdict = types.StringNull()
        }
    } else if arr, ok := item["humanVerdict"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HumanVerdict = types.StringValue(string(jsonBytes))
        } else {
            data.HumanVerdict = types.StringNull()
        }
    } else if val, ok := item["humanVerdict"].(string); ok {
        data.HumanVerdict = types.StringValue(val)
    } else {
        data.HumanVerdict = types.StringNull()
    }
    if obj, ok := item["humanVerdictAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HumanVerdictAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HumanVerdictAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HumanVerdictAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HumanVerdictAt = types.StringValue(string(jsonBytes))
        } else {
            data.HumanVerdictAt = types.StringNull()
        }
    } else if arr, ok := item["humanVerdictAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HumanVerdictAt = types.StringValue(string(jsonBytes))
        } else {
            data.HumanVerdictAt = types.StringNull()
        }
    } else if val, ok := item["humanVerdictAt"].(string); ok {
        data.HumanVerdictAt = types.StringValue(val)
    } else {
        data.HumanVerdictAt = types.StringNull()
    }
    if obj, ok := item["humanVerdictByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HumanVerdictByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HumanVerdictByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HumanVerdictByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HumanVerdictByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.HumanVerdictByUserId = types.StringNull()
        }
    } else if arr, ok := item["humanVerdictByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HumanVerdictByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.HumanVerdictByUserId = types.StringNull()
        }
    } else if val, ok := item["humanVerdictByUserId"].(string); ok {
        data.HumanVerdictByUserId = types.StringValue(val)
    } else {
        data.HumanVerdictByUserId = types.StringNull()
    }
    if obj, ok := item["insightType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.InsightType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.InsightType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.InsightType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.InsightType = types.StringValue(string(jsonBytes))
        } else {
            data.InsightType = types.StringNull()
        }
    } else if arr, ok := item["insightType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.InsightType = types.StringValue(string(jsonBytes))
        } else {
            data.InsightType = types.StringNull()
        }
    } else if val, ok := item["insightType"].(string); ok {
        data.InsightType = types.StringValue(val)
    } else {
        data.InsightType = types.StringNull()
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
    if obj, ok := item["metricName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MetricName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MetricName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MetricName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MetricName = types.StringValue(string(jsonBytes))
        } else {
            data.MetricName = types.StringNull()
        }
    } else if arr, ok := item["metricName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MetricName = types.StringValue(string(jsonBytes))
        } else {
            data.MetricName = types.StringNull()
        }
    } else if val, ok := item["metricName"].(string); ok {
        data.MetricName = types.StringValue(val)
    } else {
        data.MetricName = types.StringNull()
    }
    data.OccurrenceCount = NumberFromAPI(data.OccurrenceCount, item["occurrenceCount"])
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
    if obj, ok := item["serviceName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServiceName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServiceName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServiceName = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceName = types.StringNull()
        }
    } else if arr, ok := item["serviceName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServiceName = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceName = types.StringNull()
        }
    } else if val, ok := item["serviceName"].(string); ok {
        data.ServiceName = types.StringValue(val)
    } else {
        data.ServiceName = types.StringNull()
    }
    if obj, ok := item["severity"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Severity = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Severity = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Severity = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Severity = types.StringValue(string(jsonBytes))
        } else {
            data.Severity = types.StringNull()
        }
    } else if arr, ok := item["severity"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Severity = types.StringValue(string(jsonBytes))
        } else {
            data.Severity = types.StringNull()
        }
    } else if val, ok := item["severity"].(string); ok {
        data.Severity = types.StringValue(val)
    } else {
        data.Severity = types.StringNull()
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
    if obj, ok := item["telemetryExceptionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryExceptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TelemetryExceptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TelemetryExceptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TelemetryExceptionId = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryExceptionId = types.StringNull()
        }
    } else if arr, ok := item["telemetryExceptionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TelemetryExceptionId = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryExceptionId = types.StringNull()
        }
    } else if val, ok := item["telemetryExceptionId"].(string); ok {
        data.TelemetryExceptionId = types.StringValue(val)
    } else {
        data.TelemetryExceptionId = types.StringNull()
    }
    if obj, ok := item["telemetryServiceId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryServiceId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TelemetryServiceId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TelemetryServiceId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TelemetryServiceId = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryServiceId = types.StringNull()
        }
    } else if arr, ok := item["telemetryServiceId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TelemetryServiceId = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryServiceId = types.StringNull()
        }
    } else if val, ok := item["telemetryServiceId"].(string); ok {
        data.TelemetryServiceId = types.StringValue(val)
    } else {
        data.TelemetryServiceId = types.StringNull()
    }
    if obj, ok := item["title"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Title = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Title = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Title = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Title = types.StringValue(string(jsonBytes))
        } else {
            data.Title = types.StringNull()
        }
    } else if arr, ok := item["title"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Title = types.StringValue(string(jsonBytes))
        } else {
            data.Title = types.StringNull()
        }
    } else if val, ok := item["title"].(string); ok {
        data.Title = types.StringValue(val)
    } else {
        data.Title = types.StringNull()
    }
    if obj, ok := item["traceId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TraceId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TraceId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TraceId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TraceId = types.StringValue(string(jsonBytes))
        } else {
            data.TraceId = types.StringNull()
        }
    } else if arr, ok := item["traceId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TraceId = types.StringValue(string(jsonBytes))
        } else {
            data.TraceId = types.StringNull()
        }
    } else if val, ok := item["traceId"].(string); ok {
        data.TraceId = types.StringValue(val)
    } else {
        data.TraceId = types.StringNull()
    }
    if obj, ok := item["triageAiRunId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriageAiRunId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriageAiRunId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriageAiRunId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriageAiRunId = types.StringValue(string(jsonBytes))
        } else {
            data.TriageAiRunId = types.StringNull()
        }
    } else if arr, ok := item["triageAiRunId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriageAiRunId = types.StringValue(string(jsonBytes))
        } else {
            data.TriageAiRunId = types.StringNull()
        }
    } else if val, ok := item["triageAiRunId"].(string); ok {
        data.TriageAiRunId = types.StringValue(val)
    } else {
        data.TriageAiRunId = types.StringNull()
    }
    if obj, ok := item["triageCompletedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriageCompletedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriageCompletedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriageCompletedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriageCompletedAt = types.StringValue(string(jsonBytes))
        } else {
            data.TriageCompletedAt = types.StringNull()
        }
    } else if arr, ok := item["triageCompletedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriageCompletedAt = types.StringValue(string(jsonBytes))
        } else {
            data.TriageCompletedAt = types.StringNull()
        }
    } else if val, ok := item["triageCompletedAt"].(string); ok {
        data.TriageCompletedAt = types.StringValue(val)
    } else {
        data.TriageCompletedAt = types.StringNull()
    }
    if obj, ok := item["triageSummaryMarkdown"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TriageSummaryMarkdown = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TriageSummaryMarkdown = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TriageSummaryMarkdown = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TriageSummaryMarkdown = types.StringValue(string(jsonBytes))
        } else {
            data.TriageSummaryMarkdown = types.StringNull()
        }
    } else if arr, ok := item["triageSummaryMarkdown"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TriageSummaryMarkdown = types.StringValue(string(jsonBytes))
        } else {
            data.TriageSummaryMarkdown = types.StringNull()
        }
    } else if val, ok := item["triageSummaryMarkdown"].(string); ok {
        data.TriageSummaryMarkdown = types.StringValue(val)
    } else {
        data.TriageSummaryMarkdown = types.StringNull()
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
