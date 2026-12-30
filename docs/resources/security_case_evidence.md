---
page_title: "oneuptime_security_case_evidence Resource - oneuptime"
subcategory: "Security"
description: |-
  Files, links and security events kept on a security case as evidence, each with who added it and when: a file with the SHA-256 of what was uploaded, an event as OneUptime read it when it was kept.
---

# oneuptime_security_case_evidence (Resource)

Files, links and security events kept on a security case as evidence, each with who added it and when: a file with the SHA-256 of what was uploaded, an event as OneUptime read it when it was kept.

## Example Usage

```terraform
resource "oneuptime_security_case_evidence" "example" {
  kind             = "File"
  security_case_id = oneuptime_security_case.example.id
  name             = "Example security case evidence"
  description      = "Managed by Terraform"
}
```

## Schema

### Required

- `kind` (String) What the evidence is: a File uploaded to OneUptime, a Link to evidence kept somewhere else, or an Event bookmarked from Security Events. It can't be changed. Allowed values: `File`, `Link`, `Event`. Changing it makes Terraform replace the resource.
- `security_case_id` (String) ID of the case this evidence is kept on. The ID of a `oneuptime_security_case`. Changing it makes Terraform replace the resource.

### Optional

- `description` (String) What the evidence shows, and where and how it was collected.
- `file_id` (String) ID of the uploaded file, for File evidence: upload it first, then name it here. The ID of a `oneuptime_file`. Changing it makes Terraform replace the resource.
- `name` (String) What the evidence is, in a few words. A file's own name when none is given.
- `url` (String) Where the evidence is kept, for Link evidence: an http or https address. Changing it makes Terraform replace the resource.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the person who added the evidence. The ID of a `oneuptime_user` (see the data source).
- `event_snapshot` (String) For Event evidence: the security event as OneUptime read it when it was kept - its severity, class, message, who and where - and the hunt that found it. A JSON value: read it with `jsondecode()`.
- `event_time` (String) For Event evidence: when the security event happened.
- `event_uid` (String) For Event evidence: the security event's ID, as its source gave it.
- `file_name` (String) The file's name as it was uploaded, for File evidence.
- `file_size_in_bytes` (Number) The file's size as it was uploaded, in bytes.
- `file_type` (String) The file's type as it was uploaded, like text/plain.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this evidence belongs to. The ID of a `oneuptime_project`.
- `sha256` (String) The SHA-256 of the file's bytes as they were uploaded, in hex: compare it with a download's to check it is what was kept.

## Import

Import an existing security case evidence by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_security_case_evidence.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_security_case_evidence.example <id>
```
