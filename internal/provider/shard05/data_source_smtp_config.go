package shard05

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
var _ datasource.DataSource = &SmtpConfigDataSource{}

func NewSmtpConfigDataSource() datasource.DataSource {
    return &SmtpConfigDataSource{}
}

// SmtpConfigDataSource defines the data source implementation.
type SmtpConfigDataSource struct {
    client *Client
}

// SmtpConfigDataSourceModel describes the data source data model.
type SmtpConfigDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    CreatedAt types.String `tfsdk:"created_at"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    ProjectId types.String `tfsdk:"project_id"`
    Name types.String `tfsdk:"name"`
    Slug types.String `tfsdk:"slug"`
    Description types.String `tfsdk:"description"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    Username types.String `tfsdk:"username"`
    Hostname types.String `tfsdk:"hostname"`
    Port types.Number `tfsdk:"port"`
    FromEmail types.String `tfsdk:"from_email"`
    FromName types.String `tfsdk:"from_name"`
    Secure types.Bool `tfsdk:"secure"`
    TransportType types.String `tfsdk:"transport_type"`
    AuthType types.String `tfsdk:"auth_type"`
    ClientId types.String `tfsdk:"client_id"`
    TokenUrl types.String `tfsdk:"token_url"`
    Scope types.String `tfsdk:"scope"`
    OauthProviderType types.String `tfsdk:"oauth_provider_type"`
    AmazonSesAccessKeyId types.String `tfsdk:"amazon_ses_access_key_id"`
    AmazonSesRegion types.String `tfsdk:"amazon_ses_region"`
    AmazonSesAuthenticationType types.String `tfsdk:"amazon_ses_authentication_type"`
    AmazonSesRoleArn types.String `tfsdk:"amazon_ses_role_arn"`
    MailgunDomain types.String `tfsdk:"mailgun_domain"`
    MailgunRegion types.String `tfsdk:"mailgun_region"`
    SendingHealth types.String `tfsdk:"sending_health"`
}

func (d *SmtpConfigDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_smtp_config"
}

