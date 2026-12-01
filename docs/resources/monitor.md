---
page_title: "oneuptime_monitor Resource - oneuptime"
subcategory: "Monitors"
description: |-
  Monitor is anything that monitors your API, Websites, IP, Network or more. You can also create static monitor that does not monitor anything.
---

# oneuptime_monitor (Resource)

Monitor is anything that monitors your API, Websites, IP, Network or more. You can also create static monitor that does not monitor anything.

## Example Usage

```terraform
# The project's own statuses and severities, looked up by name.
data "oneuptime_monitor_status" "operational" {
  name = "Operational"
}

data "oneuptime_monitor_status" "offline" {
  name = "Offline"
}

data "oneuptime_incident_severity" "critical" {
  name = "Critical Incident"
}

resource "oneuptime_monitor" "example" {
  name                = "Example website"
  description         = "Checks https://example.com every minute"
  monitor_type        = "Website"
  monitoring_interval = "* * * * *"

  monitor_steps = [{
    monitor_destination      = "https://example.com"
    monitor_destination_type = "URL"
    request_type             = "GET"

    # Evaluated top to bottom; the first that matches wins.
    criteria = [
      {
        name                  = "Offline"
        description           = "The website does not answer"
        filter_condition      = "Any"
        change_monitor_status = true
        monitor_status_id     = data.oneuptime_monitor_status.offline.id
        create_incidents      = true

        filters = [
          { check_on = "Is Online", filter_type = "False" },
        ]

        incidents = [{
          title                 = "Example website is down"
          description           = "The website did not respond to the probe."
          incident_severity_id  = data.oneuptime_incident_severity.critical.id
          auto_resolve_incident = true
        }]
      },
      {
        name                  = "Online"
        description           = "The website answers"
        filter_condition      = "All"
        change_monitor_status = true
        monitor_status_id     = data.oneuptime_monitor_status.operational.id

        filters = [
          { check_on = "Is Online", filter_type = "True" },
        ]
      },
    ]
  }]
}
```

## Schema

### Required

- `monitor_type` (String) What is the type of this monitor? Website? API? etc. Allowed values: `Manual`, `Website`, `API`, `Ping`, `Kubernetes`, `Docker`, `Host`, `Podman`, `Docker Swarm`, `Proxmox`, `OpenStack`, `VMware`, `XCP-ng`, `Ceph`, `Storage Array`, `IoT Device`, `IP`, `Incoming Request`, `Incoming Email`, `Port`, `Server`, `SSL Certificate`, `SQL Query`, `Database`, `Synthetic Monitor`, `Custom JavaScript Code`, `Logs`, `Metrics`, `Traces`, `Exceptions`, `Profiles`, `Security Events`, `AI / LLM`, `Network Device`, `DNS`, `DNSSEC`, `NTP`, `Domain`, `External Status Page`, `Probe Status`.
- `name` (String) Any friendly name for this monitor.

### Optional

