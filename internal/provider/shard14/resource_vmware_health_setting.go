package shard14

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
    "context"
    "fmt"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
    "github.com/hashicorp/terraform-plugin-framework/types/basetypes"
    "github.com/hashicorp/terraform-plugin-log/tflog"
    "math/big"
    "net/http"
    "github.com/hashicorp/terraform-plugin-framework/path"
    "encoding/json"
    "net/url"
    "strings"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/numberdefault"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &VmwareHealthSettingResource{}
var _ resource.ResourceWithImportState = &VmwareHealthSettingResource{}
var _ resource.ResourceWithModifyPlan = &VmwareHealthSettingResource{}
var _ resource.ResourceWithMoveState = &VmwareHealthSettingResource{}

func NewVmwareHealthSettingResource() resource.Resource {
    return &VmwareHealthSettingResource{}
}

// NewVmwareHealthSettingLegacyResource registers this resource under the name it
// had before resource type names kept mixed-case words whole,
// oneuptime_v_mware_health_setting, so configurations that use it keep
// working. Deprecated: plans that use it say so.
func NewVmwareHealthSettingLegacyResource() resource.Resource {
    return &VmwareHealthSettingResource{isLegacyAlias: true}
}

// VmwareHealthSettingResource defines the resource implementation.
type VmwareHealthSettingResource struct {
    client *Client
    // Registered under the name this resource had before (see NewVmwareHealthSettingLegacyResource).
    isLegacyAlias bool
}

// VmwareHealthSettingResourceModel describes the resource data model.
type VmwareHealthSettingResourceModel struct {
    Id types.String `tfsdk:"id"`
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
    CreatedAt RFC3339Value `tfsdk:"created_at"`
    UpdatedAt RFC3339Value `tfsdk:"updated_at"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    LastModifiedAt RFC3339Value `tfsdk:"last_modified_at"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
}

func (r *VmwareHealthSettingResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    if r.isLegacyAlias {
        resp.TypeName = req.ProviderTypeName + "_v_mware_health_setting"
        return
    }
    resp.TypeName = req.ProviderTypeName + "_vmware_health_setting"
}

func (r *VmwareHealthSettingResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = r.schemaDefinition()
    if r.isLegacyAlias {
        resp.Schema.DeprecationMessage = "oneuptime_v_mware_health_setting has been renamed to oneuptime_vmware_health_setting. Rename the resource in your configuration and add a moved block (from = oneuptime_v_mware_health_setting.<name>, to = oneuptime_vmware_health_setting.<name>) to keep the existing vmware health setting; the old name keeps working until then."
    }
}

func (r *VmwareHealthSettingResource) schemaDefinition() schema.Schema {
    return schema.Schema{
        MarkdownDescription: "Where a project's VMware health rules mark an ESXi host, datastore, VM or resource pool as needing a look or someone now. An empty threshold turns its rule off.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Unique identifier for the resource.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of the project these settings belong to. The ID of a `oneuptime_project`.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "host_cpu_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "An ESXi host whose CPU is busier than this percent needs a look. Empty: a busy CPU marks no host.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(90)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "host_memory_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "An ESXi host whose memory is busier than this percent needs a look. Empty: busy memory marks no host.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(90)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "datastore_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "A datastore fuller than this percent needs a look. Empty: no datastore is marked for it.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(80)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "datastore_critical_percent": schema.NumberAttribute{
                MarkdownDescription: "A datastore fuller than this percent needs someone now. Empty: no datastore is critical for it.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(90)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_swap_out_critical_kib_per_second": schema.NumberAttribute{
                MarkdownDescription: "A VM whose memory the host swaps out to disk faster than this many KiB/s is under memory pressure now, and needs someone. 0: any swapping out. Empty: off.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_swap_in_warning_kib_per_second": schema.NumberAttribute{
                MarkdownDescription: "A VM reading its swapped memory back from the host's swap file faster than this many KiB/s needs a look. Empty: off.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(1024)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_swapped_warning_mebibytes": schema.NumberAttribute{
                MarkdownDescription: "A VM with more than this many MiB of memory left in the host's swap file from earlier, while nothing is swapped out now, needs a look. Empty: off.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(1024)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_ballooned_warning_mebibytes": schema.NumberAttribute{
                MarkdownDescription: "A VM the host takes more than this many MiB of memory back from by ballooning needs a look. 0: any ballooning. Empty: off.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_cpu_ready_warning_percent": schema.NumberAttribute{
                MarkdownDescription: "A VM that waits for a free physical CPU more than this percent of the time needs a look. Empty: off.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(10)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "resource_pool_swap_out_warning_kib_per_second": schema.NumberAttribute{
                MarkdownDescription: "A resource pool whose VMs' memory the host swaps out faster than this many KiB/s needs a look. 0: any swapping out. Empty: off.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "host_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes an ESXi host's CPU or memory must stay above its threshold before it needs a look. 0: the latest report.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "datastore_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a datastore must stay fuller than its threshold before it is marked. 0: the latest report.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_swap_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a VM's swapping must stay past its threshold before it is marked. 0: the latest report.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "vm_memory_cpu_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a VM's ballooning or CPU ready must stay past its threshold before it needs a look. 0: the latest report.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "resource_pool_evaluation_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes the host must keep swapping a resource pool's memory out before it needs a look. 0: the latest report.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                CustomType: RFC3339Type{},
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                CustomType: RFC3339Type{},
                Computed: true,
            },
            "created_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "created_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "last_modified_at": schema.StringAttribute{
                MarkdownDescription: "When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.",
                CustomType: RFC3339Type{},
                Computed: true,
            },
            "last_modified_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.",
                Computed: true,
            },
            "last_modified_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.",
                Computed: true,
            },
            "last_modified_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).",
                Computed: true,
            },
        },
    }
}