func (d *SmtpConfigDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "Manage Custom SMTP Servers for your project Look up an existing smtp config by `id`, or by any of its other arguments (`name`, `amazon_ses_access_key_id`, `amazon_ses_authentication_type`, ...): each one set must match, and exactly one smtp config may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "created_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.",
                Optional: true,
                Computed: true,
            },
            "created_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.",
                Optional: true,
                Computed: true,
            },
            "last_modified_at": schema.StringAttribute{
                MarkdownDescription: "When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.",
                Computed: true,
            },
            "last_modified_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.",
                Optional: true,
                Computed: true,
            },
            "last_modified_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Permissions - Create: [Project Owner, Project Admin, Create SMTP Config], Read: [Project Owner, Project Admin, Project Member, Viewer, Settings Admin, Settings Member, Settings Viewer, Read SMTP Config], Update: [Project Owner, Project Admin, Edit SMTP Config]",
                Optional: true,
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description that will help you remember.",
                Optional: true,
                Computed: true,
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Optional: true,
                Computed: true,
                Validators: DataSourceRecordIDValidators("oneuptime_user"),
            },
            "username": schema.StringAttribute{
                MarkdownDescription: "Permissions - Create: [Project Owner, Project Admin, Create SMTP Config], Read: [Project Owner, Project Admin, Project Member, Viewer, Settings Admin, Settings Member, Settings Viewer, Read SMTP Config], Update: [Project Owner, Project Admin, Edit SMTP Config]",
                Optional: true,
                Computed: true,
            },
            "hostname": schema.StringAttribute{
                MarkdownDescription: "SMTP server hostname. Required when Transport is SMTP. Not used by HTTP-API transports like Microsoft Graph.",
                Optional: true,
                Computed: true,
            },
            "port": schema.NumberAttribute{
                MarkdownDescription: "SMTP server port. Required when Transport is SMTP. Not used by HTTP-API transports.",
                Optional: true,
                Computed: true,
            },
            "from_email": schema.StringAttribute{
                MarkdownDescription: "Permissions - Create: [Project Owner, Project Admin, Create SMTP Config], Read: [Project Owner, Project Admin, Project Member, Viewer, Settings Admin, Settings Member, Settings Viewer, Read SMTP Config], Update: [Project Owner, Project Admin, Edit SMTP Config]",
                Computed: true,
            },
            "from_name": schema.StringAttribute{
                MarkdownDescription: "Permissions - Create: [Project Owner, Project Admin, Create SMTP Config], Read: [Project Owner, Project Admin, Project Member, Viewer, Settings Admin, Settings Member, Settings Viewer, Read SMTP Config], Update: [Project Owner, Project Admin, Edit SMTP Config]",
                Optional: true,
                Computed: true,
            },
            "secure": schema.BoolAttribute{
                MarkdownDescription: "Enable secure SMTP connection. Used only for SMTP transport — HTTP-API transports always use HTTPS.",
                Optional: true,
                Computed: true,
            },
            "transport_type": schema.StringAttribute{
                MarkdownDescription: "How OneUptime delivers mail for this config. 'SMTP' uses the hostname and port. 'Microsoft Graph' sends through the Microsoft Graph REST API, for a Microsoft 365 tenant with SMTP AUTH turned off. 'Amazon SES', 'SendGrid', 'Mailgun', 'Postmark' and 'Resend' send through that provider's HTTPS API with its own key, set in the columns named for it.",
                Optional: true,
                Computed: true,
            },
            "auth_type": schema.StringAttribute{
                MarkdownDescription: "The type of authentication to use for this SMTP server. Options: Username and Password, OAuth, or None.",
                Optional: true,
                Computed: true,
            },
            "client_id": schema.StringAttribute{
                MarkdownDescription: "The Client ID from your OAuth application registration. Required for OAuth authentication.",
                Optional: true,
                Computed: true,
            },
            "token_url": schema.StringAttribute{
                MarkdownDescription: "The OAuth token endpoint URL. For Microsoft 365: https://login.microsoftonline.com/{tenant-id}/oauth2/v2.0/token. For Google: https://oauth2.googleapis.com/token.",
                Optional: true,
                Computed: true,
            },
            "scope": schema.StringAttribute{
                MarkdownDescription: "The OAuth scope(s) required for SMTP access. For Microsoft 365: https://outlook.office365.com/.default. For Google: https://mail.google.com/.",
                Optional: true,
                Computed: true,
            },
            "oauth_provider_type": schema.StringAttribute{
                MarkdownDescription: "The OAuth grant type to use. 'Client Credentials' for Microsoft 365 and most providers. 'JWT Bearer' for Google Workspace service accounts.",
                Optional: true,
                Computed: true,
            },
            "amazon_ses_access_key_id": schema.StringAttribute{
                MarkdownDescription: "The access key ID of an IAM user or role allowed to send with Amazon SES (ses:SendEmail). Required when Transport is Amazon SES.",
                Optional: true,
                Computed: true,
            },
            "amazon_ses_region": schema.StringAttribute{
                MarkdownDescription: "The AWS Region your sender identity is verified in, such as us-east-1. Required when Transport is Amazon SES.",
                Optional: true,
                Computed: true,
            },
            "amazon_ses_authentication_type": schema.StringAttribute{
                MarkdownDescription: "How OneUptime signs in to Amazon SES: 'Access Key' with the access key ID and secret access key, or 'IAM Role' with an IAM role in your own AWS account (Amazon SES Role ARN), which OneUptime signs in to with this project's external ID. Read only when Transport is Amazon SES.",
                Optional: true,
                Computed: true,
            },
            "amazon_ses_role_arn": schema.StringAttribute{
                MarkdownDescription: "The ARN of the IAM role in your AWS account that OneUptime signs in to, when Amazon SES Authentication Type is 'IAM Role'. Its trust policy must let OneUptime's AWS account in with this project's external ID, and the role must be allowed ses:SendEmail.",
                Optional: true,
                Computed: true,
            },
            "mailgun_domain": schema.StringAttribute{
                MarkdownDescription: "The Mailgun sending domain mail goes out from, such as mg.example.com. Required when Transport is Mailgun.",
                Optional: true,
                Computed: true,
            },
            "mailgun_region": schema.StringAttribute{
                MarkdownDescription: "The region the Mailgun domain was created in: US or EU. US when not set.",
                Optional: true,
                Computed: true,
            },
            "sending_health": schema.StringAttribute{
                MarkdownDescription: "How the email sent through this config went: when one last went out, since when they have been failing and what the mail server or provider said. Written by OneUptime, and started again when the config's server, sign-in or sender are saved. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
        },
    }
}

