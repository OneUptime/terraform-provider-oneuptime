---
page_title: "oneuptime_cloud_savings_action Data Source - oneuptime"
subcategory: "Cloud"
description: |-
  Changes OneUptime proposes or makes in your connected clouds to act on a saving - stop an idle instance, delete an unattached disk, release an idle address, resize - with who approved each, whether it can be undone, and what the bill showed it saved. Written by OneUptime; not user-editable.
---

# oneuptime_cloud_savings_action (Data Source)

Changes OneUptime proposes or makes in your connected clouds to act on a saving - stop an idle instance, delete an unattached disk, release an idle address, resize - with who approved each, whether it can be undone, and what the bill showed it saved. Written by OneUptime; not user-editable.

Look one up by `id`, or by any of its other arguments: every argument you set must match, and exactly one cloud savings action may match them all - none, or more than one, is an error rather than an empty or arbitrary result.

## Example Usage

```terraform
data "oneuptime_cloud_savings_action" "example" {
  approved_by_user_id = data.oneuptime_user.example.id
}

# Or by id:
data "oneuptime_cloud_savings_action" "by_id" {
  id = "<id>"
}
```

## Schema

### Optional

- `approved_by_user_id` (String) ID of the person whose approval made the change, and who it ran as. The ID of a `oneuptime_user` (see the data source).
- `auto_remediation_rule_id` (String) ID of the AI rule for savings that proposed or made the change.
- `auto_remediation_rule_name` (String) The name of the AI rule for savings that proposed or made the change, as it was then.
- `cloud_account_id` (String) ID of the account the resource is in. The ID of a `oneuptime_cloud_account`.
- `cloud_connection_id` (String) ID of the connection the change is made through. The ID of a `oneuptime_cloud_connection`.
- `cloud_off_hours_schedule_id` (String) ID of the off-hours schedule that stopped the resource, for a schedule's stop. The ID of a `oneuptime_off_hours_schedule`.
- `cloud_resource_id` (String) ID of the resource the change is made to, when OneUptime holds it. The ID of a `oneuptime_cloud_resource`.
- `cost_after_daily` (Number) What the resource cost a day over the days read after the change, from its cloud's bill.
- `cost_before_daily` (Number) What the resource cost a day over the days before the change, from its cloud's bill.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the user who created this row (OneUptime writes it as root).
- `currency` (String) The currency the figures are in.
- `dismiss_reason` (String) Why the change was dismissed.
- `dismissed_by_user_id` (String) ID of the person who said no. The ID of a `oneuptime_user` (see the data source).
- `environment` (String) Whether the resource was Production, NonProduction or Unknown when the change was proposed, from its tags, its account and its labels.
- `failure_message` (String) Why the change, or its undo, failed, and what was done before it did.
- `final_snapshot` (Boolean) For a deleted disk: whether a final snapshot is taken first, which the disk can be made again from.
- `first_approved_by_user_id` (String) For a change that needs two approvals: ID of the first person who approved it. The ID of a `oneuptime_user` (see the data source).
- `from_configuration` (String) What the resource is before the change: a size, a class, a volume type.
- `id` (String) Look up by unique identifier. Leave unset to look up by the other arguments instead.
- `kind` (String) What the change does: StopInstance, StopDatabase, ChangeVolumeType, DeleteVolume, DeleteSnapshot, DeleteImage, ReleaseAddress, ResizeInstance or ResizeDatabase.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `measurement` (String) What the bill says of the change: Measuring, Realised, NotSeen or CannotMeasure.
- `monthly_savings` (Number) What the saving promised a month, in its currency.
- `origin` (String) Who started it: a Person who pressed Apply, an AI Rule, or an off-hours Schedule.
- `provider_value` (String) Which cloud the resource is in: 'aws', 'azure' or 'gcp'.
- `realised_monthly_savings` (Number) What the change saves a month as the bill shows it: the cost a day before less the cost a day after, made a month.
- `recommendation_id` (String) The recommender's own id of the saving the change acts on, kept after the saving is gone from the recommender.
- `region` (String) The Region or zone the resource is in; empty when none.
- `requested_by_user_id` (String) ID of the person who pressed Apply. The ID of a `oneuptime_user` (see the data source).
- `resource_id` (String) The resource as its cloud names it: an ARN, an ARM id, a full resource name.
- `resource_name` (String) What the resource is called.
- `resource_type` (String) What kind of resource it is, in its cloud's words.
- `saved_hours` (Number) For an off-hours stop: the hours the resource did not run.
- `status` (String) Where the change is: Proposed (waiting for an owner), Applying, Applied, AppliedWithoutAsking, Failed, Dismissed, Undoing, Undone, Expired, or Ended (an off-hours stop the schedule started again).
- `summary` (String) What was done, in a sentence: what the timeline shows.
- `to_configuration` (String) What the change makes it: a size, a class, a volume type.
- `undo` (String) Whether it can be undone: Undoable, FromSnapshot (made again from its final snapshot) or Never.
- `undone_by_user_id` (String) ID of the person who took the change back. The ID of a `oneuptime_user` (see the data source).

### Read-Only

- `applied_at` (String) When the change was made in the cloud.
- `approved_at` (String) When the change was approved.
- `created_at` (String) Date and Time when the object was created.
- `dismissed_at` (String) When the change was dismissed.
- `ended_at` (String) For an off-hours stop: when the schedule started the resource again.
- `expired_at` (String) When a waiting change was no longer needed.
- `failed_at` (String) When the change failed.
- `first_approved_at` (String) When the first of two approvals was given.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `measured_at` (String) When the bill was last read for the change.
- `next_step_at` (String) When the change's next step is taken, while it is applying or being undone.
- `progress` (String) Where the change is in its steps, and what it did: what undo puts back. A JSON value: read it with `jsondecode()`.
- `project_id` (String) ID of the project this change belongs to. The ID of a `oneuptime_project`.
- `target` (String) The resource as the change addresses it in its cloud: its id, Region or zone, and account. A JSON value: read it with `jsondecode()`.
- `undo_progress` (String) Where taking the change back is in its steps. A JSON value: read it with `jsondecode()`.
- `undone_at` (String) When the change was taken back.
- `updated_at` (String) Date and Time when the object was updated.
