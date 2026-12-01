---
page_title: "oneuptime_incoming_call_policy Resource - oneuptime"
subcategory: "On-Call & Escalation"
description: |-
  Manage incoming call routing policies with escalation rules for on-call teams
---

# oneuptime_incoming_call_policy (Resource)

Manage incoming call routing policies with escalation rules for on-call teams

## Example Usage

```terraform
resource "oneuptime_incoming_call_policy" "example" {
  name        = "Example incoming call policy"
  description = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Any friendly name of this policy.

### Optional

- `description` (String) Friendly description that will help you remember.
- `greeting_language` (String) The language the policy's voice messages are written in. Calls speak them, and OneUptime's own words, in a voice of that language when the policy's Twilio config speaks with one of OneUptime's call voices. Leave it empty for English. Allowed values: `en`, `de`, `fr`, `es`, `it`, `pt`, `nl`, `da`, `no`, `sv`, `ru`, `ja`, `ko`, `zh-CN`, `zh-TW`, `hi`, `ar`.
- `greeting_message` (String) Custom TTS greeting message for incoming calls.
- `is_enabled` (Boolean) Enable or disable this incoming call policy. Defaults to `true`.
- `labels` (Set of String) Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.
- `no_answer_message` (String) Message when escalation is exhausted and no one answers.
- `no_one_available_message` (String) Message when no one is on-call or reachable.
- `project_call_sms_config_id` (String) ID of the project-level Twilio configuration. If set, uses this config instead of global config and billing does not apply. The ID of a `oneuptime_call_and_sms_config`.
- `repeat_policy_if_no_one_answers` (Boolean) Restart from first rule if all fail. Defaults to `false`.
- `repeat_policy_if_no_one_answers_times` (Number) How many more times the escalation rules ring again from the first when nobody answers: a whole number of 1 or more while Repeat Policy If No One Answers is on. Defaults to `1`.

### Read-Only

- `call_provider_phone_number_id` (String) The call provider's ID for the phone number (e.g., Twilio SID).
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `phone_number_area_code` (String) Area code of the phone number.
- `phone_number_country_code` (String) Country code of the phone number (US, GB, etc.).
- `phone_number_purchased_at` (String) When the phone number was purchased.
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.
- `routing_phone_number` (String) The phone number for incoming calls to this policy.
- `slug` (String) Friendly globally unique name for your object.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing incoming call policy by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_incoming_call_policy.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_incoming_call_policy.example <id>
```
