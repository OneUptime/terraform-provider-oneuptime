---
page_title: "oneuptime_data_store Data Source - oneuptime"
subcategory: "Data Security"
description: |-
  Every bucket, database, warehouse and telemetry stream Data Security knows: what sensitive data it holds, who can reach it and how it is configured.
---

# oneuptime_data_store (Data Source)

Every bucket, database, warehouse and telemetry stream Data Security knows: what sensitive data it holds, who can reach it and how it is configured.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one data store may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_data_store" "example" {
  name = "Example data store"
}

# Or by id:
data "oneuptime_data_store" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `cloud_account_id` (String) The cloud account the store belongs to, for a cloud store. The ID of a `oneuptime_cloud_account`.
- `cloud_account_number` (String) The cloud's own id for the account: an AWS account id, an Azure subscription id or a Google Cloud project id.
- `cloud_connection_id` (String) The cloud connection that reads the store's configuration, if any. The ID of a `oneuptime_cloud_connection`.
- `cloud_resource_id` (String) The cloud resource the store was discovered from, if any. The ID of a `oneuptime_cloud_resource`.
- `content_scan_status` (String) How the last content scan ended, or why it could not run.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this data store. The ID of a `oneuptime_user` (see the data source).
- `database_server_id` (String) The Database product server the store is, for a self-managed database. The ID of a `oneuptime_database`.
- `description` (String) What the store is for, in your team's words.
- `discovered_from` (String) How OneUptime found the store: cloud inventory, the Database product, telemetry, the service map, or added by hand.
- `environment` (String) Which environment the store serves: Production, Staging, Development, Test or Unknown. Read from its tags and name; people may set it.
- `estimated_records` (Number) An estimate of how many records with sensitive data the store holds, from its samples.
- `exposure` (String) Where the store sits relative to the internet and other organizations: Public, Other accounts, Internet reachable, Private or Unknown.
- `family` (String) The store's family: object storage, database, warehouse, search, cache, file system, snapshot or telemetry.
- `finding_count` (Number) How many data types were found at how many locations.
- `highest_issue_severity` (String) The severity of the store's worst open issue.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `is_ai_data` (Boolean) The store holds data used to train or ground an AI model.
- `is_archived` (Boolean) The store is gone from its cloud or source; it is kept with its history.
- `is_content_scan_enabled` (Boolean) Whether Data Security samples the store's content. Configuration checks run either way.
- `is_public_by_design` (Boolean) The store is meant to be public, such as a website's assets. Public access checks pass for it.
- `is_table_health_enabled` (Boolean) Data Observability collects the store's tables every few minutes: their columns, row counts, sizes and when they last changed. Only the catalog is read, never a row.
- `kind` (String) What kind of store it is: an S3 bucket, an RDS instance, a PostgreSQL database, a service's logs. A create takes every kind but Security Events, Network Flows, Security Address Vault and Security User Vault: OneUptime adds those stores itself, once the project has such data.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `legal_basis` (String) The store's lawful basis under GDPR Article 6, for the record of processing: Consent, Contract, Legal obligation, Vital interests, Public task or Legitimate interests.
- `name` (String) The store's name: a bucket, database, dataset or service name.
- `object_count` (Number) How many objects, rows or documents the store holds, when known.
- `open_issue_count` (Number) How many of the store's issues are open.
- `probe_connection_variable` (String) For a database scanned from a probe: the environment variable on that probe that holds its connection string. The connection string itself never reaches OneUptime.
- `provider_resource_id` (String) The store's id in its cloud: an ARN, an Azure resource id or a Google Cloud resource name.
- `provider_value` (String) Where the store lives: aws, azure, gcp, self-managed or oneuptime.
- `purpose` (String) Why the store holds personal data, for the GDPR record of processing.
- `region` (String) The region the store lives in.
- `retention` (String) How long data is kept in the store, for the GDPR record of processing.
- `risk_score` (Number) The risk score of the store's worst open issue, from 0 to 100.
- `scan_probe_id` (String) A probe that scans the store's content from inside your network instead of OneUptime's workers. The ID of a `oneuptime_probe`.
- `sensitivity` (String) How sensitive the store is: Restricted, Confidential, Internal or Public, from the most sensitive data type found in it.
- `sensitivity_override` (String) A sensitivity people set by hand, which the store is treated as instead of what the scans found.
- `service_id` (String) The telemetry service whose logs, traces, exceptions, replays or AI conversations the store is. The ID of a `oneuptime_service`.
- `size_in_bytes` (Number) How much data the store holds, from the metrics already collected.
- `store_key` (String) What identifies the store within the project: its provider, kind and native id. One row per store, however often it is discovered.
- `table_health_asset_count` (Number) How many tables and views the last collection found.
- `table_health_database_name` (String) The database on that server the Database Agent reads for Data Observability.
- `table_health_database_server_id` (String) The database server whose Database Agent reads this database for Data Observability. The ID of a `oneuptime_database`.
- `table_health_message` (String) Why the last collection failed, or what it had to leave out.
- `table_health_status` (String) How the last collection of the store's tables ended: Collected, or Failed.
- `watched_paths` (String) The paths of a bucket Data Observability watches like tables, one per line.

### Read-Only

- `cloud_tags` (String) The store's tags or labels in its cloud. A JSON value: read it with `jsondecode()`.
- `configuration_read_at` (String) When the store's configuration and access were last read.
- `content_scanned_at` (String) When the store's content was last sampled.
- `created_at` (String) Date and Time when the object was created.
- `data_categories` (String) The categories of those data types. A JSON value: read it with `jsondecode()`.
- `data_subjects` (String) The categories of people the store's data is about, for the record of processing: Customers, Users, Prospects, Website visitors, Employees, Job applicants, Contractors, Business contacts, Patients, Students, Children or Members of the public. A JSON value: read it with `jsondecode()`.
- `data_type_ids` (String) The data types found in the store with at least Medium confidence. A JSON value: read it with `jsondecode()`.
- `first_seen_at` (String) When OneUptime first found the store.
- `labels` (Set of String) Labels to group and filter by. IDs of `oneuptime_label` resources.
- `last_activity_at` (String) When a service was last seen using the store, as the project's traces say.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_seen_at` (String) When OneUptime last found the store.
- `new_personal_data_columns` (String) Columns added lately whose names say they hold personal data, as a collection saw them appear. A JSON value: read it with `jsondecode()`.
- `next_content_scan_at` (String) When the store's content is next sampled.
- `posture` (String) What the store's configuration says about its safety: public access, encryption, backups, logging and the rest. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of the project this data store belongs to. The ID of a `oneuptime_project`.
- `scan_exclusions` (String) Path prefixes, tables or attribute keys the content scan skips. A JSON value: read it with `jsondecode()`.
- `subject_countries` (String) Countries whose people's data the store holds, from country-bound data types (ISO 3166-1 alpha-2). A JSON value: read it with `jsondecode()`.
- `table_health_attempted_at` (String) When the last collection of the store's tables ended, whether it collected them or failed.
- `table_health_collected_at` (String) When Data Observability last collected the store's tables.
- `table_health_removed_at` (String) When the database was removed from Data Observability. Data Security keeps it, with its connection and what its scans found.
- `table_health_skipped_tables` (String) The tables the database keeps refusing, skipped until their next try: what is not read of each, why, and when it is asked again. A JSON value: read it with `jsondecode()`.
- `updated_at` (String) Date and Time when the object was updated.
- `watched_tables` (String) The tables of a Microsoft Dataverse environment Data Observability watches beside its core business tables and its own custom tables: logical names, such as msdyn_workorder. A JSON value: read it with `jsondecode()`.
