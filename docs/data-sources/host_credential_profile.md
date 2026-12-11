---
page_title: "oneuptime_host_credential_profile Data Source - oneuptime"
subcategory: "Infrastructure"
description: |-
  Reusable encrypted credentials for agentless (probe-based) host monitoring over SSH, WinRM, SNMP, or Redfish.
---

# oneuptime_host_credential_profile (Data Source)

Reusable encrypted credentials for agentless (probe-based) host monitoring over SSH, WinRM, SNMP, or Redfish.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one host credential profile may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_host_credential_profile" "example" {
  name = "Example host credential profile"
}

# Or by id:
data "oneuptime_host_credential_profile" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `auth_method` (String) How the probe authenticates to the host (SshKey, SshPassword, WinRmNtlm, WinRmBasic, SnmpV2c, SnmpV3, RedfishBasic).
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `description` (String) Friendly description for this credential profile.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_password_set` (Boolean) Whether a password is saved in this profile. Set by the server.
- `is_snmp_community_set` (Boolean) Whether an SNMP community string is saved in this profile. Set by the server.
- `is_snmp_v3_auth_key_set` (Boolean) Whether an SNMPv3 authentication key is saved in this profile. Set by the server.
- `is_snmp_v3_priv_key_set` (Boolean) Whether an SNMPv3 privacy key is saved in this profile. Set by the server.
- `is_ssh_passphrase_set` (Boolean) Whether an SSH key passphrase is saved in this profile. Set by the server.
- `is_ssh_private_key_set` (Boolean) Whether an SSH private key is saved in this profile. Set by the server.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `name` (String) Unique name of this credential profile within the project, shown when attaching credentials to a host.
- `protocol` (String) Agentless host monitoring protocol this profile is for: SSH, WinRM, SNMP, or Redfish.
- `snmp_v3_auth_protocol` (String) SNMPv3 authentication hash algorithm (SHA, SHA256, etc.).
- `snmp_v3_priv_protocol` (String) SNMPv3 encryption cipher (AES, AES256, etc.).
- `snmp_v3_security_level` (String) SNMPv3 USM security level: noAuthNoPriv, authNoPriv, or authPriv.
- `username` (String) Account name for SSH, WinRM, SNMPv3, or Redfish authentication.
- `win_rm_domain` (String) Optional Active Directory domain for WinRM NTLM authentication (leave empty for local or UPN accounts).

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `credentials_updated_at` (String) When the credentials in this profile were last updated. Set by the server.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `updated_at` (String) Date and Time when the object was updated.
