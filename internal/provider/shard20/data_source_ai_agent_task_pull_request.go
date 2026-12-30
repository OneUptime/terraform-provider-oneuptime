package shard20

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
    "context"
    "encoding/json"
    "fmt"
    "net/http"

    "github.com/hashicorp/terraform-plugin-framework/datasource"
    "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
    "github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ datasource.DataSource = &AiAgentTaskPullRequestDataSource{}

func NewAiAgentTaskPullRequestDataSource() datasource.DataSource {
    return &AiAgentTaskPullRequestDataSource{}
}

// AiAgentTaskPullRequestDataSource defines the data source implementation.
type AiAgentTaskPullRequestDataSource struct {
    client *Client
}

// AiAgentTaskPullRequestDataSourceModel describes the data source data model.
type AiAgentTaskPullRequestDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    AiAgentId types.String `tfsdk:"ai_agent_id"`
    AiRunId types.String `tfsdk:"ai_run_id"`
    BaseRefName types.String `tfsdk:"base_ref_name"`
    CarriedAlertIds types.String `tfsdk:"carried_alert_ids"`
    CarriedIncidentIds types.String `tfsdk:"carried_incident_ids"`
    CiStatus types.String `tfsdk:"ci_status"`
    CiStatusAt types.String `tfsdk:"ci_status_at"`
    CodeRepositoryId types.String `tfsdk:"code_repository_id"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    DeployedAt types.String `tfsdk:"deployed_at"`
    DeployedCommitSha types.String `tfsdk:"deployed_commit_sha"`
    DeployedVersion types.String `tfsdk:"deployed_version"`
    Description types.String `tfsdk:"description"`
    HeadRefName types.String `tfsdk:"head_ref_name"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    MergeCommitSha types.String `tfsdk:"merge_commit_sha"`
    MergedAt types.String `tfsdk:"merged_at"`
    NextSyncAt types.String `tfsdk:"next_sync_at"`
    ProductionCheck types.String `tfsdk:"production_check"`
    ProductionStatus types.String `tfsdk:"production_status"`
    ProductionStatusAt types.String `tfsdk:"production_status_at"`
    ProductionSummary types.String `tfsdk:"production_summary"`
    ProjectId types.String `tfsdk:"project_id"`
    PullRequestId types.Number `tfsdk:"pull_request_id"`
    PullRequestNumber types.Number `tfsdk:"pull_request_number"`
    PullRequestState types.String `tfsdk:"pull_request_state"`
    PullRequestUrl types.String `tfsdk:"pull_request_url"`
    RepoName types.String `tfsdk:"repo_name"`
    RepoOrganizationName types.String `tfsdk:"repo_organization_name"`
    RunnerVerificationStatus types.String `tfsdk:"runner_verification_status"`
    RunnerVerificationSummary types.String `tfsdk:"runner_verification_summary"`
    SecurityCaseId types.String `tfsdk:"security_case_id"`
    Title types.String `tfsdk:"title"`
    UpdatedAt types.String `tfsdk:"updated_at"`
}

func (d *AiAgentTaskPullRequestDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_ai_agent_task_pull_request"
}

func (d *AiAgentTaskPullRequestDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Pull requests created by AI agents during task execution. Look up an existing ai agent task pull request by `id`, or by any of its other arguments (`ai_agent_id`, `ai_run_id`, `base_ref_name`, ...): each one set must match, and exactly one ai agent task pull request may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "ai_agent_id": schema.StringAttribute{
                MarkdownDescription: "ID of the AI Agent that created this pull request. Null when it was proposed from an AI chat conversation. The ID of a `oneuptime_ai_agent`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_ai_agent"),
            },
            "ai_run_id": schema.StringAttribute{
                MarkdownDescription: "ID of the AIRun (runType CodeFix) this pull request was opened by.",
                Optional: true,
                Computed: true,
            },
            "base_ref_name": schema.StringAttribute{
                MarkdownDescription: "The target branch for the pull request.",
                Optional: true,
                Computed: true,
            },
            "carried_alert_ids": schema.StringAttribute{
                MarkdownDescription: "IDs of the alerts this pull request carries: the subject of the AI chat it was opened from. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "carried_incident_ids": schema.StringAttribute{
                MarkdownDescription: "IDs of the incidents this pull request carries: the subject of the AI chat it was opened from. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "ci_status": schema.StringAttribute{
                MarkdownDescription: "Rolled-up conclusion of the repository's own CI check runs on this pull request (Pending, Green, Red, ExpectedFailureObserved for should-fail regression-test PRs, NoCiConfigured). Null until the sync job first polls check runs. Written by AIAgent:SyncPullRequestStates — never by users.",
                Optional: true,
                Computed: true,
            },
            "ci_status_at": schema.StringAttribute{
                MarkdownDescription: "When the CI status last changed.",
                Computed: true,
            },
            "code_repository_id": schema.StringAttribute{
                MarkdownDescription: "ID of the Code Repository this pull request was created in. The ID of a `oneuptime_code_repository`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_code_repository"),
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                Computed: true,
            },
            "created_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.",
                Optional: true,
                Computed: true,
            },
            "created_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.",
                Optional: true,
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "deployed_at": schema.StringAttribute{
                MarkdownDescription: "When the first recorded deploy that contains the fix ran. Written by the server.",
                Computed: true,
            },
            "deployed_commit_sha": schema.StringAttribute{
                MarkdownDescription: "The commit that deploy ran: the fix's merge commit or a later one. Written by the server.",
                Optional: true,
                Computed: true,
            },
            "deployed_version": schema.StringAttribute{
                MarkdownDescription: "The version that deploy reported, when it reported one. Written by the server.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Description/body of the pull request.",
                Optional: true,
                Computed: true,
            },
            "head_ref_name": schema.StringAttribute{
                MarkdownDescription: "The branch name of the pull request (source branch).",
                Optional: true,
                Computed: true,
            },
            "last_modified_at": schema.StringAttribute{
                MarkdownDescription: "When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.",
                Computed: true,
            },
            "last_modified_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "merge_commit_sha": schema.StringAttribute{
                MarkdownDescription: "The commit GitHub merged the pull request as. The fix is in production once a recorded deploy contains this commit. Written by the server when the pull request merges.",
                Optional: true,
                Computed: true,
            },
            "merged_at": schema.StringAttribute{
                MarkdownDescription: "When GitHub merged the pull request. Written by the server.",
                Computed: true,
            },
            "next_sync_at": schema.StringAttribute{
                MarkdownDescription: "When OneUptime next reads this open pull request's state and CI from its host. Empty: on the next sync. Written by OneUptime, never by users.",
                Computed: true,
            },
            "production_check": schema.StringAttribute{
                MarkdownDescription: "What production is watched for once the fix merges: Exception (the exception stops), Performance (the operation it names gets faster), Recurrence (the monitor stops raising incidents or alerts) or Telemetry (the spans and log fields it adds arrive). Empty on a watched fix of an exception from before the column existed. Written by the server when the pull request merges.",
                Optional: true,
                Computed: true,
            },
            "production_status": schema.StringAttribute{
                MarkdownDescription: "Whether the merged fix worked in production: AwaitingDeploy, Watching, Verified, Regressed or Unverifiable. Written by the server, which watches what the fix was for (Production Check) once a recorded deploy contains the fix.",
                Optional: true,
                Computed: true,
            },
            "production_status_at": schema.StringAttribute{
                MarkdownDescription: "When the production status last changed. Written by the server.",
                Computed: true,
            },
            "production_summary": schema.StringAttribute{
                MarkdownDescription: "What the production check found, in a sentence: the deploy that shipped the fix and what it measured before and since. Written by the server.",
                Optional: true,
                Computed: true,
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of the project this pull request belongs to. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "pull_request_id": schema.NumberAttribute{
                MarkdownDescription: "The unique ID of the pull request from the hosting platform.",
                Optional: true,
                Computed: true,
            },
            "pull_request_number": schema.NumberAttribute{
                MarkdownDescription: "The pull request number (e.g., #123).",
                Optional: true,
                Computed: true,
            },
            "pull_request_state": schema.StringAttribute{
                MarkdownDescription: "Current state of the pull request (open, closed, merged).",
                Optional: true,
                Computed: true,
            },
            "pull_request_url": schema.StringAttribute{
                MarkdownDescription: "URL to the pull request on the hosting platform.",
                Optional: true,
                Computed: true,
            },
            "repo_name": schema.StringAttribute{
                MarkdownDescription: "Name of the repository.",
                Optional: true,
                Computed: true,
            },
            "repo_organization_name": schema.StringAttribute{
                MarkdownDescription: "Organization or username that owns the repository.",
                Optional: true,
                Computed: true,
            },
            "runner_verification_status": schema.StringAttribute{
                MarkdownDescription: "Outcome of the Runner-side build/test verification that ran against the fix BEFORE this pull request opened (Passed, Failed, Skipped when the repository has no verification commands configured). Distinct from CI Status, which mirrors the repository's own CI checks after the PR exists. Written by the Runner at record time — never by users.",
                Optional: true,
                Computed: true,
            },
            "runner_verification_summary": schema.StringAttribute{
                MarkdownDescription: "Human-readable summary of the Runner-side verification (which commands ran, what failed, how many repair attempts were used). Written by the Runner at record time.",
                Optional: true,
                Computed: true,
            },
            "security_case_id": schema.StringAttribute{
                MarkdownDescription: "ID of the security case this pull request fixes, when Fix With AI opened it from the case.",
                Optional: true,
                Computed: true,
            },
            "title": schema.StringAttribute{
                MarkdownDescription: "Title of the pull request.",
                Optional: true,
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
        },
    }
}

func (d *AiAgentTaskPullRequestDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
    // Prevent panic if the provider has not been configured.
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*Client)

    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Data Source Configure Type",
            fmt.Sprintf("Expected *Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
        )

        return
    }

    d.client = client
}

func (d *AiAgentTaskPullRequestDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data AiAgentTaskPullRequestDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.AiAgentId.IsNull() && !data.AiAgentId.IsUnknown() {
        filters["aiAgentId"] = data.AiAgentId.ValueString()
        filterNames = append(filterNames, "ai_agent_id = "+fmt.Sprintf("%q", data.AiAgentId.ValueString()))
    }
    if !data.AiRunId.IsNull() && !data.AiRunId.IsUnknown() {
        filters["aiRunId"] = data.AiRunId.ValueString()
        filterNames = append(filterNames, "ai_run_id = "+fmt.Sprintf("%q", data.AiRunId.ValueString()))
    }
    if !data.BaseRefName.IsNull() && !data.BaseRefName.IsUnknown() {
        filters["baseRefName"] = data.BaseRefName.ValueString()
        filterNames = append(filterNames, "base_ref_name = "+fmt.Sprintf("%q", data.BaseRefName.ValueString()))
    }
    if !data.CiStatus.IsNull() && !data.CiStatus.IsUnknown() {
        filters["ciStatus"] = data.CiStatus.ValueString()
        filterNames = append(filterNames, "ci_status = "+fmt.Sprintf("%q", data.CiStatus.ValueString()))
    }
    if !data.CodeRepositoryId.IsNull() && !data.CodeRepositoryId.IsUnknown() {
        filters["codeRepositoryId"] = data.CodeRepositoryId.ValueString()
        filterNames = append(filterNames, "code_repository_id = "+fmt.Sprintf("%q", data.CodeRepositoryId.ValueString()))
    }
    if !data.CreatedByActorId.IsNull() && !data.CreatedByActorId.IsUnknown() {
        filters["createdByActorId"] = data.CreatedByActorId.ValueString()
        filterNames = append(filterNames, "created_by_actor_id = "+fmt.Sprintf("%q", data.CreatedByActorId.ValueString()))
    }
    if !data.CreatedByActorType.IsNull() && !data.CreatedByActorType.IsUnknown() {
        filters["createdByActorType"] = data.CreatedByActorType.ValueString()
        filterNames = append(filterNames, "created_by_actor_type = "+fmt.Sprintf("%q", data.CreatedByActorType.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }
    if !data.DeployedCommitSha.IsNull() && !data.DeployedCommitSha.IsUnknown() {
        filters["deployedCommitSha"] = data.DeployedCommitSha.ValueString()
        filterNames = append(filterNames, "deployed_commit_sha = "+fmt.Sprintf("%q", data.DeployedCommitSha.ValueString()))
    }
    if !data.DeployedVersion.IsNull() && !data.DeployedVersion.IsUnknown() {
        filters["deployedVersion"] = data.DeployedVersion.ValueString()
        filterNames = append(filterNames, "deployed_version = "+fmt.Sprintf("%q", data.DeployedVersion.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.HeadRefName.IsNull() && !data.HeadRefName.IsUnknown() {
        filters["headRefName"] = data.HeadRefName.ValueString()
        filterNames = append(filterNames, "head_ref_name = "+fmt.Sprintf("%q", data.HeadRefName.ValueString()))
    }
    if !data.LastModifiedByActorId.IsNull() && !data.LastModifiedByActorId.IsUnknown() {
        filters["lastModifiedByActorId"] = data.LastModifiedByActorId.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_id = "+fmt.Sprintf("%q", data.LastModifiedByActorId.ValueString()))
    }
    if !data.LastModifiedByActorType.IsNull() && !data.LastModifiedByActorType.IsUnknown() {
        filters["lastModifiedByActorType"] = data.LastModifiedByActorType.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_type = "+fmt.Sprintf("%q", data.LastModifiedByActorType.ValueString()))
    }
    if !data.LastModifiedByUserId.IsNull() && !data.LastModifiedByUserId.IsUnknown() {
        filters["lastModifiedByUserId"] = data.LastModifiedByUserId.ValueString()
        filterNames = append(filterNames, "last_modified_by_user_id = "+fmt.Sprintf("%q", data.LastModifiedByUserId.ValueString()))
    }
    if !data.MergeCommitSha.IsNull() && !data.MergeCommitSha.IsUnknown() {
        filters["mergeCommitSha"] = data.MergeCommitSha.ValueString()
        filterNames = append(filterNames, "merge_commit_sha = "+fmt.Sprintf("%q", data.MergeCommitSha.ValueString()))
    }
    if !data.ProductionCheck.IsNull() && !data.ProductionCheck.IsUnknown() {
        filters["productionCheck"] = data.ProductionCheck.ValueString()
        filterNames = append(filterNames, "production_check = "+fmt.Sprintf("%q", data.ProductionCheck.ValueString()))
    }
    if !data.ProductionStatus.IsNull() && !data.ProductionStatus.IsUnknown() {
        filters["productionStatus"] = data.ProductionStatus.ValueString()
        filterNames = append(filterNames, "production_status = "+fmt.Sprintf("%q", data.ProductionStatus.ValueString()))
    }
    if !data.ProductionSummary.IsNull() && !data.ProductionSummary.IsUnknown() {
        filters["productionSummary"] = data.ProductionSummary.ValueString()
        filterNames = append(filterNames, "production_summary = "+fmt.Sprintf("%q", data.ProductionSummary.ValueString()))
    }
    if !data.PullRequestId.IsNull() && !data.PullRequestId.IsUnknown() {
        filters["pullRequestId"] = LookupNumber(data.PullRequestId)
        filterNames = append(filterNames, "pull_request_id = "+data.PullRequestId.ValueBigFloat().String())
    }
    if !data.PullRequestNumber.IsNull() && !data.PullRequestNumber.IsUnknown() {
        filters["pullRequestNumber"] = LookupNumber(data.PullRequestNumber)
        filterNames = append(filterNames, "pull_request_number = "+data.PullRequestNumber.ValueBigFloat().String())
    }
    if !data.PullRequestState.IsNull() && !data.PullRequestState.IsUnknown() {
        filters["pullRequestState"] = data.PullRequestState.ValueString()
        filterNames = append(filterNames, "pull_request_state = "+fmt.Sprintf("%q", data.PullRequestState.ValueString()))
    }
    if !data.PullRequestUrl.IsNull() && !data.PullRequestUrl.IsUnknown() {
        filters["pullRequestUrl"] = data.PullRequestUrl.ValueString()
        filterNames = append(filterNames, "pull_request_url = "+fmt.Sprintf("%q", data.PullRequestUrl.ValueString()))
    }
    if !data.RepoName.IsNull() && !data.RepoName.IsUnknown() {
        filters["repoName"] = data.RepoName.ValueString()
        filterNames = append(filterNames, "repo_name = "+fmt.Sprintf("%q", data.RepoName.ValueString()))
    }
    if !data.RepoOrganizationName.IsNull() && !data.RepoOrganizationName.IsUnknown() {
        filters["repoOrganizationName"] = data.RepoOrganizationName.ValueString()
        filterNames = append(filterNames, "repo_organization_name = "+fmt.Sprintf("%q", data.RepoOrganizationName.ValueString()))
    }
    if !data.RunnerVerificationStatus.IsNull() && !data.RunnerVerificationStatus.IsUnknown() {
        filters["runnerVerificationStatus"] = data.RunnerVerificationStatus.ValueString()
        filterNames = append(filterNames, "runner_verification_status = "+fmt.Sprintf("%q", data.RunnerVerificationStatus.ValueString()))
    }
    if !data.RunnerVerificationSummary.IsNull() && !data.RunnerVerificationSummary.IsUnknown() {
        filters["runnerVerificationSummary"] = data.RunnerVerificationSummary.ValueString()
        filterNames = append(filterNames, "runner_verification_summary = "+fmt.Sprintf("%q", data.RunnerVerificationSummary.ValueString()))
    }
    if !data.SecurityCaseId.IsNull() && !data.SecurityCaseId.IsUnknown() {
        filters["securityCaseId"] = data.SecurityCaseId.ValueString()
        filterNames = append(filterNames, "security_case_id = "+fmt.Sprintf("%q", data.SecurityCaseId.ValueString()))
    }
    if !data.Title.IsNull() && !data.Title.IsUnknown() {
        filters["title"] = data.Title.ValueString()
        filterNames = append(filterNames, "title = "+fmt.Sprintf("%q", data.Title.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the ai agent task pull request up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the ai agent task pull request up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "aiAgentId": true,
        "aiRunId": true,
        "baseRefName": true,
        "carriedAlertIds": true,
        "carriedIncidentIds": true,
        "ciStatus": true,
        "ciStatusAt": true,
        "codeRepositoryId": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "deployedAt": true,
        "deployedCommitSha": true,
        "deployedVersion": true,
        "description": true,
        "headRefName": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "mergeCommitSha": true,
        "mergedAt": true,
        "nextSyncAt": true,
        "productionCheck": true,
        "productionStatus": true,
        "productionStatusAt": true,
        "productionSummary": true,
        "projectId": true,
        "pullRequestId": true,
        "pullRequestNumber": true,
        "pullRequestState": true,
        "pullRequestUrl": true,
        "repoName": true,
        "repoOrganizationName": true,
        "runnerVerificationStatus": true,
        "runnerVerificationSummary": true,
        "securityCaseId": true,
        "title": true,
        "updatedAt": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/ai-agent-task-pull-request/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read ai_agent_task_pull_request, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No ai agent task pull request found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read ai_agent_task_pull_request: %s", err))
            return
        }
        if wrapper, ok := itemResponse["data"].(map[string]interface{}); ok {
            item = wrapper
        } else {
            item = itemResponse
        }
    }
    if !hasId {
        listBody := map[string]interface{}{
            "query":  filters,
            "select": selectParam,
            // limit 2 is enough to detect ambiguity without paging.
            "limit": 2,
        }
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/ai-agent-task-pull-request/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list ai_agent_task_pull_request, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list ai_agent_task_pull_request: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No ai agent task pull request matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one ai agent task pull request matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for ai_agent_task_pull_request.")
            return
        }
        item = first
    }

    // Update the model with response data
    if obj, ok := item["_id"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Id = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Id = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Id = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Id = types.StringValue(string(jsonBytes))
        } else {
            data.Id = types.StringNull()
        }
    } else if arr, ok := item["_id"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Id = types.StringValue(string(jsonBytes))
        } else {
            data.Id = types.StringNull()
        }
    } else if val, ok := item["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    if obj, ok := item["aiAgentId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiAgentId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiAgentId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiAgentId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiAgentId = types.StringValue(string(jsonBytes))
        } else {
            data.AiAgentId = types.StringNull()
        }
    } else if arr, ok := item["aiAgentId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiAgentId = types.StringValue(string(jsonBytes))
        } else {
            data.AiAgentId = types.StringNull()
        }
    } else if val, ok := item["aiAgentId"].(string); ok {
        data.AiAgentId = types.StringValue(val)
    } else {
        data.AiAgentId = types.StringNull()
    }
    if obj, ok := item["aiRunId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiRunId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiRunId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiRunId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiRunId = types.StringValue(string(jsonBytes))
        } else {
            data.AiRunId = types.StringNull()
        }
    } else if arr, ok := item["aiRunId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiRunId = types.StringValue(string(jsonBytes))
        } else {
            data.AiRunId = types.StringNull()
        }
    } else if val, ok := item["aiRunId"].(string); ok {
        data.AiRunId = types.StringValue(val)
    } else {
        data.AiRunId = types.StringNull()
    }
    if obj, ok := item["baseRefName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BaseRefName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BaseRefName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BaseRefName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BaseRefName = types.StringValue(string(jsonBytes))
        } else {
            data.BaseRefName = types.StringNull()
        }
    } else if arr, ok := item["baseRefName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BaseRefName = types.StringValue(string(jsonBytes))
        } else {
            data.BaseRefName = types.StringNull()
        }
    } else if val, ok := item["baseRefName"].(string); ok {
        data.BaseRefName = types.StringValue(val)
    } else {
        data.BaseRefName = types.StringNull()
    }
    if obj, ok := item["carriedAlertIds"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CarriedAlertIds = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CarriedAlertIds = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CarriedAlertIds = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CarriedAlertIds = types.StringValue(string(jsonBytes))
        } else {
            data.CarriedAlertIds = types.StringNull()
        }
    } else if arr, ok := item["carriedAlertIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CarriedAlertIds = types.StringValue(string(jsonBytes))
        } else {
            data.CarriedAlertIds = types.StringNull()
        }
    } else if val, ok := item["carriedAlertIds"].(string); ok {
        data.CarriedAlertIds = types.StringValue(val)
    } else {
        data.CarriedAlertIds = types.StringNull()
    }
    if obj, ok := item["carriedIncidentIds"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CarriedIncidentIds = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CarriedIncidentIds = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CarriedIncidentIds = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CarriedIncidentIds = types.StringValue(string(jsonBytes))
        } else {
            data.CarriedIncidentIds = types.StringNull()
        }
    } else if arr, ok := item["carriedIncidentIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CarriedIncidentIds = types.StringValue(string(jsonBytes))
        } else {
            data.CarriedIncidentIds = types.StringNull()
        }
    } else if val, ok := item["carriedIncidentIds"].(string); ok {
        data.CarriedIncidentIds = types.StringValue(val)
    } else {
        data.CarriedIncidentIds = types.StringNull()
    }
    if obj, ok := item["ciStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CiStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CiStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CiStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CiStatus = types.StringValue(string(jsonBytes))
        } else {
            data.CiStatus = types.StringNull()
        }
    } else if arr, ok := item["ciStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CiStatus = types.StringValue(string(jsonBytes))
        } else {
            data.CiStatus = types.StringNull()
        }
    } else if val, ok := item["ciStatus"].(string); ok {
        data.CiStatus = types.StringValue(val)
    } else {
        data.CiStatus = types.StringNull()
    }
    if obj, ok := item["ciStatusAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CiStatusAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CiStatusAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CiStatusAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CiStatusAt = types.StringValue(string(jsonBytes))
        } else {
            data.CiStatusAt = types.StringNull()
        }
    } else if arr, ok := item["ciStatusAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CiStatusAt = types.StringValue(string(jsonBytes))
        } else {
            data.CiStatusAt = types.StringNull()
        }
    } else if val, ok := item["ciStatusAt"].(string); ok {
        data.CiStatusAt = types.StringValue(val)
    } else {
        data.CiStatusAt = types.StringNull()
    }
    if obj, ok := item["codeRepositoryId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CodeRepositoryId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CodeRepositoryId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CodeRepositoryId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CodeRepositoryId = types.StringValue(string(jsonBytes))
        } else {
            data.CodeRepositoryId = types.StringNull()
        }
    } else if arr, ok := item["codeRepositoryId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CodeRepositoryId = types.StringValue(string(jsonBytes))
        } else {
            data.CodeRepositoryId = types.StringNull()
        }
    } else if val, ok := item["codeRepositoryId"].(string); ok {
        data.CodeRepositoryId = types.StringValue(val)
    } else {
        data.CodeRepositoryId = types.StringNull()
    }
    if obj, ok := item["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedAt = types.StringNull()
        }
    } else if arr, ok := item["createdAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedAt = types.StringNull()
        }
    } else if val, ok := item["createdAt"].(string); ok {
        data.CreatedAt = types.StringValue(val)
    } else {
        data.CreatedAt = types.StringNull()
    }
    if obj, ok := item["createdByActorId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := item["createdByActorId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := item["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := item["createdByActorType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := item["createdByActorType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := item["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := item["createdByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if arr, ok := item["createdByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if val, ok := item["createdByUserId"].(string); ok {
        data.CreatedByUserId = types.StringValue(val)
    } else {
        data.CreatedByUserId = types.StringNull()
    }
    if obj, ok := item["deployedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeployedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeployedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeployedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeployedAt = types.StringValue(string(jsonBytes))
        } else {
            data.DeployedAt = types.StringNull()
        }
    } else if arr, ok := item["deployedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeployedAt = types.StringValue(string(jsonBytes))
        } else {
            data.DeployedAt = types.StringNull()
        }
    } else if val, ok := item["deployedAt"].(string); ok {
        data.DeployedAt = types.StringValue(val)
    } else {
        data.DeployedAt = types.StringNull()
    }
    if obj, ok := item["deployedCommitSha"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeployedCommitSha = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeployedCommitSha = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeployedCommitSha = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeployedCommitSha = types.StringValue(string(jsonBytes))
        } else {
            data.DeployedCommitSha = types.StringNull()
        }
    } else if arr, ok := item["deployedCommitSha"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeployedCommitSha = types.StringValue(string(jsonBytes))
        } else {
            data.DeployedCommitSha = types.StringNull()
        }
    } else if val, ok := item["deployedCommitSha"].(string); ok {
        data.DeployedCommitSha = types.StringValue(val)
    } else {
        data.DeployedCommitSha = types.StringNull()
    }
    if obj, ok := item["deployedVersion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DeployedVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DeployedVersion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DeployedVersion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DeployedVersion = types.StringValue(string(jsonBytes))
        } else {
            data.DeployedVersion = types.StringNull()
        }
    } else if arr, ok := item["deployedVersion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DeployedVersion = types.StringValue(string(jsonBytes))
        } else {
            data.DeployedVersion = types.StringNull()
        }
    } else if val, ok := item["deployedVersion"].(string); ok {
        data.DeployedVersion = types.StringValue(val)
    } else {
        data.DeployedVersion = types.StringNull()
    }
    if obj, ok := item["description"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Description = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if arr, ok := item["description"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if val, ok := item["description"].(string); ok {
        data.Description = types.StringValue(val)
    } else {
        data.Description = types.StringNull()
    }
    if obj, ok := item["headRefName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HeadRefName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.HeadRefName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.HeadRefName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.HeadRefName = types.StringValue(string(jsonBytes))
        } else {
            data.HeadRefName = types.StringNull()
        }
    } else if arr, ok := item["headRefName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.HeadRefName = types.StringValue(string(jsonBytes))
        } else {
            data.HeadRefName = types.StringNull()
        }
    } else if val, ok := item["headRefName"].(string); ok {
        data.HeadRefName = types.StringValue(val)
    } else {
        data.HeadRefName = types.StringNull()
    }
    if obj, ok := item["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedAt = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedAt = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedAt = types.StringNull()
        }
    } else if val, ok := item["lastModifiedAt"].(string); ok {
        data.LastModifiedAt = types.StringValue(val)
    } else {
        data.LastModifiedAt = types.StringNull()
    }
    if obj, ok := item["lastModifiedByActorId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := item["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := item["lastModifiedByActorType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := item["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := item["lastModifiedByUserId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := item["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := item["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if obj, ok := item["mergeCommitSha"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MergeCommitSha = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MergeCommitSha = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MergeCommitSha = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MergeCommitSha = types.StringValue(string(jsonBytes))
        } else {
            data.MergeCommitSha = types.StringNull()
        }
    } else if arr, ok := item["mergeCommitSha"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MergeCommitSha = types.StringValue(string(jsonBytes))
        } else {
            data.MergeCommitSha = types.StringNull()
        }
    } else if val, ok := item["mergeCommitSha"].(string); ok {
        data.MergeCommitSha = types.StringValue(val)
    } else {
        data.MergeCommitSha = types.StringNull()
    }
    if obj, ok := item["mergedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MergedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MergedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MergedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MergedAt = types.StringValue(string(jsonBytes))
        } else {
            data.MergedAt = types.StringNull()
        }
    } else if arr, ok := item["mergedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MergedAt = types.StringValue(string(jsonBytes))
        } else {
            data.MergedAt = types.StringNull()
        }
    } else if val, ok := item["mergedAt"].(string); ok {
        data.MergedAt = types.StringValue(val)
    } else {
        data.MergedAt = types.StringNull()
    }
    if obj, ok := item["nextSyncAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.NextSyncAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.NextSyncAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.NextSyncAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.NextSyncAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextSyncAt = types.StringNull()
        }
    } else if arr, ok := item["nextSyncAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.NextSyncAt = types.StringValue(string(jsonBytes))
        } else {
            data.NextSyncAt = types.StringNull()
        }
    } else if val, ok := item["nextSyncAt"].(string); ok {
        data.NextSyncAt = types.StringValue(val)
    } else {
        data.NextSyncAt = types.StringNull()
    }
    if obj, ok := item["productionCheck"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductionCheck = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProductionCheck = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProductionCheck = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProductionCheck = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionCheck = types.StringNull()
        }
    } else if arr, ok := item["productionCheck"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProductionCheck = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionCheck = types.StringNull()
        }
    } else if val, ok := item["productionCheck"].(string); ok {
        data.ProductionCheck = types.StringValue(val)
    } else {
        data.ProductionCheck = types.StringNull()
    }
    if obj, ok := item["productionStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProductionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProductionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProductionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionStatus = types.StringNull()
        }
    } else if arr, ok := item["productionStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProductionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionStatus = types.StringNull()
        }
    } else if val, ok := item["productionStatus"].(string); ok {
        data.ProductionStatus = types.StringValue(val)
    } else {
        data.ProductionStatus = types.StringNull()
    }
    if obj, ok := item["productionStatusAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductionStatusAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProductionStatusAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProductionStatusAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProductionStatusAt = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionStatusAt = types.StringNull()
        }
    } else if arr, ok := item["productionStatusAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProductionStatusAt = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionStatusAt = types.StringNull()
        }
    } else if val, ok := item["productionStatusAt"].(string); ok {
        data.ProductionStatusAt = types.StringValue(val)
    } else {
        data.ProductionStatusAt = types.StringNull()
    }
    if obj, ok := item["productionSummary"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductionSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProductionSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProductionSummary = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProductionSummary = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionSummary = types.StringNull()
        }
    } else if arr, ok := item["productionSummary"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProductionSummary = types.StringValue(string(jsonBytes))
        } else {
            data.ProductionSummary = types.StringNull()
        }
    } else if val, ok := item["productionSummary"].(string); ok {
        data.ProductionSummary = types.StringValue(val)
    } else {
        data.ProductionSummary = types.StringNull()
    }
    if obj, ok := item["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProjectId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProjectId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProjectId = types.StringValue(string(jsonBytes))
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if arr, ok := item["projectId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProjectId = types.StringValue(string(jsonBytes))
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := item["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.PullRequestId = NumberFromAPI(data.PullRequestId, item["pullRequestId"])
    data.PullRequestNumber = NumberFromAPI(data.PullRequestNumber, item["pullRequestNumber"])
    if obj, ok := item["pullRequestState"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PullRequestState = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PullRequestState = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PullRequestState = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PullRequestState = types.StringValue(string(jsonBytes))
        } else {
            data.PullRequestState = types.StringNull()
        }
    } else if arr, ok := item["pullRequestState"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PullRequestState = types.StringValue(string(jsonBytes))
        } else {
            data.PullRequestState = types.StringNull()
        }
    } else if val, ok := item["pullRequestState"].(string); ok {
        data.PullRequestState = types.StringValue(val)
    } else {
        data.PullRequestState = types.StringNull()
    }
    if obj, ok := item["pullRequestUrl"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PullRequestUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PullRequestUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PullRequestUrl = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PullRequestUrl = types.StringValue(string(jsonBytes))
        } else {
            data.PullRequestUrl = types.StringNull()
        }
    } else if arr, ok := item["pullRequestUrl"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PullRequestUrl = types.StringValue(string(jsonBytes))
        } else {
            data.PullRequestUrl = types.StringNull()
        }
    } else if val, ok := item["pullRequestUrl"].(string); ok {
        data.PullRequestUrl = types.StringValue(val)
    } else {
        data.PullRequestUrl = types.StringNull()
    }
    if obj, ok := item["repoName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RepoName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RepoName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RepoName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RepoName = types.StringValue(string(jsonBytes))
        } else {
            data.RepoName = types.StringNull()
        }
    } else if arr, ok := item["repoName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RepoName = types.StringValue(string(jsonBytes))
        } else {
            data.RepoName = types.StringNull()
        }
    } else if val, ok := item["repoName"].(string); ok {
        data.RepoName = types.StringValue(val)
    } else {
        data.RepoName = types.StringNull()
    }
    if obj, ok := item["repoOrganizationName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RepoOrganizationName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RepoOrganizationName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RepoOrganizationName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RepoOrganizationName = types.StringValue(string(jsonBytes))
        } else {
            data.RepoOrganizationName = types.StringNull()
        }
    } else if arr, ok := item["repoOrganizationName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RepoOrganizationName = types.StringValue(string(jsonBytes))
        } else {
            data.RepoOrganizationName = types.StringNull()
        }
    } else if val, ok := item["repoOrganizationName"].(string); ok {
        data.RepoOrganizationName = types.StringValue(val)
    } else {
        data.RepoOrganizationName = types.StringNull()
    }
    if obj, ok := item["runnerVerificationStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RunnerVerificationStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RunnerVerificationStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RunnerVerificationStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RunnerVerificationStatus = types.StringValue(string(jsonBytes))
        } else {
            data.RunnerVerificationStatus = types.StringNull()
        }
    } else if arr, ok := item["runnerVerificationStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RunnerVerificationStatus = types.StringValue(string(jsonBytes))
        } else {
            data.RunnerVerificationStatus = types.StringNull()
        }
    } else if val, ok := item["runnerVerificationStatus"].(string); ok {
        data.RunnerVerificationStatus = types.StringValue(val)
    } else {
        data.RunnerVerificationStatus = types.StringNull()
    }
    if obj, ok := item["runnerVerificationSummary"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RunnerVerificationSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RunnerVerificationSummary = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RunnerVerificationSummary = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RunnerVerificationSummary = types.StringValue(string(jsonBytes))
        } else {
            data.RunnerVerificationSummary = types.StringNull()
        }
    } else if arr, ok := item["runnerVerificationSummary"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RunnerVerificationSummary = types.StringValue(string(jsonBytes))
        } else {
            data.RunnerVerificationSummary = types.StringNull()
        }
    } else if val, ok := item["runnerVerificationSummary"].(string); ok {
        data.RunnerVerificationSummary = types.StringValue(val)
    } else {
        data.RunnerVerificationSummary = types.StringNull()
    }
    if obj, ok := item["securityCaseId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseId = types.StringNull()
        }
    } else if arr, ok := item["securityCaseId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseId = types.StringNull()
        }
    } else if val, ok := item["securityCaseId"].(string); ok {
        data.SecurityCaseId = types.StringValue(val)
    } else {
        data.SecurityCaseId = types.StringNull()
    }
    if obj, ok := item["title"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Title = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Title = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Title = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Title = types.StringValue(string(jsonBytes))
        } else {
            data.Title = types.StringNull()
        }
    } else if arr, ok := item["title"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Title = types.StringValue(string(jsonBytes))
        } else {
            data.Title = types.StringNull()
        }
    } else if val, ok := item["title"].(string); ok {
        data.Title = types.StringValue(val)
    } else {
        data.Title = types.StringNull()
    }
    if obj, ok := item["updatedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.UpdatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.UpdatedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.UpdatedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.UpdatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.UpdatedAt = types.StringNull()
        }
    } else if arr, ok := item["updatedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.UpdatedAt = types.StringValue(string(jsonBytes))
        } else {
            data.UpdatedAt = types.StringNull()
        }
    } else if val, ok := item["updatedAt"].(string); ok {
        data.UpdatedAt = types.StringValue(val)
    } else {
        data.UpdatedAt = types.StringNull()
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
