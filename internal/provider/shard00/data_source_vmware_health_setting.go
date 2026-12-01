package shard00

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
var _ datasource.DataSource = &VmwareHealthSettingDataSource{}

func NewVmwareHealthSettingDataSource() datasource.DataSource {
    return &VmwareHealthSettingDataSource{}
}

// NewVmwareHealthSettingLegacyDataSource registers this data source under the
// name it had before type names kept mixed-case words whole,
// oneuptime_v_mware_health_setting. Deprecated.
func NewVmwareHealthSettingLegacyDataSource() datasource.DataSource {
    return &VmwareHealthSettingDataSource{isLegacyAlias: true}
}

// VmwareHealthSettingDataSource defines the data source implementation.
type VmwareHealthSettingDataSource struct {
    client *Client
    // Registered under the name this data source had before.
    isLegacyAlias bool
}

// VmwareHealthSettingDataSourceModel describes the data source data model.
type VmwareHealthSettingDataSourceModel struct {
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
    HostCpuWarningPercent types.Number `tfsdk:"host_cpu_warning_percent"`
    HostMemoryWarningPercent types.Number `tfsdk:"host_memory_warning_percent"`
    DatastoreWarningPercent types.Number `tfsdk:"datastore_warning_percent"`
    DatastoreCriticalPercent types.Number `tfsdk:"datastore_critical_percent"`
    VmSwapOutCriticalKibPerSecond types.Number `tfsdk:"vm_swap_out_critical_kib_per_second"`
    VmSwapInWarningKibPerSecond types.Number `tfsdk:"vm_swap_in_warning_kib_per_second"`
    VmSwappedWarningMebibytes types.Number `tfsdk:"vm_swapped_warning_mebibytes"`
    VmBalloonedWarningMebibytes types.Number `tfsdk:"vm_ballooned_warning_mebibytes"`
    VmCpuReadyWarningPercent types.Number `tfsdk:"vm_cpu_ready_warning_percent"`
    ResourcePoolSwapOutWarningKibPerSecond types.Number `tfsdk:"resource_pool_swap_out_warning_kib_per_second"`
    HostEvaluationMinutes types.Number `tfsdk:"host_evaluation_minutes"`
    DatastoreEvaluationMinutes types.Number `tfsdk:"datastore_evaluation_minutes"`
    VmSwapEvaluationMinutes types.Number `tfsdk:"vm_swap_evaluation_minutes"`
    VmMemoryCpuEvaluationMinutes types.Number `tfsdk:"vm_memory_cpu_evaluation_minutes"`
    ResourcePoolEvaluationMinutes types.Number `tfsdk:"resource_pool_evaluation_minutes"`
}

func (d *VmwareHealthSettingDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    if d.isLegacyAlias {
        resp.TypeName = req.ProviderTypeName + "_v_mware_health_setting"
        return
    }
    resp.TypeName = req.ProviderTypeName + "_vmware_health_setting"
}

