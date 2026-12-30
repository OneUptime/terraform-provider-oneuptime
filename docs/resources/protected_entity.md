---
page_title: "oneuptime_protected_entity Resource - oneuptime"
subcategory: "Security"
description: |-
  Users, hosts, containers, IP addresses, domains and files that security playbooks never contain and the blocklist never blocks, such as break-glass accounts, domain controllers, VPN gateways, office addresses and your own domains.
---

# oneuptime_protected_entity (Resource)

Users, hosts, containers, IP addresses, domains and files that security playbooks never contain and the blocklist never blocks, such as break-glass accounts, domain controllers, VPN gateways, office addresses and your own domains.

## Example Usage

```terraform
resource "oneuptime_protected_entity" "example" {
  entity_type = "User"
  value       = "This is an example of longer text content that might be stored in this field."
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `entity_type` (String) User, Host, Container, IP Address, Domain or File Hash: what the value names. Allowed values: `User`, `Host`, `Container`, `IP Address`, `Domain`, `File Hash`.
- `value` (String) The user's sign-in name, the host's name or the container's, matched whatever the case. * stands for any run of characters: svc-* protects every service account. A container in Kubernetes is written as its namespace and its pod, such as kube-system/coredns-*, and kube-system/* protects every pod of the namespace. For an IP Address, an IPv4 or IPv6 address or a range such as 203.0.113.0/24, which protects every address inside it. For a Domain, a name such as status.example.com, or *.example.com to protect every name under it as well. For a File Hash, the file's MD5, SHA-1 or SHA-256 hash.

### Optional

- `description` (String) Why it is protected, for whoever reads the list later.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the person who protected it. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this protected entity belongs to. The ID of a `oneuptime_project`.

## Import

Import an existing protected entity by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_protected_entity.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_protected_entity.example <id>
```
