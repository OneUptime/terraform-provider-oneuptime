---
page_title: "oneuptime_scheduled_maintenance_template Data Source - oneuptime"
subcategory: "Scheduled Maintenance"
description: |-
  Manage scheduled maintenance templates for your project
---

# oneuptime_scheduled_maintenance_template (Data Source)

Manage scheduled maintenance templates for your project

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one scheduled maintenance template may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_scheduled_maintenance_template" "example" {
  change_monitor_status_to_id = oneuptime_monitor_status.example.id
}

# Or by id:
data "oneuptime_scheduled_maintenance_template" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `change_monitor_status_to_id` (String) Relation to Monitor Status Object ID. All monitors connected to this incident will be changed to this status when the event is ongoing. The ID of a `oneuptime_monitor_status`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) Description of this scheduled event that will show up on Status Page. This is a markdown field.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_recurring_event` (Boolean) Is this a recurring event?
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `should_status_page_subscribers_be_notified_on_event_created` (Boolean) Should subscribers be notified about this event creation?
- `should_status_page_subscribers_be_notified_when_event_changed_to_ended` (Boolean) Should subscribers be notified about this event event is changed to ended?
- `should_status_page_subscribers_be_notified_when_event_changed_to_ongoing` (Boolean) Should subscribers be notified about this event event is changed to ongoing?
- `slug` (String) Friendly globally unique name for your object.
- `template_description` (String) Description of the Scheduled Maintenance Template.
- `template_name` (String) Name of the Scheduled Maintenance Template.
- `timezone` (String) The IANA time zone the recurring schedule is read in, such as Europe/Berlin or America/New_York. Every event keeps the first event's time of day there, also after the clocks change for daylight saving time, and a monthly event keeps its day of the month. Left out when the template is created, it is the time zone in the creator's profile, or UTC when no person creates it (an API key or a workflow). Templates created before templates had a time zone are read in UTC.
- `title` (String) Title of this scheduled event.

### Read-Only

- `ceph_clusters` (Set of String) List of Ceph clusters to pre-populate on maintenance events created from this template. IDs of `oneuptime_ceph_cluster` resources.
- `cloud_resources` (Set of String) List of cloud resources to pre-populate on maintenance events created from this template. IDs of `oneuptime_cloud_resource` resources.
- `created_at` (String) Date and Time when the object was created.
- `custom_fields` (String) Custom Fields on this resource. A JSON value: read it with `jsondecode()`.
- `database_servers` (Set of String) List of databases to pre-populate on maintenance events created from this template. IDs of `oneuptime_database` resources.
- `docker_hosts` (Set of String) List of Docker hosts to pre-populate on maintenance events created from this template. IDs of `oneuptime_docker_host` resources.
- `docker_swarm_clusters` (Set of String) List of Docker Swarm clusters to pre-populate on maintenance events created from this template. IDs of `oneuptime_docker_swarm_cluster` resources.
- `first_event_ends_at` (String) When does the first event end?
- `first_event_scheduled_at` (String) When would you like to schedule the first event?
- `first_event_starts_at` (String) When does the first event start?
- `hosts` (Set of String) List of hosts to pre-populate on maintenance events created from this template. IDs of `oneuptime_host` resources.
- `iot_fleets` (Set of String) List of IoT fleets to pre-populate on maintenance events created from this template. IDs of `oneuptime_iot_fleet` resources.
- `kubernetes_clusters` (Set of String) List of Kubernetes clusters to pre-populate on maintenance events created from this template. IDs of `oneuptime_kubernetes_cluster` resources.
- `labels` (Set of String) Labels to group and filter by. IDs of `oneuptime_label` resources.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `monitors` (Set of String) List of monitors attached to this event. IDs of `oneuptime_monitor` resources.
- `network_sites` (Set of String) List of network sites to pre-populate on maintenance events created from this template. Their descendants are covered too. IDs of `oneuptime_network_site` resources.
- `open_stack_clouds` (Set of String) List of OpenStack clouds to pre-populate on maintenance events created from this template. IDs of `oneuptime_openstack_cloud` resources.
- `podman_hosts` (Set of String) List of Podman hosts to pre-populate on maintenance events created from this template. IDs of `oneuptime_podman_host` resources.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `proxmox_clusters` (Set of String) List of Proxmox clusters to pre-populate on maintenance events created from this template. IDs of `oneuptime_proxmox_cluster` resources.
- `recurring_interval` (String) How often should this event recur? A JSON value: read it with `jsondecode()`.
- `schedule_next_event_at` (String) When is the next event scheduled?
- `send_subscriber_notifications_on_before_the_event` (String) Should subscribers be notified before the event? A JSON value: read it with `jsondecode()`.
- `services` (Set of String) List of services to pre-populate on maintenance events created from this template. IDs of `oneuptime_service` resources.
- `status_pages` (Set of String) List of status pages to show this event on. IDs of `oneuptime_status_page` resources.
- `storage_arrays` (Set of String) List of storage arrays to pre-populate on maintenance events created from this template. IDs of `oneuptime_storage_array` resources.
- `updated_at` (String) Date and Time when the object was updated.
- `vmware_v_centers` (Set of String) List of vCenters to pre-populate on maintenance events created from this template. IDs of `oneuptime_vcenter` resources.
- `xcp_ng_pools` (Set of String) List of XCP-ng pools to pre-populate on maintenance events created from this template. IDs of `oneuptime_xcp_ng_pool` resources.
