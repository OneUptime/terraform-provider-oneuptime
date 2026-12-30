---
page_title: "oneuptime_ai_rule Resource - oneuptime"
subcategory: "AI"
description: |-
  Which new incidents or alerts OneUptime AI investigates and fixes, and how. A rule investigates what it matches (right away, or only if still open after a wait), and fixes it or not, asking first or not. A fix may run the project's runbooks (only the rule's, when it names some), Bash commands on a Runner the rule picks, the tools of the project's external MCP servers (only the rule's, when it names some), and open fix and telemetry pull requests in the project's code repositories (only the rule's, when it names some). With no rule, OneUptime AI investigates every one, and fixes every one while automatic fixing is on. These were auto remediation rules, and investigation rules are AI rules now too. A rule whose Trigger Entity Type is Profile, Trace, Exception, Log or Metric decides the same about the problems OneUptime finds in a service's profiles, traces, exceptions, logs or metrics, matched by their service; their fix is a pull request in one of the project's code repositories.
---

# oneuptime_ai_rule (Resource)

Which new incidents or alerts OneUptime AI investigates and fixes, and how. A rule investigates what it matches (right away, or only if still open after a wait), and fixes it or not, asking first or not. A fix may run the project's runbooks (only the rule's, when it names some), Bash commands on a Runner the rule picks, the tools of the project's external MCP servers (only the rule's, when it names some), and open fix and telemetry pull requests in the project's code repositories (only the rule's, when it names some). With no rule, OneUptime AI investigates every one, and fixes every one while automatic fixing is on. These were auto remediation rules, and investigation rules are AI rules now too. A rule whose Trigger Entity Type is Profile, Trace, Exception, Log or Metric decides the same about the problems OneUptime finds in a service's profiles, traces, exceptions, logs or metrics, matched by their service; their fix is a pull request in one of the project's code repositories.

~> **Renamed:** this resource was called `oneuptime_auto_remediation_rule` before. The old name still works, but is deprecated. To switch, rename the resource in your configuration and add a `moved` block, so Terraform keeps the existing ai rule:

```terraform
moved {
  from = oneuptime_auto_remediation_rule.example
  to   = oneuptime_ai_rule.example
}
```

## Example Usage

```terraform
resource "oneuptime_ai_rule" "example" {
  name                = "Example ai rule"
  trigger_entity_type = "Incident"
  description         = "Managed by Terraform"
}
```

## Schema

### Required

- `name` (String) Name of this AI rule.
- `trigger_entity_type` (String) Which kind of signal this rule decides about: Incident or Alert - or Profile, the slow code OneUptime finds in a service's profiles, or Trace, the slow and failing operations OneUptime finds in a service's traces, or Exception, the new and rising exceptions OneUptime finds in a service, or Log, the error, missing and noisy logs OneUptime finds in a service's logs, or Metric, the problems OneUptime finds in a service's metrics, or DataSecurityIssue, a Data Security check that failed on a store, or CloudSaving, a saving OneUptime finds in a cloud account. Allowed values: `Incident`, `Alert`, `Profile`, `Trace`, `Exception`, `Log`, `Metric`, `DataSecurityIssue`, `CloudSaving`. Changing it makes Terraform replace the resource.

### Optional

