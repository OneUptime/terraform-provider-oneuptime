package shard20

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
var _ datasource.DataSource = &IncomingCallPolicyDataSource{}

func NewIncomingCallPolicyDataSource() datasource.DataSource {
    return &IncomingCallPolicyDataSource{}
}

// IncomingCallPolicyDataSource defines the data source implementation.
type IncomingCallPolicyDataSource struct {
    client *Client
}

// IncomingCallPolicyDataSourceModel describes the data source data model.
type IncomingCallPolicyDataSourceModel struct {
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
    Slug types.String `tfsdk:"slug"`
    RoutingPhoneNumber types.String `tfsdk:"routing_phone_number"`
    CallProviderPhoneNumberId types.String `tfsdk:"call_provider_phone_number_id"`
    PhoneNumberCountryCode types.String `tfsdk:"phone_number_country_code"`
    PhoneNumberAreaCode types.String `tfsdk:"phone_number_area_code"`
    PhoneNumberPurchasedAt types.String `tfsdk:"phone_number_purchased_at"`
    GreetingMessage types.String `tfsdk:"greeting_message"`
    NoAnswerMessage types.String `tfsdk:"no_answer_message"`
    NoOneAvailableMessage types.String `tfsdk:"no_one_available_message"`
    GreetingLanguage types.String `tfsdk:"greeting_language"`
    IsEnabled types.Bool `tfsdk:"is_enabled"`
    RepeatPolicyIfNoOneAnswers types.Bool `tfsdk:"repeat_policy_if_no_one_answers"`
    RepeatPolicyIfNoOneAnswersTimes types.Number `tfsdk:"repeat_policy_if_no_one_answers_times"`
    Labels types.Set `tfsdk:"labels"`
    ProjectCallSmsConfigId types.String `tfsdk:"project_call_sms_config_id"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
}

func (d *IncomingCallPolicyDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_incoming_call_policy"
}

func (d *IncomingCallPolicyDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Manage incoming call routing policies with escalation rules for on-call teams Look up an existing incoming call policy by `id`, or by any of its other arguments (`name`, `call_provider_phone_number_id`, `created_by_actor_id`, ...): each one set must match, and exactly one incoming call policy may match them all.",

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
                MarkdownDescription: "Any friendly name of this policy.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description that will help you remember.",
                Optional: true,
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "routing_phone_number": schema.StringAttribute{
                MarkdownDescription: "The phone number for incoming calls to this policy.",
                Computed: true,
            },
            "call_provider_phone_number_id": schema.StringAttribute{
                MarkdownDescription: "The call provider's ID for the phone number (e.g., Twilio SID).",
                Optional: true,
                Computed: true,
            },
            "phone_number_country_code": schema.StringAttribute{
                MarkdownDescription: "Country code of the phone number (US, GB, etc.).",
                Optional: true,
                Computed: true,
            },
            "phone_number_area_code": schema.StringAttribute{
                MarkdownDescription: "Area code of the phone number.",
                Optional: true,
                Computed: true,
            },
            "phone_number_purchased_at": schema.StringAttribute{
                MarkdownDescription: "When the phone number was purchased.",
                Computed: true,
            },
            "greeting_message": schema.StringAttribute{
                MarkdownDescription: "Custom TTS greeting message for incoming calls.",
                Optional: true,
                Computed: true,
            },
            "no_answer_message": schema.StringAttribute{
                MarkdownDescription: "Message when escalation is exhausted and no one answers.",
                Optional: true,
                Computed: true,
            },
            "no_one_available_message": schema.StringAttribute{
                MarkdownDescription: "Message when no one is on-call or reachable.",
                Optional: true,
                Computed: true,
            },
            "greeting_language": schema.StringAttribute{
                MarkdownDescription: "The language the policy's voice messages are written in. Calls speak them, and OneUptime's own words, in a voice of that language when the policy's Twilio config speaks with one of OneUptime's call voices. Leave it empty for English.",
                Optional: true,
                Computed: true,
            },
            "is_enabled": schema.BoolAttribute{
                MarkdownDescription: "Enable or disable this incoming call policy.",
                Optional: true,
                Computed: true,
            },
            "repeat_policy_if_no_one_answers": schema.BoolAttribute{
                MarkdownDescription: "Restart from first rule if all fail.",
                Optional: true,
                Computed: true,
            },
            "repeat_policy_if_no_one_answers_times": schema.NumberAttribute{
                MarkdownDescription: "How many more times the escalation rules ring again from the first when nobody answers: a whole number of 1 or more while Repeat Policy If No One Answers is on.",
                Optional: true,
                Computed: true,
            },
            "labels": schema.SetAttribute{
                MarkdownDescription: "Labels to group and filter by. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "project_call_sms_config_id": schema.StringAttribute{
                MarkdownDescription: "ID of the project-level Twilio configuration. If set, uses this config instead of global config and billing does not apply. The ID of a `oneuptime_call_and_sms_config`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_call_and_sms_config"),
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
        },
    }
}

func (d *IncomingCallPolicyDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *IncomingCallPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data IncomingCallPolicyDataSourceModel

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
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }
    if !data.CallProviderPhoneNumberId.IsNull() && !data.CallProviderPhoneNumberId.IsUnknown() {
        filters["callProviderPhoneNumberId"] = data.CallProviderPhoneNumberId.ValueString()
        filterNames = append(filterNames, "call_provider_phone_number_id = "+fmt.Sprintf("%q", data.CallProviderPhoneNumberId.ValueString()))
    }
    if !data.PhoneNumberCountryCode.IsNull() && !data.PhoneNumberCountryCode.IsUnknown() {
        filters["phoneNumberCountryCode"] = data.PhoneNumberCountryCode.ValueString()
        filterNames = append(filterNames, "phone_number_country_code = "+fmt.Sprintf("%q", data.PhoneNumberCountryCode.ValueString()))
    }
    if !data.PhoneNumberAreaCode.IsNull() && !data.PhoneNumberAreaCode.IsUnknown() {
        filters["phoneNumberAreaCode"] = data.PhoneNumberAreaCode.ValueString()
        filterNames = append(filterNames, "phone_number_area_code = "+fmt.Sprintf("%q", data.PhoneNumberAreaCode.ValueString()))
    }
    if !data.GreetingMessage.IsNull() && !data.GreetingMessage.IsUnknown() {
        filters["greetingMessage"] = data.GreetingMessage.ValueString()
        filterNames = append(filterNames, "greeting_message = "+fmt.Sprintf("%q", data.GreetingMessage.ValueString()))
    }
    if !data.NoAnswerMessage.IsNull() && !data.NoAnswerMessage.IsUnknown() {
        filters["noAnswerMessage"] = data.NoAnswerMessage.ValueString()
        filterNames = append(filterNames, "no_answer_message = "+fmt.Sprintf("%q", data.NoAnswerMessage.ValueString()))
    }
    if !data.NoOneAvailableMessage.IsNull() && !data.NoOneAvailableMessage.IsUnknown() {
        filters["noOneAvailableMessage"] = data.NoOneAvailableMessage.ValueString()
        filterNames = append(filterNames, "no_one_available_message = "+fmt.Sprintf("%q", data.NoOneAvailableMessage.ValueString()))
    }
    if !data.GreetingLanguage.IsNull() && !data.GreetingLanguage.IsUnknown() {
        filters["greetingLanguage"] = data.GreetingLanguage.ValueString()
        filterNames = append(filterNames, "greeting_language = "+fmt.Sprintf("%q", data.GreetingLanguage.ValueString()))
    }
    if !data.IsEnabled.IsNull() && !data.IsEnabled.IsUnknown() {
        filters["isEnabled"] = data.IsEnabled.ValueBool()
        filterNames = append(filterNames, "is_enabled = "+fmt.Sprintf("%t", data.IsEnabled.ValueBool()))
    }
    if !data.RepeatPolicyIfNoOneAnswers.IsNull() && !data.RepeatPolicyIfNoOneAnswers.IsUnknown() {
        filters["repeatPolicyIfNoOneAnswers"] = data.RepeatPolicyIfNoOneAnswers.ValueBool()
        filterNames = append(filterNames, "repeat_policy_if_no_one_answers = "+fmt.Sprintf("%t", data.RepeatPolicyIfNoOneAnswers.ValueBool()))
    }
    if !data.RepeatPolicyIfNoOneAnswersTimes.IsNull() && !data.RepeatPolicyIfNoOneAnswersTimes.IsUnknown() {
        filters["repeatPolicyIfNoOneAnswersTimes"] = LookupNumber(data.RepeatPolicyIfNoOneAnswersTimes)
        filterNames = append(filterNames, "repeat_policy_if_no_one_answers_times = "+data.RepeatPolicyIfNoOneAnswersTimes.ValueBigFloat().String())
    }
    if !data.ProjectCallSmsConfigId.IsNull() && !data.ProjectCallSmsConfigId.IsUnknown() {
        filters["projectCallSMSConfigId"] = data.ProjectCallSmsConfigId.ValueString()
        filterNames = append(filterNames, "project_call_sms_config_id = "+fmt.Sprintf("%q", data.ProjectCallSmsConfigId.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the incoming call policy up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the incoming call policy up by.",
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
        "slug": true,
        "routingPhoneNumber": true,
        "callProviderPhoneNumberId": true,
        "phoneNumberCountryCode": true,
        "phoneNumberAreaCode": true,
        "phoneNumberPurchasedAt": true,
        "greetingMessage": true,
        "noAnswerMessage": true,
        "noOneAvailableMessage": true,
        "greetingLanguage": true,
        "isEnabled": true,
        "repeatPolicyIfNoOneAnswers": true,
        "repeatPolicyIfNoOneAnswersTimes": true,
        "labels": true,
        "projectCallSMSConfigId": true,
        "createdByUserId": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/incoming-call-policy/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read incoming_call_policy, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No incoming call policy found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read incoming_call_policy: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/incoming-call-policy/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list incoming_call_policy, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list incoming_call_policy: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No incoming call policy matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one incoming call policy matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for incoming_call_policy.")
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
    if obj, ok := item["routingPhoneNumber"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RoutingPhoneNumber = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RoutingPhoneNumber = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RoutingPhoneNumber = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RoutingPhoneNumber = types.StringValue(string(jsonBytes))
        } else {
            data.RoutingPhoneNumber = types.StringNull()
        }
    } else if arr, ok := item["routingPhoneNumber"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RoutingPhoneNumber = types.StringValue(string(jsonBytes))
        } else {
            data.RoutingPhoneNumber = types.StringNull()
        }
    } else if val, ok := item["routingPhoneNumber"].(string); ok {
        data.RoutingPhoneNumber = types.StringValue(val)
    } else {
        data.RoutingPhoneNumber = types.StringNull()
    }
    if obj, ok := item["callProviderPhoneNumberId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallProviderPhoneNumberId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CallProviderPhoneNumberId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CallProviderPhoneNumberId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CallProviderPhoneNumberId = types.StringValue(string(jsonBytes))
        } else {
            data.CallProviderPhoneNumberId = types.StringNull()
        }
    } else if arr, ok := item["callProviderPhoneNumberId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CallProviderPhoneNumberId = types.StringValue(string(jsonBytes))
        } else {
            data.CallProviderPhoneNumberId = types.StringNull()
        }
    } else if val, ok := item["callProviderPhoneNumberId"].(string); ok {
        data.CallProviderPhoneNumberId = types.StringValue(val)
    } else {
        data.CallProviderPhoneNumberId = types.StringNull()
    }
    if obj, ok := item["phoneNumberCountryCode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PhoneNumberCountryCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PhoneNumberCountryCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PhoneNumberCountryCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PhoneNumberCountryCode = types.StringValue(string(jsonBytes))
        } else {
            data.PhoneNumberCountryCode = types.StringNull()
        }
    } else if arr, ok := item["phoneNumberCountryCode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PhoneNumberCountryCode = types.StringValue(string(jsonBytes))
        } else {
            data.PhoneNumberCountryCode = types.StringNull()
        }
    } else if val, ok := item["phoneNumberCountryCode"].(string); ok {
        data.PhoneNumberCountryCode = types.StringValue(val)
    } else {
        data.PhoneNumberCountryCode = types.StringNull()
    }
    if obj, ok := item["phoneNumberAreaCode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PhoneNumberAreaCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PhoneNumberAreaCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PhoneNumberAreaCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PhoneNumberAreaCode = types.StringValue(string(jsonBytes))
        } else {
            data.PhoneNumberAreaCode = types.StringNull()
        }
    } else if arr, ok := item["phoneNumberAreaCode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PhoneNumberAreaCode = types.StringValue(string(jsonBytes))
        } else {
            data.PhoneNumberAreaCode = types.StringNull()
        }
    } else if val, ok := item["phoneNumberAreaCode"].(string); ok {
        data.PhoneNumberAreaCode = types.StringValue(val)
    } else {
        data.PhoneNumberAreaCode = types.StringNull()
    }
    if obj, ok := item["phoneNumberPurchasedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PhoneNumberPurchasedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PhoneNumberPurchasedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PhoneNumberPurchasedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PhoneNumberPurchasedAt = types.StringValue(string(jsonBytes))
        } else {
            data.PhoneNumberPurchasedAt = types.StringNull()
        }
    } else if arr, ok := item["phoneNumberPurchasedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PhoneNumberPurchasedAt = types.StringValue(string(jsonBytes))
        } else {
            data.PhoneNumberPurchasedAt = types.StringNull()
        }
    } else if val, ok := item["phoneNumberPurchasedAt"].(string); ok {
        data.PhoneNumberPurchasedAt = types.StringValue(val)
    } else {
        data.PhoneNumberPurchasedAt = types.StringNull()
    }
    if obj, ok := item["greetingMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GreetingMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.GreetingMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.GreetingMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.GreetingMessage = types.StringValue(string(jsonBytes))
        } else {
            data.GreetingMessage = types.StringNull()
        }
    } else if arr, ok := item["greetingMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.GreetingMessage = types.StringValue(string(jsonBytes))
        } else {
            data.GreetingMessage = types.StringNull()
        }
    } else if val, ok := item["greetingMessage"].(string); ok {
        data.GreetingMessage = types.StringValue(val)
    } else {
        data.GreetingMessage = types.StringNull()
    }
    if obj, ok := item["noAnswerMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NoAnswerMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NoAnswerMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NoAnswerMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NoAnswerMessage = types.StringValue(string(jsonBytes))
        } else {
            data.NoAnswerMessage = types.StringNull()
        }
    } else if arr, ok := item["noAnswerMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NoAnswerMessage = types.StringValue(string(jsonBytes))
        } else {
            data.NoAnswerMessage = types.StringNull()
        }
    } else if val, ok := item["noAnswerMessage"].(string); ok {
        data.NoAnswerMessage = types.StringValue(val)
    } else {
        data.NoAnswerMessage = types.StringNull()
    }
    if obj, ok := item["noOneAvailableMessage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NoOneAvailableMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NoOneAvailableMessage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NoOneAvailableMessage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NoOneAvailableMessage = types.StringValue(string(jsonBytes))
        } else {
            data.NoOneAvailableMessage = types.StringNull()
        }
    } else if arr, ok := item["noOneAvailableMessage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NoOneAvailableMessage = types.StringValue(string(jsonBytes))
        } else {
            data.NoOneAvailableMessage = types.StringNull()
        }
    } else if val, ok := item["noOneAvailableMessage"].(string); ok {
        data.NoOneAvailableMessage = types.StringValue(val)
    } else {
        data.NoOneAvailableMessage = types.StringNull()
    }
    if obj, ok := item["greetingLanguage"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GreetingLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.GreetingLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.GreetingLanguage = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.GreetingLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.GreetingLanguage = types.StringNull()
        }
    } else if arr, ok := item["greetingLanguage"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.GreetingLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.GreetingLanguage = types.StringNull()
        }
    } else if val, ok := item["greetingLanguage"].(string); ok {
        data.GreetingLanguage = types.StringValue(val)
    } else {
        data.GreetingLanguage = types.StringNull()
    }
    if val, ok := item["isEnabled"].(bool); ok {
        data.IsEnabled = types.BoolValue(val)
    } else {
        data.IsEnabled = types.BoolNull()
    }
    if val, ok := item["repeatPolicyIfNoOneAnswers"].(bool); ok {
        data.RepeatPolicyIfNoOneAnswers = types.BoolValue(val)
    } else {
        data.RepeatPolicyIfNoOneAnswers = types.BoolNull()
    }
    data.RepeatPolicyIfNoOneAnswersTimes = NumberFromAPI(data.RepeatPolicyIfNoOneAnswersTimes, item["repeatPolicyIfNoOneAnswersTimes"])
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
    if obj, ok := item["projectCallSMSConfigId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProjectCallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProjectCallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProjectCallSmsConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProjectCallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.ProjectCallSmsConfigId = types.StringNull()
        }
    } else if arr, ok := item["projectCallSMSConfigId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProjectCallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.ProjectCallSmsConfigId = types.StringNull()
        }
    } else if val, ok := item["projectCallSMSConfigId"].(string); ok {
        data.ProjectCallSmsConfigId = types.StringValue(val)
    } else {
        data.ProjectCallSmsConfigId = types.StringNull()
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
