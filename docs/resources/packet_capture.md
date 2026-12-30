---
page_title: "oneuptime_packet_capture Resource - oneuptime"
subcategory: "Probes"
description: |-
  A packet capture run on one of the project's probes, and the pcap file it produced. Captures and their files are deleted 7 days after they start.
---

# oneuptime_packet_capture (Resource)

A packet capture run on one of the project's probes, and the pcap file it produced. Captures and their files are deleted 7 days after they start.

~> **A change replaces it:** OneUptime has no update for this resource. When you change an attribute, Terraform deletes the record and creates a new one, with an `id` of its own.

## Example Usage

```terraform
resource "oneuptime_packet_capture" "example" {
  interface_name = "eth0"
  probe_id       = oneuptime_probe.example.id
}
```

## Schema

### Required

- `interface_name` (String) The network interface the probe captures on, as the probe reported it: "eth0", or "any" for every interface at once. Changing it makes Terraform replace the resource.
- `probe_id` (String) ID of the probe that runs the capture: one of the project's own probes, with packet capture turned on. The ID of a `oneuptime_probe`. Changing it makes Terraform replace the resource.

### Optional

- `bpf_filter` (String) A BPF filter expression - the capture-filter language of tcpdump and Wireshark - that decides which packets are kept: host 10.0.0.5 and tcp port 443. Empty keeps every packet. Changing it makes Terraform replace the resource.
- `max_duration_in_seconds` (Number) How long the capture runs, in seconds, at most: from 5 seconds to 30 minutes, and no longer than the probe allows. It stops earlier when it reaches its packet or file size limit. Defaults to `60`. Changing it makes Terraform replace the resource.
- `max_file_size_in_mb` (Number) The capture stops when its file reaches this many megabytes: from 1 to 25, and no more than the probe allows. The file is cut at the last whole packet. Defaults to `10`. Changing it makes Terraform replace the resource.
- `max_packets` (Number) The capture stops after this many packets: from 1 to 1,000,000. Defaults to `100000`. Changing it makes Terraform replace the resource.
- `network_device_id` (String) ID of the network device the capture was started from, if it was started from a device's page. The ID of a `oneuptime_network_device`. Changing it makes Terraform replace the resource.

### Read-Only

- `completed_at` (String) When the capture completed or failed. Managed by OneUptime.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `end_reason` (String) Why a completed capture stopped: "DurationReached", "PacketLimitReached", "FileSizeLimitReached", "StoppedFromDashboard" or "CaptureToolStopped". Managed by the probe.
- `file_size_in_bytes` (Number) The size of the pcap file in bytes. Managed by OneUptime.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) The interface and the filter of the capture, written by OneUptime: eth0: host 10.0.0.5.
- `packet_count` (Number) How many packets the file holds, counted by OneUptime from the file. Managed by OneUptime.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `started_at` (String) When the probe started capturing. Managed by OneUptime.
- `status` (String) Where the capture is: "Pending" (waiting for the probe), "Running" (the probe is capturing), "Completed" (the file is ready) or "Failed" (see Status Message). Managed by OneUptime and the probe.
- `status_message` (String) Why a capture failed - the interface is gone, the probe may not capture, the filter did not compile - or what the capture tool said when it stopped by itself. Managed by OneUptime and the probe.
- `stop_requested_at` (String) When someone pressed Stop on the running capture. The probe stops at its next check, within about ten seconds, and uploads what it captured. Managed by OneUptime.

## Import

Import an existing packet capture by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_packet_capture.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_packet_capture.example <id>
```
