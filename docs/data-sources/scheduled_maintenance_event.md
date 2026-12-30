---
page_title: "oneuptime_scheduled_maintenance_event Data Source - oneuptime"
subcategory: "Scheduled Maintenance"
description: |-
  Manage maintenance events for your project
---

# oneuptime_scheduled_maintenance_event (Data Source)

Manage maintenance events for your project

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one scheduled maintenance event may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_scheduled_maintenance_event" "example" {
  change_monitor_status_to_id = oneuptime_monitor_status.example.id
}

# Or by id:
data "oneuptime_scheduled_maintenance_event" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `change_monitor_status_to_id` (String) Relation to Monitor Status Object ID. The monitors attached to this event change to this status when the event starts, and back to operational when it ends. It can be changed until the event starts. The ID of a `oneuptime_monitor_status`.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `current_scheduled_maintenance_state_id` (String) Scheduled Maintenance State ID. The state the event currently is in. The ID of a `oneuptime_scheduled_maintenance_state`.
- `description` (String) Description of this scheduled event that will show up on Status Page. This is in markdown.
- `enable_reminders` (Boolean) Should reminder notifications be sent to owners while this maintenance event is still not complete? Reminders are sent based on the reminder rules configured for this project.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_owner_notified_of_resource_creation` (Boolean) Are owners notified of when this resource is created?
- `is_visible_on_status_page` (Boolean) Should this incident be visible on the status page?
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `reminder_notification_sent_count` (Number) How many reminder notifications have been sent to owners of this maintenance event so far.
- `scheduled_maintenance_number` (Number) Scheduled Maintenance Number.
- `scheduled_maintenance_number_with_prefix` (String) Scheduled maintenance number with prefix (e.g., 'SM-42' or '#42').
- `should_status_page_subscribers_be_notified_on_event_created` (Boolean) Should subscribers be notified about this event creation?
- `should_status_page_subscribers_be_notified_when_event_changed_to_ended` (Boolean) Should subscribers be notified about this event event is changed to ended?
- `should_status_page_subscribers_be_notified_when_event_changed_to_ongoing` (Boolean) Should subscribers be notified about this event event is changed to ongoing?
- `slug` (String) Friendly globally unique name for your object.
- `subscriber_notification_status_message` (String) Status message for subscriber notifications when event is scheduled - includes success messages, failure reasons, or skip reasons.
- `subscriber_notification_status_on_event_scheduled` (String) Status of notification sent to subscribers when event was scheduled.
- `title` (String) Title of this scheduled event.

### Read-Only

- `ceph_clusters` (Set of String) List of Ceph clusters affected by this event. IDs of `oneuptime_ceph_cluster` resources.
- `cloud_resources` (Set of String) List of cloud resources affected by this event. Their monitors open no incident or alert while it is in progress. IDs of `oneuptime_cloud_resource` resources.
- `created_at` (String) Date and Time when the object was created.
- `custom_fields` (String) Custom Fields on this resource. A JSON value: read it with `jsondecode()`.
- `data_store_ids` (String) The databases Data Observability watches that this maintenance affects: their data alerts stay quiet while it is on. A JSON value: read it with `jsondecode()`.
- `database_servers` (Set of String) List of databases affected by this event. IDs of `oneuptime_database` resources.
- `docker_hosts` (Set of String) List of Docker hosts affected by this event. IDs of `oneuptime_docker_host` resources.
- `docker_swarm_clusters` (Set of String) List of Docker Swarm clusters affected by this event. IDs of `oneuptime_docker_swarm_cluster` resources.
- `ends_at` (String) When does this event end?
- `hosts` (Set of String) List of hosts affected by this event. IDs of `oneuptime_host` resources.
- `iot_fleets` (Set of String) List of IoT fleets affected by this event. IDs of `oneuptime_iot_fleet` resources.
- `kubernetes_clusters` (Set of String) List of Kubernetes clusters affected by this event. IDs of `oneuptime_kubernetes_cluster` resources.
- `labels` (Set of String) Labels to group and filter by. IDs of `oneuptime_label` resources.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `monitors` (Set of String) List of monitors attached to this event. IDs of `oneuptime_monitor` resources.
- `network_sites` (Set of String) List of network sites affected by this event. Their descendants are covered too. IDs of `oneuptime_network_site` resources.
- `next_reminder_notification_at` (String) When will the next reminder notification be sent to owners of this maintenance event? This is set automatically based on the reminder rules configured for this project.
- `next_subscriber_notification_before_the_event_at` (String) When will the next notification to subscribers be sent out?
- `open_stack_clouds` (Set of String) List of OpenStack clouds affected by this event. IDs of `oneuptime_openstack_cloud` resources.
- `open_stack_parts` (String) The hypervisors and availability zones of an OpenStack cloud this maintenance is on. Only what those parts say stays quiet while it is on, and the cloud's other parts go on paging. Without any, an event linked to a cloud is about the whole of it. A JSON value: read it with `jsondecode()`.
- `podman_hosts` (Set of String) List of Podman hosts affected by this event. IDs of `oneuptime_podman_host` resources.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `proxmox_clusters` (Set of String) List of Proxmox clusters affected by this event. IDs of `oneuptime_proxmox_cluster` resources.
- `publish_on_status_page_at` (String) When this event first shows on its status pages and their subscribers hear about it. Left empty, it shows as soon as it is created.
- `send_subscriber_notifications_on_before_the_event` (String) Should subscribers be notified before the event? A JSON value: read it with `jsondecode()`.
- `services` (Set of String) List of services affected by this event. IDs of `oneuptime_service` resources.
- `starts_at` (String) When does this event start?
- `status_pages` (Set of String) List of status pages to show this event on. IDs of `oneuptime_status_page` resources.
- `storage_arrays` (Set of String) List of storage arrays affected by this event. IDs of `oneuptime_storage_array` resources.
- `updated_at` (String) Date and Time when the object was updated.
- `vmware_v_centers` (Set of String) List of vCenters affected by this event. IDs of `oneuptime_vcenter` resources.
- `xcp_ng_pools` (Set of String) List of XCP-ng pools affected by this event. IDs of `oneuptime_xcp_ng_pool` resources.
