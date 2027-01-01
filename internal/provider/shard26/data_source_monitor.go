package shard26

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
var _ datasource.DataSource = &MonitorDataSource{}

func NewMonitorDataSource() datasource.DataSource {
    return &MonitorDataSource{}
}

// MonitorDataSource defines the data source implementation.
type MonitorDataSource struct {
    client *Client
}

// MonitorDataSourceModel describes the data source data model.
type MonitorDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    ArchivedAt types.String `tfsdk:"archived_at"`
    ArchivedByUserId types.String `tfsdk:"archived_by_user_id"`
    AutoProvisionedNetworkDeviceId types.String `tfsdk:"auto_provisioned_network_device_id"`
    CephClusters types.Set `tfsdk:"ceph_clusters"`
    CloudResources types.Set `tfsdk:"cloud_resources"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    CreatedFromMonitorTemplateId types.String `tfsdk:"created_from_monitor_template_id"`
    CurrentMonitorStatusId types.String `tfsdk:"current_monitor_status_id"`
    CustomFields types.String `tfsdk:"custom_fields"`
    DatabaseServers types.Set `tfsdk:"database_servers"`
    DependsOnMonitors types.Set `tfsdk:"depends_on_monitors"`
    Description types.String `tfsdk:"description"`
    DisableActiveMonitoring types.Bool `tfsdk:"disable_active_monitoring"`
    DisableActiveMonitoringBecauseOfManualIncident types.Bool `tfsdk:"disable_active_monitoring_because_of_manual_incident"`
    DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent types.Bool `tfsdk:"disable_active_monitoring_because_of_scheduled_maintenance_event"`
    DockerHosts types.Set `tfsdk:"docker_hosts"`
    DockerSwarmClusters types.Set `tfsdk:"docker_swarm_clusters"`
    FirstMeasuredAt types.String `tfsdk:"first_measured_at"`
    Hosts types.Set `tfsdk:"hosts"`
    IncomingEmailCustomLocalPart types.String `tfsdk:"incoming_email_custom_local_part"`
    IncomingEmailMonitorHeartbeatCheckedAt types.String `tfsdk:"incoming_email_monitor_heartbeat_checked_at"`
    IncomingEmailMonitorLastEmailReceivedAt types.String `tfsdk:"incoming_email_monitor_last_email_received_at"`
    IncomingEmailMonitorRequest types.String `tfsdk:"incoming_email_monitor_request"`
    IncomingEmailSecretKey types.String `tfsdk:"incoming_email_secret_key"`
    IncomingMonitorRequest types.String `tfsdk:"incoming_monitor_request"`
    IncomingRequestMonitorHeartbeatCheckedAt types.String `tfsdk:"incoming_request_monitor_heartbeat_checked_at"`
    IncomingRequestSecretKey types.String `tfsdk:"incoming_request_secret_key"`
    IncomingRequestWithSecretAt types.String `tfsdk:"incoming_request_with_secret_at"`
    IncomingRequestWithoutSecretAt types.String `tfsdk:"incoming_request_without_secret_at"`
    IncomingRequestWithoutSecretReason types.String `tfsdk:"incoming_request_without_secret_reason"`
    IotFleets types.Set `tfsdk:"iot_fleets"`
    IsAllProbesDisconnectedFromThisMonitor types.Bool `tfsdk:"is_all_probes_disconnected_from_this_monitor"`
    IsArchived types.Bool `tfsdk:"is_archived"`
    IsNoProbeEnabledOnThisMonitor types.Bool `tfsdk:"is_no_probe_enabled_on_this_monitor"`
    IsOwnerNotifiedOfResourceCreation types.Bool `tfsdk:"is_owner_notified_of_resource_creation"`
    KeepMonitoringDuringIncidents types.Bool `tfsdk:"keep_monitoring_during_incidents"`
    KeepResponseContent types.Bool `tfsdk:"keep_response_content"`
    KubernetesClusters types.Set `tfsdk:"kubernetes_clusters"`
    Labels types.Set `tfsdk:"labels"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    MinimumProbeAgreement types.Number `tfsdk:"minimum_probe_agreement"`
    MonitorSteps types.String `tfsdk:"monitor_steps"`
    MonitorTemplateId types.String `tfsdk:"monitor_template_id"`
    MonitorType types.String `tfsdk:"monitor_type"`
    MonitoringInterval types.String `tfsdk:"monitoring_interval"`
    Name types.String `tfsdk:"name"`
    NetworkAlertPolicyId types.String `tfsdk:"network_alert_policy_id"`
    NetworkDeviceId types.String `tfsdk:"network_device_id"`
    NetworkDeviceTieSource types.String `tfsdk:"network_device_tie_source"`
    NoProbeCanCheckReason types.String `tfsdk:"no_probe_can_check_reason"`
    OpenStackClouds types.Set `tfsdk:"open_stack_clouds"`
    PodmanHosts types.Set `tfsdk:"podman_hosts"`
    ProjectId types.String `tfsdk:"project_id"`
    ProxmoxClusters types.Set `tfsdk:"proxmox_clusters"`
    ReleasedFromNetworkAlertPolicyId types.String `tfsdk:"released_from_network_alert_policy_id"`
    ServerMonitorRequestReceivedAt types.String `tfsdk:"server_monitor_request_received_at"`
    ServerMonitorResponse types.String `tfsdk:"server_monitor_response"`
    ServerMonitorSecretKey types.String `tfsdk:"server_monitor_secret_key"`
    Services types.Set `tfsdk:"services"`
    SiteId types.String `tfsdk:"site_id"`
    Slug types.String `tfsdk:"slug"`
    StorageArrays types.Set `tfsdk:"storage_arrays"`
    SuppressAlertsWhenParentMonitorStatuses types.Set `tfsdk:"suppress_alerts_when_parent_monitor_statuses"`
    TelemetryMonitorLastMonitorAt types.String `tfsdk:"telemetry_monitor_last_monitor_at"`
    TelemetryMonitorNextMonitorAt types.String `tfsdk:"telemetry_monitor_next_monitor_at"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    VmwareVCenters types.Set `tfsdk:"vmware_v_centers"`
    XcpNgPools types.Set `tfsdk:"xcp_ng_pools"`
}

func (d *MonitorDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_monitor"
}

func (d *MonitorDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Monitor is anything that monitors your API, Websites, IP, Network or more. You can also create static monitor that does not monitor anything. Look up an existing monitor by `id`, or by any of its other arguments (`name`, `archived_by_user_id`, `auto_provisioned_network_device_id`, ...): each one set must match, and exactly one monitor may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "archived_at": schema.StringAttribute{
                MarkdownDescription: "When this monitor was archived. Empty while it is not archived.",
                Computed: true,
            },
            "archived_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "auto_provisioned_network_device_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Network Device that caused this monitor to be provisioned automatically. The ID of a `oneuptime_network_device`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_network_device"),
            },
            "ceph_clusters": schema.SetAttribute{
                MarkdownDescription: "Ceph clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_ceph_cluster` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "cloud_resources": schema.SetAttribute{
                MarkdownDescription: "Cloud resources this monitor watches. Incidents and alerts it creates are linked to them. IDs of `oneuptime_cloud_resource` resources.",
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
            "created_from_monitor_template_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Monitor Template this monitor was created from, kept when it is linked to another template or unlinked. Imports, auto import rules and alert policies never make that template's monitor again for the device this monitor checks. Empty for a monitor made from no template, and for one made before this was recorded that is still linked to its template.",
                Optional: true,
                Computed: true,
            },
            "current_monitor_status_id": schema.StringAttribute{
                MarkdownDescription: "Whats the current status ID of this monitor? The ID of a `oneuptime_monitor_status`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_monitor_status"),
            },
            "custom_fields": schema.StringAttribute{
                MarkdownDescription: "Custom Fields on this resource. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "database_servers": schema.SetAttribute{
                MarkdownDescription: "Databases this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_database` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "depends_on_monitors": schema.SetAttribute{
                MarkdownDescription: "Parent monitors this monitor depends on. When a parent is offline (or in one of the configured suppression statuses), alerts and incidents from this monitor are suppressed at creation time — the monitor keeps evaluating and its status timeline still updates. IDs of `oneuptime_monitor` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description that will help you remember.",
                Optional: true,
                Computed: true,
            },
            "disable_active_monitoring": schema.BoolAttribute{
                MarkdownDescription: "Disable active monitoring for this resource?",
                Optional: true,
                Computed: true,
            },
            "disable_active_monitoring_because_of_manual_incident": schema.BoolAttribute{
                MarkdownDescription: "True while an open incident declared by hand pauses this monitor's checks: one that lists it and pauses monitoring, on a monitor that does not keep monitoring during incidents. Set by OneUptime; it cannot be written.",
                Optional: true,
                Computed: true,
            },
            "disable_active_monitoring_because_of_scheduled_maintenance_event": schema.BoolAttribute{
                MarkdownDescription: "Disable Monitoring because of Ongoing Maintenance Event.",
                Optional: true,
                Computed: true,
            },
            "docker_hosts": schema.SetAttribute{
                MarkdownDescription: "Docker hosts this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_docker_host` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "docker_swarm_clusters": schema.SetAttribute{
                MarkdownDescription: "Docker Swarm clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_docker_swarm_cluster` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "first_measured_at": schema.StringAttribute{
                MarkdownDescription: "When a check result, heartbeat, email, agent report or evaluation first reached this monitor. Empty while nothing has measured it yet: its status is then only the one every monitor is created in. A manual monitor, whose status a person sets, holds the time it was created.",
                Computed: true,
            },
            "hosts": schema.SetAttribute{
                MarkdownDescription: "Hosts this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_host` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "incoming_email_custom_local_part": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Email Monitor only. A custom name for this monitor's inbound email address: the part before the @, on the server's inbound email domain. While set, it replaces the generated monitor-{secret key} address. Must be unique across all monitors. Set to null to go back to the generated address.",
                Optional: true,
                Computed: true,
            },
            "incoming_email_monitor_heartbeat_checked_at": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Email monitor only. When was the last time we checked the heartbeat?",
                Computed: true,
            },
            "incoming_email_monitor_last_email_received_at": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Email Monitor only. When was the last email received?",
                Computed: true,
            },
            "incoming_email_monitor_request": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Email Monitor only. Last email data received. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "incoming_email_secret_key": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Email Monitor only. Secret Key used to generate unique email address.",
                Computed: true,
                Sensitive: true,
            },
            "incoming_monitor_request": schema.StringAttribute{
                MarkdownDescription: "The latest request this monitor received, as its logs keep it: secrets masked, and no headers or body when it keeps no request content. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "incoming_request_monitor_heartbeat_checked_at": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Request monitor only. When was the last time we checked the heartbeat?",
                Computed: true,
            },
            "incoming_request_secret_key": schema.StringAttribute{
                MarkdownDescription: "This field is for Incoming Request Monitor only. Secret Key to authenticate the request.",
                Computed: true,
                Sensitive: true,
            },
            "incoming_request_with_secret_at": schema.StringAttribute{
                MarkdownDescription: "About when this Incoming Request monitor last received a request that sent one of its project's incoming request secrets, to the nearest five minutes. Empty until one does.",
                Computed: true,
            },
            "incoming_request_without_secret_at": schema.StringAttribute{
                MarkdownDescription: "About when this Incoming Request monitor last received a request without a valid incoming request secret, to the nearest five minutes - refused if its project requires one. Recorded only while the project has a secret.",
                Computed: true,
            },
            "incoming_request_without_secret_reason": schema.StringAttribute{
                MarkdownDescription: "Why the request in Last Request Without Secret At had no valid secret: it sent none, or one that is not one of the project's.",
                Optional: true,
                Computed: true,
            },
            "iot_fleets": schema.SetAttribute{
                MarkdownDescription: "IoT fleets this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_iot_fleet` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "is_all_probes_disconnected_from_this_monitor": schema.BoolAttribute{
                MarkdownDescription: "All Probes Disconnected From This Monitor. Is this monitor not being monitored?",
                Optional: true,
                Computed: true,
            },
            "is_archived": schema.BoolAttribute{
                MarkdownDescription: "Archived monitors are hidden from monitor lists and status pages, are not checked, and open no incidents or alerts. Unarchiving resumes monitoring.",
                Optional: true,
                Computed: true,
            },
            "is_no_probe_enabled_on_this_monitor": schema.BoolAttribute{
                MarkdownDescription: "No Probe Enabled On This Monitor. Is this monitor not being monitored?",
                Optional: true,
                Computed: true,
            },
            "is_owner_notified_of_resource_creation": schema.BoolAttribute{
                MarkdownDescription: "Are owners notified of when this resource is created?",
                Optional: true,
                Computed: true,
            },
            "keep_monitoring_during_incidents": schema.BoolAttribute{
                MarkdownDescription: "Keep checking this monitor while an incident declared by hand is open on it. Off, such an incident pauses its checks until the incident is resolved.",
                Optional: true,
                Computed: true,
            },
            "keep_response_content": schema.BoolAttribute{
                MarkdownDescription: "Keep the response part that matched, and the response body and headers, in this monitor's logs and on its incidents and alerts. Secrets are masked either way.",
                Optional: true,
                Computed: true,
            },
            "kubernetes_clusters": schema.SetAttribute{
                MarkdownDescription: "Kubernetes clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_kubernetes_cluster` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "labels": schema.SetAttribute{
                MarkdownDescription: "Labels to group and filter by. IDs of `oneuptime_label` resources.",
                Computed: true,
                ElementType: types.StringType,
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
            "minimum_probe_agreement": schema.NumberAttribute{
                MarkdownDescription: "Minimum number of probes that must agree on a status before the monitor status changes. If null, all enabled and connected probes must agree.",
                Optional: true,
                Computed: true,
            },
            "monitor_steps": schema.StringAttribute{
                MarkdownDescription: "What the monitor checks, and the criteria that judge each result. The Dashboard shows a step's criteria on the monitor's Criteria page.",
                Computed: true,
            },
            "monitor_template_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Monitor Template this monitor is linked to. Null for a monitor linked to no template. The ID of a `oneuptime_monitor_template`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_monitor_template"),
            },
            "monitor_type": schema.StringAttribute{
                MarkdownDescription: "What is the type of this monitor? Website? API? etc.",
                Optional: true,
                Computed: true,
            },
            "monitoring_interval": schema.StringAttribute{
                MarkdownDescription: "How often would you like OneUptime to monitor this resource? A 5-field cron expression, not a label: \"*/5 * * * *\" is every five minutes.",
                Optional: true,
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Any friendly name for this monitor.",
                Optional: true,
                Computed: true,
            },
            "network_alert_policy_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Network Alert Policy that provisioned this monitor, when one did. The ID of a `oneuptime_network_alert_policy`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_network_alert_policy"),
            },
            "network_device_id": schema.StringAttribute{
                MarkdownDescription: "ID of the network device this monitor checks, when a person made it for that device. Null for a monitor that checks no device, and for one an import made (see Auto-Provisioned Network Device ID). The ID of a `oneuptime_network_device`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_network_device"),
            },
            "network_device_tie_source": schema.StringAttribute{
                MarkdownDescription: "Who set Network Device: Automatic (OneUptime, by the address the monitor checks seen from its probes) or Person. OneUptime updates an automatic one when the monitor's probes change, and never one a person set. Empty on a monitor tied before this was recorded.",
                Optional: true,
                Computed: true,
            },
            "no_probe_can_check_reason": schema.StringAttribute{
                MarkdownDescription: "Why none of this monitor's probes can check it, as the probe says it: a synthetic monitor needs a probe with a browser to run it in, and a Ping or IP monitor one that can send pings or hears from the host otherwise. Its status is then the last one recorded. Set and cleared by OneUptime; empty while a probe checks the monitor.",
                Optional: true,
                Computed: true,
            },
            "open_stack_clouds": schema.SetAttribute{
                MarkdownDescription: "OpenStack clouds this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_openstack_cloud` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "podman_hosts": schema.SetAttribute{
                MarkdownDescription: "Podman hosts this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_podman_host` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "proxmox_clusters": schema.SetAttribute{
                MarkdownDescription: "Proxmox clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_proxmox_cluster` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "released_from_network_alert_policy_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Network Alert Policy that made this monitor and let it go when a person moved it to another template or unlinked it. The policy never makes another monitor for the device this monitor checks. Empty for a monitor no policy let go.",
                Optional: true,
                Computed: true,
            },
            "server_monitor_request_received_at": schema.StringAttribute{
                MarkdownDescription: "This field is for Server Monitor only. When was the last time we received a request?",
                Computed: true,
            },
            "server_monitor_response": schema.StringAttribute{
                MarkdownDescription: "Server Monitor Response for Server Monitor. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "server_monitor_secret_key": schema.StringAttribute{
                MarkdownDescription: "This field is for Server Monitor only. Secret Key to authenticate the request.",
                Computed: true,
                Sensitive: true,
            },
            "services": schema.SetAttribute{
                MarkdownDescription: "Services this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_service` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "site_id": schema.StringAttribute{
                MarkdownDescription: "ID of the network site this monitor is at. Null for a monitor that is at no site. The ID of a `oneuptime_network_site`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_network_site"),
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "storage_arrays": schema.SetAttribute{
                MarkdownDescription: "Storage arrays this monitor watches. Incidents and alerts it creates are linked to them. IDs of `oneuptime_storage_array` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "suppress_alerts_when_parent_monitor_statuses": schema.SetAttribute{
                MarkdownDescription: "Parent monitor statuses that suppress this monitor's alerts and incidents. When empty, statuses flagged as offline suppress (the default). Only used when Depends On Monitors is set. IDs of `oneuptime_monitor_status` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "telemetry_monitor_last_monitor_at": schema.StringAttribute{
                MarkdownDescription: "This field is for Telemetry Monitor only. When was the last time we monitored?",
                Computed: true,
            },
            "telemetry_monitor_next_monitor_at": schema.StringAttribute{
                MarkdownDescription: "This field is for Telemetry Monitor only. When is the next time we should monitor?",
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "vmware_v_centers": schema.SetAttribute{
                MarkdownDescription: "VMware vCenters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_vcenter` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
            "xcp_ng_pools": schema.SetAttribute{
                MarkdownDescription: "XCP-ng pools this monitor watches. Incidents and alerts it creates are linked to them. IDs of `oneuptime_xcp_ng_pool` resources.",
                Computed: true,
                ElementType: types.StringType,
            },
        },
    }
}