func (d *VmwareHealthSettingDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Where a project's VMware health rules mark an ESXi host, datastore, VM or resource pool as needing a look or someone now. An empty threshold turns its rule off. Look up an existing vmware health setting by `id`, or by any of its other arguments (`created_by_actor_id`, `created_by_actor_type`, `datastore_critical_percent`, ...): each one set must match, and exactly one vmware health setting may match them all.",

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
                MarkdownDescription: "ID of the project these settings belong to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "host_cpu_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "An ESXi host whose CPU is busier than this percent needs a look. Empty: a busy CPU marks no host.",
                Optional: true,
                Computed: true,
            },
            "host_memory_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "An ESXi host whose memory is busier than this percent needs a look. Empty: busy memory marks no host.",
                Optional: true,
                Computed: true,
            },
            "datastore_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "A datastore fuller than this percent needs a look. Empty: no datastore is marked for it.",
                Optional: true,
                Computed: true,
            },
            "datastore_critical_percent": schema.NumberAttribute{
                MarkdownDescription: "A datastore fuller than this percent needs someone now. Empty: no datastore is critical for it.",
                Optional: true,
                Computed: true,
            },
            "vm_swap_out_critical_kib_per_second": schema.NumberAttribute{
                MarkdownDescription: "A VM whose memory the host swaps out to disk faster than this many KiB/s is under memory pressure now, and needs someone. 0: any swapping out. Empty: off.",
                Optional: true,
                Computed: true,
            },
            "vm_swap_in_warning_kib_per_second": schema.NumberAttribute{
                MarkdownDescription: "A VM reading its swapped memory back from the host's swap file faster than this many KiB/s needs a look. Empty: off.",
                Optional: true,
                Computed: true,
            },
            "vm_swapped_warning_mebibytes": schema.NumberAttribute{
                MarkdownDescription: "A VM with more than this many MiB of memory left in the host's swap file from earlier, while nothing is swapped out now, needs a look. Empty: off.",
                Optional: true,
                Computed: true,
            },
            "vm_ballooned_warning_mebibytes": schema.NumberAttribute{
                MarkdownDescription: "A VM the host takes more than this many MiB of memory back from by ballooning needs a look. 0: any ballooning. Empty: off.",
                Optional: true,
                Computed: true,
            },
            "vm_cpu_ready_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "A VM that waits for a free physical CPU more than this percent of the time needs a look. Empty: off.",
                Optional: true,
                Computed: true,
            },
            "resource_pool_swap_out_warning_kib_per_second": schema.NumberAttribute{
                MarkdownDescription: "A resource pool whose VMs' memory the host swaps out faster than this many KiB/s needs a look. 0: any swapping out. Empty: off.",
                Optional: true,
                Computed: true,
            },
            "host_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes an ESXi host's CPU or memory must stay above its threshold before it needs a look. 0: the latest report.",
                Optional: true,
                Computed: true,
            },
            "datastore_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a datastore must stay fuller than its threshold before it is marked. 0: the latest report.",
                Optional: true,
                Computed: true,
            },
            "vm_swap_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a VM's swapping must stay past its threshold before it is marked. 0: the latest report.",
                Optional: true,
                Computed: true,
            },
            "vm_memory_cpu_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a VM's ballooning or CPU ready must stay past its threshold before it needs a look. 0: the latest report.",
                Optional: true,
                Computed: true,
            },
            "resource_pool_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes the host must keep swapping a resource pool's memory out before it needs a look. 0: the latest report.",
                Optional: true,
                Computed: true,
            },
        },
    }
    if d.isLegacyAlias {
        resp.Schema.DeprecationMessage = "oneuptime_v_mware_health_setting has been renamed to oneuptime_vmware_health_setting. Use the new name; the old one keeps working until then."
    }
}

