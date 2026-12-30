package shard23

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
var _ datasource.DataSource = &NetworkDeviceDataSource{}

func NewNetworkDeviceDataSource() datasource.DataSource {
    return &NetworkDeviceDataSource{}
}

// NetworkDeviceDataSource defines the data source implementation.
type NetworkDeviceDataSource struct {
    client *Client
}

// NetworkDeviceDataSourceModel describes the data source data model.
type NetworkDeviceDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    ArchivedAt types.String `tfsdk:"archived_at"`
    ArchivedByUserId types.String `tfsdk:"archived_by_user_id"`
    AutoApplyVendorHealthTemplate types.Bool `tfsdk:"auto_apply_vendor_health_template"`
    CdpNeighbors types.String `tfsdk:"cdp_neighbors"`
    CollectEndpoints types.Bool `tfsdk:"collect_endpoints"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    CurrentMonitorStatusId types.String `tfsdk:"current_monitor_status_id"`
    Description types.String `tfsdk:"description"`
    DeviceModel types.String `tfsdk:"device_model"`
    DeviceRole types.String `tfsdk:"device_role"`
    DiscoveredDetails types.String `tfsdk:"discovered_details"`
    DiscoveredName types.String `tfsdk:"discovered_name"`
    DiscoveredNameSource types.String `tfsdk:"discovered_name_source"`
    DnsName types.String `tfsdk:"dns_name"`
    FirmwareVersion types.String `tfsdk:"firmware_version"`
    Hostname types.String `tfsdk:"hostname"`
    InterfacesDown types.Number `tfsdk:"interfaces_down"`
    InterfacesTotal types.Number `tfsdk:"interfaces_total"`
    InterfacesUp types.Number `tfsdk:"interfaces_up"`
    IsArchived types.Bool `tfsdk:"is_archived"`
    IsMacAddressLearned types.Bool `tfsdk:"is_mac_address_learned"`
    IsPollingEnabled types.Bool `tfsdk:"is_polling_enabled"`
    IsReachable types.Bool `tfsdk:"is_reachable"`
    IsSnmpReachable types.Bool `tfsdk:"is_snmp_reachable"`
    Labels types.Set `tfsdk:"labels"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    LastPollReceivedAt types.String `tfsdk:"last_poll_received_at"`
    LastPolledAt types.String `tfsdk:"last_polled_at"`
    LastRebootedAt types.String `tfsdk:"last_rebooted_at"`
    LastSeenAt types.String `tfsdk:"last_seen_at"`
    LastSnmpSeenAt types.String `tfsdk:"last_snmp_seen_at"`
    LastWalkLog types.String `tfsdk:"last_walk_log"`
    LldpNeighbors types.String `tfsdk:"lldp_neighbors"`
    MacAddress types.String `tfsdk:"mac_address"`
    Manufacturer types.String `tfsdk:"manufacturer"`
    MonitorId types.String `tfsdk:"monitor_id"`
    MonitoringMethod types.String `tfsdk:"monitoring_method"`
    Name types.String `tfsdk:"name"`
    NetworkDeviceRoleId types.String `tfsdk:"network_device_role_id"`
    NextPollAt types.String `tfsdk:"next_poll_at"`
    OidTemplateId types.String `tfsdk:"oid_template_id"`
    OtherAddresses types.String `tfsdk:"other_addresses"`
    PollingIntervalInMinutes types.Number `tfsdk:"polling_interval_in_minutes"`
    ProbeId types.String `tfsdk:"probe_id"`
    ProjectId types.String `tfsdk:"project_id"`
    RefreshRequestedAt types.String `tfsdk:"refresh_requested_at"`
    RuleAssignedName types.String `tfsdk:"rule_assigned_name"`
    SerialNumber types.String `tfsdk:"serial_number"`
    SiteId types.String `tfsdk:"site_id"`
    Slug types.String `tfsdk:"slug"`
    SnmpCommunityString types.String `tfsdk:"snmp_community_string"`
    SnmpCredentialProfileId types.String `tfsdk:"snmp_credential_profile_id"`
    SnmpEngineId types.String `tfsdk:"snmp_engine_id"`
    SnmpOids types.String `tfsdk:"snmp_oids"`
    SnmpPort types.Number `tfsdk:"snmp_port"`
    SnmpTableSnapshot types.String `tfsdk:"snmp_table_snapshot"`
    SnmpTables types.String `tfsdk:"snmp_tables"`
    SnmpV3Auth types.String `tfsdk:"snmp_v3_auth"`
    SnmpV3AuthKey types.String `tfsdk:"snmp_v3_auth_key"`
    SnmpV3AuthProtocol types.String `tfsdk:"snmp_v3_auth_protocol"`
    SnmpV3ContextName types.String `tfsdk:"snmp_v3_context_name"`
    SnmpV3PrivKey types.String `tfsdk:"snmp_v3_priv_key"`
    SnmpV3PrivProtocol types.String `tfsdk:"snmp_v3_priv_protocol"`
    SnmpV3SecurityLevel types.String `tfsdk:"snmp_v3_security_level"`
    SnmpV3Username types.String `tfsdk:"snmp_v3_username"`
    SnmpVersion types.String `tfsdk:"snmp_version"`
    SoftwareVersion types.String `tfsdk:"software_version"`
    SysContact types.String `tfsdk:"sys_contact"`
    SysDescr types.String `tfsdk:"sys_descr"`
    SysLocation types.String `tfsdk:"sys_location"`
    SysName types.String `tfsdk:"sys_name"`
    SysObjectId types.String `tfsdk:"sys_object_id"`
    TransceiverSnapshot types.String `tfsdk:"transceiver_snapshot"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    Vendor types.String `tfsdk:"vendor"`
    WalkInterfaces types.Bool `tfsdk:"walk_interfaces"`
}

func (d *NetworkDeviceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_network_device"
}

func (d *NetworkDeviceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Network Devices (routers, switches, firewalls) that are being monitored in this project via SNMP polling and traps. Look up an existing network device by `id`, or by any of its other arguments (`name`, `archived_by_user_id`, `auto_apply_vendor_health_template`, ...): each one set must match, and exactly one network device may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "archived_at": schema.StringAttribute{
                MarkdownDescription: "When was this network device archived?",
                Computed: true,
            },
            "archived_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "auto_apply_vendor_health_template": schema.BoolAttribute{
                MarkdownDescription: "When the device's vendor is fingerprinted from its SNMP sysObjectID and no Health OIDs are configured yet, apply the matching vendor health template automatically on the next poll. Off by default for hand-made devices — the vendor template banner stays the manual path; auto-imported devices enable it so the zero-touch pipeline ends with health metrics, not an empty OID list.",
                Optional: true,
                Computed: true,
            },
            "cdp_neighbors": schema.StringAttribute{
                MarkdownDescription: "CDP neighbors discovered on the last SNMP walk, complementing LLDP for the topology graph. Managed by the probe. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "collect_endpoints": schema.BoolAttribute{
                MarkdownDescription: "Also walk the device's ARP cache and bridge forwarding database on each poll to discover endpoints (laptops, printers, POS terminals) attached to it. Strictly opt-in: costs extra SNMP table walks per poll. Only meaningful when Walk Interfaces is on.",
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
            "current_monitor_status_id": schema.StringAttribute{
                MarkdownDescription: "Whats the current status ID of this network device? Stamped from the monitor that polls it. The ID of a `oneuptime_monitor_status`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_monitor_status"),
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description for this network device.",
                Optional: true,
                Computed: true,
            },
            "device_model": schema.StringAttribute{
                MarkdownDescription: "Hardware model from ENTITY-MIB (entPhysicalModelName). Managed by the probe.",
                Optional: true,
                Computed: true,
            },
            "device_role": schema.StringAttribute{
                MarkdownDescription: "Deprecated legacy device role key. Use the Network Device Role relation instead; this column exists only for the backfill migration and will be removed.",
                Optional: true,
                Computed: true,
            },
            "discovered_details": schema.StringAttribute{
                MarkdownDescription: "What discovery found out about this device and has not been saved on it: the SNMP system information and the reverse-DNS and NetBIOS names a discovery scan read at its address, the MAC address a walked router's ARP table gave it, and the IP address its probe resolved its DNS name to - each with how it was read, by which scan, device or probe, and when. Managed by the server; it never changes the device's own details. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "discovered_name": schema.StringAttribute{
                MarkdownDescription: "The name a discovery scan gave this device. While the device is still called exactly this, a later scan that finds a better name for it (its own name instead of its DNS name or IP address) renames it. Rename the device yourself and discovery never changes its name again.",
                Optional: true,
                Computed: true,
            },
            "discovered_name_source": schema.StringAttribute{
                MarkdownDescription: "Where the discovered name came from: system-name (the name the device reports over SNMP), netbios-name (the computer name a Windows or Samba host reports over NetBIOS), dns-name (its reverse-DNS record) or address (its IP address). Empty for devices discovery did not name.",
                Optional: true,
                Computed: true,
            },
            "dns_name": schema.StringAttribute{
                MarkdownDescription: "Fully qualified DNS name of this device, from its reverse-DNS (PTR) record when it was discovered, or its previous full name when its name was shortened to the hostname. Kept so the device can still be found, and matched by site-assignment hostname patterns, by the name DNS gives it.",
                Optional: true,
                Computed: true,
            },
            "firmware_version": schema.StringAttribute{
                MarkdownDescription: "Firmware revision from ENTITY-MIB (entPhysicalFirmwareRev). Managed by the probe.",
                Optional: true,
                Computed: true,
            },
            "hostname": schema.StringAttribute{
                MarkdownDescription: "IP address or hostname the probe polls; also matches SNMP trap sources.",
                Optional: true,
                Computed: true,
            },
            "interfaces_down": schema.NumberAttribute{
                MarkdownDescription: "Count of operationally down interfaces on this device, from the last SNMP walk that read them. NULL when nothing reads them.",
                Optional: true,
                Computed: true,
            },
            "interfaces_total": schema.NumberAttribute{
                MarkdownDescription: "Total count of interfaces on this device, from the last SNMP walk that read them. NULL when nothing reads them.",
                Optional: true,
                Computed: true,
            },
            "interfaces_up": schema.NumberAttribute{
                MarkdownDescription: "Count of operationally up interfaces on this device, from the last SNMP walk that read them. NULL when nothing reads them.",
                Optional: true,
                Computed: true,
            },
            "is_archived": schema.BoolAttribute{
                MarkdownDescription: "Is this network device archived? Archived network devices are hidden from lists but keep collecting telemetry.",
                Optional: true,
                Computed: true,
            },
            "is_mac_address_learned": schema.BoolAttribute{
                MarkdownDescription: "True when the MAC Address was filled in from a walked device's ARP table rather than typed. A learned MAC is corrected when a later walk binds the device's address to a different MAC; a typed one is never touched.",
                Optional: true,
                Computed: true,
            },
            "is_polling_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether the assigned probe polls this device on a schedule. Disable to pause polling without deleting the device: nothing checks it then, so it has no status and its site leaves it out until it is polled again.",
                Optional: true,
                Computed: true,
            },
            "is_reachable": schema.BoolAttribute{
                MarkdownDescription: "Whether the most recent poll reached this device, by ping or by an SNMP walk. NULL means that no poll has reported it yet, or that nobody polls it: its polling is disabled, or it has no probe. This — not the age of lastSeenAt — is what the device list, the topology graph and the site rollup read, so a device whose last poll succeeded is never shown as down just because the probe is behind schedule. Managed by the probe.",
                Optional: true,
                Computed: true,
            },
            "is_snmp_reachable": schema.BoolAttribute{
                MarkdownDescription: "Whether the most recent SNMP walk of this device succeeded. Separate from isReachable, which is the ping verdict: a device that answers ping but not SNMP is Up with a failing SNMP walk, which almost always means wrong credentials or SNMP disabled on the device. NULL means no walk was attempted — the device has no usable SNMP credentials (it is pinged only), no poll has reported it yet, or nobody polls it. Managed by the probe.",
                Optional: true,
                Computed: true,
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
            "last_poll_received_at": schema.StringAttribute{
                MarkdownDescription: "When OneUptime received the poll whose result this device shows (isReachable, isSnmpReachable, the interface counts, the SNMP table and transceiver snapshots). A poll received earlier never overwrites that result: a retried poll, or one that waited longer in the queue than the poll after it. Enabling polling sets it too, so that only polls after that count. Managed by OneUptime.",
                Computed: true,
            },
            "last_polled_at": schema.StringAttribute{
                MarkdownDescription: "When the assigned probe last ATTEMPTED an SNMP walk of this device, whether or not the device answered. Paired with lastSeenAt (which only moves on a successful walk) this is what separates \"the device did not answer\" from \"we have not asked recently\". Managed by the probe.",
                Computed: true,
            },
            "last_rebooted_at": schema.StringAttribute{
                MarkdownDescription: "Device boot time computed from sysUpTime on each walk. Managed by the probe.",
                Computed: true,
            },
            "last_seen_at": schema.StringAttribute{
                MarkdownDescription: "When SNMP data was last received from this device.",
                Computed: true,
            },
            "last_snmp_seen_at": schema.StringAttribute{
                MarkdownDescription: "When the last SUCCESSFUL SNMP walk of this device completed — the moment its interfaces, inventory and health OIDs were last refreshed. Only moves on a successful walk, so it stays honest while lastSeenAt keeps moving on ping alone. Managed by the probe.",
                Computed: true,
            },
            "last_walk_log": schema.StringAttribute{
                MarkdownDescription: "The previous poll's interface counters. Kept so interface rates (bandwidth, utilization, errors/sec) can be computed as counter deltas between polls, and stores nothing else - the rest of the walk response has no reader and this column is rewritten on every poll of every device. Managed by the server. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "lldp_neighbors": schema.StringAttribute{
                MarkdownDescription: "LLDP neighbors discovered on the last SNMP walk, used to build the network topology graph. Managed by the probe. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "mac_address": schema.StringAttribute{
                MarkdownDescription: "MAC address of this device. Lets the topology map find the switch port it is plugged into from the forwarding tables of walked switches, for a device that speaks neither LLDP nor CDP (one monitored by ping alone). Optional: a device whose hostname is an IP address that a walked router's ARP table resolves is matched by address, and the MAC learned that way is stored here.",
                Optional: true,
                Computed: true,
            },
            "manufacturer": schema.StringAttribute{
                MarkdownDescription: "Who made the device, as OneUptime shows it: the vendor saved on the device or read by its SNMP poll, or else the maker its SNMP identity, its network controller or the Discovered Devices list names. Worked out by the server from the device's details and kept up to date as they change; read-only.",
                Optional: true,
                Computed: true,
            },
            "monitor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the monitor that reports this device's health when its monitoring method is Monitor. The ID of a `oneuptime_monitor`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_monitor"),
            },
            "monitoring_method": schema.StringAttribute{
                MarkdownDescription: "How this device's health is established: SNMP (an assigned probe walks it on a schedule) or Monitor (no polling — the linked monitor's status is the device's status). Devices created before this existed are SNMP.",
                Optional: true,
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Friendly name for this network device.",
                Optional: true,
                Computed: true,
            },
            "network_device_role_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Network Device Role this device is assigned. The ID of a `oneuptime_network_device_role`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_network_device_role"),
            },
            "next_poll_at": schema.StringAttribute{
                MarkdownDescription: "When the assigned probe should next poll this device. Advanced by the claim cycle; a device created now is due immediately.",
                Computed: true,
            },
            "oid_template_id": schema.StringAttribute{
                MarkdownDescription: "ID of the OID Collection Template this device collects. The ID of a `oneuptime_oid_collection_template`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_oid_collection_template"),
            },
            "other_addresses": schema.StringAttribute{
                MarkdownDescription: "Other IP addresses this device sends traps, syslog and flow records from - a loopback or another interface - separated by commas. Records from its hostname always match; these match too.",
                Optional: true,
                Computed: true,
            },
            "polling_interval_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How often, in minutes, the assigned probe polls this device: at least 1. Empty: every 5 minutes.",
                Optional: true,
                Computed: true,
            },
            "probe_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Probe that polls this network device. The ID of a `oneuptime_probe`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_probe"),
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "refresh_requested_at": schema.StringAttribute{
                MarkdownDescription: "When someone last asked for this device to be read again now (Refresh). Its probe reads it within a minute. Managed by the server.",
                Computed: true,
            },
            "rule_assigned_name": schema.StringAttribute{
                MarkdownDescription: "The name a naming rule gave this device. While the device is still called exactly this, applying the naming rules again may rename it when the rules change. Rename the device yourself and the naming rules leave it alone unless you choose to rename it.",
                Optional: true,
                Computed: true,
            },
            "serial_number": schema.StringAttribute{
                MarkdownDescription: "Chassis serial number from ENTITY-MIB (entPhysicalSerialNum). Managed by the probe.",
                Optional: true,
                Computed: true,
            },
            "site_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Network Site this network device belongs to. The ID of a `oneuptime_network_site`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_network_site"),
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "snmp_community_string": schema.StringAttribute{
                MarkdownDescription: "Community string used for SNMP v1/v2c polling. Kept encrypted at rest.",
                Computed: true,
                Sensitive: true,
            },
            "snmp_credential_profile_id": schema.StringAttribute{
                MarkdownDescription: "ID of the SNMP Credential Profile this device is walked with. The ID of a `oneuptime_snmp_credential_profile`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_snmp_credential_profile"),
            },
            "snmp_engine_id": schema.StringAttribute{
                MarkdownDescription: "The SNMP engine ID the device's agent answered with when it was last polled over SNMPv3, as hex. Tells apart devices that send SNMPv3 traps from one address. Set by OneUptime.",
                Optional: true,
                Computed: true,
            },
            "snmp_oids": schema.StringAttribute{
                MarkdownDescription: "SNMP OIDs collected on each poll for this device ALONE, on top of whatever its OID Collection Template collects. Values are recorded as metrics and can be alerted on through monitor criteria. If several devices need the same OID, put it on a template instead. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "snmp_port": schema.NumberAttribute{
                MarkdownDescription: "UDP port the device's SNMP agent listens on, whichever credentials it is read with. A device left at 161 is read on the port of the SNMP credential profile its credentials come from, and on 161 without one.",
                Optional: true,
                Computed: true,
            },
            "snmp_table_snapshot": schema.StringAttribute{
                MarkdownDescription: "The rows of every SNMP table collected on the last successful walk - tunnels, radios, neighbours and so on - with their values. Managed by the probe. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "snmp_tables": schema.StringAttribute{
                MarkdownDescription: "SNMP tables walked on each poll for this device alone, on top of its OID Collection Template's tables. A table with the same key as a template table replaces it on this device. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "snmp_v3_auth": schema.StringAttribute{
                MarkdownDescription: "Deprecated: SNMP v3 auth is now stored in the snmpV3* columns below. Retained for reading legacy devices. Its authKey and privKey are kept encrypted at rest. A JSON value: read it with `jsondecode()`.",
                Computed: true,
                Sensitive: true,
            },
            "snmp_v3_auth_key": schema.StringAttribute{
                MarkdownDescription: "SNMP v3 authentication passphrase. Kept encrypted at rest.",
                Computed: true,
                Sensitive: true,
            },
            "snmp_v3_auth_protocol": schema.StringAttribute{
                MarkdownDescription: "SNMP v3 authentication protocol: MD5, SHA, SHA256, or SHA512.",
                Optional: true,
                Computed: true,
            },
            "snmp_v3_context_name": schema.StringAttribute{
                MarkdownDescription: "SNMPv3 context the device is polled in, such as VF:128 for a Brocade logical switch. Empty for the agent's default context.",
                Optional: true,
                Computed: true,
            },
            "snmp_v3_priv_key": schema.StringAttribute{
                MarkdownDescription: "SNMP v3 privacy (encryption) passphrase. Kept encrypted at rest.",
                Computed: true,
                Sensitive: true,
            },
            "snmp_v3_priv_protocol": schema.StringAttribute{
                MarkdownDescription: "SNMP v3 privacy (encryption) protocol: DES, AES, or AES256.",
                Optional: true,
                Computed: true,
            },
            "snmp_v3_security_level": schema.StringAttribute{
                MarkdownDescription: "SNMP v3 security level: noAuthNoPriv, authNoPriv, or authPriv.",
                Optional: true,
                Computed: true,
            },
            "snmp_v3_username": schema.StringAttribute{
                MarkdownDescription: "Security name (username) used for SNMP v3 polling.",
                Optional: true,
                Computed: true,
            },
            "snmp_version": schema.StringAttribute{
                MarkdownDescription: "SNMP version to use when polling this device (V1, V2c, V3).",
                Optional: true,
                Computed: true,
            },
            "software_version": schema.StringAttribute{
                MarkdownDescription: "Operating system / software revision from ENTITY-MIB (entPhysicalSoftwareRev). Managed by the probe.",
                Optional: true,
                Computed: true,
            },
            "sys_contact": schema.StringAttribute{
                MarkdownDescription: "System contact (sysContact) enriched from SNMP walks of this device.",
                Optional: true,
                Computed: true,
            },
            "sys_descr": schema.StringAttribute{
                MarkdownDescription: "System description (sysDescr) enriched from SNMP walks of this device.",
                Optional: true,
                Computed: true,
            },
            "sys_location": schema.StringAttribute{
                MarkdownDescription: "System location (sysLocation) enriched from SNMP walks of this device.",
                Optional: true,
                Computed: true,
            },
            "sys_name": schema.StringAttribute{
                MarkdownDescription: "System name (sysName) enriched from SNMP walks of this device.",
                Optional: true,
                Computed: true,
            },
            "sys_object_id": schema.StringAttribute{
                MarkdownDescription: "sysObjectID — the vendor's registered OID for this device model, enriched from SNMP walks. Used to fingerprint the vendor and suggest an OID template.",
                Optional: true,
                Computed: true,
            },
            "transceiver_snapshot": schema.StringAttribute{
                MarkdownDescription: "The transceivers (SFP, SFP+, QSFP and similar optics) in this device's ports: who made each one, its temperature, supply voltage, bias current and transmit and receive power against the device's own warning and alarm thresholds, its health, whether it is still detected, and a month of daily received power averages. Managed by the probe. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "vendor": schema.StringAttribute{
                MarkdownDescription: "Hardware vendor, from ENTITY-MIB or derived from sysObjectID. Managed by the probe.",
                Optional: true,
                Computed: true,
            },
            "walk_interfaces": schema.BoolAttribute{
                MarkdownDescription: "Walk the IF-MIB interface tables on each poll to inventory interfaces, bandwidth, and errors. Also collects LLDP/CDP neighbors for the topology graph. The interface counts are empty while it is disabled.",
                Optional: true,
                Computed: true,
            },
        },
    }
}

func (d *NetworkDeviceDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *NetworkDeviceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data NetworkDeviceDataSourceModel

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
    if !data.AutoApplyVendorHealthTemplate.IsNull() && !data.AutoApplyVendorHealthTemplate.IsUnknown() {
        filters["autoApplyVendorHealthTemplate"] = data.AutoApplyVendorHealthTemplate.ValueBool()
        filterNames = append(filterNames, "auto_apply_vendor_health_template = "+fmt.Sprintf("%t", data.AutoApplyVendorHealthTemplate.ValueBool()))
    }
    if !data.CollectEndpoints.IsNull() && !data.CollectEndpoints.IsUnknown() {
        filters["collectEndpoints"] = data.CollectEndpoints.ValueBool()
        filterNames = append(filterNames, "collect_endpoints = "+fmt.Sprintf("%t", data.CollectEndpoints.ValueBool()))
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
    if !data.CurrentMonitorStatusId.IsNull() && !data.CurrentMonitorStatusId.IsUnknown() {
        filters["currentMonitorStatusId"] = data.CurrentMonitorStatusId.ValueString()
        filterNames = append(filterNames, "current_monitor_status_id = "+fmt.Sprintf("%q", data.CurrentMonitorStatusId.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.DeviceModel.IsNull() && !data.DeviceModel.IsUnknown() {
        filters["deviceModel"] = data.DeviceModel.ValueString()
        filterNames = append(filterNames, "device_model = "+fmt.Sprintf("%q", data.DeviceModel.ValueString()))
    }
    if !data.DeviceRole.IsNull() && !data.DeviceRole.IsUnknown() {
        filters["deviceRole"] = data.DeviceRole.ValueString()
        filterNames = append(filterNames, "device_role = "+fmt.Sprintf("%q", data.DeviceRole.ValueString()))
    }
    if !data.DiscoveredName.IsNull() && !data.DiscoveredName.IsUnknown() {
        filters["discoveredName"] = data.DiscoveredName.ValueString()
        filterNames = append(filterNames, "discovered_name = "+fmt.Sprintf("%q", data.DiscoveredName.ValueString()))
    }
    if !data.DiscoveredNameSource.IsNull() && !data.DiscoveredNameSource.IsUnknown() {
        filters["discoveredNameSource"] = data.DiscoveredNameSource.ValueString()
        filterNames = append(filterNames, "discovered_name_source = "+fmt.Sprintf("%q", data.DiscoveredNameSource.ValueString()))
    }
    if !data.DnsName.IsNull() && !data.DnsName.IsUnknown() {
        filters["dnsName"] = data.DnsName.ValueString()
        filterNames = append(filterNames, "dns_name = "+fmt.Sprintf("%q", data.DnsName.ValueString()))
    }
    if !data.FirmwareVersion.IsNull() && !data.FirmwareVersion.IsUnknown() {
        filters["firmwareVersion"] = data.FirmwareVersion.ValueString()
        filterNames = append(filterNames, "firmware_version = "+fmt.Sprintf("%q", data.FirmwareVersion.ValueString()))
    }
    if !data.Hostname.IsNull() && !data.Hostname.IsUnknown() {
        filters["hostname"] = data.Hostname.ValueString()
        filterNames = append(filterNames, "hostname = "+fmt.Sprintf("%q", data.Hostname.ValueString()))
    }
    if !data.InterfacesDown.IsNull() && !data.InterfacesDown.IsUnknown() {
        filters["interfacesDown"] = LookupNumber(data.InterfacesDown)
        filterNames = append(filterNames, "interfaces_down = "+data.InterfacesDown.ValueBigFloat().String())
    }
    if !data.InterfacesTotal.IsNull() && !data.InterfacesTotal.IsUnknown() {
        filters["interfacesTotal"] = LookupNumber(data.InterfacesTotal)
        filterNames = append(filterNames, "interfaces_total = "+data.InterfacesTotal.ValueBigFloat().String())
    }
    if !data.InterfacesUp.IsNull() && !data.InterfacesUp.IsUnknown() {
        filters["interfacesUp"] = LookupNumber(data.InterfacesUp)
        filterNames = append(filterNames, "interfaces_up = "+data.InterfacesUp.ValueBigFloat().String())
    }
    if !data.IsArchived.IsNull() && !data.IsArchived.IsUnknown() {
        filters["isArchived"] = data.IsArchived.ValueBool()
        filterNames = append(filterNames, "is_archived = "+fmt.Sprintf("%t", data.IsArchived.ValueBool()))
    }
    if !data.IsMacAddressLearned.IsNull() && !data.IsMacAddressLearned.IsUnknown() {
        filters["isMacAddressLearned"] = data.IsMacAddressLearned.ValueBool()
        filterNames = append(filterNames, "is_mac_address_learned = "+fmt.Sprintf("%t", data.IsMacAddressLearned.ValueBool()))
    }
    if !data.IsPollingEnabled.IsNull() && !data.IsPollingEnabled.IsUnknown() {
        filters["isPollingEnabled"] = data.IsPollingEnabled.ValueBool()
        filterNames = append(filterNames, "is_polling_enabled = "+fmt.Sprintf("%t", data.IsPollingEnabled.ValueBool()))
    }
    if !data.IsReachable.IsNull() && !data.IsReachable.IsUnknown() {
        filters["isReachable"] = data.IsReachable.ValueBool()
        filterNames = append(filterNames, "is_reachable = "+fmt.Sprintf("%t", data.IsReachable.ValueBool()))
    }
    if !data.IsSnmpReachable.IsNull() && !data.IsSnmpReachable.IsUnknown() {
        filters["isSnmpReachable"] = data.IsSnmpReachable.ValueBool()
        filterNames = append(filterNames, "is_snmp_reachable = "+fmt.Sprintf("%t", data.IsSnmpReachable.ValueBool()))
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
    if !data.MacAddress.IsNull() && !data.MacAddress.IsUnknown() {
        filters["macAddress"] = data.MacAddress.ValueString()
        filterNames = append(filterNames, "mac_address = "+fmt.Sprintf("%q", data.MacAddress.ValueString()))
    }
    if !data.Manufacturer.IsNull() && !data.Manufacturer.IsUnknown() {
        filters["manufacturer"] = data.Manufacturer.ValueString()
        filterNames = append(filterNames, "manufacturer = "+fmt.Sprintf("%q", data.Manufacturer.ValueString()))
    }
    if !data.MonitorId.IsNull() && !data.MonitorId.IsUnknown() {
        filters["monitorId"] = data.MonitorId.ValueString()
        filterNames = append(filterNames, "monitor_id = "+fmt.Sprintf("%q", data.MonitorId.ValueString()))
    }
    if !data.MonitoringMethod.IsNull() && !data.MonitoringMethod.IsUnknown() {
        filters["monitoringMethod"] = data.MonitoringMethod.ValueString()
        filterNames = append(filterNames, "monitoring_method = "+fmt.Sprintf("%q", data.MonitoringMethod.ValueString()))
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.NetworkDeviceRoleId.IsNull() && !data.NetworkDeviceRoleId.IsUnknown() {
        filters["networkDeviceRoleId"] = data.NetworkDeviceRoleId.ValueString()
        filterNames = append(filterNames, "network_device_role_id = "+fmt.Sprintf("%q", data.NetworkDeviceRoleId.ValueString()))
    }
    if !data.OidTemplateId.IsNull() && !data.OidTemplateId.IsUnknown() {
        filters["oidTemplateId"] = data.OidTemplateId.ValueString()
        filterNames = append(filterNames, "oid_template_id = "+fmt.Sprintf("%q", data.OidTemplateId.ValueString()))
    }
    if !data.OtherAddresses.IsNull() && !data.OtherAddresses.IsUnknown() {
        filters["otherAddresses"] = data.OtherAddresses.ValueString()
        filterNames = append(filterNames, "other_addresses = "+fmt.Sprintf("%q", data.OtherAddresses.ValueString()))
    }
    if !data.PollingIntervalInMinutes.IsNull() && !data.PollingIntervalInMinutes.IsUnknown() {
        filters["pollingIntervalInMinutes"] = LookupNumber(data.PollingIntervalInMinutes)
        filterNames = append(filterNames, "polling_interval_in_minutes = "+data.PollingIntervalInMinutes.ValueBigFloat().String())
    }
    if !data.ProbeId.IsNull() && !data.ProbeId.IsUnknown() {
        filters["probeId"] = data.ProbeId.ValueString()
        filterNames = append(filterNames, "probe_id = "+fmt.Sprintf("%q", data.ProbeId.ValueString()))
    }
    if !data.RuleAssignedName.IsNull() && !data.RuleAssignedName.IsUnknown() {
        filters["ruleAssignedName"] = data.RuleAssignedName.ValueString()
        filterNames = append(filterNames, "rule_assigned_name = "+fmt.Sprintf("%q", data.RuleAssignedName.ValueString()))
    }
    if !data.SerialNumber.IsNull() && !data.SerialNumber.IsUnknown() {
        filters["serialNumber"] = data.SerialNumber.ValueString()
        filterNames = append(filterNames, "serial_number = "+fmt.Sprintf("%q", data.SerialNumber.ValueString()))
    }
    if !data.SiteId.IsNull() && !data.SiteId.IsUnknown() {
        filters["siteId"] = data.SiteId.ValueString()
        filterNames = append(filterNames, "site_id = "+fmt.Sprintf("%q", data.SiteId.ValueString()))
    }
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }
    if !data.SnmpCredentialProfileId.IsNull() && !data.SnmpCredentialProfileId.IsUnknown() {
        filters["snmpCredentialProfileId"] = data.SnmpCredentialProfileId.ValueString()
        filterNames = append(filterNames, "snmp_credential_profile_id = "+fmt.Sprintf("%q", data.SnmpCredentialProfileId.ValueString()))
    }
    if !data.SnmpEngineId.IsNull() && !data.SnmpEngineId.IsUnknown() {
        filters["snmpEngineId"] = data.SnmpEngineId.ValueString()
        filterNames = append(filterNames, "snmp_engine_id = "+fmt.Sprintf("%q", data.SnmpEngineId.ValueString()))
    }
    if !data.SnmpPort.IsNull() && !data.SnmpPort.IsUnknown() {
        filters["snmpPort"] = LookupNumber(data.SnmpPort)
        filterNames = append(filterNames, "snmp_port = "+data.SnmpPort.ValueBigFloat().String())
    }
    if !data.SnmpV3AuthProtocol.IsNull() && !data.SnmpV3AuthProtocol.IsUnknown() {
        filters["snmpV3AuthProtocol"] = data.SnmpV3AuthProtocol.ValueString()
        filterNames = append(filterNames, "snmp_v3_auth_protocol = "+fmt.Sprintf("%q", data.SnmpV3AuthProtocol.ValueString()))
    }
    if !data.SnmpV3ContextName.IsNull() && !data.SnmpV3ContextName.IsUnknown() {
        filters["snmpV3ContextName"] = data.SnmpV3ContextName.ValueString()
        filterNames = append(filterNames, "snmp_v3_context_name = "+fmt.Sprintf("%q", data.SnmpV3ContextName.ValueString()))
    }
    if !data.SnmpV3PrivProtocol.IsNull() && !data.SnmpV3PrivProtocol.IsUnknown() {
        filters["snmpV3PrivProtocol"] = data.SnmpV3PrivProtocol.ValueString()
        filterNames = append(filterNames, "snmp_v3_priv_protocol = "+fmt.Sprintf("%q", data.SnmpV3PrivProtocol.ValueString()))
    }
    if !data.SnmpV3SecurityLevel.IsNull() && !data.SnmpV3SecurityLevel.IsUnknown() {
        filters["snmpV3SecurityLevel"] = data.SnmpV3SecurityLevel.ValueString()
        filterNames = append(filterNames, "snmp_v3_security_level = "+fmt.Sprintf("%q", data.SnmpV3SecurityLevel.ValueString()))
    }
    if !data.SnmpV3Username.IsNull() && !data.SnmpV3Username.IsUnknown() {
        filters["snmpV3Username"] = data.SnmpV3Username.ValueString()
        filterNames = append(filterNames, "snmp_v3_username = "+fmt.Sprintf("%q", data.SnmpV3Username.ValueString()))
    }
    if !data.SnmpVersion.IsNull() && !data.SnmpVersion.IsUnknown() {
        filters["snmpVersion"] = data.SnmpVersion.ValueString()
        filterNames = append(filterNames, "snmp_version = "+fmt.Sprintf("%q", data.SnmpVersion.ValueString()))
    }
    if !data.SoftwareVersion.IsNull() && !data.SoftwareVersion.IsUnknown() {
        filters["softwareVersion"] = data.SoftwareVersion.ValueString()
        filterNames = append(filterNames, "software_version = "+fmt.Sprintf("%q", data.SoftwareVersion.ValueString()))
    }
    if !data.SysContact.IsNull() && !data.SysContact.IsUnknown() {
        filters["sysContact"] = data.SysContact.ValueString()
        filterNames = append(filterNames, "sys_contact = "+fmt.Sprintf("%q", data.SysContact.ValueString()))
    }
    if !data.SysDescr.IsNull() && !data.SysDescr.IsUnknown() {
        filters["sysDescr"] = data.SysDescr.ValueString()
        filterNames = append(filterNames, "sys_descr = "+fmt.Sprintf("%q", data.SysDescr.ValueString()))
    }
    if !data.SysLocation.IsNull() && !data.SysLocation.IsUnknown() {
        filters["sysLocation"] = data.SysLocation.ValueString()
        filterNames = append(filterNames, "sys_location = "+fmt.Sprintf("%q", data.SysLocation.ValueString()))
    }
    if !data.SysName.IsNull() && !data.SysName.IsUnknown() {
        filters["sysName"] = data.SysName.ValueString()
        filterNames = append(filterNames, "sys_name = "+fmt.Sprintf("%q", data.SysName.ValueString()))
    }
    if !data.SysObjectId.IsNull() && !data.SysObjectId.IsUnknown() {
        filters["sysObjectId"] = data.SysObjectId.ValueString()
        filterNames = append(filterNames, "sys_object_id = "+fmt.Sprintf("%q", data.SysObjectId.ValueString()))
    }
    if !data.Vendor.IsNull() && !data.Vendor.IsUnknown() {
        filters["vendor"] = data.Vendor.ValueString()
        filterNames = append(filterNames, "vendor = "+fmt.Sprintf("%q", data.Vendor.ValueString()))
    }
    if !data.WalkInterfaces.IsNull() && !data.WalkInterfaces.IsUnknown() {
        filters["walkInterfaces"] = data.WalkInterfaces.ValueBool()
        filterNames = append(filterNames, "walk_interfaces = "+fmt.Sprintf("%t", data.WalkInterfaces.ValueBool()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the network device up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the network device up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "archivedAt": true,
        "archivedByUserId": true,
        "autoApplyVendorHealthTemplate": true,
        "cdpNeighbors": true,
        "collectEndpoints": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "currentMonitorStatusId": true,
        "description": true,
        "deviceModel": true,
        "deviceRole": true,
        "discoveredDetails": true,
        "discoveredName": true,
        "discoveredNameSource": true,
        "dnsName": true,
        "firmwareVersion": true,
        "hostname": true,
        "interfacesDown": true,
        "interfacesTotal": true,
        "interfacesUp": true,
        "isArchived": true,
        "isMacAddressLearned": true,
        "isPollingEnabled": true,
        "isReachable": true,
        "isSnmpReachable": true,
        "labels": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "lastPollReceivedAt": true,
        "lastPolledAt": true,
        "lastRebootedAt": true,
        "lastSeenAt": true,
        "lastSnmpSeenAt": true,
        "lastWalkLog": true,
        "lldpNeighbors": true,
        "macAddress": true,
        "manufacturer": true,
        "monitorId": true,
        "monitoringMethod": true,
        "name": true,
        "networkDeviceRoleId": true,
        "nextPollAt": true,
        "oidTemplateId": true,
        "otherAddresses": true,
        "pollingIntervalInMinutes": true,
        "probeId": true,
        "projectId": true,
        "refreshRequestedAt": true,
        "ruleAssignedName": true,
        "serialNumber": true,
        "siteId": true,
        "slug": true,
        "snmpCommunityString": true,
        "snmpCredentialProfileId": true,
        "snmpEngineId": true,
        "snmpOids": true,
        "snmpPort": true,
        "snmpTableSnapshot": true,
        "snmpTables": true,
        "snmpV3Auth": true,
        "snmpV3AuthKey": true,
        "snmpV3AuthProtocol": true,
        "snmpV3ContextName": true,
        "snmpV3PrivKey": true,
        "snmpV3PrivProtocol": true,
        "snmpV3SecurityLevel": true,
        "snmpV3Username": true,
        "snmpVersion": true,
        "softwareVersion": true,
        "sysContact": true,
        "sysDescr": true,
        "sysLocation": true,
        "sysName": true,
        "sysObjectId": true,
        "transceiverSnapshot": true,
        "updatedAt": true,
        "vendor": true,
        "walkInterfaces": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/network-device/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read network_device, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No network device found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read network_device: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/network-device/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list network_device, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list network_device: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No network device matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one network device matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for network_device.")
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
    if val, ok := item["autoApplyVendorHealthTemplate"].(bool); ok {
        data.AutoApplyVendorHealthTemplate = types.BoolValue(val)
    } else {
        data.AutoApplyVendorHealthTemplate = types.BoolNull()
    }
    if obj, ok := item["cdpNeighbors"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CdpNeighbors = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CdpNeighbors = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CdpNeighbors = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CdpNeighbors = types.StringValue(string(jsonBytes))
        } else {
            data.CdpNeighbors = types.StringNull()
        }
    } else if arr, ok := item["cdpNeighbors"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CdpNeighbors = types.StringValue(string(jsonBytes))
        } else {
            data.CdpNeighbors = types.StringNull()
        }
    } else if val, ok := item["cdpNeighbors"].(string); ok {
        data.CdpNeighbors = types.StringValue(val)
    } else {
        data.CdpNeighbors = types.StringNull()
    }
    if val, ok := item["collectEndpoints"].(bool); ok {
        data.CollectEndpoints = types.BoolValue(val)
    } else {
        data.CollectEndpoints = types.BoolNull()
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
    if obj, ok := item["deviceModel"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeviceModel = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeviceModel = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeviceModel = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeviceModel = types.StringValue(string(jsonBytes))
        } else {
            data.DeviceModel = types.StringNull()
        }
    } else if arr, ok := item["deviceModel"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeviceModel = types.StringValue(string(jsonBytes))
        } else {
            data.DeviceModel = types.StringNull()
        }
    } else if val, ok := item["deviceModel"].(string); ok {
        data.DeviceModel = types.StringValue(val)
    } else {
        data.DeviceModel = types.StringNull()
    }
    if obj, ok := item["deviceRole"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeviceRole = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeviceRole = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeviceRole = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeviceRole = types.StringValue(string(jsonBytes))
        } else {
            data.DeviceRole = types.StringNull()
        }
    } else if arr, ok := item["deviceRole"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeviceRole = types.StringValue(string(jsonBytes))
        } else {
            data.DeviceRole = types.StringNull()
        }
    } else if val, ok := item["deviceRole"].(string); ok {
        data.DeviceRole = types.StringValue(val)
    } else {
        data.DeviceRole = types.StringNull()
    }
    if obj, ok := item["discoveredDetails"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DiscoveredDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DiscoveredDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DiscoveredDetails = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DiscoveredDetails = types.StringValue(string(jsonBytes))
        } else {
            data.DiscoveredDetails = types.StringNull()
        }
    } else if arr, ok := item["discoveredDetails"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DiscoveredDetails = types.StringValue(string(jsonBytes))
        } else {
            data.DiscoveredDetails = types.StringNull()
        }
    } else if val, ok := item["discoveredDetails"].(string); ok {
        data.DiscoveredDetails = types.StringValue(val)
    } else {
        data.DiscoveredDetails = types.StringNull()
    }
    if obj, ok := item["discoveredName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DiscoveredName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DiscoveredName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DiscoveredName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DiscoveredName = types.StringValue(string(jsonBytes))
        } else {
            data.DiscoveredName = types.StringNull()
        }
    } else if arr, ok := item["discoveredName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DiscoveredName = types.StringValue(string(jsonBytes))
        } else {
            data.DiscoveredName = types.StringNull()
        }
    } else if val, ok := item["discoveredName"].(string); ok {
        data.DiscoveredName = types.StringValue(val)
    } else {
        data.DiscoveredName = types.StringNull()
    }
    if obj, ok := item["discoveredNameSource"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DiscoveredNameSource = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DiscoveredNameSource = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DiscoveredNameSource = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DiscoveredNameSource = types.StringValue(string(jsonBytes))
        } else {
            data.DiscoveredNameSource = types.StringNull()
        }
    } else if arr, ok := item["discoveredNameSource"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DiscoveredNameSource = types.StringValue(string(jsonBytes))
        } else {
            data.DiscoveredNameSource = types.StringNull()
        }
    } else if val, ok := item["discoveredNameSource"].(string); ok {
        data.DiscoveredNameSource = types.StringValue(val)
    } else {
        data.DiscoveredNameSource = types.StringNull()
    }
    if obj, ok := item["dnsName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DnsName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DnsName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DnsName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DnsName = types.StringValue(string(jsonBytes))
        } else {
            data.DnsName = types.StringNull()
        }
    } else if arr, ok := item["dnsName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DnsName = types.StringValue(string(jsonBytes))
        } else {
            data.DnsName = types.StringNull()
        }
    } else if val, ok := item["dnsName"].(string); ok {
        data.DnsName = types.StringValue(val)
    } else {
        data.DnsName = types.StringNull()
    }
    if obj, ok := item["firmwareVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FirmwareVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FirmwareVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FirmwareVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FirmwareVersion = types.StringValue(string(jsonBytes))
        } else {
            data.FirmwareVersion = types.StringNull()
        }
    } else if arr, ok := item["firmwareVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FirmwareVersion = types.StringValue(string(jsonBytes))
        } else {
            data.FirmwareVersion = types.StringNull()
        }
    } else if val, ok := item["firmwareVersion"].(string); ok {
        data.FirmwareVersion = types.StringValue(val)
    } else {
        data.FirmwareVersion = types.StringNull()
    }
    if obj, ok := item["hostname"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Hostname = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Hostname = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Hostname = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Hostname = types.StringValue(string(jsonBytes))
        } else {
            data.Hostname = types.StringNull()
        }
    } else if arr, ok := item["hostname"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Hostname = types.StringValue(string(jsonBytes))
        } else {
            data.Hostname = types.StringNull()
        }
    } else if val, ok := item["hostname"].(string); ok {
        data.Hostname = types.StringValue(val)
    } else {
        data.Hostname = types.StringNull()
    }
    data.InterfacesDown = NumberFromAPI(data.InterfacesDown, item["interfacesDown"])
    data.InterfacesTotal = NumberFromAPI(data.InterfacesTotal, item["interfacesTotal"])
    data.InterfacesUp = NumberFromAPI(data.InterfacesUp, item["interfacesUp"])
    if val, ok := item["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    } else {
        data.IsArchived = types.BoolNull()
    }
    if val, ok := item["isMacAddressLearned"].(bool); ok {
        data.IsMacAddressLearned = types.BoolValue(val)
    } else {
        data.IsMacAddressLearned = types.BoolNull()
    }
    if val, ok := item["isPollingEnabled"].(bool); ok {
        data.IsPollingEnabled = types.BoolValue(val)
    } else {
        data.IsPollingEnabled = types.BoolNull()
    }
    if val, ok := item["isReachable"].(bool); ok {
        data.IsReachable = types.BoolValue(val)
    } else {
        data.IsReachable = types.BoolNull()
    }
    if val, ok := item["isSnmpReachable"].(bool); ok {
        data.IsSnmpReachable = types.BoolValue(val)
    } else {
        data.IsSnmpReachable = types.BoolNull()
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
    if obj, ok := item["lastPollReceivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastPollReceivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastPollReceivedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastPollReceivedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastPollReceivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastPollReceivedAt = types.StringNull()
        }
    } else if arr, ok := item["lastPollReceivedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastPollReceivedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastPollReceivedAt = types.StringNull()
        }
    } else if val, ok := item["lastPollReceivedAt"].(string); ok {
        data.LastPollReceivedAt = types.StringValue(val)
    } else {
        data.LastPollReceivedAt = types.StringNull()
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
    if obj, ok := item["lastRebootedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastRebootedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastRebootedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastRebootedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastRebootedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastRebootedAt = types.StringNull()
        }
    } else if arr, ok := item["lastRebootedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastRebootedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastRebootedAt = types.StringNull()
        }
    } else if val, ok := item["lastRebootedAt"].(string); ok {
        data.LastRebootedAt = types.StringValue(val)
    } else {
        data.LastRebootedAt = types.StringNull()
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
    if obj, ok := item["lastSnmpSeenAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastSnmpSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastSnmpSeenAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastSnmpSeenAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastSnmpSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSnmpSeenAt = types.StringNull()
        }
    } else if arr, ok := item["lastSnmpSeenAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastSnmpSeenAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastSnmpSeenAt = types.StringNull()
        }
    } else if val, ok := item["lastSnmpSeenAt"].(string); ok {
        data.LastSnmpSeenAt = types.StringValue(val)
    } else {
        data.LastSnmpSeenAt = types.StringNull()
    }
    if obj, ok := item["lastWalkLog"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastWalkLog = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastWalkLog = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastWalkLog = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastWalkLog = types.StringValue(string(jsonBytes))
        } else {
            data.LastWalkLog = types.StringNull()
        }
    } else if arr, ok := item["lastWalkLog"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastWalkLog = types.StringValue(string(jsonBytes))
        } else {
            data.LastWalkLog = types.StringNull()
        }
    } else if val, ok := item["lastWalkLog"].(string); ok {
        data.LastWalkLog = types.StringValue(val)
    } else {
        data.LastWalkLog = types.StringNull()
    }
    if obj, ok := item["lldpNeighbors"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LldpNeighbors = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LldpNeighbors = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LldpNeighbors = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LldpNeighbors = types.StringValue(string(jsonBytes))
        } else {
            data.LldpNeighbors = types.StringNull()
        }
    } else if arr, ok := item["lldpNeighbors"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LldpNeighbors = types.StringValue(string(jsonBytes))
        } else {
            data.LldpNeighbors = types.StringNull()
        }
    } else if val, ok := item["lldpNeighbors"].(string); ok {
        data.LldpNeighbors = types.StringValue(val)
    } else {
        data.LldpNeighbors = types.StringNull()
    }
    if obj, ok := item["macAddress"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MacAddress = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MacAddress = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MacAddress = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MacAddress = types.StringValue(string(jsonBytes))
        } else {
            data.MacAddress = types.StringNull()
        }
    } else if arr, ok := item["macAddress"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MacAddress = types.StringValue(string(jsonBytes))
        } else {
            data.MacAddress = types.StringNull()
        }
    } else if val, ok := item["macAddress"].(string); ok {
        data.MacAddress = types.StringValue(val)
    } else {
        data.MacAddress = types.StringNull()
    }
    if obj, ok := item["manufacturer"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Manufacturer = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Manufacturer = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Manufacturer = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Manufacturer = types.StringValue(string(jsonBytes))
        } else {
            data.Manufacturer = types.StringNull()
        }
    } else if arr, ok := item["manufacturer"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Manufacturer = types.StringValue(string(jsonBytes))
        } else {
            data.Manufacturer = types.StringNull()
        }
    } else if val, ok := item["manufacturer"].(string); ok {
        data.Manufacturer = types.StringValue(val)
    } else {
        data.Manufacturer = types.StringNull()
    }
    if obj, ok := item["monitorId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitorId = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorId = types.StringNull()
        }
    } else if arr, ok := item["monitorId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitorId = types.StringValue(string(jsonBytes))
        } else {
            data.MonitorId = types.StringNull()
        }
    } else if val, ok := item["monitorId"].(string); ok {
        data.MonitorId = types.StringValue(val)
    } else {
        data.MonitorId = types.StringNull()
    }
    if obj, ok := item["monitoringMethod"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MonitoringMethod = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MonitoringMethod = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MonitoringMethod = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MonitoringMethod = types.StringValue(string(jsonBytes))
        } else {
            data.MonitoringMethod = types.StringNull()
        }
    } else if arr, ok := item["monitoringMethod"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MonitoringMethod = types.StringValue(string(jsonBytes))
        } else {
            data.MonitoringMethod = types.StringNull()
        }
    } else if val, ok := item["monitoringMethod"].(string); ok {
        data.MonitoringMethod = types.StringValue(val)
    } else {
        data.MonitoringMethod = types.StringNull()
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
    if obj, ok := item["networkDeviceRoleId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NetworkDeviceRoleId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NetworkDeviceRoleId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NetworkDeviceRoleId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NetworkDeviceRoleId = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkDeviceRoleId = types.StringNull()
        }
    } else if arr, ok := item["networkDeviceRoleId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NetworkDeviceRoleId = types.StringValue(string(jsonBytes))
        } else {
            data.NetworkDeviceRoleId = types.StringNull()
        }
    } else if val, ok := item["networkDeviceRoleId"].(string); ok {
        data.NetworkDeviceRoleId = types.StringValue(val)
    } else {
        data.NetworkDeviceRoleId = types.StringNull()
    }
    if obj, ok := item["nextPollAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextPollAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextPollAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextPollAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextPollAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextPollAt = types.StringNull()
        }
    } else if arr, ok := item["nextPollAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextPollAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextPollAt = types.StringNull()
        }
    } else if val, ok := item["nextPollAt"].(string); ok {
        data.NextPollAt = types.StringValue(val)
    } else {
        data.NextPollAt = types.StringNull()
    }
    if obj, ok := item["oidTemplateId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OidTemplateId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OidTemplateId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OidTemplateId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OidTemplateId = types.StringValue(string(jsonBytes))
        } else {
            data.OidTemplateId = types.StringNull()
        }
    } else if arr, ok := item["oidTemplateId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OidTemplateId = types.StringValue(string(jsonBytes))
        } else {
            data.OidTemplateId = types.StringNull()
        }
    } else if val, ok := item["oidTemplateId"].(string); ok {
        data.OidTemplateId = types.StringValue(val)
    } else {
        data.OidTemplateId = types.StringNull()
    }
    if obj, ok := item["otherAddresses"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OtherAddresses = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OtherAddresses = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OtherAddresses = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OtherAddresses = types.StringValue(string(jsonBytes))
        } else {
            data.OtherAddresses = types.StringNull()
        }
    } else if arr, ok := item["otherAddresses"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OtherAddresses = types.StringValue(string(jsonBytes))
        } else {
            data.OtherAddresses = types.StringNull()
        }
    } else if val, ok := item["otherAddresses"].(string); ok {
        data.OtherAddresses = types.StringValue(val)
    } else {
        data.OtherAddresses = types.StringNull()
    }
    data.PollingIntervalInMinutes = NumberFromAPI(data.PollingIntervalInMinutes, item["pollingIntervalInMinutes"])
    if obj, ok := item["probeId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProbeId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProbeId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProbeId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProbeId = types.StringValue(string(jsonBytes))
        } else {
            data.ProbeId = types.StringNull()
        }
    } else if arr, ok := item["probeId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProbeId = types.StringValue(string(jsonBytes))
        } else {
            data.ProbeId = types.StringNull()
        }
    } else if val, ok := item["probeId"].(string); ok {
        data.ProbeId = types.StringValue(val)
    } else {
        data.ProbeId = types.StringNull()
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
    if obj, ok := item["refreshRequestedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RefreshRequestedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RefreshRequestedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RefreshRequestedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RefreshRequestedAt = types.StringValue(string(jsonBytes))
        } else {
            data.RefreshRequestedAt = types.StringNull()
        }
    } else if arr, ok := item["refreshRequestedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RefreshRequestedAt = types.StringValue(string(jsonBytes))
        } else {
            data.RefreshRequestedAt = types.StringNull()
        }
    } else if val, ok := item["refreshRequestedAt"].(string); ok {
        data.RefreshRequestedAt = types.StringValue(val)
    } else {
        data.RefreshRequestedAt = types.StringNull()
    }
    if obj, ok := item["ruleAssignedName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RuleAssignedName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RuleAssignedName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RuleAssignedName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RuleAssignedName = types.StringValue(string(jsonBytes))
        } else {
            data.RuleAssignedName = types.StringNull()
        }
    } else if arr, ok := item["ruleAssignedName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RuleAssignedName = types.StringValue(string(jsonBytes))
        } else {
            data.RuleAssignedName = types.StringNull()
        }
    } else if val, ok := item["ruleAssignedName"].(string); ok {
        data.RuleAssignedName = types.StringValue(val)
    } else {
        data.RuleAssignedName = types.StringNull()
    }
    if obj, ok := item["serialNumber"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SerialNumber = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SerialNumber = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SerialNumber = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SerialNumber = types.StringValue(string(jsonBytes))
        } else {
            data.SerialNumber = types.StringNull()
        }
    } else if arr, ok := item["serialNumber"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SerialNumber = types.StringValue(string(jsonBytes))
        } else {
            data.SerialNumber = types.StringNull()
        }
    } else if val, ok := item["serialNumber"].(string); ok {
        data.SerialNumber = types.StringValue(val)
    } else {
        data.SerialNumber = types.StringNull()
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
    if obj, ok := item["snmpCommunityString"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpCommunityString = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpCommunityString = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpCommunityString = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpCommunityString = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpCommunityString = types.StringNull()
        }
    } else if arr, ok := item["snmpCommunityString"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpCommunityString = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpCommunityString = types.StringNull()
        }
    } else if val, ok := item["snmpCommunityString"].(string); ok {
        data.SnmpCommunityString = types.StringValue(val)
    } else {
        data.SnmpCommunityString = types.StringNull()
    }
    if obj, ok := item["snmpCredentialProfileId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpCredentialProfileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpCredentialProfileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpCredentialProfileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpCredentialProfileId = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpCredentialProfileId = types.StringNull()
        }
    } else if arr, ok := item["snmpCredentialProfileId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpCredentialProfileId = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpCredentialProfileId = types.StringNull()
        }
    } else if val, ok := item["snmpCredentialProfileId"].(string); ok {
        data.SnmpCredentialProfileId = types.StringValue(val)
    } else {
        data.SnmpCredentialProfileId = types.StringNull()
    }
    if obj, ok := item["snmpEngineId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpEngineId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpEngineId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpEngineId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpEngineId = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpEngineId = types.StringNull()
        }
    } else if arr, ok := item["snmpEngineId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpEngineId = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpEngineId = types.StringNull()
        }
    } else if val, ok := item["snmpEngineId"].(string); ok {
        data.SnmpEngineId = types.StringValue(val)
    } else {
        data.SnmpEngineId = types.StringNull()
    }
    if obj, ok := item["snmpOids"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpOids = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpOids = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpOids = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpOids = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpOids = types.StringNull()
        }
    } else if arr, ok := item["snmpOids"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpOids = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpOids = types.StringNull()
        }
    } else if val, ok := item["snmpOids"].(string); ok {
        data.SnmpOids = types.StringValue(val)
    } else {
        data.SnmpOids = types.StringNull()
    }
    data.SnmpPort = NumberFromAPI(data.SnmpPort, item["snmpPort"])
    if obj, ok := item["snmpTableSnapshot"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpTableSnapshot = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpTableSnapshot = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpTableSnapshot = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpTableSnapshot = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpTableSnapshot = types.StringNull()
        }
    } else if arr, ok := item["snmpTableSnapshot"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpTableSnapshot = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpTableSnapshot = types.StringNull()
        }
    } else if val, ok := item["snmpTableSnapshot"].(string); ok {
        data.SnmpTableSnapshot = types.StringValue(val)
    } else {
        data.SnmpTableSnapshot = types.StringNull()
    }
    if obj, ok := item["snmpTables"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpTables = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpTables = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpTables = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpTables = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpTables = types.StringNull()
        }
    } else if arr, ok := item["snmpTables"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpTables = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpTables = types.StringNull()
        }
    } else if val, ok := item["snmpTables"].(string); ok {
        data.SnmpTables = types.StringValue(val)
    } else {
        data.SnmpTables = types.StringNull()
    }
    if obj, ok := item["snmpV3Auth"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3Auth = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3Auth = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3Auth = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3Auth = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3Auth = types.StringNull()
        }
    } else if arr, ok := item["snmpV3Auth"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3Auth = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3Auth = types.StringNull()
        }
    } else if val, ok := item["snmpV3Auth"].(string); ok {
        data.SnmpV3Auth = types.StringValue(val)
    } else {
        data.SnmpV3Auth = types.StringNull()
    }
    if obj, ok := item["snmpV3AuthKey"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3AuthKey = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3AuthKey = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3AuthKey = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3AuthKey = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3AuthKey = types.StringNull()
        }
    } else if arr, ok := item["snmpV3AuthKey"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3AuthKey = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3AuthKey = types.StringNull()
        }
    } else if val, ok := item["snmpV3AuthKey"].(string); ok {
        data.SnmpV3AuthKey = types.StringValue(val)
    } else {
        data.SnmpV3AuthKey = types.StringNull()
    }
    if obj, ok := item["snmpV3AuthProtocol"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3AuthProtocol = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3AuthProtocol = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3AuthProtocol = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3AuthProtocol = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3AuthProtocol = types.StringNull()
        }
    } else if arr, ok := item["snmpV3AuthProtocol"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3AuthProtocol = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3AuthProtocol = types.StringNull()
        }
    } else if val, ok := item["snmpV3AuthProtocol"].(string); ok {
        data.SnmpV3AuthProtocol = types.StringValue(val)
    } else {
        data.SnmpV3AuthProtocol = types.StringNull()
    }
    if obj, ok := item["snmpV3ContextName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3ContextName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3ContextName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3ContextName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3ContextName = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3ContextName = types.StringNull()
        }
    } else if arr, ok := item["snmpV3ContextName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3ContextName = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3ContextName = types.StringNull()
        }
    } else if val, ok := item["snmpV3ContextName"].(string); ok {
        data.SnmpV3ContextName = types.StringValue(val)
    } else {
        data.SnmpV3ContextName = types.StringNull()
    }
    if obj, ok := item["snmpV3PrivKey"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3PrivKey = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3PrivKey = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3PrivKey = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3PrivKey = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3PrivKey = types.StringNull()
        }
    } else if arr, ok := item["snmpV3PrivKey"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3PrivKey = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3PrivKey = types.StringNull()
        }
    } else if val, ok := item["snmpV3PrivKey"].(string); ok {
        data.SnmpV3PrivKey = types.StringValue(val)
    } else {
        data.SnmpV3PrivKey = types.StringNull()
    }
    if obj, ok := item["snmpV3PrivProtocol"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3PrivProtocol = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3PrivProtocol = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3PrivProtocol = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3PrivProtocol = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3PrivProtocol = types.StringNull()
        }
    } else if arr, ok := item["snmpV3PrivProtocol"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3PrivProtocol = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3PrivProtocol = types.StringNull()
        }
    } else if val, ok := item["snmpV3PrivProtocol"].(string); ok {
        data.SnmpV3PrivProtocol = types.StringValue(val)
    } else {
        data.SnmpV3PrivProtocol = types.StringNull()
    }
    if obj, ok := item["snmpV3SecurityLevel"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3SecurityLevel = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3SecurityLevel = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3SecurityLevel = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3SecurityLevel = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3SecurityLevel = types.StringNull()
        }
    } else if arr, ok := item["snmpV3SecurityLevel"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3SecurityLevel = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3SecurityLevel = types.StringNull()
        }
    } else if val, ok := item["snmpV3SecurityLevel"].(string); ok {
        data.SnmpV3SecurityLevel = types.StringValue(val)
    } else {
        data.SnmpV3SecurityLevel = types.StringNull()
    }
    if obj, ok := item["snmpV3Username"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpV3Username = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpV3Username = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpV3Username = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpV3Username = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3Username = types.StringNull()
        }
    } else if arr, ok := item["snmpV3Username"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpV3Username = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpV3Username = types.StringNull()
        }
    } else if val, ok := item["snmpV3Username"].(string); ok {
        data.SnmpV3Username = types.StringValue(val)
    } else {
        data.SnmpV3Username = types.StringNull()
    }
    if obj, ok := item["snmpVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SnmpVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SnmpVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SnmpVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SnmpVersion = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpVersion = types.StringNull()
        }
    } else if arr, ok := item["snmpVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SnmpVersion = types.StringValue(string(jsonBytes))
        } else {
            data.SnmpVersion = types.StringNull()
        }
    } else if val, ok := item["snmpVersion"].(string); ok {
        data.SnmpVersion = types.StringValue(val)
    } else {
        data.SnmpVersion = types.StringNull()
    }
    if obj, ok := item["softwareVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SoftwareVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SoftwareVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SoftwareVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SoftwareVersion = types.StringValue(string(jsonBytes))
        } else {
            data.SoftwareVersion = types.StringNull()
        }
    } else if arr, ok := item["softwareVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SoftwareVersion = types.StringValue(string(jsonBytes))
        } else {
            data.SoftwareVersion = types.StringNull()
        }
    } else if val, ok := item["softwareVersion"].(string); ok {
        data.SoftwareVersion = types.StringValue(val)
    } else {
        data.SoftwareVersion = types.StringNull()
    }
    if obj, ok := item["sysContact"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SysContact = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SysContact = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SysContact = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SysContact = types.StringValue(string(jsonBytes))
        } else {
            data.SysContact = types.StringNull()
        }
    } else if arr, ok := item["sysContact"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SysContact = types.StringValue(string(jsonBytes))
        } else {
            data.SysContact = types.StringNull()
        }
    } else if val, ok := item["sysContact"].(string); ok {
        data.SysContact = types.StringValue(val)
    } else {
        data.SysContact = types.StringNull()
    }
    if obj, ok := item["sysDescr"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SysDescr = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SysDescr = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SysDescr = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SysDescr = types.StringValue(string(jsonBytes))
        } else {
            data.SysDescr = types.StringNull()
        }
    } else if arr, ok := item["sysDescr"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SysDescr = types.StringValue(string(jsonBytes))
        } else {
            data.SysDescr = types.StringNull()
        }
    } else if val, ok := item["sysDescr"].(string); ok {
        data.SysDescr = types.StringValue(val)
    } else {
        data.SysDescr = types.StringNull()
    }
    if obj, ok := item["sysLocation"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SysLocation = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SysLocation = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SysLocation = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SysLocation = types.StringValue(string(jsonBytes))
        } else {
            data.SysLocation = types.StringNull()
        }
    } else if arr, ok := item["sysLocation"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SysLocation = types.StringValue(string(jsonBytes))
        } else {
            data.SysLocation = types.StringNull()
        }
    } else if val, ok := item["sysLocation"].(string); ok {
        data.SysLocation = types.StringValue(val)
    } else {
        data.SysLocation = types.StringNull()
    }
    if obj, ok := item["sysName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SysName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SysName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SysName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SysName = types.StringValue(string(jsonBytes))
        } else {
            data.SysName = types.StringNull()
        }
    } else if arr, ok := item["sysName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SysName = types.StringValue(string(jsonBytes))
        } else {
            data.SysName = types.StringNull()
        }
    } else if val, ok := item["sysName"].(string); ok {
        data.SysName = types.StringValue(val)
    } else {
        data.SysName = types.StringNull()
    }
    if obj, ok := item["sysObjectId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SysObjectId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SysObjectId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SysObjectId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SysObjectId = types.StringValue(string(jsonBytes))
        } else {
            data.SysObjectId = types.StringNull()
        }
    } else if arr, ok := item["sysObjectId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SysObjectId = types.StringValue(string(jsonBytes))
        } else {
            data.SysObjectId = types.StringNull()
        }
    } else if val, ok := item["sysObjectId"].(string); ok {
        data.SysObjectId = types.StringValue(val)
    } else {
        data.SysObjectId = types.StringNull()
    }
    if obj, ok := item["transceiverSnapshot"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TransceiverSnapshot = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TransceiverSnapshot = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TransceiverSnapshot = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TransceiverSnapshot = types.StringValue(string(jsonBytes))
        } else {
            data.TransceiverSnapshot = types.StringNull()
        }
    } else if arr, ok := item["transceiverSnapshot"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TransceiverSnapshot = types.StringValue(string(jsonBytes))
        } else {
            data.TransceiverSnapshot = types.StringNull()
        }
    } else if val, ok := item["transceiverSnapshot"].(string); ok {
        data.TransceiverSnapshot = types.StringValue(val)
    } else {
        data.TransceiverSnapshot = types.StringNull()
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
    if obj, ok := item["vendor"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Vendor = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Vendor = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Vendor = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Vendor = types.StringValue(string(jsonBytes))
        } else {
            data.Vendor = types.StringNull()
        }
    } else if arr, ok := item["vendor"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Vendor = types.StringValue(string(jsonBytes))
        } else {
            data.Vendor = types.StringNull()
        }
    } else if val, ok := item["vendor"].(string); ok {
        data.Vendor = types.StringValue(val)
    } else {
        data.Vendor = types.StringNull()
    }
    if val, ok := item["walkInterfaces"].(bool); ok {
        data.WalkInterfaces = types.BoolValue(val)
    } else {
        data.WalkInterfaces = types.BoolNull()
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