- `ai_composes_commands` (Boolean) Kept for rules saved before rules were simplified: the AI investigates the incident/alert and composes Bash commands for the rule's Runner and Command Runners, and the rule does nothing else. Suggest mode proposes a command plan for one-click approval; FullAuto mode may execute commands inline, but only ones matching the command allowlist. A OneUptime AI rule now composes commands on its Runner when it picks one, so new rules leave this off. Defaults to `false`.
- `ai_context` (String) Notes OneUptime AI reads after the project's AI context when it works on what this rule matches. Markdown, at most 5,000 characters. An AI rule for savings cannot have any.
- `ai_selects_runbook` (Boolean) Kept for rules saved before rules were simplified: an AI planning run reads the incident/alert context and picks the most applicable runbook (from the attached candidates, or all enabled runbooks when none are attached), always proposing it for approval, and the rule does nothing else. Every OneUptime AI rule now lets AI pick a runbook on its own, so new rules leave this off. Defaults to `false`.
- `alert_severities` (Set of String) Only trigger for alerts with these severities (alert rules only). Leave empty to match any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_alert_severity` resources.
- `auto_resolve_on_verified_recovery` (Boolean) When verification confirms the monitors recovered inside the window, automatically resolve the incident/alert. Off by default — the timeline note is posted either way. Defaults to `false`.
- `cloud_saving_action_groups` (String) Savings AI rules only: match savings whose change is one of these: Stop (idle instances and databases), ChangeVolumeType (gp2 to gp3), Resize (instances and databases), DeleteVolume (unattached disks, after a final snapshot). Leave empty to match every change. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `cloud_saving_autonomy` (String) Savings AI rules only: what OneUptime AI does with the cloud savings this rule matches that it can act on through the account's cloud connection. Off: nothing on its own. Suggest: proposed to an owner of the resource. WithoutAsking: made, up to the rule's monthly limit, on resources known not to be production, and only when it can be undone; anything else is proposed. Left out of a create, Suggest. Allowed values: `Off`, `Suggest`, `WithoutAsking`.
- `cloud_saving_environments` (String) Savings AI rules only: match savings on resources in these environments: Production, NonProduction or Unknown, as their tags, their account and their labels say. Leave empty to match any environment. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `cloud_saving_monthly_limit` (Number) Savings AI rules only: the most a saving may be worth a month, in its currency, for OneUptime AI to make it without asking, from 0 to 10000000. A saving worth more is proposed instead. Empty is a limit of 500.
- `cloud_saving_providers` (String) Savings AI rules only: match savings in these clouds: aws, azure or gcp. Leave empty to match every cloud. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `code_repositories` (Set of String) The code repositories OneUptime AI may read while it investigates and fixes what this rule matches, and open the rule's pull requests in. Leave empty to let it use every repository the project has connected. IDs of `oneuptime_code_repository` resources.
- `command_allowlist` (String) Glob patterns for commands the AI may execute WITHOUT human approval under FullAuto (for example: systemctl restart *). Commands that do not match are proposed for one-click approval instead. Destructive commands are always refused by the built-in policy. A JSON value: write it with `jsonencode()`.
- `command_runners` (Set of String) Kept for rules saved before rules were simplified: more Runners the AI may target with composed commands, besides the rule's Runner. A Runner runs a rule's commands only when the rule names it. IDs of `oneuptime_runner` resources.
- `criteria` (String) The conditions that decide what this rule applies to. While a rule has them, it goes by them alone, and its settings (the patterns and lists it can match by) say the same or are empty. What is written last counts: a setting written without criteria changes what the rule applies to, the other settings then hold what the conditions said, and criteria becomes null. A change that settings cannot say, such as one to a rule whose conditions are combined with Any or compared with DoesNotContain, is refused. So is a write of criteria and settings that say different things. To go by settings again, send them together with criteria as null. A JSON value: write it with `jsonencode()`.
- `data_categories` (String) Data Security AI rules only: match issues whose data types are of at least one of these categories: Contact and identity, Government ID, Financial, Health, Secrets and credentials, Special category or Business confidential. Leave empty to match any data. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_security_analyze` (String) Data Security AI rules only: whether OneUptime AI analyzes the issues this rule matches on its own - what is wrong, what it puts at risk and how to fix it, written on the issue's timeline. Off or WithoutAsking: an analysis changes nothing. Left out of a create, WithoutAsking. Allowed values: `Off`, `WithoutAsking`.
- `data_security_check_groups` (String) Data Security AI rules only: match issues of checks in these groups: Exposure, Encryption, Recovery, Visibility, Access, Data hygiene, Telemetry, Residency or AI. Leave empty to match any group. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_security_checks` (String) Data Security AI rules only: match issues of these checks, by their ids (public-read, secrets-in-telemetry). Leave empty to match any check. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_security_contain` (String) Data Security AI rules only: how OneUptime AI contains the issues this rule matches - a scrub rule that hides a telemetry issue's data from now on. Off; Suggest, proposed for one-click approval; or WithoutAsking, made on its own and undone with one press. A change of who can reach data runs without asking only where a rule names it, and deleting data never does. Left out of a create, Suggest. Allowed values: `Off`, `Suggest`, `WithoutAsking`.
- `data_security_fix` (String) Data Security AI rules only: whether OneUptime AI fixes the cause of the issues this rule matches with a pull request in one of the project's code repositories. Off; Suggest, offered for a person to open; or WithoutAsking, opened on its own for review. Nothing is ever merged. Left out of a create, Suggest. Allowed values: `Off`, `Suggest`, `WithoutAsking`.
- `data_security_judge` (String) Data Security AI rules only: whether OneUptime AI judges what the issues this rule matches rest on - which findings are real, who owns the store. Off; Suggest, proposed for a person to confirm; or WithoutAsking, recorded on its own and set back with one press. Left out of a create, Suggest. Allowed values: `Off`, `Suggest`, `WithoutAsking`.
- `data_security_severities` (String) Data Security AI rules only: match issues of these severities: Critical, High, Medium or Low. Leave empty to match any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_store_environments` (String) Data Security AI rules only: match issues on stores that serve these environments: Production, Staging, Development, Test or Unknown. Leave empty to match any environment. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_store_kinds` (String) Data Security AI rules only: match issues on stores of these kinds (AWS S3 Bucket, Logs). Leave empty to match any kind. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_store_labels` (Set of String) Data Security AI rules only: match issues on stores that carry at least one of these labels. Leave empty to match any label. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `data_store_providers` (String) Data Security AI rules only: match issues on stores of these providers: aws, azure, gcp, self-managed or oneuptime. Leave empty to match any provider. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `data_store_sensitivities` (String) Data Security AI rules only: match issues on stores of these sensitivities: Restricted, Confidential, Internal or Public. Leave empty to match any sensitivity. A rule that has criteria goes by them until a setting like this one is written: see criteria. A JSON value: write it with `jsonencode()`.
- `description` (String) Description of this AI rule.
- `description_pattern` (String) Case-insensitive regex matched against the entity's description. Leave empty to match any description. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `execution_mode` (String) How a rule that fixes asks. Suggest asks before fixing: every fix the rule starts waits for one-click human approval. FullAuto fixes without asking: OneUptime AI fixes on its own where the cluster's or resource's AI agent page allows, a runbook it picks from the ones the rule names starts right away (one it picks from all of the project's runbooks still waits for approval), a change through an MCP server the rule names is made right away (through any of the project's MCP servers, it still waits for approval), and a rule that runs its runbooks every time starts them immediately. Allowed values: `Suggest`, `FullAuto`. Defaults to `Suggest`.
- `external_mcp_servers` (Set of String) The external MCP servers OneUptime AI may use while it investigates and fixes what this rule matches (an investigation uses only their tools that read). Leave empty to let it use all of the project's MCP servers; changes through them are then always proposed for approval first. IDs of `oneuptime_external_mcp_server` resources.
- `fixes` (Boolean) Whether OneUptime AI fixes the incidents or alerts this rule matches, the way its Execution Mode says. Off, the rule only investigates them. With enabled rules, an incident is fixed only when a rule that fixes matches it. On by default. Defaults to `true`.
- `incident_severities` (Set of String) Only trigger for incidents with these severities (incident rules only). Leave empty to match any severity. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_incident_severity` resources.
- `investigates` (Boolean) Whether OneUptime AI investigates the incidents or alerts this rule matches. With enabled rules that investigate, only their matches are investigated. Off, the rule only fixes, and does not change which incidents are investigated. The dashboard turns it on for every rule; left out of an API write, it is off. Defaults to `false`.
- `is_enabled` (Boolean) Whether this rule is enabled. Defaults to `true`.
- `labels` (Set of String) Only trigger for incidents/alerts that carry at least one of these labels. Leave empty to match any label. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `llm_provider_id` (String) ID of the LLM provider OneUptime AI uses for everything this rule starts. Empty: the project's default provider, else the global one. The ID of a `oneuptime_llm_provider`.
- `monitor_labels` (Set of String) Only trigger when the incident/alert's monitor carries at least one of these labels — the natural way to scope rules to environments (e.g. staging vs production). Leave empty to match any monitor label. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `monitors` (Set of String) Only trigger for incidents/alerts from these monitors. Leave empty to match any monitor. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_monitor` resources.
- `only_if_open_after_minutes` (Number) Investigate only incidents or alerts still open this many minutes after they were created: OneUptime AI waits that long, then investigates if it is still open. Leave empty to investigate right away. When several rules match, the shortest wait decides. At most 1440 minutes (a day).
- `open_code_fix_pull_requests` (Boolean) When an investigation of an incident or alert this rule matches finds the cause in your code, OneUptime AI opens a pull request with the fix, for review. Nothing is merged. Acts only while fixing new incidents (or alerts) automatically is on. On by default. Defaults to `true`.
- `open_telemetry_pull_requests` (Boolean) When missing logs, traces or metrics stop an investigation of an incident or alert this rule matches, OneUptime AI opens a pull request that adds them, for review. Nothing is merged. Acts only while fixing new incidents (or alerts) automatically is on. On by default. Defaults to `true`.
- `remediation_action` (String) OneUptimeAI (the default): OneUptime AI fixes the matched incident or alert - on the Kubernetes clusters and infrastructure it is linked to, the way each one's AI agent page allows, with the project's runbooks (only the rule's Runbooks when it names some) and with commands on the rule's Runner when it picks one. Runbooks: the rule starts every one of its Runbooks for every match, without OneUptime AI deciding. Whether a person approves first is the rule's Execution Mode. Allowed values: `OneUptimeAI`, `Runbooks`. Defaults to `OneUptimeAI`.
- `runbooks` (Set of String) The runbooks OneUptime AI may pick and run for this rule. Leave empty to let it pick any of the project's runbooks. A rule whose Fix With is Runbooks starts every one of them for every match instead. IDs of `oneuptime_runbook` resources.
- `runner_id` (String) ID of the Runner OneUptime AI runs this rule's Bash commands on: one of the project's own Runners. Empty means none: OneUptime AI runs no commands of its own for the rule. Commands on the affected Kubernetes cluster or host always go through its AI agent. The ID of a `oneuptime_runner`.
- `service_labels` (Set of String) Profile, Trace, Exception, Log, Metric and Data Security AI rules only: match what OneUptime found in a service that carries at least one of these labels. Leave empty to match any label. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_label` resources.
- `service_name_pattern` (String) Profile, Trace, Exception, Log, Metric and Data Security AI rules only: case-insensitive regex matched against the name of the service OneUptime found the problem in. Leave empty to match any name. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `services` (Set of String) Profile, Trace, Exception, Log, Metric and Data Security AI rules only: match what OneUptime found in one of these services - for a Data Security issue, on a store that is the service's telemetry. Leave empty to match any service. A rule that has criteria goes by them until a setting like this one is written: see criteria. IDs of `oneuptime_service` resources.
- `title_pattern` (String) Case-insensitive regex matched against the entity's title. Leave empty to match any title. A rule that has criteria goes by them until a setting like this one is written: see criteria.
- `verification_window_minutes` (Number) How long after the runbook starts the subject's monitors get to recover before verification fails. Defaults to 15 minutes.

### Read-Only

- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) User ID who created this object. The ID of a `oneuptime_user` (see the data source).
- `emptied_limits` (String) The lists this rule was limited to whose every record was deleted since: each list, the deleted records' names, how many and when. Deleting the last record a list held would make the rule match every record instead, so OneUptime switched the rule off and wrote this. It is cleared when the rule is switched on again; until a list named here holds a record again, switching the rule on must say what the list holds in the same update. Written by OneUptime; any value sent for it is refused. A JSON value: read it with `jsondecode()`.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `project_id` (String) ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.

## Import

Import an existing ai rule by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_ai_rule.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_ai_rule.example <id>
```