func (d *VmwareHealthSettingDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *VmwareHealthSettingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data VmwareHealthSettingDataSourceModel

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
    if !data.HostCpuWarningPercent.IsNull() && !data.HostCpuWarningPercent.IsUnknown() {
        filters["hostCpuWarningPercent"] = LookupNumber(data.HostCpuWarningPercent)
        filterNames = append(filterNames, "host_cpu_warning_percent = "+data.HostCpuWarningPercent.ValueBigFloat().String())
    }
    if !data.HostMemoryWarningPercent.IsNull() && !data.HostMemoryWarningPercent.IsUnknown() {
        filters["hostMemoryWarningPercent"] = LookupNumber(data.HostMemoryWarningPercent)
        filterNames = append(filterNames, "host_memory_warning_percent = "+data.HostMemoryWarningPercent.ValueBigFloat().String())
    }
    if !data.DatastoreWarningPercent.IsNull() && !data.DatastoreWarningPercent.IsUnknown() {
        filters["datastoreWarningPercent"] = LookupNumber(data.DatastoreWarningPercent)
        filterNames = append(filterNames, "datastore_warning_percent = "+data.DatastoreWarningPercent.ValueBigFloat().String())
    }
    if !data.DatastoreCriticalPercent.IsNull() && !data.DatastoreCriticalPercent.IsUnknown() {
        filters["datastoreCriticalPercent"] = LookupNumber(data.DatastoreCriticalPercent)
        filterNames = append(filterNames, "datastore_critical_percent = "+data.DatastoreCriticalPercent.ValueBigFloat().String())
    }
    if !data.VmSwapOutCriticalKibPerSecond.IsNull() && !data.VmSwapOutCriticalKibPerSecond.IsUnknown() {
        filters["vmSwapOutCriticalKibPerSecond"] = LookupNumber(data.VmSwapOutCriticalKibPerSecond)
        filterNames = append(filterNames, "vm_swap_out_critical_kib_per_second = "+data.VmSwapOutCriticalKibPerSecond.ValueBigFloat().String())
    }
    if !data.VmSwapInWarningKibPerSecond.IsNull() && !data.VmSwapInWarningKibPerSecond.IsUnknown() {
        filters["vmSwapInWarningKibPerSecond"] = LookupNumber(data.VmSwapInWarningKibPerSecond)
        filterNames = append(filterNames, "vm_swap_in_warning_kib_per_second = "+data.VmSwapInWarningKibPerSecond.ValueBigFloat().String())
    }
    if !data.VmSwappedWarningMebibytes.IsNull() && !data.VmSwappedWarningMebibytes.IsUnknown() {
        filters["vmSwappedWarningMebibytes"] = LookupNumber(data.VmSwappedWarningMebibytes)
        filterNames = append(filterNames, "vm_swapped_warning_mebibytes = "+data.VmSwappedWarningMebibytes.ValueBigFloat().String())
    }
    if !data.VmBalloonedWarningMebibytes.IsNull() && !data.VmBalloonedWarningMebibytes.IsUnknown() {
        filters["vmBalloonedWarningMebibytes"] = LookupNumber(data.VmBalloonedWarningMebibytes)
        filterNames = append(filterNames, "vm_ballooned_warning_mebibytes = "+data.VmBalloonedWarningMebibytes.ValueBigFloat().String())
    }
    if !data.VmCpuReadyWarningPercent.IsNull() && !data.VmCpuReadyWarningPercent.IsUnknown() {
        filters["vmCpuReadyWarningPercent"] = LookupNumber(data.VmCpuReadyWarningPercent)
        filterNames = append(filterNames, "vm_cpu_ready_warning_percent = "+data.VmCpuReadyWarningPercent.ValueBigFloat().String())
    }
    if !data.ResourcePoolSwapOutWarningKibPerSecond.IsNull() && !data.ResourcePoolSwapOutWarningKibPerSecond.IsUnknown() {
        filters["resourcePoolSwapOutWarningKibPerSecond"] = LookupNumber(data.ResourcePoolSwapOutWarningKibPerSecond)
        filterNames = append(filterNames, "resource_pool_swap_out_warning_kib_per_second = "+data.ResourcePoolSwapOutWarningKibPerSecond.ValueBigFloat().String())
    }
    if !data.HostEvaluationMinutes.IsNull() && !data.HostEvaluationMinutes.IsUnknown() {
        filters["hostEvaluationMinutes"] = LookupNumber(data.HostEvaluationMinutes)
        filterNames = append(filterNames, "host_evaluation_minutes = "+data.HostEvaluationMinutes.ValueBigFloat().String())
    }
    if !data.DatastoreEvaluationMinutes.IsNull() && !data.DatastoreEvaluationMinutes.IsUnknown() {
        filters["datastoreEvaluationMinutes"] = LookupNumber(data.DatastoreEvaluationMinutes)
        filterNames = append(filterNames, "datastore_evaluation_minutes = "+data.DatastoreEvaluationMinutes.ValueBigFloat().String())
    }
    if !data.VmSwapEvaluationMinutes.IsNull() && !data.VmSwapEvaluationMinutes.IsUnknown() {
        filters["vmSwapEvaluationMinutes"] = LookupNumber(data.VmSwapEvaluationMinutes)
        filterNames = append(filterNames, "vm_swap_evaluation_minutes = "+data.VmSwapEvaluationMinutes.ValueBigFloat().String())
    }
    if !data.VmMemoryCpuEvaluationMinutes.IsNull() && !data.VmMemoryCpuEvaluationMinutes.IsUnknown() {
        filters["vmMemoryCpuEvaluationMinutes"] = LookupNumber(data.VmMemoryCpuEvaluationMinutes)
        filterNames = append(filterNames, "vm_memory_cpu_evaluation_minutes = "+data.VmMemoryCpuEvaluationMinutes.ValueBigFloat().String())
    }
    if !data.ResourcePoolEvaluationMinutes.IsNull() && !data.ResourcePoolEvaluationMinutes.IsUnknown() {
        filters["resourcePoolEvaluationMinutes"] = LookupNumber(data.ResourcePoolEvaluationMinutes)
        filterNames = append(filterNames, "resource_pool_evaluation_minutes = "+data.ResourcePoolEvaluationMinutes.ValueBigFloat().String())
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the vmware health setting up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the vmware health setting up by.",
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
        "hostCpuWarningPercent": true,
        "hostMemoryWarningPercent": true,
        "datastoreWarningPercent": true,
        "datastoreCriticalPercent": true,
        "vmSwapOutCriticalKibPerSecond": true,
        "vmSwapInWarningKibPerSecond": true,
        "vmSwappedWarningMebibytes": true,
        "vmBalloonedWarningMebibytes": true,
        "vmCpuReadyWarningPercent": true,
        "resourcePoolSwapOutWarningKibPerSecond": true,
        "hostEvaluationMinutes": true,
        "datastoreEvaluationMinutes": true,
        "vmSwapEvaluationMinutes": true,
        "vmMemoryCpuEvaluationMinutes": true,
        "resourcePoolEvaluationMinutes": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/vmware-health-setting/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read vmware_health_setting, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No vmware health setting found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read vmware_health_setting: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/vmware-health-setting/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list vmware_health_setting, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list vmware_health_setting: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No vmware health setting matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one vmware health setting matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for vmware_health_setting.")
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
    data.HostCpuWarningPercent = NumberFromAPI(data.HostCpuWarningPercent, item["hostCpuWarningPercent"])
    data.HostMemoryWarningPercent = NumberFromAPI(data.HostMemoryWarningPercent, item["hostMemoryWarningPercent"])
    data.DatastoreWarningPercent = NumberFromAPI(data.DatastoreWarningPercent, item["datastoreWarningPercent"])
    data.DatastoreCriticalPercent = NumberFromAPI(data.DatastoreCriticalPercent, item["datastoreCriticalPercent"])
    data.VmSwapOutCriticalKibPerSecond = NumberFromAPI(data.VmSwapOutCriticalKibPerSecond, item["vmSwapOutCriticalKibPerSecond"])
    data.VmSwapInWarningKibPerSecond = NumberFromAPI(data.VmSwapInWarningKibPerSecond, item["vmSwapInWarningKibPerSecond"])
    data.VmSwappedWarningMebibytes = NumberFromAPI(data.VmSwappedWarningMebibytes, item["vmSwappedWarningMebibytes"])
    data.VmBalloonedWarningMebibytes = NumberFromAPI(data.VmBalloonedWarningMebibytes, item["vmBalloonedWarningMebibytes"])
    data.VmCpuReadyWarningPercent = NumberFromAPI(data.VmCpuReadyWarningPercent, item["vmCpuReadyWarningPercent"])
    data.ResourcePoolSwapOutWarningKibPerSecond = NumberFromAPI(data.ResourcePoolSwapOutWarningKibPerSecond, item["resourcePoolSwapOutWarningKibPerSecond"])
    data.HostEvaluationMinutes = NumberFromAPI(data.HostEvaluationMinutes, item["hostEvaluationMinutes"])
    data.DatastoreEvaluationMinutes = NumberFromAPI(data.DatastoreEvaluationMinutes, item["datastoreEvaluationMinutes"])
    data.VmSwapEvaluationMinutes = NumberFromAPI(data.VmSwapEvaluationMinutes, item["vmSwapEvaluationMinutes"])
    data.VmMemoryCpuEvaluationMinutes = NumberFromAPI(data.VmMemoryCpuEvaluationMinutes, item["vmMemoryCpuEvaluationMinutes"])
    data.ResourcePoolEvaluationMinutes = NumberFromAPI(data.ResourcePoolEvaluationMinutes, item["resourcePoolEvaluationMinutes"])

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