func (d *MonitorDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *MonitorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data MonitorDataSourceModel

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
    if !data.AutoProvisionedNetworkDeviceId.IsNull() && !data.AutoProvisionedNetworkDeviceId.IsUnknown() {
        filters["autoProvisionedNetworkDeviceId"] = data.AutoProvisionedNetworkDeviceId.ValueString()
        filterNames = append(filterNames, "auto_provisioned_network_device_id = "+fmt.Sprintf("%q", data.AutoProvisionedNetworkDeviceId.ValueString()))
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
    if !data.CreatedFromMonitorTemplateId.IsNull() && !data.CreatedFromMonitorTemplateId.IsUnknown() {
        filters["createdFromMonitorTemplateId"] = data.CreatedFromMonitorTemplateId.ValueString()
        filterNames = append(filterNames, "created_from_monitor_template_id = "+fmt.Sprintf("%q", data.CreatedFromMonitorTemplateId.ValueString()))
    }
    if !data.CurrentMonitorStatusId.IsNull() && !data.CurrentMonitorStatusId.IsUnknown() {
        filters["currentMonitorStatusId"] = data.CurrentMonitorStatusId.ValueString()
        filterNames = append(filterNames, "current_monitor_status_id = "+fmt.Sprintf("%q", data.CurrentMonitorStatusId.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.DisableActiveMonitoring.IsNull() && !data.DisableActiveMonitoring.IsUnknown() {
        filters["disableActiveMonitoring"] = data.DisableActiveMonitoring.ValueBool()
        filterNames = append(filterNames, "disable_active_monitoring = "+fmt.Sprintf("%t", data.DisableActiveMonitoring.ValueBool()))
    }
    if !data.DisableActiveMonitoringBecauseOfManualIncident.IsNull() && !data.DisableActiveMonitoringBecauseOfManualIncident.IsUnknown() {
        filters["disableActiveMonitoringBecauseOfManualIncident"] = data.DisableActiveMonitoringBecauseOfManualIncident.ValueBool()
        filterNames = append(filterNames, "disable_active_monitoring_because_of_manual_incident = "+fmt.Sprintf("%t", data.DisableActiveMonitoringBecauseOfManualIncident.ValueBool()))
    }
    if !data.DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent.IsNull() && !data.DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent.IsUnknown() {
        filters["disableActiveMonitoringBecauseOfScheduledMaintenanceEvent"] = data.DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent.ValueBool()
        filterNames = append(filterNames, "disable_active_monitoring_because_of_scheduled_maintenance_event = "+fmt.Sprintf("%t", data.DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent.ValueBool()))
    }
    if !data.IncomingEmailCustomLocalPart.IsNull() && !data.IncomingEmailCustomLocalPart.IsUnknown() {
        filters["incomingEmailCustomLocalPart"] = data.IncomingEmailCustomLocalPart.ValueString()
        filterNames = append(filterNames, "incoming_email_custom_local_part = "+fmt.Sprintf("%q", data.IncomingEmailCustomLocalPart.ValueString()))
    }
    if !data.IncomingRequestWithoutSecretReason.IsNull() && !data.IncomingRequestWithoutSecretReason.IsUnknown() {
        filters["incomingRequestWithoutSecretReason"] = data.IncomingRequestWithoutSecretReason.ValueString()
        filterNames = append(filterNames, "incoming_request_without_secret_reason = "+fmt.Sprintf("%q", data.IncomingRequestWithoutSecretReason.ValueString()))
    }
    if !data.IsAllProbesDisconnectedFromThisMonitor.IsNull() && !data.IsAllProbesDisconnectedFromThisMonitor.IsUnknown() {
        filters["isAllProbesDisconnectedFromThisMonitor"] = data.IsAllProbesDisconnectedFromThisMonitor.ValueBool()
        filterNames = append(filterNames, "is_all_probes_disconnected_from_this_monitor = "+fmt.Sprintf("%t", data.IsAllProbesDisconnectedFromThisMonitor.ValueBool()))
    }
    if !data.IsArchived.IsNull() && !data.IsArchived.IsUnknown() {
        filters["isArchived"] = data.IsArchived.ValueBool()
        filterNames = append(filterNames, "is_archived = "+fmt.Sprintf("%t", data.IsArchived.ValueBool()))
    }
    if !data.IsNoProbeEnabledOnThisMonitor.IsNull() && !data.IsNoProbeEnabledOnThisMonitor.IsUnknown() {
        filters["isNoProbeEnabledOnThisMonitor"] = data.IsNoProbeEnabledOnThisMonitor.ValueBool()
        filterNames = append(filterNames, "is_no_probe_enabled_on_this_monitor = "+fmt.Sprintf("%t", data.IsNoProbeEnabledOnThisMonitor.ValueBool()))
    }
    if !data.IsOwnerNotifiedOfResourceCreation.IsNull() && !data.IsOwnerNotifiedOfResourceCreation.IsUnknown() {
        filters["isOwnerNotifiedOfResourceCreation"] = data.IsOwnerNotifiedOfResourceCreation.ValueBool()
        filterNames = append(filterNames, "is_owner_notified_of_resource_creation = "+fmt.Sprintf("%t", data.IsOwnerNotifiedOfResourceCreation.ValueBool()))
    }
    if !data.KeepMonitoringDuringIncidents.IsNull() && !data.KeepMonitoringDuringIncidents.IsUnknown() {
        filters["keepMonitoringDuringIncidents"] = data.KeepMonitoringDuringIncidents.ValueBool()
        filterNames = append(filterNames, "keep_monitoring_during_incidents = "+fmt.Sprintf("%t", data.KeepMonitoringDuringIncidents.ValueBool()))
    }
    if !data.KeepResponseContent.IsNull() && !data.KeepResponseContent.IsUnknown() {
        filters["keepResponseContent"] = data.KeepResponseContent.ValueBool()
        filterNames = append(filterNames, "keep_response_content = "+fmt.Sprintf("%t", data.KeepResponseContent.ValueBool()))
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
    if !data.MinimumProbeAgreement.IsNull() && !data.MinimumProbeAgreement.IsUnknown() {
        filters["minimumProbeAgreement"] = LookupNumber(data.MinimumProbeAgreement)
        filterNames = append(filterNames, "minimum_probe_agreement = "+data.MinimumProbeAgreement.ValueBigFloat().String())
    }
    if !data.MonitorTemplateId.IsNull() && !data.MonitorTemplateId.IsUnknown() {
        filters["monitorTemplateId"] = data.MonitorTemplateId.ValueString()
        filterNames = append(filterNames, "monitor_template_id = "+fmt.Sprintf("%q", data.MonitorTemplateId.ValueString()))
    }
    if !data.MonitorType.IsNull() && !data.MonitorType.IsUnknown() {
        filters["monitorType"] = data.MonitorType.ValueString()
        filterNames = append(filterNames, "monitor_type = "+fmt.Sprintf("%q", data.MonitorType.ValueString()))
    }
    if !data.MonitoringInterval.IsNull() && !data.MonitoringInterval.IsUnknown() {
        filters["monitoringInterval"] = data.MonitoringInterval.ValueString()
        filterNames = append(filterNames, "monitoring_interval = "+fmt.Sprintf("%q", data.MonitoringInterval.ValueString()))
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.NetworkAlertPolicyId.IsNull() && !data.NetworkAlertPolicyId.IsUnknown() {
        filters["networkAlertPolicyId"] = data.NetworkAlertPolicyId.ValueString()
        filterNames = append(filterNames, "network_alert_policy_id = "+fmt.Sprintf("%q", data.NetworkAlertPolicyId.ValueString()))
    }
    if !data.NetworkDeviceId.IsNull() && !data.NetworkDeviceId.IsUnknown() {
        filters["networkDeviceId"] = data.NetworkDeviceId.ValueString()
        filterNames = append(filterNames, "network_device_id = "+fmt.Sprintf("%q", data.NetworkDeviceId.ValueString()))
    }
    if !data.NetworkDeviceTieSource.IsNull() && !data.NetworkDeviceTieSource.IsUnknown() {
        filters["networkDeviceTieSource"] = data.NetworkDeviceTieSource.ValueString()
        filterNames = append(filterNames, "network_device_tie_source = "+fmt.Sprintf("%q", data.NetworkDeviceTieSource.ValueString()))
    }
    if !data.NoProbeCanCheckReason.IsNull() && !data.NoProbeCanCheckReason.IsUnknown() {
        filters["noProbeCanCheckReason"] = data.NoProbeCanCheckReason.ValueString()
        filterNames = append(filterNames, "no_probe_can_check_reason = "+fmt.Sprintf("%q", data.NoProbeCanCheckReason.ValueString()))
    }
    if !data.ReleasedFromNetworkAlertPolicyId.IsNull() && !data.ReleasedFromNetworkAlertPolicyId.IsUnknown() {
        filters["releasedFromNetworkAlertPolicyId"] = data.ReleasedFromNetworkAlertPolicyId.ValueString()
        filterNames = append(filterNames, "released_from_network_alert_policy_id = "+fmt.Sprintf("%q", data.ReleasedFromNetworkAlertPolicyId.ValueString()))
    }
    if !data.SiteId.IsNull() && !data.SiteId.IsUnknown() {
        filters["siteId"] = data.SiteId.ValueString()
        filterNames = append(filterNames, "site_id = "+fmt.Sprintf("%q", data.SiteId.ValueString()))
    }
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the monitor up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the monitor up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "archivedAt": true,
        "archivedByUserId": true,
        "autoProvisionedNetworkDeviceId": true,
        "cephClusters": true,
        "cloudResources": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "createdFromMonitorTemplateId": true,
        "currentMonitorStatusId": true,
        "customFields": true,
        "databaseServers": true,
        "dependsOnMonitors": true,
        "description": true,
        "disableActiveMonitoring": true,
        "disableActiveMonitoringBecauseOfManualIncident": true,
        "disableActiveMonitoringBecauseOfScheduledMaintenanceEvent": true,
        "dockerHosts": true,
        "dockerSwarmClusters": true,
        "firstMeasuredAt": true,
        "hosts": true,
        "incomingEmailCustomLocalPart": true,
        "incomingEmailMonitorHeartbeatCheckedAt": true,
        "incomingEmailMonitorLastEmailReceivedAt": true,
        "incomingEmailMonitorRequest": true,
        "incomingEmailSecretKey": true,
        "incomingMonitorRequest": true,
        "incomingRequestMonitorHeartbeatCheckedAt": true,
        "incomingRequestSecretKey": true,
        "incomingRequestWithSecretAt": true,
        "incomingRequestWithoutSecretAt": true,
        "incomingRequestWithoutSecretReason": true,
        "iotFleets": true,
        "isAllProbesDisconnectedFromThisMonitor": true,
        "isArchived": true,
        "isNoProbeEnabledOnThisMonitor": true,
        "isOwnerNotifiedOfResourceCreation": true,
        "keepMonitoringDuringIncidents": true,
        "keepResponseContent": true,
        "kubernetesClusters": true,
        "labels": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "minimumProbeAgreement": true,
        "monitorSteps": true,
        "monitorTemplateId": true,
        "monitorType": true,
        "monitoringInterval": true,
        "name": true,
        "networkAlertPolicyId": true,
        "networkDeviceId": true,
        "networkDeviceTieSource": true,
        "noProbeCanCheckReason": true,
        "openStackClouds": true,
        "podmanHosts": true,
        "projectId": true,
        "proxmoxClusters": true,
        "releasedFromNetworkAlertPolicyId": true,
        "serverMonitorRequestReceivedAt": true,
        "serverMonitorResponse": true,
        "serverMonitorSecretKey": true,
        "services": true,
        "siteId": true,
        "slug": true,
        "storageArrays": true,
        "suppressAlertsWhenParentMonitorStatuses": true,
        "telemetryMonitorLastMonitorAt": true,
        "telemetryMonitorNextMonitorAt": true,
        "updatedAt": true,
        "vmwareVCenters": true,
        "xcpNgPools": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/monitor/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read monitor, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No monitor found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read monitor: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/monitor/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list monitor, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list monitor: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No monitor matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one monitor matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for monitor.")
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
    if obj, ok := item["autoProvisionedNetworkDeviceId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AutoProvisionedNetworkDeviceId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AutoProvisionedNetworkDeviceId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AutoProvisionedNetworkDeviceId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AutoProvisionedNetworkDeviceId = types.StringValue(string(jsonBytes))
        } else {
            data.AutoProvisionedNetworkDeviceId = types.StringNull()
        }
    } else if arr, ok := item["autoProvisionedNetworkDeviceId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AutoProvisionedNetworkDeviceId = types.StringValue(string(jsonBytes))
        } else {
            data.AutoProvisionedNetworkDeviceId = types.StringNull()
        }
    } else if val, ok := item["autoProvisionedNetworkDeviceId"].(string); ok {
        data.AutoProvisionedNetworkDeviceId = types.StringValue(val)
    } else {
        data.AutoProvisionedNetworkDeviceId = types.StringNull()
    }
    if val, ok := item["cephClusters"].([]interface{}); ok {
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
        data.CephClusters = types.SetValueMust(types.StringType, setItems)
    } else {
        data.CephClusters = types.SetNull(types.StringType)
    }
    if val, ok := item["cloudResources"].([]interface{}); ok {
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
        data.CloudResources = types.SetValueMust(types.StringType, setItems)
    } else {
        data.CloudResources = types.SetNull(types.StringType)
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
    if obj, ok := item["createdFromMonitorTemplateId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedFromMonitorTemplateId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedFromMonitorTemplateId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedFromMonitorTemplateId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedFromMonitorTemplateId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedFromMonitorTemplateId = types.StringNull()
        }
    } else if arr, ok := item["createdFromMonitorTemplateId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedFromMonitorTemplateId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedFromMonitorTemplateId = types.StringNull()
        }
    } else if val, ok := item["createdFromMonitorTemplateId"].(string); ok {
        data.CreatedFromMonitorTemplateId = types.StringValue(val)
    } else {
        data.CreatedFromMonitorTemplateId = types.StringNull()
    }
    if obj, ok := item["currentMonitorStatusId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CurrentMonitorStatusId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CurrentMonitorStatusId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CurrentMonitorStatusId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CurrentMonitorStatusId = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentMonitorStatusId = types.StringNull()
        }
    } else if arr, ok := item["currentMonitorStatusId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CurrentMonitorStatusId = types.StringValue(string(jsonBytes))
        } else {
            data.CurrentMonitorStatusId = types.StringNull()
        }
    } else if val, ok := item["currentMonitorStatusId"].(string); ok {
        data.CurrentMonitorStatusId = types.StringValue(val)
    } else {
        data.CurrentMonitorStatusId = types.StringNull()
    }
    if obj, ok := item["customFields"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomFields = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CustomFields = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CustomFields = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CustomFields = types.StringValue(string(jsonBytes))
        } else {
            data.CustomFields = types.StringNull()
        }
    } else if arr, ok := item["customFields"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CustomFields = types.StringValue(string(jsonBytes))
        } else {
            data.CustomFields = types.StringNull()
        }
    } else if val, ok := item["customFields"].(string); ok {
        data.CustomFields = types.StringValue(val)
    } else {
        data.CustomFields = types.StringNull()
    }
    if val, ok := item["databaseServers"].([]interface{}); ok {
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
        data.DatabaseServers = types.SetValueMust(types.StringType, setItems)
    } else {
        data.DatabaseServers = types.SetNull(types.StringType)
    }
    if val, ok := item["dependsOnMonitors"].([]interface{}); ok {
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
        data.DependsOnMonitors = types.SetValueMust(types.StringType, setItems)
    } else {
        data.DependsOnMonitors = types.SetNull(types.StringType)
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
    if val, ok := item["disableActiveMonitoring"].(bool); ok {
        data.DisableActiveMonitoring = types.BoolValue(val)
    } else {
        data.DisableActiveMonitoring = types.BoolNull()
    }
    if val, ok := item["disableActiveMonitoringBecauseOfManualIncident"].(bool); ok {
        data.DisableActiveMonitoringBecauseOfManualIncident = types.BoolValue(val)
    } else {
        data.DisableActiveMonitoringBecauseOfManualIncident = types.BoolNull()
    }
    if val, ok := item["disableActiveMonitoringBecauseOfScheduledMaintenanceEvent"].(bool); ok {
        data.DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent = types.BoolValue(val)
    } else {
        data.DisableActiveMonitoringBecauseOfScheduledMaintenanceEvent = types.BoolNull()
    }
    if val, ok := item["dockerHosts"].([]interface{}); ok {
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
        data.DockerHosts = types.SetValueMust(types.StringType, setItems)
    } else {
        data.DockerHosts = types.SetNull(types.StringType)
    }
    if val, ok := item["dockerSwarmClusters"].([]interface{}); ok {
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
        data.DockerSwarmClusters = types.SetValueMust(types.StringType, setItems)
    } else {
        data.DockerSwarmClusters = types.SetNull(types.StringType)
    }
    if obj, ok := item["firstMeasuredAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FirstMeasuredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FirstMeasuredAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FirstMeasuredAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FirstMeasuredAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstMeasuredAt = types.StringNull()
        }
    } else if arr, ok := item["firstMeasuredAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FirstMeasuredAt = types.StringValue(string(jsonBytes))
        } else {
            data.FirstMeasuredAt = types.StringNull()
        }
    } else if val, ok := item["firstMeasuredAt"].(string); ok {
        data.FirstMeasuredAt = types.StringValue(val)
    } else {
        data.FirstMeasuredAt = types.StringNull()
    }
    if val, ok := item["hosts"].([]interface{}); ok {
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
        data.Hosts = types.SetValueMust(types.StringType, setItems)
    } else {
        data.Hosts = types.SetNull(types.StringType)
    }
    if obj, ok := item["incomingEmailCustomLocalPart"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingEmailCustomLocalPart = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingEmailCustomLocalPart = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingEmailCustomLocalPart = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingEmailCustomLocalPart = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailCustomLocalPart = types.StringNull()
        }
    } else if arr, ok := item["incomingEmailCustomLocalPart"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingEmailCustomLocalPart = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailCustomLocalPart = types.StringNull()
        }
    } else if val, ok := item["incomingEmailCustomLocalPart"].(string); ok {
        data.IncomingEmailCustomLocalPart = types.StringValue(val)
    } else {
        data.IncomingEmailCustomLocalPart = types.StringNull()
    }
    if obj, ok := item["incomingEmailMonitorHeartbeatCheckedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringNull()
        }
    } else if arr, ok := item["incomingEmailMonitorHeartbeatCheckedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringNull()
        }
    } else if val, ok := item["incomingEmailMonitorHeartbeatCheckedAt"].(string); ok {
        data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringValue(val)
    } else {
        data.IncomingEmailMonitorHeartbeatCheckedAt = types.StringNull()
    }
    if obj, ok := item["incomingEmailMonitorLastEmailReceivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringNull()
        }
    } else if arr, ok := item["incomingEmailMonitorLastEmailReceivedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailMonitorLastEmailReceivedAt = types.StringNull()
        }
    } else if val, ok := item["incomingEmailMonitorLastEmailReceivedAt"].(string); ok {
        data.IncomingEmailMonitorLastEmailReceivedAt = types.StringValue(val)
    } else {
        data.IncomingEmailMonitorLastEmailReceivedAt = types.StringNull()
    }
    if obj, ok := item["incomingEmailMonitorRequest"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingEmailMonitorRequest = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingEmailMonitorRequest = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingEmailMonitorRequest = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingEmailMonitorRequest = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailMonitorRequest = types.StringNull()
        }
    } else if arr, ok := item["incomingEmailMonitorRequest"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingEmailMonitorRequest = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailMonitorRequest = types.StringNull()
        }
    } else if val, ok := item["incomingEmailMonitorRequest"].(string); ok {
        data.IncomingEmailMonitorRequest = types.StringValue(val)
    } else {
        data.IncomingEmailMonitorRequest = types.StringNull()
    }
    if obj, ok := item["incomingEmailSecretKey"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingEmailSecretKey = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingEmailSecretKey = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingEmailSecretKey = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingEmailSecretKey = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailSecretKey = types.StringNull()
        }
    } else if arr, ok := item["incomingEmailSecretKey"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingEmailSecretKey = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingEmailSecretKey = types.StringNull()
        }
    } else if val, ok := item["incomingEmailSecretKey"].(string); ok {
        data.IncomingEmailSecretKey = types.StringValue(val)
    } else {
        data.IncomingEmailSecretKey = types.StringNull()
    }
    if obj, ok := item["incomingMonitorRequest"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingMonitorRequest = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingMonitorRequest = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingMonitorRequest = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingMonitorRequest = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingMonitorRequest = types.StringNull()
        }
    } else if arr, ok := item["incomingMonitorRequest"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingMonitorRequest = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingMonitorRequest = types.StringNull()
        }
    } else if val, ok := item["incomingMonitorRequest"].(string); ok {
        data.IncomingMonitorRequest = types.StringValue(val)
    } else {
        data.IncomingMonitorRequest = types.StringNull()
    }
    if obj, ok := item["incomingRequestMonitorHeartbeatCheckedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringNull()
        }
    } else if arr, ok := item["incomingRequestMonitorHeartbeatCheckedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringNull()
        }
    } else if val, ok := item["incomingRequestMonitorHeartbeatCheckedAt"].(string); ok {
        data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringValue(val)
    } else {
        data.IncomingRequestMonitorHeartbeatCheckedAt = types.StringNull()
    }
    if obj, ok := item["incomingRequestSecretKey"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingRequestSecretKey = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingRequestSecretKey = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingRequestSecretKey = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingRequestSecretKey = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestSecretKey = types.StringNull()
        }
    } else if arr, ok := item["incomingRequestSecretKey"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingRequestSecretKey = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestSecretKey = types.StringNull()
        }
    } else if val, ok := item["incomingRequestSecretKey"].(string); ok {
        data.IncomingRequestSecretKey = types.StringValue(val)
    } else {
        data.IncomingRequestSecretKey = types.StringNull()
    }
    if obj, ok := item["incomingRequestWithSecretAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingRequestWithSecretAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingRequestWithSecretAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingRequestWithSecretAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingRequestWithSecretAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestWithSecretAt = types.StringNull()
        }
    } else if arr, ok := item["incomingRequestWithSecretAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingRequestWithSecretAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestWithSecretAt = types.StringNull()
        }
    } else if val, ok := item["incomingRequestWithSecretAt"].(string); ok {
        data.IncomingRequestWithSecretAt = types.StringValue(val)
    } else {
        data.IncomingRequestWithSecretAt = types.StringNull()
    }
    if obj, ok := item["incomingRequestWithoutSecretAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingRequestWithoutSecretAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingRequestWithoutSecretAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingRequestWithoutSecretAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingRequestWithoutSecretAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestWithoutSecretAt = types.StringNull()
        }
    } else if arr, ok := item["incomingRequestWithoutSecretAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingRequestWithoutSecretAt = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestWithoutSecretAt = types.StringNull()
        }
    } else if val, ok := item["incomingRequestWithoutSecretAt"].(string); ok {
        data.IncomingRequestWithoutSecretAt = types.StringValue(val)
    } else {
        data.IncomingRequestWithoutSecretAt = types.StringNull()
    }
    if obj, ok := item["incomingRequestWithoutSecretReason"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncomingRequestWithoutSecretReason = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncomingRequestWithoutSecretReason = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncomingRequestWithoutSecretReason = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncomingRequestWithoutSecretReason = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestWithoutSecretReason = types.StringNull()
        }
    } else if arr, ok := item["incomingRequestWithoutSecretReason"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncomingRequestWithoutSecretReason = types.StringValue(string(jsonBytes))
        } else {
            data.IncomingRequestWithoutSecretReason = types.StringNull()
        }
    } else if val, ok := item["incomingRequestWithoutSecretReason"].(string); ok {
        data.IncomingRequestWithoutSecretReason = types.StringValue(val)
    } else {
        data.IncomingRequestWithoutSecretReason = types.StringNull()
    }
    if val, ok := item["iotFleets"].([]interface{}); ok {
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
        data.IotFleets = types.SetValueMust(types.StringType, setItems)
    } else {
        data.IotFleets = types.SetNull(types.StringType)
    }
    if val, ok := item["isAllProbesDisconnectedFromThisMonitor"].(bool); ok {
        data.IsAllProbesDisconnectedFromThisMonitor = types.BoolValue(val)
    } else {
        data.IsAllProbesDisconnectedFromThisMonitor = types.BoolNull()
    }
    if val, ok := item["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    } else {
        data.IsArchived = types.BoolNull()
    }
    if val, ok := item["isNoProbeEnabledOnThisMonitor"].(bool); ok {
        data.IsNoProbeEnabledOnThisMonitor = types.BoolValue(val)
    } else {
        data.IsNoProbeEnabledOnThisMonitor = types.BoolNull()
    }
    if val, ok := item["isOwnerNotifiedOfResourceCreation"].(bool); ok {
        data.IsOwnerNotifiedOfResourceCreation = types.BoolValue(val)
    } else {
        data.IsOwnerNotifiedOfResourceCreation = types.BoolNull()
    }
    if val, ok := item["keepMonitoringDuringIncidents"].(bool); ok {
        data.KeepMonitoringDuringIncidents = types.BoolValue(val)
    } else {
        data.KeepMonitoringDuringIncidents = types.BoolNull()
    }
    if val, ok := item["keepResponseContent"].(bool); ok {
        data.KeepResponseContent = types.BoolValue(val)
    } else {
        data.KeepResponseContent = types.BoolNull()
    }
    if val, ok := item["kubernetesClusters"].([]interface{}); ok {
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
        data.KubernetesClusters = types.SetValueMust(types.StringType, setItems)
    } else {
        data.KubernetesClusters = types.SetNull(types.StringType)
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
    data.MinimumProbeAgreement = NumberFromAPI(data.MinimumProbeAgreement, item["minimumProbeAgreement"])
    if obj, ok := item["monitorSteps"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorSteps = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorSteps = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorSteps = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorSteps = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorSteps = types.StringNull()
        }
    } else if arr, ok := item["monitorSteps"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorSteps = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorSteps = types.StringNull()
        }
    } else if val, ok := item["monitorSteps"].(string); ok {
        data.MonitorSteps = types.StringValue(val)
    } else {
        data.MonitorSteps = types.StringNull()
    }
    if obj, ok := item["monitorTemplateId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorTemplateId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorTemplateId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorTemplateId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorTemplateId = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorTemplateId = types.StringNull()
        }
    } else if arr, ok := item["monitorTemplateId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorTemplateId = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorTemplateId = types.StringNull()
        }
    } else if val, ok := item["monitorTemplateId"].(string); ok {
        data.MonitorTemplateId = types.StringValue(val)
    } else {
        data.MonitorTemplateId = types.StringNull()
    }
    if obj, ok := item["monitorType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorType = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorType = types.StringNull()
        }
    } else if arr, ok := item["monitorType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorType = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorType = types.StringNull()
        }
    } else if val, ok := item["monitorType"].(string); ok {
        data.MonitorType = types.StringValue(val)
    } else {
        data.MonitorType = types.StringNull()
    }
    if obj, ok := item["monitoringInterval"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitoringInterval = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitoringInterval = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitoringInterval = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitoringInterval = types.StringValue(string(jsonBytes))
        } else {
            data.MonitoringInterval = types.StringNull()
        }
    } else if arr, ok := item["monitoringInterval"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitoringInterval = types.StringValue(string(jsonBytes))
        } else {
            data.MonitoringInterval = types.StringNull()
        }
    } else if val, ok := item["monitoringInterval"].(string); ok {
        data.MonitoringInterval = types.StringValue(val)
    } else {
        data.MonitoringInterval = types.StringNull()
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
    if obj, ok := item["networkAlertPolicyId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NetworkAlertPolicyId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NetworkAlertPolicyId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NetworkAlertPolicyId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NetworkAlertPolicyId = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkAlertPolicyId = types.StringNull()
        }
    } else if arr, ok := item["networkAlertPolicyId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NetworkAlertPolicyId = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkAlertPolicyId = types.StringNull()
        }
    } else if val, ok := item["networkAlertPolicyId"].(string); ok {
        data.NetworkAlertPolicyId = types.StringValue(val)
    } else {
        data.NetworkAlertPolicyId = types.StringNull()
    }
    if obj, ok := item["networkDeviceId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NetworkDeviceId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NetworkDeviceId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NetworkDeviceId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NetworkDeviceId = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkDeviceId = types.StringNull()
        }
    } else if arr, ok := item["networkDeviceId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NetworkDeviceId = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkDeviceId = types.StringNull()
        }
    } else if val, ok := item["networkDeviceId"].(string); ok {
        data.NetworkDeviceId = types.StringValue(val)
    } else {
        data.NetworkDeviceId = types.StringNull()
    }
    if obj, ok := item["networkDeviceTieSource"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NetworkDeviceTieSource = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NetworkDeviceTieSource = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NetworkDeviceTieSource = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NetworkDeviceTieSource = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkDeviceTieSource = types.StringNull()
        }
    } else if arr, ok := item["networkDeviceTieSource"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NetworkDeviceTieSource = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkDeviceTieSource = types.StringNull()
        }
    } else if val, ok := item["networkDeviceTieSource"].(string); ok {
        data.NetworkDeviceTieSource = types.StringValue(val)
    } else {
        data.NetworkDeviceTieSource = types.StringNull()
    }
    if obj, ok := item["noProbeCanCheckReason"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NoProbeCanCheckReason = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NoProbeCanCheckReason = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NoProbeCanCheckReason = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NoProbeCanCheckReason = types.StringValue(string(jsonBytes))
        } else {
            data.NoProbeCanCheckReason = types.StringNull()
        }
    } else if arr, ok := item["noProbeCanCheckReason"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NoProbeCanCheckReason = types.StringValue(string(jsonBytes))
        } else {
            data.NoProbeCanCheckReason = types.StringNull()
        }
    } else if val, ok := item["noProbeCanCheckReason"].(string); ok {
        data.NoProbeCanCheckReason = types.StringValue(val)
    } else {
        data.NoProbeCanCheckReason = types.StringNull()
    }
    if val, ok := item["openStackClouds"].([]interface{}); ok {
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
        data.OpenStackClouds = types.SetValueMust(types.StringType, setItems)
    } else {
        data.OpenStackClouds = types.SetNull(types.StringType)
    }
    if val, ok := item["podmanHosts"].([]interface{}); ok {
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
        data.PodmanHosts = types.SetValueMust(types.StringType, setItems)
    } else {
        data.PodmanHosts = types.SetNull(types.StringType)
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
    if val, ok := item["proxmoxClusters"].([]interface{}); ok {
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
        data.ProxmoxClusters = types.SetValueMust(types.StringType, setItems)
    } else {
        data.ProxmoxClusters = types.SetNull(types.StringType)
    }
    if obj, ok := item["releasedFromNetworkAlertPolicyId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReleasedFromNetworkAlertPolicyId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ReleasedFromNetworkAlertPolicyId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ReleasedFromNetworkAlertPolicyId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ReleasedFromNetworkAlertPolicyId = types.StringValue(string(jsonBytes))
        } else {
            data.ReleasedFromNetworkAlertPolicyId = types.StringNull()
        }
    } else if arr, ok := item["releasedFromNetworkAlertPolicyId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ReleasedFromNetworkAlertPolicyId = types.StringValue(string(jsonBytes))
        } else {
            data.ReleasedFromNetworkAlertPolicyId = types.StringNull()
        }
    } else if val, ok := item["releasedFromNetworkAlertPolicyId"].(string); ok {
        data.ReleasedFromNetworkAlertPolicyId = types.StringValue(val)
    } else {
        data.ReleasedFromNetworkAlertPolicyId = types.StringNull()
    }
    if obj, ok := item["serverMonitorRequestReceivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServerMonitorRequestReceivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServerMonitorRequestReceivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServerMonitorRequestReceivedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServerMonitorRequestReceivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ServerMonitorRequestReceivedAt = types.StringNull()
        }
    } else if arr, ok := item["serverMonitorRequestReceivedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServerMonitorRequestReceivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.ServerMonitorRequestReceivedAt = types.StringNull()
        }
    } else if val, ok := item["serverMonitorRequestReceivedAt"].(string); ok {
        data.ServerMonitorRequestReceivedAt = types.StringValue(val)
    } else {
        data.ServerMonitorRequestReceivedAt = types.StringNull()
    }
    if obj, ok := item["serverMonitorResponse"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServerMonitorResponse = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServerMonitorResponse = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServerMonitorResponse = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServerMonitorResponse = types.StringValue(string(jsonBytes))
        } else {
            data.ServerMonitorResponse = types.StringNull()
        }
    } else if arr, ok := item["serverMonitorResponse"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServerMonitorResponse = types.StringValue(string(jsonBytes))
        } else {
            data.ServerMonitorResponse = types.StringNull()
        }
    } else if val, ok := item["serverMonitorResponse"].(string); ok {
        data.ServerMonitorResponse = types.StringValue(val)
    } else {
        data.ServerMonitorResponse = types.StringNull()
    }
    if obj, ok := item["serverMonitorSecretKey"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServerMonitorSecretKey = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ServerMonitorSecretKey = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ServerMonitorSecretKey = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ServerMonitorSecretKey = types.StringValue(string(jsonBytes))
        } else {
            data.ServerMonitorSecretKey = types.StringNull()
        }
    } else if arr, ok := item["serverMonitorSecretKey"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ServerMonitorSecretKey = types.StringValue(string(jsonBytes))
        } else {
            data.ServerMonitorSecretKey = types.StringNull()
        }
    } else if val, ok := item["serverMonitorSecretKey"].(string); ok {
        data.ServerMonitorSecretKey = types.StringValue(val)
    } else {
        data.ServerMonitorSecretKey = types.StringNull()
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
    if obj, ok := item["siteId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SiteId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SiteId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SiteId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SiteId = types.StringValue(string(jsonBytes))
        } else {
            data.SiteId = types.StringNull()
        }
    } else if arr, ok := item["siteId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SiteId = types.StringValue(string(jsonBytes))
        } else {
            data.SiteId = types.StringNull()
        }
    } else if val, ok := item["siteId"].(string); ok {
        data.SiteId = types.StringValue(val)
    } else {
        data.SiteId = types.StringNull()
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
    if val, ok := item["storageArrays"].([]interface{}); ok {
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
        data.StorageArrays = types.SetValueMust(types.StringType, setItems)
    } else {
        data.StorageArrays = types.SetNull(types.StringType)
    }
    if val, ok := item["suppressAlertsWhenParentMonitorStatuses"].([]interface{}); ok {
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
        data.SuppressAlertsWhenParentMonitorStatuses = types.SetValueMust(types.StringType, setItems)
    } else {
        data.SuppressAlertsWhenParentMonitorStatuses = types.SetNull(types.StringType)
    }
    if obj, ok := item["telemetryMonitorLastMonitorAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryMonitorLastMonitorAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TelemetryMonitorLastMonitorAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TelemetryMonitorLastMonitorAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TelemetryMonitorLastMonitorAt = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryMonitorLastMonitorAt = types.StringNull()
        }
    } else if arr, ok := item["telemetryMonitorLastMonitorAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TelemetryMonitorLastMonitorAt = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryMonitorLastMonitorAt = types.StringNull()
        }
    } else if val, ok := item["telemetryMonitorLastMonitorAt"].(string); ok {
        data.TelemetryMonitorLastMonitorAt = types.StringValue(val)
    } else {
        data.TelemetryMonitorLastMonitorAt = types.StringNull()
    }
    if obj, ok := item["telemetryMonitorNextMonitorAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryMonitorNextMonitorAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TelemetryMonitorNextMonitorAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TelemetryMonitorNextMonitorAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TelemetryMonitorNextMonitorAt = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryMonitorNextMonitorAt = types.StringNull()
        }
    } else if arr, ok := item["telemetryMonitorNextMonitorAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TelemetryMonitorNextMonitorAt = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryMonitorNextMonitorAt = types.StringNull()
        }
    } else if val, ok := item["telemetryMonitorNextMonitorAt"].(string); ok {
        data.TelemetryMonitorNextMonitorAt = types.StringValue(val)
    } else {
        data.TelemetryMonitorNextMonitorAt = types.StringNull()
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
    if val, ok := item["vmwareVCenters"].([]interface{}); ok {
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
        data.VmwareVCenters = types.SetValueMust(types.StringType, setItems)
    } else {
        data.VmwareVCenters = types.SetNull(types.StringType)
    }
    if val, ok := item["xcpNgPools"].([]interface{}); ok {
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
        data.XcpNgPools = types.SetValueMust(types.StringType, setItems)
    } else {
        data.XcpNgPools = types.SetNull(types.StringType)
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
