---
page_title: "oneuptime_network_device Resource - oneuptime"
subcategory: "Network"
description: |-
  Network Devices (routers, switches, firewalls) that are being monitored in this project via SNMP polling and traps.
---

# oneuptime_network_device (Resource)

Network Devices (routers, switches, firewalls) that are being monitored in this project via SNMP polling and traps.

## Example Usage

```terraform
resource "oneuptime_network_device" "example" {
  name        = "Example network device"
  hostname    = "10.0.0.1"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `hostname` (String) IP address or hostname the probe polls; also matches SNMP trap sources.
- `name` (String) Friendly name for this network device.

### Optional

- `auto_apply_vendor_health_template` (Boolean) When the device's vendor is fingerprinted from its SNMP sysObjectID and no Health OIDs are configured yet, apply the matching vendor health template automatically on the next poll. Off by default for hand-made devices — the vendor template banner stays the manual path; auto-imported devices enable it so the zero-touch pipeline ends with health metrics, not an empty OID list. Defaults to `false`.
- `collect_endpoints` (Boolean) Also walk the device's ARP cache and bridge forwarding database on each poll to discover endpoints (laptops, printers, POS terminals) attached to it. Strictly opt-in: costs extra SNMP table walks per poll. Only meaningful when Walk Interfaces is on. Defaults to `false`.
- `description` (String) Friendly description for this network device.
- `device_role` (String) Deprecated legacy device role key. Use the Network Device Role relation instead; this column exists only for the backfill migration and will be removed.
- `dns_name` (String) Fully qualified DNS name of this device, from its reverse-DNS (PTR) record when it was discovered, or its previous full name when its name was shortened to the hostname. Kept so the device can still be found, and matched by site-assignment hostname patterns, by the name DNS gives it.
- `is_archived` (Boolean) Is this network device archived? Archived network devices are hidden from lists but keep collecting telemetry. Defaults to `false`.
- `is_polling_enabled` (Boolean) Whether the assigned probe polls this device on a schedule. Disable to pause SNMP polling without deleting the device. Defaults to `true`.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `mac_address` (String) MAC address of this device. Lets the topology map find the switch port it is plugged into from the forwarding tables of walked switches, for a device that speaks neither LLDP nor CDP (one monitored by ping alone). Optional: a device whose hostname is an IP address that a walked router's ARP table resolves is matched by address, and the MAC learned that way is stored here. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it.
- `monitor_id` (String) ID of the monitor that reports this device's health when its monitoring method is Monitor. The ID of a `oneuptime_monitor`.
- `monitoring_method` (String) How this device's health is established: SNMP (an assigned probe walks it on a schedule) or Monitor (no polling — the linked monitor's status is the device's status). Devices created before this existed are SNMP.
- `network_device_role_id` (String) ID of the Network Device Role this device is assigned. The ID of a `oneuptime_network_device_role`.
- `oid_template_id` (String) ID of the OID Collection Template this device collects. The ID of a `oneuptime_oid_collection_template`.
- `other_addresses` (String) Other IP addresses this device sends traps, syslog and flow records from - a loopback or another interface - separated by commas. Records from its hostname always match; these match too.
- `polling_interval_in_minutes` (Number) How often, in minutes, the assigned probe polls this device via SNMP.
- `probe_id` (String) ID of the Probe that polls this network device. The ID of a `oneuptime_probe`.
- `site_id` (String) ID of the Network Site this network device belongs to. OneUptime changes it too, on its own: left out, it keeps the value OneUptime gives it. The ID of a `oneuptime_network_site`.
- `snmp_community_string` (String, Sensitive) Community string used for SNMP v1/v2c polling. Kept encrypted at rest.
- `snmp_credential_profile_id` (String) ID of the SNMP Credential Profile this device is walked with. The ID of a `oneuptime_snmp_credential_profile`.
- `snmp_oids` (String) SNMP OIDs collected on each poll for this device ALONE, on top of whatever its OID Collection Template collects. Values are recorded as metrics and can be alerted on through monitor criteria. If several devices need the same OID, put it on a template instead. A JSON value: write it with `jsonencode()`.
- `snmp_port` (Number) UDP port used for SNMP polling.
- `snmp_tables` (String) SNMP tables walked on each poll for this device alone, on top of its OID Collection Template's tables. A table with the same key as a template table replaces it on this device. A JSON value: write it with `jsonencode()`.
- `snmp_v3_auth` (String, Sensitive) Deprecated: SNMP v3 auth is now stored in the snmpV3* columns below. Retained for reading legacy devices. Its authKey and privKey are kept encrypted at rest. A JSON value: write it with `jsonencode()`.
- `snmp_v3_auth_key` (String, Sensitive) SNMP v3 authentication passphrase. Kept encrypted at rest.
- `snmp_v3_auth_protocol` (String) SNMP v3 authentication protocol: MD5, SHA, SHA256, or SHA512.
- `snmp_v3_context_name` (String) SNMPv3 context the device is polled in, such as VF:128 for a Brocade logical switch. Empty for the agent's default context.
- `snmp_v3_priv_key` (String, Sensitive) SNMP v3 privacy (encryption) passphrase. Kept encrypted at rest.
- `snmp_v3_priv_protocol` (String) SNMP v3 privacy (encryption) protocol: DES, AES, or AES256.
- `snmp_v3_security_level` (String) SNMP v3 security level: noAuthNoPriv, authNoPriv, or authPriv.
- `snmp_v3_username` (String) Security name (username) used for SNMP v3 polling.
- `snmp_version` (String) SNMP version to use when polling this device (V1, V2c, V3).
- `walk_interfaces` (Boolean) Walk the IF-MIB interface tables on each poll to inventory interfaces, bandwidth, and errors. Also collects LLDP/CDP neighbors for the topology graph. Defaults to `true`.

### Read-Only

- `archived_at` (String) When was this network device archived?
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `cdp_neighbors` (String) CDP neighbors discovered on the last SNMP walk, complementing LLDP for the topology graph. Managed by the probe. A JSON value: read it with `jsondecode()`.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `current_monitor_status_id` (String) Whats the current status ID of this network device? Stamped from the monitor that polls it. The ID of a `oneuptime_monitor_status`.
- `device_model` (String) Hardware model from ENTITY-MIB (entPhysicalModelName). Managed by the probe.
- `discovered_details` (String) What discovery found out about this device and has not been saved on it: the SNMP system information and the reverse-DNS and NetBIOS names a discovery scan read at its address, the MAC address a walked router's ARP table gave it, and the IP address its probe resolved its DNS name to - each with how it was read, by which scan, device or probe, and when. Managed by the server; it never changes the device's own details. A JSON value: read it with `jsondecode()`.
- `discovered_name` (String) The name a discovery scan gave this device. While the device is still called exactly this, a later scan that finds a better name for it (its own name instead of its DNS name or IP address) renames it. Rename the device yourself and discovery never changes its name again.
- `discovered_name_source` (String) Where the discovered name came from: system-name (the name the device reports over SNMP), netbios-name (the computer name a Windows or Samba host reports over NetBIOS), dns-name (its reverse-DNS record) or address (its IP address). Empty for devices discovery did not name.
- `firmware_version` (String) Firmware revision from ENTITY-MIB (entPhysicalFirmwareRev). Managed by the probe.
- `id` (String) Unique identifier for the resource.
- `interfaces_down` (Number) Cached count of operationally down interfaces on this device.
- `interfaces_total` (Number) Cached total count of interfaces on this device.
- `interfaces_up` (Number) Cached count of operationally up interfaces on this device.
- `is_mac_address_learned` (Boolean) True when the MAC Address was filled in from a walked device's ARP table rather than typed. A learned MAC is corrected when a later walk binds the device's address to a different MAC; a typed one is never touched.
- `is_reachable` (Boolean) Whether the most recent SNMP walk reached this device. NULL means it has never been polled. This — not the age of lastSeenAt — is what the device list, the topology graph and the site rollup read, so a device whose last poll succeeded is never shown as down just because the probe is behind schedule. Managed by the probe.
- `is_snmp_reachable` (Boolean) Whether the most recent SNMP walk of this device succeeded. Separate from isReachable, which is the ping verdict: a device that answers ping but not SNMP is Up with a failing SNMP walk, which almost always means wrong credentials or SNMP disabled on the device. NULL means no walk was attempted — the device has no usable SNMP credentials (it is pinged only) or has never been polled. Managed by the probe.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `last_poll_received_at` (String) When OneUptime received the poll whose result this device shows (isReachable, isSnmpReachable, the interface counts, the SNMP table and transceiver snapshots). A poll received earlier never overwrites that result: a retried poll, or one that waited longer in the queue than the poll after it. Managed by OneUptime.
- `last_polled_at` (String) When the assigned probe last ATTEMPTED an SNMP walk of this device, whether or not the device answered. Paired with lastSeenAt (which only moves on a successful walk) this is what separates "the device did not answer" from "we have not asked recently". Managed by the probe.
- `last_rebooted_at` (String) Device boot time computed from sysUpTime on each walk. Managed by the probe.
- `last_seen_at` (String) When SNMP data was last received from this device.
- `last_snmp_seen_at` (String) When the last SUCCESSFUL SNMP walk of this device completed — the moment its interfaces, inventory and health OIDs were last refreshed. Only moves on a successful walk, so it stays honest while lastSeenAt keeps moving on ping alone. Managed by the probe.
- `last_walk_log` (String) The previous poll's interface counters. Kept so interface rates (bandwidth, utilization, errors/sec) can be computed as counter deltas between polls, and stores nothing else - the rest of the walk response has no reader and this column is rewritten on every poll of every device. Managed by the server. A JSON value: read it with `jsondecode()`.
- `lldp_neighbors` (String) LLDP neighbors discovered on the last SNMP walk, used to build the network topology graph. Managed by the probe. A JSON value: read it with `jsondecode()`.
- `manufacturer` (String) Who made the device, as OneUptime shows it: the vendor saved on the device or read by its SNMP poll, or else the maker its SNMP identity, its network controller or the Discovered Devices list names. Worked out by the server from the device's details and kept up to date as they change; read-only.
- `next_poll_at` (String) When the assigned probe should next poll this device. Advanced by the claim cycle; a device created now is due immediately.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `refresh_requested_at` (String) When someone last asked for this device to be read again now (Refresh). Its probe reads it within a minute. Managed by the server.
- `rule_assigned_name` (String) The name a naming rule gave this device. While the device is still called exactly this, applying the naming rules again may rename it when the rules change. Rename the device yourself and the naming rules leave it alone unless you choose to rename it.
- `serial_number` (String) Chassis serial number from ENTITY-MIB (entPhysicalSerialNum). Managed by the probe.
- `slug` (String) Friendly globally unique name for your object.
- `snmp_engine_id` (String) The SNMP engine ID the device's agent answered with when it was last polled over SNMPv3, as hex. Tells apart devices that send SNMPv3 traps from one address. Set by OneUptime.
- `snmp_table_snapshot` (String) The rows of every SNMP table collected on the last successful walk - tunnels, radios, neighbours and so on - with their values. Managed by the probe. A JSON value: read it with `jsondecode()`.
- `software_version` (String) Operating system / software revision from ENTITY-MIB (entPhysicalSoftwareRev). Managed by the probe.
- `sys_contact` (String) System contact (sysContact) enriched from SNMP walks of this device.
- `sys_descr` (String) System description (sysDescr) enriched from SNMP walks of this device.
- `sys_location` (String) System location (sysLocation) enriched from SNMP walks of this device.
- `sys_name` (String) System name (sysName) enriched from SNMP walks of this device.
- `sys_object_id` (String) sysObjectID — the vendor's registered OID for this device model, enriched from SNMP walks. Used to fingerprint the vendor and suggest an OID template.
- `transceiver_snapshot` (String) The transceivers (SFP, SFP+, QSFP and similar optics) in this device's ports: who made each one, its temperature, supply voltage, bias current and transmit and receive power against the device's own warning and alarm thresholds, its health, whether it is still detected, and a month of daily received power averages. Managed by the probe. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
- `vendor` (String) Hardware vendor, from ENTITY-MIB or derived from sysObjectID. Managed by the probe.

## Import

Import an existing network device by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_network_device.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_network_device.example <id>
```