func (d *SmtpConfigDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *SmtpConfigDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data SmtpConfigDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.CreatedByActorType.IsNull() && !data.CreatedByActorType.IsUnknown() {
        filters["createdByActorType"] = data.CreatedByActorType.ValueString()
        filterNames = append(filterNames, "created_by_actor_type = "+fmt.Sprintf("%q", data.CreatedByActorType.ValueString()))
    }
    if !data.CreatedByActorId.IsNull() && !data.CreatedByActorId.IsUnknown() {
        filters["createdByActorId"] = data.CreatedByActorId.ValueString()
        filterNames = append(filterNames, "created_by_actor_id = "+fmt.Sprintf("%q", data.CreatedByActorId.ValueString()))
    }
    if !data.LastModifiedByActorType.IsNull() && !data.LastModifiedByActorType.IsUnknown() {
        filters["lastModifiedByActorType"] = data.LastModifiedByActorType.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_type = "+fmt.Sprintf("%q", data.LastModifiedByActorType.ValueString()))
    }
    if !data.LastModifiedByActorId.IsNull() && !data.LastModifiedByActorId.IsUnknown() {
        filters["lastModifiedByActorId"] = data.LastModifiedByActorId.ValueString()
        filterNames = append(filterNames, "last_modified_by_actor_id = "+fmt.Sprintf("%q", data.LastModifiedByActorId.ValueString()))
    }
    if !data.LastModifiedByUserId.IsNull() && !data.LastModifiedByUserId.IsUnknown() {
        filters["lastModifiedByUserId"] = data.LastModifiedByUserId.ValueString()
        filterNames = append(filterNames, "last_modified_by_user_id = "+fmt.Sprintf("%q", data.LastModifiedByUserId.ValueString()))
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        filters["description"] = data.Description.ValueString()
        filterNames = append(filterNames, "description = "+fmt.Sprintf("%q", data.Description.ValueString()))
    }
    if !data.CreatedByUserId.IsNull() && !data.CreatedByUserId.IsUnknown() {
        filters["createdByUserId"] = data.CreatedByUserId.ValueString()
        filterNames = append(filterNames, "created_by_user_id = "+fmt.Sprintf("%q", data.CreatedByUserId.ValueString()))
    }
    if !data.Username.IsNull() && !data.Username.IsUnknown() {
        filters["username"] = data.Username.ValueString()
        filterNames = append(filterNames, "username = "+fmt.Sprintf("%q", data.Username.ValueString()))
    }
    if !data.Hostname.IsNull() && !data.Hostname.IsUnknown() {
        filters["hostname"] = data.Hostname.ValueString()
        filterNames = append(filterNames, "hostname = "+fmt.Sprintf("%q", data.Hostname.ValueString()))
    }
    if !data.Port.IsNull() && !data.Port.IsUnknown() {
        filters["port"] = LookupNumber(data.Port)
        filterNames = append(filterNames, "port = "+data.Port.ValueBigFloat().String())
    }
    if !data.FromName.IsNull() && !data.FromName.IsUnknown() {
        filters["fromName"] = data.FromName.ValueString()
        filterNames = append(filterNames, "from_name = "+fmt.Sprintf("%q", data.FromName.ValueString()))
    }
    if !data.Secure.IsNull() && !data.Secure.IsUnknown() {
        filters["secure"] = data.Secure.ValueBool()
        filterNames = append(filterNames, "secure = "+fmt.Sprintf("%t", data.Secure.ValueBool()))
    }
    if !data.TransportType.IsNull() && !data.TransportType.IsUnknown() {
        filters["transportType"] = data.TransportType.ValueString()
        filterNames = append(filterNames, "transport_type = "+fmt.Sprintf("%q", data.TransportType.ValueString()))
    }
    if !data.AuthType.IsNull() && !data.AuthType.IsUnknown() {
        filters["authType"] = data.AuthType.ValueString()
        filterNames = append(filterNames, "auth_type = "+fmt.Sprintf("%q", data.AuthType.ValueString()))
    }
    if !data.ClientId.IsNull() && !data.ClientId.IsUnknown() {
        filters["clientId"] = data.ClientId.ValueString()
        filterNames = append(filterNames, "client_id = "+fmt.Sprintf("%q", data.ClientId.ValueString()))
    }
    if !data.TokenUrl.IsNull() && !data.TokenUrl.IsUnknown() {
        filters["tokenUrl"] = data.TokenUrl.ValueString()
        filterNames = append(filterNames, "token_url = "+fmt.Sprintf("%q", data.TokenUrl.ValueString()))
    }
    if !data.Scope.IsNull() && !data.Scope.IsUnknown() {
        filters["scope"] = data.Scope.ValueString()
        filterNames = append(filterNames, "scope = "+fmt.Sprintf("%q", data.Scope.ValueString()))
    }
    if !data.OauthProviderType.IsNull() && !data.OauthProviderType.IsUnknown() {
        filters["oauthProviderType"] = data.OauthProviderType.ValueString()
        filterNames = append(filterNames, "oauth_provider_type = "+fmt.Sprintf("%q", data.OauthProviderType.ValueString()))
    }
    if !data.AmazonSesAccessKeyId.IsNull() && !data.AmazonSesAccessKeyId.IsUnknown() {
        filters["amazonSesAccessKeyId"] = data.AmazonSesAccessKeyId.ValueString()
        filterNames = append(filterNames, "amazon_ses_access_key_id = "+fmt.Sprintf("%q", data.AmazonSesAccessKeyId.ValueString()))
    }
    if !data.AmazonSesRegion.IsNull() && !data.AmazonSesRegion.IsUnknown() {
        filters["amazonSesRegion"] = data.AmazonSesRegion.ValueString()
        filterNames = append(filterNames, "amazon_ses_region = "+fmt.Sprintf("%q", data.AmazonSesRegion.ValueString()))
    }
    if !data.AmazonSesAuthenticationType.IsNull() && !data.AmazonSesAuthenticationType.IsUnknown() {
        filters["amazonSesAuthenticationType"] = data.AmazonSesAuthenticationType.ValueString()
        filterNames = append(filterNames, "amazon_ses_authentication_type = "+fmt.Sprintf("%q", data.AmazonSesAuthenticationType.ValueString()))
    }
    if !data.AmazonSesRoleArn.IsNull() && !data.AmazonSesRoleArn.IsUnknown() {
        filters["amazonSesRoleArn"] = data.AmazonSesRoleArn.ValueString()
        filterNames = append(filterNames, "amazon_ses_role_arn = "+fmt.Sprintf("%q", data.AmazonSesRoleArn.ValueString()))
    }
    if !data.MailgunDomain.IsNull() && !data.MailgunDomain.IsUnknown() {
        filters["mailgunDomain"] = data.MailgunDomain.ValueString()
        filterNames = append(filterNames, "mailgun_domain = "+fmt.Sprintf("%q", data.MailgunDomain.ValueString()))
    }
    if !data.MailgunRegion.IsNull() && !data.MailgunRegion.IsUnknown() {
        filters["mailgunRegion"] = data.MailgunRegion.ValueString()
        filterNames = append(filterNames, "mailgun_region = "+fmt.Sprintf("%q", data.MailgunRegion.ValueString()))
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the smtp config up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the smtp config up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "createdAt": true,
        "updatedAt": true,
        "createdByActorType": true,
        "createdByActorId": true,
        "lastModifiedAt": true,
        "lastModifiedByActorType": true,
        "lastModifiedByActorId": true,
        "lastModifiedByUserId": true,
        "projectId": true,
        "name": true,
        "slug": true,
        "description": true,
        "createdByUserId": true,
        "username": true,
        "hostname": true,
        "port": true,
        "fromEmail": true,
        "fromName": true,
        "secure": true,
        "transportType": true,
        "authType": true,
        "clientId": true,
        "tokenUrl": true,
        "scope": true,
        "oauthProviderType": true,
        "amazonSesAccessKeyId": true,
        "amazonSesRegion": true,
        "amazonSesAuthenticationType": true,
        "amazonSesRoleArn": true,
        "mailgunDomain": true,
        "mailgunRegion": true,
        "sendingHealth": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/smtp-config/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read smtp_config, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No smtp config found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read smtp_config: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/smtp-config/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list smtp_config, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list smtp_config: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No smtp config matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one smtp config matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for smtp_config.")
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
    if obj, ok := item["name"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Name = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if arr, ok := item["name"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if val, ok := item["name"].(string); ok {
        data.Name = types.StringValue(val)
    } else {
        data.Name = types.StringNull()
    }
    if obj, ok := item["slug"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Slug = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if arr, ok := item["slug"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if val, ok := item["slug"].(string); ok {
        data.Slug = types.StringValue(val)
    } else {
        data.Slug = types.StringNull()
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
    if obj, ok := item["username"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Username = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Username = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Username = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Username = types.StringValue(string(jsonBytes))
        } else {
            data.Username = types.StringNull()
        }
    } else if arr, ok := item["username"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Username = types.StringValue(string(jsonBytes))
        } else {
            data.Username = types.StringNull()
        }
    } else if val, ok := item["username"].(string); ok {
        data.Username = types.StringValue(val)
    } else {
        data.Username = types.StringNull()
    }
    if obj, ok := item["hostname"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Hostname = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Hostname = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Hostname = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Hostname = types.StringValue(string(jsonBytes))
        } else {
            data.Hostname = types.StringNull()
        }
    } else if arr, ok := item["hostname"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Hostname = types.StringValue(string(jsonBytes))
        } else {
            data.Hostname = types.StringNull()
        }
    } else if val, ok := item["hostname"].(string); ok {
        data.Hostname = types.StringValue(val)
    } else {
        data.Hostname = types.StringNull()
    }
    data.Port = NumberFromAPI(data.Port, item["port"])
    if obj, ok := item["fromEmail"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FromEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FromEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FromEmail = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FromEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FromEmail = types.StringNull()
        }
    } else if arr, ok := item["fromEmail"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FromEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FromEmail = types.StringNull()
        }
    } else if val, ok := item["fromEmail"].(string); ok {
        data.FromEmail = types.StringValue(val)
    } else {
        data.FromEmail = types.StringNull()
    }
    if obj, ok := item["fromName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FromName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FromName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FromName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FromName = types.StringValue(string(jsonBytes))
        } else {
            data.FromName = types.StringNull()
        }
    } else if arr, ok := item["fromName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FromName = types.StringValue(string(jsonBytes))
        } else {
            data.FromName = types.StringNull()
        }
    } else if val, ok := item["fromName"].(string); ok {
        data.FromName = types.StringValue(val)
    } else {
        data.FromName = types.StringNull()
    }
    if val, ok := item["secure"].(bool); ok {
        data.Secure = types.BoolValue(val)
    } else {
        data.Secure = types.BoolNull()
    }
    if obj, ok := item["transportType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TransportType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TransportType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TransportType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TransportType = types.StringValue(string(jsonBytes))
        } else {
            data.TransportType = types.StringNull()
        }
    } else if arr, ok := item["transportType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TransportType = types.StringValue(string(jsonBytes))
        } else {
            data.TransportType = types.StringNull()
        }
    } else if val, ok := item["transportType"].(string); ok {
        data.TransportType = types.StringValue(val)
    } else {
        data.TransportType = types.StringNull()
    }
    if obj, ok := item["authType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AuthType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AuthType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AuthType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AuthType = types.StringValue(string(jsonBytes))
        } else {
            data.AuthType = types.StringNull()
        }
    } else if arr, ok := item["authType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AuthType = types.StringValue(string(jsonBytes))
        } else {
            data.AuthType = types.StringNull()
        }
    } else if val, ok := item["authType"].(string); ok {
        data.AuthType = types.StringValue(val)
    } else {
        data.AuthType = types.StringNull()
    }
    if obj, ok := item["clientId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ClientId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ClientId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ClientId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ClientId = types.StringValue(string(jsonBytes))
        } else {
            data.ClientId = types.StringNull()
        }
    } else if arr, ok := item["clientId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ClientId = types.StringValue(string(jsonBytes))
        } else {
            data.ClientId = types.StringNull()
        }
    } else if val, ok := item["clientId"].(string); ok {
        data.ClientId = types.StringValue(val)
    } else {
        data.ClientId = types.StringNull()
    }
    if obj, ok := item["tokenUrl"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TokenUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TokenUrl = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TokenUrl = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TokenUrl = types.StringValue(string(jsonBytes))
        } else {
            data.TokenUrl = types.StringNull()
        }
    } else if arr, ok := item["tokenUrl"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TokenUrl = types.StringValue(string(jsonBytes))
        } else {
            data.TokenUrl = types.StringNull()
        }
    } else if val, ok := item["tokenUrl"].(string); ok {
        data.TokenUrl = types.StringValue(val)
    } else {
        data.TokenUrl = types.StringNull()
    }
    if obj, ok := item["scope"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Scope = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Scope = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Scope = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Scope = types.StringValue(string(jsonBytes))
        } else {
            data.Scope = types.StringNull()
        }
    } else if arr, ok := item["scope"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Scope = types.StringValue(string(jsonBytes))
        } else {
            data.Scope = types.StringNull()
        }
    } else if val, ok := item["scope"].(string); ok {
        data.Scope = types.StringValue(val)
    } else {
        data.Scope = types.StringNull()
    }
    if obj, ok := item["oauthProviderType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OauthProviderType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OauthProviderType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OauthProviderType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OauthProviderType = types.StringValue(string(jsonBytes))
        } else {
            data.OauthProviderType = types.StringNull()
        }
    } else if arr, ok := item["oauthProviderType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OauthProviderType = types.StringValue(string(jsonBytes))
        } else {
            data.OauthProviderType = types.StringNull()
        }
    } else if val, ok := item["oauthProviderType"].(string); ok {
        data.OauthProviderType = types.StringValue(val)
    } else {
        data.OauthProviderType = types.StringNull()
    }
    if obj, ok := item["amazonSesAccessKeyId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AmazonSesAccessKeyId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AmazonSesAccessKeyId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AmazonSesAccessKeyId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AmazonSesAccessKeyId = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesAccessKeyId = types.StringNull()
        }
    } else if arr, ok := item["amazonSesAccessKeyId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AmazonSesAccessKeyId = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesAccessKeyId = types.StringNull()
        }
    } else if val, ok := item["amazonSesAccessKeyId"].(string); ok {
        data.AmazonSesAccessKeyId = types.StringValue(val)
    } else {
        data.AmazonSesAccessKeyId = types.StringNull()
    }
    if obj, ok := item["amazonSesRegion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AmazonSesRegion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AmazonSesRegion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AmazonSesRegion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AmazonSesRegion = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesRegion = types.StringNull()
        }
    } else if arr, ok := item["amazonSesRegion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AmazonSesRegion = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesRegion = types.StringNull()
        }
    } else if val, ok := item["amazonSesRegion"].(string); ok {
        data.AmazonSesRegion = types.StringValue(val)
    } else {
        data.AmazonSesRegion = types.StringNull()
    }
    if obj, ok := item["amazonSesAuthenticationType"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AmazonSesAuthenticationType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AmazonSesAuthenticationType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AmazonSesAuthenticationType = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AmazonSesAuthenticationType = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesAuthenticationType = types.StringNull()
        }
    } else if arr, ok := item["amazonSesAuthenticationType"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AmazonSesAuthenticationType = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesAuthenticationType = types.StringNull()
        }
    } else if val, ok := item["amazonSesAuthenticationType"].(string); ok {
        data.AmazonSesAuthenticationType = types.StringValue(val)
    } else {
        data.AmazonSesAuthenticationType = types.StringNull()
    }
    if obj, ok := item["amazonSesRoleArn"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AmazonSesRoleArn = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AmazonSesRoleArn = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AmazonSesRoleArn = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AmazonSesRoleArn = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesRoleArn = types.StringNull()
        }
    } else if arr, ok := item["amazonSesRoleArn"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AmazonSesRoleArn = types.StringValue(string(jsonBytes))
        } else {
            data.AmazonSesRoleArn = types.StringNull()
        }
    } else if val, ok := item["amazonSesRoleArn"].(string); ok {
        data.AmazonSesRoleArn = types.StringValue(val)
    } else {
        data.AmazonSesRoleArn = types.StringNull()
    }
    if obj, ok := item["mailgunDomain"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MailgunDomain = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MailgunDomain = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MailgunDomain = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MailgunDomain = types.StringValue(string(jsonBytes))
        } else {
            data.MailgunDomain = types.StringNull()
        }
    } else if arr, ok := item["mailgunDomain"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MailgunDomain = types.StringValue(string(jsonBytes))
        } else {
            data.MailgunDomain = types.StringNull()
        }
    } else if val, ok := item["mailgunDomain"].(string); ok {
        data.MailgunDomain = types.StringValue(val)
    } else {
        data.MailgunDomain = types.StringNull()
    }
    if obj, ok := item["mailgunRegion"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MailgunRegion = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.MailgunRegion = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.MailgunRegion = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.MailgunRegion = types.StringValue(string(jsonBytes))
        } else {
            data.MailgunRegion = types.StringNull()
        }
    } else if arr, ok := item["mailgunRegion"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.MailgunRegion = types.StringValue(string(jsonBytes))
        } else {
            data.MailgunRegion = types.StringNull()
        }
    } else if val, ok := item["mailgunRegion"].(string); ok {
        data.MailgunRegion = types.StringValue(val)
    } else {
        data.MailgunRegion = types.StringNull()
    }
    if obj, ok := item["sendingHealth"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SendingHealth = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SendingHealth = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SendingHealth = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SendingHealth = types.StringValue(string(jsonBytes))
        } else {
            data.SendingHealth = types.StringNull()
        }
    } else if arr, ok := item["sendingHealth"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SendingHealth = types.StringValue(string(jsonBytes))
        } else {
            data.SendingHealth = types.StringNull()
        }
    } else if val, ok := item["sendingHealth"].(string); ok {
        data.SendingHealth = types.StringValue(val)
    } else {
        data.SendingHealth = types.StringNull()
    }

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
