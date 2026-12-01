---
page_title: "oneuptime_log_scrub_rule Resource - oneuptime"
subcategory: "Logs, Traces & Metrics"
description: |-
  Configure rules to automatically detect and scrub sensitive data (PII) from logs at ingest time.
---

# oneuptime_log_scrub_rule (Resource)

Configure rules to automatically detect and scrub sensitive data (PII) from logs at ingest time.

## Example Usage

```terraform
resource "oneuptime_log_scrub_rule" "example" {
  name         = "Example log scrub rule"
  pattern_type = "email"
  description  = "Managed by Terraform"
}
```

<a id="order"></a>
## Order

`sort_order` is this log scrub rule's place among the log scrub rules of its project, lowest first. Setting it places this log scrub rule and moves no other, so a configuration that numbers every log scrub rule of a project is applied exactly as written, whatever order the provider's writes land in, and the next plan is empty. For example, over a `for_each` of `local.log_scrub_rules`:

```terraform
sort_order = index(local.log_scrub_rules, each.key) + 1
```

- Give each log scrub rule a number of its own: two log scrub rules at one number are shown the older first.
- A log scrub rule created without `sort_order` goes after the last one of its project.
- Deleting a log scrub rule leaves a gap in the numbers, which changes nothing: log scrub rules go by their numbers, not by counting.
- Moving a log scrub rule in the OneUptime Dashboard numbers the project's log scrub rules 1..n again; the next plan shows that as changes to `sort_order`.


## Schema

### Required

- `name` (String) Friendly name for this scrub rule.
- `pattern_type` (String) The type of sensitive data to detect: email, creditCard, ssn, phoneNumber, ipAddress, postalCode (UK and Canadian postcodes, and US ZIP codes beside a word or under a key that names them), coordinates (latitude and longitude pairs, and a lone coordinate beside a word or under a key that names it), sensitiveKeys (the whole value of every attribute whose key looks sensitive, such as password or token), namedKeys (the whole value of the attributes in attributeKeys), or custom (the regular expression in customRegex). Any other value is refused: it would scrub nothing. Allowed values: `email`, `creditCard`, `ssn`, `phoneNumber`, `ipAddress`, `postalCode`, `coordinates`, `sensitiveKeys`, `namedKeys`, `custom`.

### Optional

- `attribute_keys` (String) The attributes this rule reads, each by its key or a dotted prefix of it (customer_name, request.headers). A Named Attributes rule hides the whole value of each; any other pattern looks for its matches only in their values. Empty for every attribute. A JSON value: write it with `jsonencode()`.
- `custom_regex` (String) The regular expression a 'custom' rule scrubs, written without slashes or flags and matched case-sensitively. Required when patternType is 'custom': a pattern that is empty, does not compile, or matches empty text is refused. Ignored for the other pattern types.
- `description` (String) Description of what this scrub rule does.
- `fields_to_scrub` (String) Which log fields to scrub: 'body' (the log message), 'attributes' (attribute values), or 'both', the default. A sensitiveKeys rule always scrubs attribute values, whatever this says. Defaults to `both`.
- `is_enabled` (Boolean) Whether this scrub rule is active. Defaults to `true`.
- `scrub_action` (String) How to scrub matched data: 'redact' replaces it with [REDACTED] (the default), 'mask' partially hides it, 'hash' replaces it with a short hash of the value. Allowed values: `mask`, `hash`, `redact`. Defaults to `redact`.
- `service_id` (String) ID of the service whose logs this rule scrubs: a rule that names a service scrubs only the logs that service sends. Null scrubs the logs of every service in the project. The ID of a `oneuptime_service`.
- `sort_order` (Number) Where this rule is applied among the project's log scrub rules, lowest number first. A new rule is added to the end of the list. Setting a number places it there and moves no other one: two at one number are read the older first. In the dashboard, drag the rows to reorder them. See [Order](#order).

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this log scrub rule. The ID of a `oneuptime_user` (see the data source).
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of the project this log scrub rule belongs to. The ID of a `oneuptime_project`.
- `proof` (String) Written by OneUptime: how this rule was proven to hide what Data Security found, on the very logs it was found in - the records read, the values that held the data and the share of other values it changed. It counts only while the rule is unchanged. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.

## Import

Import an existing log scrub rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_log_scrub_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_log_scrub_rule.example <id>
```