// MoveState lets a moved block bring state over from the old name:
//
//     moved {
//       from = oneuptime_v_mware_health_setting.example
//       to   = oneuptime_vmware_health_setting.example
//     }
func (r *VmwareHealthSettingResource) MoveState(ctx context.Context) []resource.StateMover {
    if r.isLegacyAlias {
        return nil
    }

    return []resource.StateMover{
        LegacyNameStateMover("oneuptime_v_mware_health_setting", r.schemaDefinition()),
    }
}

// ModifyPlan keeps the state when nothing a configuration sets changes (see
// importsettle.go).
func (r *VmwareHealthSettingResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
    // Destroying: nothing to plan.
    if req.Plan.Raw.IsNull() {
        return
    }

    // Under Crossplane, what a manifest leaves out is the record's (see crossplane.go).
    KeepLeftOutUnderCrossplane(ctx, req, resp)

    KeepStateWhenNothingChanges(ctx, req, resp)
}

func (r *VmwareHealthSettingResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
    // Prevent panic if the provider has not been configured.
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*Client)

    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Resource Configure Type",
            fmt.Sprintf("Expected *Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
        )

        return
    }

    r.client = client
}


func (r *VmwareHealthSettingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // A name another record has is refused with what to import (see client.go's ForResource).
    ctx = ForResource(ctx, "oneuptime_vmware_health_setting")

    var data VmwareHealthSettingResourceModel

    // Read Terraform plan data into the model
    resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // What the configuration sets, and what Terraform planned (see keepPlannedValues).
    var config VmwareHealthSettingResourceModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    plan := data



    // Create API request body. Unset (null/unknown) optional fields are
    // omitted so server-side defaults apply instead of being overwritten
    // with zero values.
    vmwareHealthSettingRequest := map[string]interface{}{
        "data": map[string]interface{}{},
    }
    requestDataMap := vmwareHealthSettingRequest["data"].(map[string]interface{})

    if !data.HostCpuWarningPercent.IsNull() && !data.HostCpuWarningPercent.IsUnknown() {
        requestDataMap["hostCpuWarningPercent"] = r.bigFloatToFloat64(data.HostCpuWarningPercent.ValueBigFloat())
    }
    if !data.HostMemoryWarningPercent.IsNull() && !data.HostMemoryWarningPercent.IsUnknown() {
        requestDataMap["hostMemoryWarningPercent"] = r.bigFloatToFloat64(data.HostMemoryWarningPercent.ValueBigFloat())
    }
    if !data.DatastoreWarningPercent.IsNull() && !data.DatastoreWarningPercent.IsUnknown() {
        requestDataMap["datastoreWarningPercent"] = r.bigFloatToFloat64(data.DatastoreWarningPercent.ValueBigFloat())
    }
    if !data.DatastoreCriticalPercent.IsNull() && !data.DatastoreCriticalPercent.IsUnknown() {
        requestDataMap["datastoreCriticalPercent"] = r.bigFloatToFloat64(data.DatastoreCriticalPercent.ValueBigFloat())
    }
    if !data.VmSwapOutCriticalKibPerSecond.IsNull() && !data.VmSwapOutCriticalKibPerSecond.IsUnknown() {
        requestDataMap["vmSwapOutCriticalKibPerSecond"] = r.bigFloatToFloat64(data.VmSwapOutCriticalKibPerSecond.ValueBigFloat())
    }
    if !data.VmSwapInWarningKibPerSecond.IsNull() && !data.VmSwapInWarningKibPerSecond.IsUnknown() {
        requestDataMap["vmSwapInWarningKibPerSecond"] = r.bigFloatToFloat64(data.VmSwapInWarningKibPerSecond.ValueBigFloat())
    }
    if !data.VmSwappedWarningMebibytes.IsNull() && !data.VmSwappedWarningMebibytes.IsUnknown() {
        requestDataMap["vmSwappedWarningMebibytes"] = r.bigFloatToFloat64(data.VmSwappedWarningMebibytes.ValueBigFloat())
    }
    if !data.VmBalloonedWarningMebibytes.IsNull() && !data.VmBalloonedWarningMebibytes.IsUnknown() {
        requestDataMap["vmBalloonedWarningMebibytes"] = r.bigFloatToFloat64(data.VmBalloonedWarningMebibytes.ValueBigFloat())
    }
    if !data.VmCpuReadyWarningPercent.IsNull() && !data.VmCpuReadyWarningPercent.IsUnknown() {
        requestDataMap["vmCpuReadyWarningPercent"] = r.bigFloatToFloat64(data.VmCpuReadyWarningPercent.ValueBigFloat())
    }
    if !data.ResourcePoolSwapOutWarningKibPerSecond.IsNull() && !data.ResourcePoolSwapOutWarningKibPerSecond.IsUnknown() {
        requestDataMap["resourcePoolSwapOutWarningKibPerSecond"] = r.bigFloatToFloat64(data.ResourcePoolSwapOutWarningKibPerSecond.ValueBigFloat())
    }
    if !data.HostEvaluationMinutes.IsNull() && !data.HostEvaluationMinutes.IsUnknown() {
        requestDataMap["hostEvaluationMinutes"] = r.bigFloatToFloat64(data.HostEvaluationMinutes.ValueBigFloat())
    }
    if !data.DatastoreEvaluationMinutes.IsNull() && !data.DatastoreEvaluationMinutes.IsUnknown() {
        requestDataMap["datastoreEvaluationMinutes"] = r.bigFloatToFloat64(data.DatastoreEvaluationMinutes.ValueBigFloat())
    }
    if !data.VmSwapEvaluationMinutes.IsNull() && !data.VmSwapEvaluationMinutes.IsUnknown() {
        requestDataMap["vmSwapEvaluationMinutes"] = r.bigFloatToFloat64(data.VmSwapEvaluationMinutes.ValueBigFloat())
    }
    if !data.VmMemoryCpuEvaluationMinutes.IsNull() && !data.VmMemoryCpuEvaluationMinutes.IsUnknown() {
        requestDataMap["vmMemoryCpuEvaluationMinutes"] = r.bigFloatToFloat64(data.VmMemoryCpuEvaluationMinutes.ValueBigFloat())
    }
    if !data.ResourcePoolEvaluationMinutes.IsNull() && !data.ResourcePoolEvaluationMinutes.IsUnknown() {
        requestDataMap["resourcePoolEvaluationMinutes"] = r.bigFloatToFloat64(data.ResourcePoolEvaluationMinutes.ValueBigFloat())
    }

    // Make API call
    httpResp, err := r.client.Post(ctx, "/vmware-health-setting", vmwareHealthSettingRequest)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create vmware_health_setting, got error: %s", err))
        return
    }

    var vmwareHealthSettingResponse map[string]interface{}
    err = r.client.ParseResponse(httpResp, &vmwareHealthSettingResponse)
    if err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to create vmware_health_setting: %s", err))
        return
    }

    // What OneUptime left out because only it writes it, if anything (see entries.go).
    resp.Diagnostics.Append(FieldsLeftOutWarning(httpResp, "vmware health setting")...)

    // What the write does that someone should know, if anything (see entries.go).
    resp.Diagnostics.Append(WriteWarnings(httpResp, "vmware health setting")...)

    // Extract the new resource id from the create response.
    createdId := ""
    if wrapper, ok := vmwareHealthSettingResponse["data"].(map[string]interface{}); ok {
        if val, ok := wrapper["_id"].(string); ok {
            createdId = val
        }
    } else if val, ok := vmwareHealthSettingResponse["_id"].(string); ok {
        createdId = val
    }
    if createdId == "" {
        resp.Diagnostics.AddError("OneUptime API Error", "Create response for vmware_health_setting did not contain an id. This is a bug in the provider or the API; please report it.")
        return
    }
    data.Id = types.StringValue(createdId)


    /*
     * The server has committed the row. Persist what we know to state BEFORE
     * the read-back: if the read-back fails and we return without setting
     * state, Terraform never learns the resource exists and the created
     * vmware_health_setting is orphaned server-side — never refreshed, never
     * destroyed. Delete already refuses to drop state on failure for the
     * same reason; Create must not either.
     */
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Re-read the resource so state reflects server-normalized values.
    selectParam := map[string]interface{}{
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
        "createdAt": true,
        "updatedAt": true,
        "createdByActorType": true,
        "createdByActorId": true,
        "lastModifiedAt": true,
        "lastModifiedByActorType": true,
        "lastModifiedByActorId": true,
        "lastModifiedByUserId": true,
        "_id": true,
    }

    readResp, err := r.client.PostWithSelect(ctx, "/vmware-health-setting/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        /*
         * State already owns the id, so the resource is tracked and the next
         * refresh reconciles the remaining attributes. Warn rather than
         * error: erroring here would strand a real resource.
         */
        resp.Diagnostics.AddWarning("Read After Create Failed", fmt.Sprintf("Created vmware_health_setting but could not read it back; state is incomplete until the next refresh: %s", err))
        return
    }

    var readResponse map[string]interface{}
    err = r.client.ParseResponse(readResp, &readResponse)
    if err != nil {
        resp.Diagnostics.AddWarning("Read After Create Failed", fmt.Sprintf("Created vmware_health_setting but could not parse the read-back response; state is incomplete until the next refresh: %s", err))
        return
    }

    // Update the model with the authoritative read response
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := readResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = readResponse
    }

    if obj, ok := dataMap["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := dataMap["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.HostCpuWarningPercent = NumberFromAPI(data.HostCpuWarningPercent, dataMap["hostCpuWarningPercent"])
    data.HostMemoryWarningPercent = NumberFromAPI(data.HostMemoryWarningPercent, dataMap["hostMemoryWarningPercent"])
    data.DatastoreWarningPercent = NumberFromAPI(data.DatastoreWarningPercent, dataMap["datastoreWarningPercent"])
    data.DatastoreCriticalPercent = NumberFromAPI(data.DatastoreCriticalPercent, dataMap["datastoreCriticalPercent"])
    data.VmSwapOutCriticalKibPerSecond = NumberFromAPI(data.VmSwapOutCriticalKibPerSecond, dataMap["vmSwapOutCriticalKibPerSecond"])
    data.VmSwapInWarningKibPerSecond = NumberFromAPI(data.VmSwapInWarningKibPerSecond, dataMap["vmSwapInWarningKibPerSecond"])
    data.VmSwappedWarningMebibytes = NumberFromAPI(data.VmSwappedWarningMebibytes, dataMap["vmSwappedWarningMebibytes"])
    data.VmBalloonedWarningMebibytes = NumberFromAPI(data.VmBalloonedWarningMebibytes, dataMap["vmBalloonedWarningMebibytes"])
    data.VmCpuReadyWarningPercent = NumberFromAPI(data.VmCpuReadyWarningPercent, dataMap["vmCpuReadyWarningPercent"])
    data.ResourcePoolSwapOutWarningKibPerSecond = NumberFromAPI(data.ResourcePoolSwapOutWarningKibPerSecond, dataMap["resourcePoolSwapOutWarningKibPerSecond"])
    data.HostEvaluationMinutes = NumberFromAPI(data.HostEvaluationMinutes, dataMap["hostEvaluationMinutes"])
    data.DatastoreEvaluationMinutes = NumberFromAPI(data.DatastoreEvaluationMinutes, dataMap["datastoreEvaluationMinutes"])
    data.VmSwapEvaluationMinutes = NumberFromAPI(data.VmSwapEvaluationMinutes, dataMap["vmSwapEvaluationMinutes"])
    data.VmMemoryCpuEvaluationMinutes = NumberFromAPI(data.VmMemoryCpuEvaluationMinutes, dataMap["vmMemoryCpuEvaluationMinutes"])
    data.ResourcePoolEvaluationMinutes = NumberFromAPI(data.ResourcePoolEvaluationMinutes, dataMap["resourcePoolEvaluationMinutes"])
    if obj, ok := dataMap["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.CreatedAt = NewRFC3339Value(val)
        } else {
            data.CreatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["createdAt"].(string); ok && val != "" {
        data.CreatedAt = NewRFC3339Value(val)
    } else {
        data.CreatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["updatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.UpdatedAt = NewRFC3339Value(val)
        } else {
            data.UpdatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["updatedAt"].(string); ok && val != "" {
        data.UpdatedAt = NewRFC3339Value(val)
    } else {
        data.UpdatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["createdByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["createdByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.LastModifiedAt = NewRFC3339Value(val)
        } else {
            data.LastModifiedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["lastModifiedAt"].(string); ok && val != "" {
        data.LastModifiedAt = NewRFC3339Value(val)
    } else {
        data.LastModifiedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["lastModifiedByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    // The read response is authoritative, but never let it clobber the id we just received.
    data.Id = types.StringValue(createdId)

    // Unconfigured attributes keep their planned value; see keepPlannedValues.
    r.keepPlannedValues(&data, &plan, &config)

    // Write logs using the tflog package
    tflog.Trace(ctx, "created a resource")


    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VmwareHealthSettingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    var data VmwareHealthSettingResourceModel

    // Read Terraform prior state data into the model
    resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // Create select parameter to get full object
    selectParam := map[string]interface{}{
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
        "createdAt": true,
        "updatedAt": true,
        "createdByActorType": true,
        "createdByActorId": true,
        "lastModifiedAt": true,
        "lastModifiedByActorType": true,
        "lastModifiedByActorId": true,
        "lastModifiedByUserId": true,
        "_id": true,
    }

    // Make API call with select parameter
    httpResp, err := r.client.PostWithSelect(ctx, "/vmware-health-setting/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read vmware_health_setting, got error: %s", err))
        return
    }

    if httpResp.StatusCode == http.StatusNotFound {
        resp.State.RemoveResource(ctx)
        return
    }

    var vmwareHealthSettingResponse map[string]interface{}
    err = r.client.ParseResponse(httpResp, &vmwareHealthSettingResponse)
    if err != nil {
        resp.Diagnostics.AddError("Parse Error", fmt.Sprintf("Unable to parse vmware_health_setting response, got error: %s", err))
        return
    }

    // Update the model with response data
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := vmwareHealthSettingResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = vmwareHealthSettingResponse
    }

    if obj, ok := dataMap["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := dataMap["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.HostCpuWarningPercent = NumberFromAPI(data.HostCpuWarningPercent, dataMap["hostCpuWarningPercent"])
    data.HostMemoryWarningPercent = NumberFromAPI(data.HostMemoryWarningPercent, dataMap["hostMemoryWarningPercent"])
    data.DatastoreWarningPercent = NumberFromAPI(data.DatastoreWarningPercent, dataMap["datastoreWarningPercent"])
    data.DatastoreCriticalPercent = NumberFromAPI(data.DatastoreCriticalPercent, dataMap["datastoreCriticalPercent"])
    data.VmSwapOutCriticalKibPerSecond = NumberFromAPI(data.VmSwapOutCriticalKibPerSecond, dataMap["vmSwapOutCriticalKibPerSecond"])
    data.VmSwapInWarningKibPerSecond = NumberFromAPI(data.VmSwapInWarningKibPerSecond, dataMap["vmSwapInWarningKibPerSecond"])
    data.VmSwappedWarningMebibytes = NumberFromAPI(data.VmSwappedWarningMebibytes, dataMap["vmSwappedWarningMebibytes"])
    data.VmBalloonedWarningMebibytes = NumberFromAPI(data.VmBalloonedWarningMebibytes, dataMap["vmBalloonedWarningMebibytes"])
    data.VmCpuReadyWarningPercent = NumberFromAPI(data.VmCpuReadyWarningPercent, dataMap["vmCpuReadyWarningPercent"])
    data.ResourcePoolSwapOutWarningKibPerSecond = NumberFromAPI(data.ResourcePoolSwapOutWarningKibPerSecond, dataMap["resourcePoolSwapOutWarningKibPerSecond"])
    data.HostEvaluationMinutes = NumberFromAPI(data.HostEvaluationMinutes, dataMap["hostEvaluationMinutes"])
    data.DatastoreEvaluationMinutes = NumberFromAPI(data.DatastoreEvaluationMinutes, dataMap["datastoreEvaluationMinutes"])
    data.VmSwapEvaluationMinutes = NumberFromAPI(data.VmSwapEvaluationMinutes, dataMap["vmSwapEvaluationMinutes"])
    data.VmMemoryCpuEvaluationMinutes = NumberFromAPI(data.VmMemoryCpuEvaluationMinutes, dataMap["vmMemoryCpuEvaluationMinutes"])
    data.ResourcePoolEvaluationMinutes = NumberFromAPI(data.ResourcePoolEvaluationMinutes, dataMap["resourcePoolEvaluationMinutes"])
    if obj, ok := dataMap["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.CreatedAt = NewRFC3339Value(val)
        } else {
            data.CreatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["createdAt"].(string); ok && val != "" {
        data.CreatedAt = NewRFC3339Value(val)
    } else {
        data.CreatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["updatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.UpdatedAt = NewRFC3339Value(val)
        } else {
            data.UpdatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["updatedAt"].(string); ok && val != "" {
        data.UpdatedAt = NewRFC3339Value(val)
    } else {
        data.UpdatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["createdByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["createdByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.LastModifiedAt = NewRFC3339Value(val)
        } else {
            data.LastModifiedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["lastModifiedAt"].(string); ok && val != "" {
        data.LastModifiedAt = NewRFC3339Value(val)
    } else {
        data.LastModifiedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["lastModifiedByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }

    // Save updated data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VmwareHealthSettingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    // A name another record has is refused with what to import (see client.go's ForResource).
    ctx = ForResource(ctx, "oneuptime_vmware_health_setting")

    var data VmwareHealthSettingResourceModel
    var state VmwareHealthSettingResourceModel

    // Read Terraform current state data to get the ID
    resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Read Terraform plan data to get the new values
    resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Use the ID from the current state
    data.Id = state.Id

    // What the configuration sets, and what Terraform planned (see keepPlannedValues).
    var config VmwareHealthSettingResourceModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    plan := data

    // Create API request body
    vmwareHealthSettingRequest := map[string]interface{}{
        "data": map[string]interface{}{},
    }
    requestDataMap := vmwareHealthSettingRequest["data"].(map[string]interface{})

    if !data.HostCpuWarningPercent.IsUnknown() && !state.HostCpuWarningPercent.IsUnknown() && !data.HostCpuWarningPercent.Equal(state.HostCpuWarningPercent) {
        requestDataMap["hostCpuWarningPercent"] = r.bigFloatToFloat64(data.HostCpuWarningPercent.ValueBigFloat())
    }
    if !data.HostMemoryWarningPercent.IsUnknown() && !state.HostMemoryWarningPercent.IsUnknown() && !data.HostMemoryWarningPercent.Equal(state.HostMemoryWarningPercent) {
        requestDataMap["hostMemoryWarningPercent"] = r.bigFloatToFloat64(data.HostMemoryWarningPercent.ValueBigFloat())
    }
    if !data.DatastoreWarningPercent.IsUnknown() && !state.DatastoreWarningPercent.IsUnknown() && !data.DatastoreWarningPercent.Equal(state.DatastoreWarningPercent) {
        requestDataMap["datastoreWarningPercent"] = r.bigFloatToFloat64(data.DatastoreWarningPercent.ValueBigFloat())
    }
    if !data.DatastoreCriticalPercent.IsUnknown() && !state.DatastoreCriticalPercent.IsUnknown() && !data.DatastoreCriticalPercent.Equal(state.DatastoreCriticalPercent) {
        requestDataMap["datastoreCriticalPercent"] = r.bigFloatToFloat64(data.DatastoreCriticalPercent.ValueBigFloat())
    }
    if !data.VmSwapOutCriticalKibPerSecond.IsUnknown() && !state.VmSwapOutCriticalKibPerSecond.IsUnknown() && !data.VmSwapOutCriticalKibPerSecond.Equal(state.VmSwapOutCriticalKibPerSecond) {
        requestDataMap["vmSwapOutCriticalKibPerSecond"] = r.bigFloatToFloat64(data.VmSwapOutCriticalKibPerSecond.ValueBigFloat())
    }
    if !data.VmSwapInWarningKibPerSecond.IsUnknown() && !state.VmSwapInWarningKibPerSecond.IsUnknown() && !data.VmSwapInWarningKibPerSecond.Equal(state.VmSwapInWarningKibPerSecond) {
        requestDataMap["vmSwapInWarningKibPerSecond"] = r.bigFloatToFloat64(data.VmSwapInWarningKibPerSecond.ValueBigFloat())
    }
    if !data.VmSwappedWarningMebibytes.IsUnknown() && !state.VmSwappedWarningMebibytes.IsUnknown() && !data.VmSwappedWarningMebibytes.Equal(state.VmSwappedWarningMebibytes) {
        requestDataMap["vmSwappedWarningMebibytes"] = r.bigFloatToFloat64(data.VmSwappedWarningMebibytes.ValueBigFloat())
    }
    if !data.VmBalloonedWarningMebibytes.IsUnknown() && !state.VmBalloonedWarningMebibytes.IsUnknown() && !data.VmBalloonedWarningMebibytes.Equal(state.VmBalloonedWarningMebibytes) {
        requestDataMap["vmBalloonedWarningMebibytes"] = r.bigFloatToFloat64(data.VmBalloonedWarningMebibytes.ValueBigFloat())
    }
    if !data.VmCpuReadyWarningPercent.IsUnknown() && !state.VmCpuReadyWarningPercent.IsUnknown() && !data.VmCpuReadyWarningPercent.Equal(state.VmCpuReadyWarningPercent) {
        requestDataMap["vmCpuReadyWarningPercent"] = r.bigFloatToFloat64(data.VmCpuReadyWarningPercent.ValueBigFloat())
    }
    if !data.ResourcePoolSwapOutWarningKibPerSecond.IsUnknown() && !state.ResourcePoolSwapOutWarningKibPerSecond.IsUnknown() && !data.ResourcePoolSwapOutWarningKibPerSecond.Equal(state.ResourcePoolSwapOutWarningKibPerSecond) {
        requestDataMap["resourcePoolSwapOutWarningKibPerSecond"] = r.bigFloatToFloat64(data.ResourcePoolSwapOutWarningKibPerSecond.ValueBigFloat())
    }
    if !data.HostEvaluationMinutes.IsUnknown() && !state.HostEvaluationMinutes.IsUnknown() && !data.HostEvaluationMinutes.Equal(state.HostEvaluationMinutes) {
        requestDataMap["hostEvaluationMinutes"] = r.bigFloatToFloat64(data.HostEvaluationMinutes.ValueBigFloat())
    }
    if !data.DatastoreEvaluationMinutes.IsUnknown() && !state.DatastoreEvaluationMinutes.IsUnknown() && !data.DatastoreEvaluationMinutes.Equal(state.DatastoreEvaluationMinutes) {
        requestDataMap["datastoreEvaluationMinutes"] = r.bigFloatToFloat64(data.DatastoreEvaluationMinutes.ValueBigFloat())
    }
    if !data.VmSwapEvaluationMinutes.IsUnknown() && !state.VmSwapEvaluationMinutes.IsUnknown() && !data.VmSwapEvaluationMinutes.Equal(state.VmSwapEvaluationMinutes) {
        requestDataMap["vmSwapEvaluationMinutes"] = r.bigFloatToFloat64(data.VmSwapEvaluationMinutes.ValueBigFloat())
    }
    if !data.VmMemoryCpuEvaluationMinutes.IsUnknown() && !state.VmMemoryCpuEvaluationMinutes.IsUnknown() && !data.VmMemoryCpuEvaluationMinutes.Equal(state.VmMemoryCpuEvaluationMinutes) {
        requestDataMap["vmMemoryCpuEvaluationMinutes"] = r.bigFloatToFloat64(data.VmMemoryCpuEvaluationMinutes.ValueBigFloat())
    }
    if !data.ResourcePoolEvaluationMinutes.IsUnknown() && !state.ResourcePoolEvaluationMinutes.IsUnknown() && !data.ResourcePoolEvaluationMinutes.Equal(state.ResourcePoolEvaluationMinutes) {
        requestDataMap["resourcePoolEvaluationMinutes"] = r.bigFloatToFloat64(data.ResourcePoolEvaluationMinutes.ValueBigFloat())
    }

    // Only call the API when there are changed fields to send. An empty
    // update body is rejected by the API; state is still refreshed below so
    // this method never writes unverified plan values into state.
    if len(vmwareHealthSettingRequest["data"].(map[string]interface{})) > 0 {
        httpResp, err := r.client.Put(ctx, "/vmware-health-setting/" + data.Id.ValueString() + "", vmwareHealthSettingRequest)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update vmware_health_setting, got error: %s", err))
            return
        }

        // Parse the update response
        var vmwareHealthSettingResponse map[string]interface{}
        err = r.client.ParseResponse(httpResp, &vmwareHealthSettingResponse)
        if err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to update vmware_health_setting: %s", err))
            return
        }
        _ = vmwareHealthSettingResponse

        // What the write does that someone should know, if anything (see entries.go).
        resp.Diagnostics.Append(WriteWarnings(httpResp, "vmware health setting")...)
    }

    // After successful update, fetch the current state by calling Read with select parameter
    selectParam := map[string]interface{}{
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
        "createdAt": true,
        "updatedAt": true,
        "createdByActorType": true,
        "createdByActorId": true,
        "lastModifiedAt": true,
        "lastModifiedByActorType": true,
        "lastModifiedByActorId": true,
        "lastModifiedByUserId": true,
        "_id": true,
    }

    readResp, err := r.client.PostWithSelect(ctx, "/vmware-health-setting/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read vmware_health_setting after update, got error: %s", err))
        return
    }

    var readResponse map[string]interface{}
    err = r.client.ParseResponse(readResp, &readResponse)
    if err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read vmware_health_setting after update: %s", err))
        return
    }

    // Update the model with response data from the Read operation
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := readResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = readResponse
    }

    if obj, ok := dataMap["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := dataMap["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.HostCpuWarningPercent = NumberFromAPI(data.HostCpuWarningPercent, dataMap["hostCpuWarningPercent"])
    data.HostMemoryWarningPercent = NumberFromAPI(data.HostMemoryWarningPercent, dataMap["hostMemoryWarningPercent"])
    data.DatastoreWarningPercent = NumberFromAPI(data.DatastoreWarningPercent, dataMap["datastoreWarningPercent"])
    data.DatastoreCriticalPercent = NumberFromAPI(data.DatastoreCriticalPercent, dataMap["datastoreCriticalPercent"])
    data.VmSwapOutCriticalKibPerSecond = NumberFromAPI(data.VmSwapOutCriticalKibPerSecond, dataMap["vmSwapOutCriticalKibPerSecond"])
    data.VmSwapInWarningKibPerSecond = NumberFromAPI(data.VmSwapInWarningKibPerSecond, dataMap["vmSwapInWarningKibPerSecond"])
    data.VmSwappedWarningMebibytes = NumberFromAPI(data.VmSwappedWarningMebibytes, dataMap["vmSwappedWarningMebibytes"])
    data.VmBalloonedWarningMebibytes = NumberFromAPI(data.VmBalloonedWarningMebibytes, dataMap["vmBalloonedWarningMebibytes"])
    data.VmCpuReadyWarningPercent = NumberFromAPI(data.VmCpuReadyWarningPercent, dataMap["vmCpuReadyWarningPercent"])
    data.ResourcePoolSwapOutWarningKibPerSecond = NumberFromAPI(data.ResourcePoolSwapOutWarningKibPerSecond, dataMap["resourcePoolSwapOutWarningKibPerSecond"])
    data.HostEvaluationMinutes = NumberFromAPI(data.HostEvaluationMinutes, dataMap["hostEvaluationMinutes"])
    data.DatastoreEvaluationMinutes = NumberFromAPI(data.DatastoreEvaluationMinutes, dataMap["datastoreEvaluationMinutes"])
    data.VmSwapEvaluationMinutes = NumberFromAPI(data.VmSwapEvaluationMinutes, dataMap["vmSwapEvaluationMinutes"])
    data.VmMemoryCpuEvaluationMinutes = NumberFromAPI(data.VmMemoryCpuEvaluationMinutes, dataMap["vmMemoryCpuEvaluationMinutes"])
    data.ResourcePoolEvaluationMinutes = NumberFromAPI(data.ResourcePoolEvaluationMinutes, dataMap["resourcePoolEvaluationMinutes"])
    if obj, ok := dataMap["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.CreatedAt = NewRFC3339Value(val)
        } else {
            data.CreatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["createdAt"].(string); ok && val != "" {
        data.CreatedAt = NewRFC3339Value(val)
    } else {
        data.CreatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["updatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.UpdatedAt = NewRFC3339Value(val)
        } else {
            data.UpdatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["updatedAt"].(string); ok && val != "" {
        data.UpdatedAt = NewRFC3339Value(val)
    } else {
        data.UpdatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["createdByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["createdByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.LastModifiedAt = NewRFC3339Value(val)
        } else {
            data.LastModifiedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["lastModifiedAt"].(string); ok && val != "" {
        data.LastModifiedAt = NewRFC3339Value(val)
    } else {
        data.LastModifiedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["lastModifiedByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    data.Id = state.Id

    // Unconfigured attributes keep their planned value; see keepPlannedValues.
    r.keepPlannedValues(&data, &plan, &config)

    // Save updated data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VmwareHealthSettingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var data VmwareHealthSettingResourceModel

    // Read Terraform prior state data into the model
    resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // Make API call
    httpResp, err := r.client.Delete(ctx, "/vmware-health-setting/" + data.Id.ValueString() + "")
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete vmware_health_setting, got error: %s", err))
        return
    }

    // A failed delete must keep the resource in state — silently dropping it
    // orphans real infrastructure. 404 means it is already gone.
    if httpResp.StatusCode >= 400 && httpResp.StatusCode != http.StatusNotFound {
        err = r.client.ParseResponse(httpResp, nil)
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to delete vmware_health_setting: %s", err))
        return
    }
    if httpResp.Body != nil {
        httpResp.Body.Close()
    }
}


func (r *VmwareHealthSettingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}


// keepPlannedValues puts back, after a create or an update, the planned value
// of each optional attribute the configuration leaves out. The server keeps
// some of these up to date on its own (when it last checked a heartbeat, the
// status a probe last reported...), so the value read back after the write can
// already differ from the plan, and Terraform would fail the apply with
// "Provider produced inconsistent result after apply". The next refresh reads
// the server's value, which is never a diff for an attribute nobody configured.
func (r *VmwareHealthSettingResource) keepPlannedValues(data *VmwareHealthSettingResourceModel, plan *VmwareHealthSettingResourceModel, config *VmwareHealthSettingResourceModel) {
    if config.HostCpuWarningPercent.IsNull() && !plan.HostCpuWarningPercent.IsUnknown() {
        data.HostCpuWarningPercent = plan.HostCpuWarningPercent
    }
    if config.HostMemoryWarningPercent.IsNull() && !plan.HostMemoryWarningPercent.IsUnknown() {
        data.HostMemoryWarningPercent = plan.HostMemoryWarningPercent
    }
    if config.DatastoreWarningPercent.IsNull() && !plan.DatastoreWarningPercent.IsUnknown() {
        data.DatastoreWarningPercent = plan.DatastoreWarningPercent
    }
    if config.DatastoreCriticalPercent.IsNull() && !plan.DatastoreCriticalPercent.IsUnknown() {
        data.DatastoreCriticalPercent = plan.DatastoreCriticalPercent
    }
    if config.VmSwapOutCriticalKibPerSecond.IsNull() && !plan.VmSwapOutCriticalKibPerSecond.IsUnknown() {
        data.VmSwapOutCriticalKibPerSecond = plan.VmSwapOutCriticalKibPerSecond
    }
    if config.VmSwapInWarningKibPerSecond.IsNull() && !plan.VmSwapInWarningKibPerSecond.IsUnknown() {
        data.VmSwapInWarningKibPerSecond = plan.VmSwapInWarningKibPerSecond
    }
    if config.VmSwappedWarningMebibytes.IsNull() && !plan.VmSwappedWarningMebibytes.IsUnknown() {
        data.VmSwappedWarningMebibytes = plan.VmSwappedWarningMebibytes
    }
    if config.VmBalloonedWarningMebibytes.IsNull() && !plan.VmBalloonedWarningMebibytes.IsUnknown() {
        data.VmBalloonedWarningMebibytes = plan.VmBalloonedWarningMebibytes
    }
    if config.VmCpuReadyWarningPercent.IsNull() && !plan.VmCpuReadyWarningPercent.IsUnknown() {
        data.VmCpuReadyWarningPercent = plan.VmCpuReadyWarningPercent
    }
    if config.ResourcePoolSwapOutWarningKibPerSecond.IsNull() && !plan.ResourcePoolSwapOutWarningKibPerSecond.IsUnknown() {
        data.ResourcePoolSwapOutWarningKibPerSecond = plan.ResourcePoolSwapOutWarningKibPerSecond
    }
    if config.HostEvaluationMinutes.IsNull() && !plan.HostEvaluationMinutes.IsUnknown() {
        data.HostEvaluationMinutes = plan.HostEvaluationMinutes
    }
    if config.DatastoreEvaluationMinutes.IsNull() && !plan.DatastoreEvaluationMinutes.IsUnknown() {
        data.DatastoreEvaluationMinutes = plan.DatastoreEvaluationMinutes
    }
    if config.VmSwapEvaluationMinutes.IsNull() && !plan.VmSwapEvaluationMinutes.IsUnknown() {
        data.VmSwapEvaluationMinutes = plan.VmSwapEvaluationMinutes
    }
    if config.VmMemoryCpuEvaluationMinutes.IsNull() && !plan.VmMemoryCpuEvaluationMinutes.IsUnknown() {
        data.VmMemoryCpuEvaluationMinutes = plan.VmMemoryCpuEvaluationMinutes
    }
    if config.ResourcePoolEvaluationMinutes.IsNull() && !plan.ResourcePoolEvaluationMinutes.IsUnknown() {
        data.ResourcePoolEvaluationMinutes = plan.ResourcePoolEvaluationMinutes
    }
}

// Helper method to convert Terraform map to Go interface{}
func (r *VmwareHealthSettingResource) convertTerraformMapToInterface(terraformMap types.Map) interface{} {
    if terraformMap.IsNull() || terraformMap.IsUnknown() {
        return nil
    }
    
    result := make(map[string]string)
    terraformMap.ElementsAs(context.Background(), &result, false)
    
    // Convert map[string]string to map[string]interface{}
    interfaceResult := make(map[string]interface{})
    for key, value := range result {
        interfaceResult[key] = value
    }
    
    return interfaceResult
}

// Helper method to convert Terraform list to Go interface{}
func (r *VmwareHealthSettingResource) convertTerraformListToInterface(terraformList types.List) interface{} {
    if terraformList.IsNull() || terraformList.IsUnknown() {
        return nil
    }

    var stringList []string
    terraformList.ElementsAs(context.Background(), &stringList, false)

    // Convert string array to OneUptime format with _id fields
    var result []interface{}
    for _, str := range stringList {
        if str != "" {
            result = append(result, map[string]interface{}{
                "_id": str,
            })
        }
    }
    return result
}

// Helper method to convert Terraform set to Go interface{}
func (r *VmwareHealthSettingResource) convertTerraformSetToInterface(terraformSet types.Set) interface{} {
    if terraformSet.IsNull() || terraformSet.IsUnknown() {
        return nil
    }

    var stringList []string
    terraformSet.ElementsAs(context.Background(), &stringList, false)

    // Convert string array to OneUptime format with _id fields
    var result []interface{}
    for _, str := range stringList {
        if str != "" {
            result = append(result, map[string]interface{}{
                "_id": str,
            })
        }
    }
    return result
}


// Helper method to parse JSON field for complex objects
func (r *VmwareHealthSettingResource) parseJSONField(terraformString basetypes.StringValuable) interface{} {
    sv, _ := terraformString.ToStringValue(context.Background())
    if sv.IsNull() || sv.IsUnknown() || sv.ValueString() == "" {
        return nil
    }

    var result interface{}
    if err := json.Unmarshal([]byte(sv.ValueString()), &result); err != nil {
        // If JSON parsing fails, return the raw string
        return sv.ValueString()
    }

    return result
}

// Normalize URL wrapper objects to avoid drift (e.g., trailing slash differences).
func (r *VmwareHealthSettingResource) normalizeURLWrappers(value interface{}) interface{} {
    switch v := value.(type) {
    case map[string]interface{}:
        if typeStr, ok := v["_type"].(string); ok && typeStr == "URL" {
            if val, ok := v["value"].(string); ok {
                v["value"] = r.normalizeURLString(val)
            }
        }
        for key, child := range v {
            v[key] = r.normalizeURLWrappers(child)
        }
        return v
    case []interface{}:
        for i, child := range v {
            v[i] = r.normalizeURLWrappers(child)
        }
        return v
    default:
        return v
    }
}

func (r *VmwareHealthSettingResource) normalizeURLString(value string) string {
    parsed, err := url.Parse(value)
    if err != nil {
        return value
    }
    if parsed.Path == "/" && parsed.RawQuery == "" && parsed.Fragment == "" {
        return strings.TrimSuffix(value, "/")
    }
    return value
}

// Helper method to convert *big.Float to float64 for JSON serialization
func (r *VmwareHealthSettingResource) bigFloatToFloat64(bf *big.Float) interface{} {
    if bf == nil {
        return nil
    }
    f, _ := bf.Float64()
    return f
}

// Helper method to check if a type string is a valid OneUptime ObjectType.
// The registry itself lives in objecttypes.go, shared across the package.
func (r *VmwareHealthSettingResource) isValidOneUptimeObjectType(typeStr string) bool {
    return ValidOneUptimeObjectTypes[typeStr]
}