- `ceph_clusters` (Set of String) Ceph clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_ceph_cluster` resources.
- `cloud_resources` (Set of String) Cloud resources this monitor watches. Incidents and alerts it creates are linked to them. IDs of `oneuptime_cloud_resource` resources.
- `current_monitor_status_id` (String) Whats the current status ID of this monitor? OneUptime keeps it up to date once the record exists: the value given here is the one the record starts with, and a later change of it is never sent. The ID of a `oneuptime_monitor_status`.
- `custom_fields` (String) Custom Fields on this resource. A JSON value: write it with `jsonencode()`.
- `database_servers` (Set of String) Databases this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_database` resources.
- `depends_on_monitors` (Set of String) Parent monitors this monitor depends on. When a parent is offline (or in one of the configured suppression statuses), alerts and incidents from this monitor are suppressed at creation time — the monitor keeps evaluating and its status timeline still updates. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_monitor` resources.
- `description` (String) Friendly description that will help you remember.
- `disable_active_monitoring` (Boolean) Disable active monitoring for this resource? Defaults to `false`.
- `docker_hosts` (Set of String) Docker hosts this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_docker_host` resources.
- `docker_swarm_clusters` (Set of String) Docker Swarm clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_docker_swarm_cluster` resources.
- `hosts` (Set of String) Hosts this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_host` resources.
- `incoming_email_custom_local_part` (String) This field is for Incoming Email Monitor only. A custom name for this monitor's inbound email address: the part before the @, on the server's inbound email domain. While set, it replaces the generated monitor-{secret key} address. Must be unique across all monitors. Set to null to go back to the generated address.
- `iot_fleets` (Set of String) IoT fleets this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_iot_fleet` resources.
- `is_archived` (Boolean) Archived monitors are hidden from monitor lists and status pages, are not checked, and open no incidents or alerts. Unarchiving resumes monitoring. Defaults to `false`.
- `keep_monitoring_during_incidents` (Boolean) Keep checking this monitor while an incident declared by hand is open on it. Off, such an incident pauses its checks until the incident is resolved. Defaults to `false`.
- `keep_response_content` (Boolean) Keep the response part that matched, and the response body and headers, in this monitor's logs and on its incidents and alerts. Secrets are masked either way. Defaults to `true`.
- `kubernetes_clusters` (Set of String) Kubernetes clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_kubernetes_cluster` resources.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `minimum_probe_agreement` (Number) Minimum number of probes that must agree on a status before the monitor status changes. If null, all enabled and connected probes must agree.
- `monitor_steps` (Attributes List) What the monitor checks, and the criteria that judge each result. The Dashboard shows a step's criteria on the monitor's Criteria page. (see [below for nested schema](#nestedatt--monitor_steps))
- `monitor_template_id` (String) ID of the Monitor Template this monitor is linked to. Null for a monitor linked to no template. The ID of a `oneuptime_monitor_template`.
- `monitoring_interval` (String) How often would you like OneUptime to monitor this resource? A 5-field cron expression, not a label: "*/5 * * * *" is every five minutes.
- `network_device_id` (String) ID of the network device this monitor checks, when a person made it for that device. Null for a monitor that checks no device, and for one an import made (see Auto-Provisioned Network Device ID). The ID of a `oneuptime_network_device`.
- `open_stack_clouds` (Set of String) OpenStack clouds this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_openstack_cloud` resources.
- `podman_hosts` (Set of String) Podman hosts this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_podman_host` resources.
- `proxmox_clusters` (Set of String) Proxmox clusters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_proxmox_cluster` resources.
- `services` (Set of String) Services this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_service` resources.
- `storage_arrays` (Set of String) Storage arrays this monitor watches. Incidents and alerts it creates are linked to them. IDs of `oneuptime_storage_array` resources.
- `suppress_alerts_when_parent_monitor_statuses` (Set of String) Parent monitor statuses that suppress this monitor's alerts and incidents. When empty, statuses flagged as offline suppress (the default). Only used when Depends On Monitors is set. IDs of `oneuptime_monitor_status` resources.
- `vmware_v_centers` (Set of String) VMware vCenters this monitor watches. Incidents and alerts it creates are linked to them, so OneUptime AI can investigate and fix them there. IDs of `oneuptime_vcenter` resources.
- `xcp_ng_pools` (Set of String) XCP-ng pools this monitor watches. Incidents and alerts it creates are linked to them. IDs of `oneuptime_xcp_ng_pool` resources.

### Read-Only

- `archived_at` (String) When this monitor was archived. Empty while it is not archived.
- `archived_by_user_id` (String) User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).
- `auto_provisioned_network_device_id` (String) ID of the Network Device that caused this monitor to be provisioned automatically. The ID of a `oneuptime_network_device`.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `created_from_monitor_template_id` (String) ID of the Monitor Template this monitor was created from, kept when it is linked to another template or unlinked. Imports, auto import rules and alert policies never make that template's monitor again for the device this monitor checks. Empty for a monitor made from no template, and for one made before this was recorded that is still linked to its template.
- `disable_active_monitoring_because_of_manual_incident` (Boolean) True while an open incident declared by hand pauses this monitor's checks: one that lists it and pauses monitoring, on a monitor that does not keep monitoring during incidents. Set by OneUptime; it cannot be written.
- `disable_active_monitoring_because_of_scheduled_maintenance_event` (Boolean) Disable Monitoring because of Ongoing Maintenance Event.
- `first_measured_at` (String) When a check result, heartbeat, email, agent report or evaluation first reached this monitor. Empty while nothing has measured it yet: its status is then only the one every monitor is created in. A manual monitor, whose status a person sets, holds the time it was created.
- `id` (String) Unique identifier for the resource.
- `incoming_email_monitor_heartbeat_checked_at` (String) This field is for Incoming Email monitor only. When was the last time we checked the heartbeat?
- `incoming_email_monitor_last_email_received_at` (String) This field is for Incoming Email Monitor only. When was the last email received?
- `incoming_email_monitor_request` (String) This field is for Incoming Email Monitor only. Last email data received. A JSON value: read it with `jsondecode()`.
- `incoming_email_secret_key` (String, Sensitive) This field is for Incoming Email Monitor only. Secret Key used to generate unique email address.
- `incoming_monitor_request` (String) The latest request this monitor received, as its logs keep it: secrets masked, and no headers or body when it keeps no request content. A JSON value: read it with `jsondecode()`.
- `incoming_request_monitor_heartbeat_checked_at` (String) This field is for Incoming Request monitor only. When was the last time we checked the heartbeat?
- `incoming_request_secret_key` (String, Sensitive) This field is for Incoming Request Monitor only. Secret Key to authenticate the request.
- `incoming_request_with_secret_at` (String) About when this Incoming Request monitor last received a request that sent one of its project's incoming request secrets, to the nearest five minutes. Empty until one does.
- `incoming_request_without_secret_at` (String) About when this Incoming Request monitor last received a request without a valid incoming request secret, to the nearest five minutes - refused if its project requires one. Recorded only while the project has a secret.
- `incoming_request_without_secret_reason` (String) Why the request in Last Request Without Secret At had no valid secret: it sent none, or one that is not one of the project's.
- `is_all_probes_disconnected_from_this_monitor` (Boolean) All Probes Disconnected From This Monitor. Is this monitor not being monitored?
- `is_no_probe_enabled_on_this_monitor` (Boolean) No Probe Enabled On This Monitor. Is this monitor not being monitored?
- `is_owner_notified_of_resource_creation` (Boolean) Are owners notified of when this resource is created?
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `network_alert_policy_id` (String) ID of the Network Alert Policy that provisioned this monitor, when one did. The ID of a `oneuptime_network_alert_policy`.
- `network_device_tie_source` (String) Who set Network Device: Automatic (OneUptime, by the address the monitor checks seen from its probes) or Person. OneUptime updates an automatic one when the monitor's probes change, and never one a person set. Empty on a monitor tied before this was recorded.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `released_from_network_alert_policy_id` (String) ID of the Network Alert Policy that made this monitor and let it go when a person moved it to another template or unlinked it. The policy never makes another monitor for the device this monitor checks. Empty for a monitor no policy let go.
- `server_monitor_request_received_at` (String) This field is for Server Monitor only. When was the last time we received a request?
- `server_monitor_response` (String) Server Monitor Response for Server Monitor. A JSON value: read it with `jsondecode()`.
- `server_monitor_secret_key` (String, Sensitive) This field is for Server Monitor only. Secret Key to authenticate the request.
- `slug` (String) Friendly globally unique name for your object.
- `telemetry_monitor_last_monitor_at` (String) This field is for Telemetry Monitor only. When was the last time we monitored?
- `telemetry_monitor_next_monitor_at` (String) This field is for Telemetry Monitor only. When is the next time we should monitor?
- `updated_at` (String) Date and Time when the object was updated.

<a id="nestedatt--monitor_steps"></a>
### Nested Schema for `monitor_steps`

Required:

- `criteria` (Attributes List) Ordered criteria evaluated after each check. The first matching criteria decides the monitor status and incident/alert actions. (see [below for nested schema](#nestedatt--monitor_steps--criteria))

Optional:

- `allow_self_signed_certificates` (Boolean) Accept self-signed TLS certificates (API and Website monitors).
- `browser_types` (List of String) Browsers for Synthetic monitors: `Chromium`, `Firefox`.
- `ceph_monitor` (String) Raw JSON escape hatch for the Ceph monitor config (clusterIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `custom_code` (String) JavaScript (Custom Code monitors) or Playwright script (Synthetic monitors) executed by this step.
- `database_monitor` (String) Raw JSON escape hatch for the Database Health monitor config (databaseType, host, port, databaseName, username, password, enabledMetricGroups, ...). Write it with `jsonencode()`.
- `dns_monitor` (String) Raw JSON escape hatch for the DNS monitor config (queryName, recordType, ...). Write it with `jsonencode()`.
- `dnssec_monitor` (String) Raw JSON escape hatch for the DNSSEC monitor config (domainName, resolvers). Write it with `jsonencode()`.
- `do_not_follow_redirects` (Boolean) Do not follow HTTP redirects (API and Website monitors).
- `do_not_sync_fields` (List of String) Monitor templates only: the fields each monitor linked to the template keeps as its own when the template syncs its steps onto them, such as `monitorDestination` or `dnsMonitor.queryName`. The fields a monitor type offers are the ones the template's **Template sync settings** card lists. On a monitor it is kept but does nothing. Omit instead of passing an empty list.
- `docker_monitor` (String) Raw JSON escape hatch for the Docker monitor config (hostIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `docker_swarm_monitor` (String) Raw JSON escape hatch for the Docker Swarm monitor config (clusterIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `domain_monitor` (String) Raw JSON escape hatch for the Domain monitor config (domainName, lookupMethod, timeout, retries). lookupMethod is one of Auto, RDAP, WHOIS and defaults to Auto. Write it with `jsonencode()`.
- `exception_monitor` (String) Raw JSON escape hatch for the Exceptions monitor query config. Write it with `jsonencode()`.
- `external_status_page_monitor` (String) Raw JSON escape hatch for the External Status Page monitor config (statusPageUrl, provider, componentGroupName, componentNames). Write it with `jsonencode()`.
- `host_monitor` (String) Raw JSON escape hatch for the Host monitor config (hostIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `iot_monitor` (String) Raw JSON escape hatch for the IoT monitor config (fleetIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `kubernetes_monitor` (String) Raw JSON escape hatch for the Kubernetes monitor config (clusterIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `llm_monitor` (String) Raw JSON escape hatch for the AI / LLM monitor config (issues, slowAnswerSeconds, model, telemetryServiceIds, lastXSecondsOfCalls). Write it with `jsonencode()`.
- `log_monitor` (String) Raw JSON escape hatch for the Logs monitor query config (attributes, body, severityTexts, telemetryServiceIds, lastXSecondsOfLogs). Write it with `jsonencode()`.
- `metric_monitor` (String) Raw JSON escape hatch for the Metrics monitor query config (metricViewConfig, rollingTime). The server normalizes this object, so provide the full shape to avoid drift. rollingTime is how far back each check reads: one of `Past 1 Minute`, `Past 5 Minutes`, `Past 10 Minutes`, `Past 15 Minutes`, `Past 30 Minutes`, `Past 1 Hour`, `Past 2 Hours`, `Past 3 Hours`, `Past 6 Hours`, `Past 12 Hours`, `Past 1 Day`, `Past 2 Days`, `Past 3 Days`, `Past 7 Days`, `Past 14 Days`, `Past 30 Days`, `Past 60 Days`, `Past 90 Days`, `Past 180 Days` or `Past 365 Days`. A length written another way that is exactly as long as one of them (`15 minutes`, `1h`, `PT15M`) is stored as that one and plans no change; on a Metrics monitor any other value is refused at plan time. Write it with `jsonencode()`.
- `monitor_destination` (String) The URL, IP address or hostname this step probes (e.g. `https://example.com`, `8.8.8.8`, `example.com`). Requires `monitor_destination_type`.
- `monitor_destination_type` (String) Kind of destination: `URL` (Website, API, SSL Certificate monitors), `IP` or `Hostname` (Ping, Port monitors). Allowed values: `URL`, `IP`, `Hostname`.
- `network_device_monitor` (String) Raw JSON escape hatch for the Network Device monitor config (networkDeviceId). Write it with `jsonencode()`.
- `openstack_monitor` (String) Raw JSON escape hatch for the OpenStack monitor config (cloudIdentifier, resourceFilters, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `podman_monitor` (String) Raw JSON escape hatch for the Podman monitor config (hostIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `port` (Number) TCP port to probe (Port monitors).
- `probe_status_monitor` (String) Raw JSON escape hatch for the Probe Status monitor config (probeIds: the ids of the probes the monitor watches - this project's own probes and the global probes). Write it with `jsonencode()`.
- `profile_monitor` (String) Raw JSON escape hatch for the Profiles monitor query config. Write it with `jsonencode()`.
- `proxmox_monitor` (String) Raw JSON escape hatch for the Proxmox monitor config (clusterIdentifier, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `request_body` (String) HTTP request body sent by API monitors.
- `request_body_format` (String) How an API monitor sends `request_body`: `json` (the default) sends any JSON value as written; `text` sends the body exactly as written, never read as JSON, such as XML or form fields, under the `Content-Type` in `request_headers` or `text/plain`. Allowed values: `json`, `text`.
- `request_headers` (Map of String) HTTP request headers sent by API and Website monitors. Omit instead of passing an empty map.
- `request_timeout_in_ms` (Number) Per-step request timeout in milliseconds for probe-based monitors. The probe clamps anything above 60000 to 60000.
- `request_type` (String) HTTP method for API monitors (`GET`, `POST`, `PUT`, `DELETE`, `HEAD`, `PATCH`). The server defaults to `GET` when omitted. Allowed values: `GET`, `POST`, `DELETE`, `PUT`, `HEAD`, `PATCH`.
- `retry_count` (Number) Per-step retries for probe-based monitors when a check fails. This counts retries AFTER the first attempt: `0` runs the check once, `3` runs it up to four times. The probe clamps anything above 3 to 3.
- `retry_count_on_error` (Number) Retries on script error (Synthetic monitors). This counts retries AFTER the first attempt: `0` runs the script once, `2` runs it up to three times. Must be `0` or greater; the dashboard caps it at 5.
- `screen_size_types` (List of String) Screen sizes for Synthetic monitors: `Mobile`, `Tablet`, `Desktop`.
- `security_events_monitor` (String) Raw JSON escape hatch for the Security Events monitor config (attributes, messageContains, severityNames, classNames, telemetryServiceIds, lastXSecondsOfEvents, watchlistFilters). Write it with `jsonencode()`.
- `sql_monitor` (String) Raw JSON escape hatch for the SQL Query monitor config (databaseType, host, port, databaseName, query, ...). Write it with `jsonencode()`.
- `storage_array_monitor` (String) Raw JSON escape hatch for the Storage Array monitor config (arrayIdentifier, storageSystem, resourceFilters, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `tls_client_certificate` (String) Client certificate (PEM or `{{monitorSecrets.name}}` reference) for mTLS (API and Website monitors).
- `tls_client_key` (String, Sensitive) Client private key (PEM or `{{monitorSecrets.name}}` reference) for mTLS (API and Website monitors).
- `tls_client_key_passphrase` (String, Sensitive) Passphrase for the client private key.
- `trace_monitor` (String) Raw JSON escape hatch for the Traces monitor query config. Write it with `jsonencode()`.
- `vmware_monitor` (String) Raw JSON escape hatch for the VMware monitor config (vcenterIdentifier, resourceFilters, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.
- `xcp_ng_monitor` (String) Raw JSON escape hatch for the XCP-ng monitor config (poolIdentifier - the pool's UUID, resourceFilters, ...). rollingTime takes the values listed for `metric_monitor`, read the same way. Write it with `jsonencode()`.

<a id="nestedatt--monitor_steps--criteria"></a>
### Nested Schema for `monitor_steps.criteria`

Required:

- `filter_condition` (String) How the filters combine: `All` (every filter must match) or `Any` (one match is enough). Allowed values: `All`, `Any`.
- `filters` (Attributes List) Conditions evaluated against the probe result. At least one filter is required. (see [below for nested schema](#nestedatt--monitor_steps--criteria--filters))
- `name` (String) Human-readable name of this criteria (e.g. `Check if online`).

Optional:

- `active_hours` (Attributes) Judge this criteria only on these days and between these times, on the clock of `active_hours_timezone`: the same hours on each day picked, as the dashboard's picker sets them. Outside them the criteria is skipped as a disabled one is, so what it opened resolves. Omit to judge it on every check. (see [below for nested schema](#nestedatt--monitor_steps--criteria--active_hours))
- `active_hours_timezone` (String) The IANA time zone `active_hours` are read in, e.g. `Europe/Oslo`. Required with `active_hours`: a project has no time zone of its own.
- `alerts` (Attributes List) Alert templates created when this criteria matches and `create_alerts` is true. Omit instead of passing an empty list. (see [below for nested schema](#nestedatt--monitor_steps--criteria--alerts))
- `change_monitor_status` (Boolean) Change the monitor status to `monitor_status_id` when this criteria matches. Defaults to false server-side.
- `create_alerts` (Boolean) Create the alerts declared in `alerts` when this criteria matches. Defaults to false server-side.
- `create_incidents` (Boolean) Create the incidents declared in `incidents` when this criteria matches. Defaults to false server-side.
- `description` (String) Description of what this criteria checks.
- `incident_grouping` (String) Raw JSON escape hatch for per-criteria incident grouping (Incoming Request monitors only; groupByJSONPath, resolvedWhenJSONPath, resolvedWhenValue). Write it with `jsonencode()`.
- `incidents` (Attributes List) Incident templates created when this criteria matches and `create_incidents` is true. Omit instead of passing an empty list. (see [below for nested schema](#nestedatt--monitor_steps--criteria--incidents))
- `is_enabled` (Boolean) Whether this criteria is evaluated. Defaults to true server-side.
- `monitor_status_id` (String) ID of the monitor status (e.g. Operational, Offline) to set when this criteria matches.
- `open_for_every_email` (Boolean) Incoming Email monitors only: every email that matches opens an incident (and an alert) of its own, instead of one at a time. A reply is added as a note to what its email opened, and the same email delivered twice opens one. Defaults to false server-side.
- `recovery_filter_condition` (String) How the `recovery_filters` combine: `All` (every one must match, the default) or `Any`. Allowed values: `All`, `Any`.
- `recovery_filters` (Attributes List) When this criteria recovers, if not as soon as its `filters` stop matching: filters with the same attributes as `filters`, such as `Response Time (in ms)` `Less Than` `300` evaluated over 10 minutes. Once the criteria has acted - the monitor has its status, or an incident or alert it opened is still open - it keeps acting on every check until these filters match. On a monitor that judges each series on its own, each series recovers on its own. Omit instead of passing an empty list. (see [below for nested schema](#nestedatt--monitor_steps--criteria--recovery_filters))

<a id="nestedatt--monitor_steps--criteria--filters"></a>
### Nested Schema for `monitor_steps.criteria.filters`

Required:

- `check_on` (String) What this filter inspects (e.g. `Is Online`, `Response Status Code`, `Response Time (in ms)`). Allowed values: `Response Time (in ms)`, `Packet Loss (in %)`, `Jitter (in ms)`, `Port DNS Lookup Time (in ms)`, `Port TCP Connect Time (in ms)`, `Response Status Code`, `Response Header`, `Response Header Value`, `Response Body`, `Is Online`, `Incoming Request`, `Server Process Name`, `Server Process Command`, `Server Process PID`, `Request Body`, `Request Header`, `Request Header Value`, `JavaScript Expression`, `Disk Usage (in %)`, `CPU Usage (in %)`, `Memory Usage (in %)`, `Load Average (1 minute)`, `Load Average (5 minute)`, `Load Average (15 minute)`, `Swap Usage (in %)`, `CPU IO Wait (in %)`, `Expires In Hours`, `Expires In Days`, `Is Self Signed Certificate`, `Is Expired Certificate`, `Is Valid Certificate`, `Is Not A Valid Certificate`, `Is Revoked Certificate`, `Is Request Timeout`, `Result Value`, `Error`, `Execution Time (in ms)`, `Screen Size`, `Browser Type`, `Log Count`, `Security Event Count`, `Span Count`, `Bad AI Answers (in %)`, `Bad AI Answers`, `AI Answers`, `Exception Count`, `New Exceptions`, `Regressed Exceptions`, `Exception Increase (in %)`, `Sessions With Exceptions (in %)`, `Sessions`, `Installs With Exceptions (in %)`, `Installs`, `Profile Count`, `Function Share (in %)`, `Metric Value`, `Email Subject`, `Email From Address`, `Email Body`, `Email To Address`, `Email Received`, `SNMP OID Value`, `SNMP OID Exists`, `SNMP OID Rate (per second)`, `SNMP Response Time (in ms)`, `SNMP Device Is Online`, `Device Is Reachable (ICMP)`, `ICMP Response Time (in ms)`, `ICMP Packet Loss (in %)`, `SNMP Walk Is Succeeding`, `SNMP Interface Is Down`, `SNMP Trap Received (Trap OID)`, `SNMP Interface Utilization (in %)`, `SNMP Interface Errors (per second)`, `SNMP Table Value`, `SNMP Table Row Count`, `SNMP Table Row Is Unhealthy`, `SNMP Trap Varbind Value`, `SNMP Transceiver Not Detected`, `SNMP Transceiver Past Alarm Threshold`, `SNMP Transceiver Past Warning Threshold`, `SNMP Transceiver Reading`, `SNMP Transceiver RX Power Drop (in dB)`, `SNMP Fibre Channel Counter (per second)`, `DNS Response Time (in ms)`, `DNS Is Online`, `DNS Record Value`, `DNSSEC Is Valid`, `DNS Record Exists`, `Domain Expires In Days`, `Domain Registrar`, `Domain Name Server`, `Domain Status Code`, `Domain Is Expired`, `DNSSEC Chain Is Valid`, `DNSSEC DNSKEY Record Exists`, `DNSSEC DS Record Exists At Parent`, `DNSSEC Signature Expires In Days`, `DNSSEC Resolver Consensus (AD Flag)`, `DNSSEC Nameservers Are Consistent`, `NTP Is Online`, `NTP Is Synchronized`, `NTP Stratum`, `NTP Clock Offset (in ms)`, `NTP Response Time (in ms)`, `NTP Root Dispersion (in ms)`, `SQL Is Online`, `SQL Query Row Count`, `SQL Query Scalar Value`, `SQL Query Execution Time (in ms)`, `SQL Query Error`, `Database Is Online`, `Database Metric`, `Database Collection Error`, `External Status Page Is Online`, `External Status Page Overall Status`, `External Status Page Component Status`, `External Status Page Active Incidents`, `External Status Page Response Time (in ms)`, `Connected Probes`, `Disconnected Probes`, `Probes Behind`.

Optional:

- `custom_code_monitor_options` (String) Raw JSON escape hatch for Custom Code and Synthetic monitor filter options (resultValuePath - the field of the returned data a `Result Value` filter compares, e.g. `status` or `data.items[0].value`: dots for nested fields, `[n]` for array items). Omit it to compare the whole value. Write it with `jsonencode()`.
- `database_monitor_options` (String) Raw JSON escape hatch for Database Health filter options (metricType). Required on every `Database Metric` filter — it names the series the threshold applies to. Write it with `jsonencode()`.
- `disk_path` (String) Disk path for `Disk Usage (in %)` filters on Server monitors (e.g. `/` or `C:`).
- `evaluate_over_time` (Boolean) Evaluate this filter over a time window instead of the latest probe result. A filter with no series of its own - `Response Body`, `Response Header`, `Response Header Value`, `JavaScript Expression` and `Is Request Timeout` on Website and API monitors, `Is Request Timeout` on Ping, IP and Port monitors - is judged from a record of whether it matched on each check.
- `evaluate_over_time_change_type` (String) With `evaluate_over_time_type` `Previous Check`, on a measured value: whether `evaluate_over_time_change_value` is an `Amount` in the check's own unit (`200` ms) or a `Percentage` of the previous check's value (`50` %). `Amount` when unset. Allowed values: `Amount`, `Percentage`.
- `evaluate_over_time_change_value` (Number) With `evaluate_over_time_type` `Previous Check`, on a measured value: how far from the previous check this check must be, in the direction of `filter_type` - above it for `Greater Than` and `Greater Than Or Equal To`, below it for `Less Than` and `Less Than Or Equal To`. 0 when unset: any rise or fall. `Equal To` and `Not Equal To` compare with the previous value itself, and `value` is not read.
- `evaluate_over_time_count_filter_type` (String) With `evaluate_over_time_type` `Count`, `Percentage` or `Status Changes`: how the number of checks that met the filter's condition (their share of the window's checks, in %, for `Percentage`; the times it changed between met and not met, for `Status Changes`) is compared with `evaluate_over_time_count_value`. `Greater Than` when unset. Allowed values: `Greater Than`, `Greater Than Or Equal To`, `Less Than`, `Less Than Or Equal To`, `Equal To`, `Not Equal To`.
- `evaluate_over_time_count_value` (Number) With `evaluate_over_time_type` `Count`, `Percentage` or `Status Changes`: the number `evaluate_over_time_count_filter_type` compares with, such as `30` failed checks. 0 when unset.
- `evaluate_over_time_minutes` (Number) Length of the evaluation window in minutes (used with `evaluate_over_time`).
- `evaluate_over_time_no_data_policy` (String) What the filter does while the evaluation window does not hold enough data to judge it — for example a monitor that has just been created. `Ignore` (the default) does not match, `Trigger` treats the missing data as the failure, and `Treat As Zero` compares the window as a single zero. Allowed values: `Ignore`, `Treat As Zero`, `Trigger`.
- `evaluate_over_time_percentile` (Number) With `evaluate_over_time_type` `Percentile`: which percentile of the window's values is compared with the filter's value, from 1 to 99 (95 when unset).
- `evaluate_over_time_type` (String) Aggregation applied over the evaluation window (e.g. `Average`, `Sum`, `Any Value`). `All Values` only matches once the window is actually covered by data, so give it a window at least twice the monitoring interval. True/false checks and the checks judged from whether they matched on each check (see `evaluate_over_time`) take `All Values`, `Any Value`, the counts and `Previous Check`; any other aggregation on them is evaluated as `All Values`. `Previous Check` compares each check with its probe's previous check, at most `evaluate_over_time_minutes` old: a measured value by `evaluate_over_time_change_type` and `evaluate_over_time_change_value`, a true/false or match-history check by whether it started to meet the filter's condition on this check. Allowed values: `Average`, `Sum`, `Maximum Value`, `Minimum Value`, `All Values`, `Any Value`, `Percentile`, `Count`, `Percentage`, `Status Changes`, `Previous Check`.
- `filter_type` (String) Comparison operator for the filter (e.g. `True`, `Equal To`, `Greater Than`). Allowed values: `Equal To`, `Not Equal To`, `Greater Than`, `Less Than`, `Greater Than Or Equal To`, `Less Than Or Equal To`, `Contains`, `Not Contains`, `Starts With`, `Ends With`, `Is Empty`, `Is Not Empty`, `True`, `False`, `Not Recieved In Minutes`, `Recieved In Minutes`, `Evaluates To True`, `Is Executing`, `Is Not Executing`, `Anomalously High`, `Anomalously Low`, `Anomalous`, `Forecast Above`, `Forecast Below`.
- `metric_monitor_options` (String) Raw JSON escape hatch for metric filter options (metricAlias, metricAggregationType, anomaly detection, ...). metricAggregationType is one of `Average`, `Sum`, `Maximum Value`, `Minimum Value`, `All Values` or `Any Value` - the window types `Percentile`, `Count`, `Percentage`, `Status Changes` and `Previous Check` are taken there too, though the dashboard offers a metric criteria only those six - and onNoDataPolicy one of `Ignore`, `Treat As Zero` or `Trigger`. One written another way (`avg`, `max`, `treat_as_zero`) is stored as the value it means and plans no change; any other value is refused at plan time. Write it with `jsonencode()`.
- `snmp_monitor_options` (String) Raw JSON escape hatch for SNMP filter options (oid, interfaceName, and for SNMP table criteria tableKey, tableColumnOid and tableRow). Write it with `jsonencode()`.
- `value` (String) Threshold or comparison value. Always a string — write numbers as strings (e.g. `"200"`).

<a id="nestedatt--monitor_steps--criteria--active_hours"></a>
### Nested Schema for `monitor_steps.criteria.active_hours`

Required:

- `days` (List of Number) The days the hours are on: Monday is `0`, Sunday `6`, e.g. `[0, 1, 2, 3, 4]` for Monday to Friday.
- `from` (String) When the hours begin each day, `HH:mm` on a 24-hour clock, e.g. `"08:00"`.
- `to` (String) When the hours end each day, `HH:mm`, e.g. `"18:00"`. Earlier than `from` ends the next morning: `"22:00"` to `"06:00"`.

<a id="nestedatt--monitor_steps--criteria--alerts"></a>
### Nested Schema for `monitor_steps.criteria.alerts`

Required:

- `description` (String) Description of the alert created when this criteria matches.
- `title` (String) Title of the alert created when this criteria matches.

Optional:

- `alert_severity_id` (String) ID of the alert severity to use.
- `auto_resolve_alert` (Boolean) Automatically resolve the alert when the criteria stops matching.
- `is_private` (Boolean) Mark the alert as private.
- `label_ids` (List of String) IDs of labels to attach to the alert. Omit instead of passing an empty list.
- `on_call_policy_ids` (List of String) IDs of on-call duty policies to execute when the alert is created. Omit instead of passing an empty list.
- `owner_team_ids` (List of String) IDs of teams to add as alert owners. Omit instead of passing an empty list.
- `owner_user_ids` (List of String) IDs of users to add as alert owners. Omit instead of passing an empty list.
- `remediation_notes` (String) Remediation notes attached to the alert.

<a id="nestedatt--monitor_steps--criteria--incidents"></a>
### Nested Schema for `monitor_steps.criteria.incidents`

Required:

- `description` (String) Description of the incident created when this criteria matches.
- `title` (String) Title of the incident created when this criteria matches.

Optional:

- `auto_resolve_incident` (Boolean) Automatically resolve the incident when the criteria stops matching.
- `incident_member_roles` (Attributes List) People given a role on each incident this criteria opens, such as an incident commander: one `{ role_id, user_id }` per person and role. A user who has left the project gets no role. Omit instead of passing an empty list. (see [below for nested schema](#nestedatt--monitor_steps--criteria--incidents--incident_member_roles))
- `incident_severity_id` (String) ID of the incident severity to use.
- `is_private` (Boolean) Mark the incident as private.
- `label_ids` (List of String) IDs of labels to attach to the incident. Omit instead of passing an empty list.
- `on_call_policy_ids` (List of String) IDs of on-call duty policies to execute when the incident is created. Omit instead of passing an empty list.
- `owner_team_ids` (List of String) IDs of teams to add as incident owners. Omit instead of passing an empty list.
- `owner_user_ids` (List of String) IDs of users to add as incident owners. Omit instead of passing an empty list.
- `remediation_notes` (String) Remediation notes attached to the incident.
- `show_incident_on_status_page` (Boolean) Show the incident on status pages this monitor is attached to.

<a id="nestedatt--monitor_steps--criteria--incidents--incident_member_roles"></a>
### Nested Schema for `monitor_steps.criteria.incidents.incident_member_roles`

Required:

- `role_id` (String) ID of the incident role.
- `user_id` (String) ID of the user given the role.

<a id="nestedatt--monitor_steps--criteria--recovery_filters"></a>
### Nested Schema for `monitor_steps.criteria.recovery_filters`

Required:

- `check_on` (String) What this filter inspects (e.g. `Is Online`, `Response Status Code`, `Response Time (in ms)`). Allowed values: `Response Time (in ms)`, `Packet Loss (in %)`, `Jitter (in ms)`, `Port DNS Lookup Time (in ms)`, `Port TCP Connect Time (in ms)`, `Response Status Code`, `Response Header`, `Response Header Value`, `Response Body`, `Is Online`, `Incoming Request`, `Server Process Name`, `Server Process Command`, `Server Process PID`, `Request Body`, `Request Header`, `Request Header Value`, `JavaScript Expression`, `Disk Usage (in %)`, `CPU Usage (in %)`, `Memory Usage (in %)`, `Load Average (1 minute)`, `Load Average (5 minute)`, `Load Average (15 minute)`, `Swap Usage (in %)`, `CPU IO Wait (in %)`, `Expires In Hours`, `Expires In Days`, `Is Self Signed Certificate`, `Is Expired Certificate`, `Is Valid Certificate`, `Is Not A Valid Certificate`, `Is Revoked Certificate`, `Is Request Timeout`, `Result Value`, `Error`, `Execution Time (in ms)`, `Screen Size`, `Browser Type`, `Log Count`, `Security Event Count`, `Span Count`, `Bad AI Answers (in %)`, `Bad AI Answers`, `AI Answers`, `Exception Count`, `New Exceptions`, `Regressed Exceptions`, `Exception Increase (in %)`, `Sessions With Exceptions (in %)`, `Sessions`, `Installs With Exceptions (in %)`, `Installs`, `Profile Count`, `Function Share (in %)`, `Metric Value`, `Email Subject`, `Email From Address`, `Email Body`, `Email To Address`, `Email Received`, `SNMP OID Value`, `SNMP OID Exists`, `SNMP OID Rate (per second)`, `SNMP Response Time (in ms)`, `SNMP Device Is Online`, `Device Is Reachable (ICMP)`, `ICMP Response Time (in ms)`, `ICMP Packet Loss (in %)`, `SNMP Walk Is Succeeding`, `SNMP Interface Is Down`, `SNMP Trap Received (Trap OID)`, `SNMP Interface Utilization (in %)`, `SNMP Interface Errors (per second)`, `SNMP Table Value`, `SNMP Table Row Count`, `SNMP Table Row Is Unhealthy`, `SNMP Trap Varbind Value`, `SNMP Transceiver Not Detected`, `SNMP Transceiver Past Alarm Threshold`, `SNMP Transceiver Past Warning Threshold`, `SNMP Transceiver Reading`, `SNMP Transceiver RX Power Drop (in dB)`, `SNMP Fibre Channel Counter (per second)`, `DNS Response Time (in ms)`, `DNS Is Online`, `DNS Record Value`, `DNSSEC Is Valid`, `DNS Record Exists`, `Domain Expires In Days`, `Domain Registrar`, `Domain Name Server`, `Domain Status Code`, `Domain Is Expired`, `DNSSEC Chain Is Valid`, `DNSSEC DNSKEY Record Exists`, `DNSSEC DS Record Exists At Parent`, `DNSSEC Signature Expires In Days`, `DNSSEC Resolver Consensus (AD Flag)`, `DNSSEC Nameservers Are Consistent`, `NTP Is Online`, `NTP Is Synchronized`, `NTP Stratum`, `NTP Clock Offset (in ms)`, `NTP Response Time (in ms)`, `NTP Root Dispersion (in ms)`, `SQL Is Online`, `SQL Query Row Count`, `SQL Query Scalar Value`, `SQL Query Execution Time (in ms)`, `SQL Query Error`, `Database Is Online`, `Database Metric`, `Database Collection Error`, `External Status Page Is Online`, `External Status Page Overall Status`, `External Status Page Component Status`, `External Status Page Active Incidents`, `External Status Page Response Time (in ms)`, `Connected Probes`, `Disconnected Probes`, `Probes Behind`.

Optional:

- `custom_code_monitor_options` (String) Raw JSON escape hatch for Custom Code and Synthetic monitor filter options (resultValuePath - the field of the returned data a `Result Value` filter compares, e.g. `status` or `data.items[0].value`: dots for nested fields, `[n]` for array items). Omit it to compare the whole value. Write it with `jsonencode()`.
- `database_monitor_options` (String) Raw JSON escape hatch for Database Health filter options (metricType). Required on every `Database Metric` filter — it names the series the threshold applies to. Write it with `jsonencode()`.
- `disk_path` (String) Disk path for `Disk Usage (in %)` filters on Server monitors (e.g. `/` or `C:`).
- `evaluate_over_time` (Boolean) Evaluate this filter over a time window instead of the latest probe result. A filter with no series of its own - `Response Body`, `Response Header`, `Response Header Value`, `JavaScript Expression` and `Is Request Timeout` on Website and API monitors, `Is Request Timeout` on Ping, IP and Port monitors - is judged from a record of whether it matched on each check.
- `evaluate_over_time_change_type` (String) With `evaluate_over_time_type` `Previous Check`, on a measured value: whether `evaluate_over_time_change_value` is an `Amount` in the check's own unit (`200` ms) or a `Percentage` of the previous check's value (`50` %). `Amount` when unset. Allowed values: `Amount`, `Percentage`.
- `evaluate_over_time_change_value` (Number) With `evaluate_over_time_type` `Previous Check`, on a measured value: how far from the previous check this check must be, in the direction of `filter_type` - above it for `Greater Than` and `Greater Than Or Equal To`, below it for `Less Than` and `Less Than Or Equal To`. 0 when unset: any rise or fall. `Equal To` and `Not Equal To` compare with the previous value itself, and `value` is not read.
- `evaluate_over_time_count_filter_type` (String) With `evaluate_over_time_type` `Count`, `Percentage` or `Status Changes`: how the number of checks that met the filter's condition (their share of the window's checks, in %, for `Percentage`; the times it changed between met and not met, for `Status Changes`) is compared with `evaluate_over_time_count_value`. `Greater Than` when unset. Allowed values: `Greater Than`, `Greater Than Or Equal To`, `Less Than`, `Less Than Or Equal To`, `Equal To`, `Not Equal To`.
- `evaluate_over_time_count_value` (Number) With `evaluate_over_time_type` `Count`, `Percentage` or `Status Changes`: the number `evaluate_over_time_count_filter_type` compares with, such as `30` failed checks. 0 when unset.
- `evaluate_over_time_minutes` (Number) Length of the evaluation window in minutes (used with `evaluate_over_time`).
- `evaluate_over_time_no_data_policy` (String) What the filter does while the evaluation window does not hold enough data to judge it — for example a monitor that has just been created. `Ignore` (the default) does not match, `Trigger` treats the missing data as the failure, and `Treat As Zero` compares the window as a single zero. Allowed values: `Ignore`, `Treat As Zero`, `Trigger`.
- `evaluate_over_time_percentile` (Number) With `evaluate_over_time_type` `Percentile`: which percentile of the window's values is compared with the filter's value, from 1 to 99 (95 when unset).
- `evaluate_over_time_type` (String) Aggregation applied over the evaluation window (e.g. `Average`, `Sum`, `Any Value`). `All Values` only matches once the window is actually covered by data, so give it a window at least twice the monitoring interval. True/false checks and the checks judged from whether they matched on each check (see `evaluate_over_time`) take `All Values`, `Any Value`, the counts and `Previous Check`; any other aggregation on them is evaluated as `All Values`. `Previous Check` compares each check with its probe's previous check, at most `evaluate_over_time_minutes` old: a measured value by `evaluate_over_time_change_type` and `evaluate_over_time_change_value`, a true/false or match-history check by whether it started to meet the filter's condition on this check. Allowed values: `Average`, `Sum`, `Maximum Value`, `Minimum Value`, `All Values`, `Any Value`, `Percentile`, `Count`, `Percentage`, `Status Changes`, `Previous Check`.
- `filter_type` (String) Comparison operator for the filter (e.g. `True`, `Equal To`, `Greater Than`). Allowed values: `Equal To`, `Not Equal To`, `Greater Than`, `Less Than`, `Greater Than Or Equal To`, `Less Than Or Equal To`, `Contains`, `Not Contains`, `Starts With`, `Ends With`, `Is Empty`, `Is Not Empty`, `True`, `False`, `Not Recieved In Minutes`, `Recieved In Minutes`, `Evaluates To True`, `Is Executing`, `Is Not Executing`, `Anomalously High`, `Anomalously Low`, `Anomalous`, `Forecast Above`, `Forecast Below`.
- `metric_monitor_options` (String) Raw JSON escape hatch for metric filter options (metricAlias, metricAggregationType, anomaly detection, ...). metricAggregationType is one of `Average`, `Sum`, `Maximum Value`, `Minimum Value`, `All Values` or `Any Value` - the window types `Percentile`, `Count`, `Percentage`, `Status Changes` and `Previous Check` are taken there too, though the dashboard offers a metric criteria only those six - and onNoDataPolicy one of `Ignore`, `Treat As Zero` or `Trigger`. One written another way (`avg`, `max`, `treat_as_zero`) is stored as the value it means and plans no change; any other value is refused at plan time. Write it with `jsonencode()`.
- `snmp_monitor_options` (String) Raw JSON escape hatch for SNMP filter options (oid, interfaceName, and for SNMP table criteria tableKey, tableColumnOid and tableRow). Write it with `jsonencode()`.
- `value` (String) Threshold or comparison value. Always a string — write numbers as strings (e.g. `"200"`).

## Import

Import an existing monitor by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_monitor.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_monitor.example <id>
```
