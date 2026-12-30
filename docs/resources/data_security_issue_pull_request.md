---
page_title: "oneuptime_data_security_issue_pull_request Resource - oneuptime"
subcategory: "Data Security"
description: |-
  A pull request a person linked to a Data Security issue as its fix, which OneUptime follows to production as it follows OneUptime AI's.
---

# oneuptime_data_security_issue_pull_request (Resource)

A pull request a person linked to a Data Security issue as its fix, which OneUptime follows to production as it follows OneUptime AI's.

~> **A change replaces it:** OneUptime has no update for this resource. When you change an attribute, Terraform deletes the record and creates a new one, with an `id` of its own.

## Example Usage

```terraform
resource "oneuptime_data_security_issue_pull_request" "example" {
  data_security_issue_id = data.oneuptime_data_security_issue.example.id
  pull_request_url       = "https://www.example.com/path/to/resource?param=value"
}
```

## Schema

### Required

- `data_security_issue_id` (String) ID of the issue this pull request fixes. The ID of a `oneuptime_data_security_issue` (see the data source). Changing it makes Terraform replace the resource.
- `pull_request_url` (String) The pull request's page, on a repository the project connected under Code: GitHub, GitLab, Forgejo or Gitea. Changing it makes Terraform replace the resource.

### Read-Only

- `code_repository_id` (String) ID of the repository the pull request is in. Found by OneUptime from the address. The ID of a `oneuptime_code_repository`.
- `created_at` (String) Date and Time when the object was created.
- `created_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.
- `created_by_actor_type` (String) What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.
- `created_by_user_id` (String) ID of the person who linked the pull request to the issue. The ID of a `oneuptime_user` (see the data source).
- `deployed_at` (String) When the first recorded deploy that contains the pull request's merge commit ran. Written by OneUptime.
- `deployed_commit_sha` (String) The commit that deploy ran: the merge commit or a later one. Written by OneUptime.
- `deployed_version` (String) The version that deploy shipped, when it named one. Written by OneUptime.
- `id` (String) Unique identifier for the resource.
- `last_modified_at` (String) When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.
- `last_modified_by_actor_id` (String) ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.
- `last_modified_by_actor_type` (String) What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.
- `last_modified_by_user_id` (String) ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).
- `merge_commit_sha` (String) The commit the pull request merged as: what a deploy must contain to ship it. Written by OneUptime.
- `merged_at` (String) When the pull request merged. Written by OneUptime.
- `project_id` (String) ID of the project this pull request belongs to. The ID of a `oneuptime_project`.
- `pull_request_number` (Number) The pull request's number in its repository. Written by OneUptime.
- `repo_name` (String) Name of the repository. Written by OneUptime.
- `repo_organization_name` (String) Organization, user or group that owns the repository. Written by OneUptime.

## Import

Import an existing data security issue pull request by its id, with an `import` block (Terraform 1.5+, OpenTofu 1.6+):

```terraform
import {
  to = oneuptime_data_security_issue_pull_request.example
  id = "<id>"
}
```

or on the command line:

```shell
terraform import oneuptime_data_security_issue_pull_request.example <id>
```
