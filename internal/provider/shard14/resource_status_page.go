package shard14

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
    "context"
    "fmt"
    "github.com/hashicorp/terraform-plugin-framework/resource"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema"
    "github.com/hashicorp/terraform-plugin-framework/types"
    "github.com/hashicorp/terraform-plugin-framework/types/basetypes"
    "github.com/hashicorp/terraform-plugin-log/tflog"
    "math/big"
    "net/http"
    "github.com/hashicorp/terraform-plugin-framework/path"
    "encoding/json"
    "net/url"
    "strings"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/numberdefault"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
    "github.com/hashicorp/terraform-plugin-framework/attr"
    "sort"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/schema/validator"
    "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &StatusPageResource{}
var _ resource.ResourceWithImportState = &StatusPageResource{}
var _ resource.ResourceWithModifyPlan = &StatusPageResource{}

func NewStatusPageResource() resource.Resource {
    return &StatusPageResource{}
}

// StatusPageResource defines the resource implementation.
type StatusPageResource struct {
    client *Client
}

// StatusPageResourceModel describes the resource data model.
type StatusPageResourceModel struct {
    Id types.String `tfsdk:"id"`
    AllowSubscribersToChooseEventTypes types.Bool `tfsdk:"allow_subscribers_to_choose_event_types"`
    AllowSubscribersToChooseResources types.Bool `tfsdk:"allow_subscribers_to_choose_resources"`
    AllowedSubscriberEmailDomains types.String `tfsdk:"allowed_subscriber_email_domains"`
    CallSmsConfigId types.String `tfsdk:"call_sms_config_id"`
    CopyrightText types.String `tfsdk:"copyright_text"`
    CoverImageAltText types.String `tfsdk:"cover_image_alt_text"`
    CoverImageFileId types.String `tfsdk:"cover_image_file_id"`
    CustomCss types.String `tfsdk:"custom_css"`
    CustomFields JSONSubsetValue `tfsdk:"custom_fields"`
    CustomJavaScript types.String `tfsdk:"custom_java_script"`
    DarkThemeLogoFileId types.String `tfsdk:"dark_theme_logo_file_id"`
    DefaultBarColor JSONSubsetValue `tfsdk:"default_bar_color"`
    DefaultLanguage types.String `tfsdk:"default_language"`
    Description types.String `tfsdk:"description"`
    DowntimeMonitorStatuses types.Set `tfsdk:"downtime_monitor_statuses"`
    EmbeddedOverallStatusToken types.String `tfsdk:"embedded_overall_status_token"`
    EnableCustomSubscriberEmailNotificationFooterText types.Bool `tfsdk:"enable_custom_subscriber_email_notification_footer_text"`
    EnableEmailSubscribers types.Bool `tfsdk:"enable_email_subscribers"`
    EnableEmbeddedOverallStatus types.Bool `tfsdk:"enable_embedded_overall_status"`
    EnableMagicLinkLogin types.Bool `tfsdk:"enable_magic_link_login"`
    EnableMasterPassword types.Bool `tfsdk:"enable_master_password"`
    EnableMcpServer types.Bool `tfsdk:"enable_mcp_server"`
    EnableMicrosoftTeamsSubscribers types.Bool `tfsdk:"enable_microsoft_teams_subscribers"`
    EnableSearchEngineIndexing types.Bool `tfsdk:"enable_search_engine_indexing"`
    EnableSlackSubscribers types.Bool `tfsdk:"enable_slack_subscribers"`
    EnableSmsSubscribers types.Bool `tfsdk:"enable_sms_subscribers"`
    EnableWebhookSubscribers types.Bool `tfsdk:"enable_webhook_subscribers"`
    EnabledLanguages JSONSubsetValue `tfsdk:"enabled_languages"`
    FaviconFileId types.String `tfsdk:"favicon_file_id"`
    FooterHtml types.String `tfsdk:"footer_html"`
    Forms types.Set `tfsdk:"forms"`
    GroupIncidentsByEpisode types.Bool `tfsdk:"group_incidents_by_episode"`
    HeaderHtml types.String `tfsdk:"header_html"`
    HidePoweredByOneUptimeBranding types.Bool `tfsdk:"hide_powered_by_one_uptime_branding"`
    IpWhitelist types.String `tfsdk:"ip_whitelist"`
    IsArchived types.Bool `tfsdk:"is_archived"`
    IsPublicStatusPage types.Bool `tfsdk:"is_public_status_page"`
    IsReportEnabled types.Bool `tfsdk:"is_report_enabled"`
    Labels types.Set `tfsdk:"labels"`
    LimitSubscribersToPrivateUsers types.Bool `tfsdk:"limit_subscribers_to_private_users"`
    LogoAltText types.String `tfsdk:"logo_alt_text"`
    LogoFileId types.String `tfsdk:"logo_file_id"`
    MasterPassword types.String `tfsdk:"master_password"`
    Name types.String `tfsdk:"name"`
    OnlyShowScopedIncidents types.Bool `tfsdk:"only_show_scoped_incidents"`
    OverallUptimePercentPrecision types.String `tfsdk:"overall_uptime_percent_precision"`
    OverviewPageDescription types.String `tfsdk:"overview_page_description"`
    PageDescription types.String `tfsdk:"page_description"`
    PageTitle types.String `tfsdk:"page_title"`
    PrivateUserSessionLengthInHours types.Number `tfsdk:"private_user_session_length_in_hours"`
    ProjectId types.String `tfsdk:"project_id"`
    ReportDataInDays types.Number `tfsdk:"report_data_in_days"`
    ReportPeriodType types.String `tfsdk:"report_period_type"`
    ReportRecurringInterval JSONSubsetValue `tfsdk:"report_recurring_interval"`
    ReportStartDateTime RFC3339Value `tfsdk:"report_start_date_time"`
    ReportTimezone types.String `tfsdk:"report_timezone"`
    RequireSsoForLogin types.Bool `tfsdk:"require_sso_for_login"`
    SendReportsToNewSubscribers types.Bool `tfsdk:"send_reports_to_new_subscribers"`
    SendSubscriberNotifications types.Bool `tfsdk:"send_subscriber_notifications"`
    ServiceHours JSONSubsetValue `tfsdk:"service_hours"`
    ServiceHoursHolidayCalendarId types.String `tfsdk:"service_hours_holiday_calendar_id"`
    ServiceHoursTimezone types.String `tfsdk:"service_hours_timezone"`
    ShowAnnouncementHistoryInDays types.Number `tfsdk:"show_announcement_history_in_days"`
    ShowAnnouncementsOnStatusPage types.Bool `tfsdk:"show_announcements_on_status_page"`
    ShowEpisodeHistoryInDays types.Number `tfsdk:"show_episode_history_in_days"`
    ShowEpisodeLabelsOnStatusPage types.Bool `tfsdk:"show_episode_labels_on_status_page"`
    ShowEpisodesOnStatusPage types.Bool `tfsdk:"show_episodes_on_status_page"`
    ShowIncidentHistoryInDays types.Number `tfsdk:"show_incident_history_in_days"`
    ShowIncidentLabelsOnStatusPage types.Bool `tfsdk:"show_incident_labels_on_status_page"`
    ShowIncidentsOnStatusPage types.Bool `tfsdk:"show_incidents_on_status_page"`
    ShowOverallUptimePercentOnStatusPage types.Bool `tfsdk:"show_overall_uptime_percent_on_status_page"`
    ShowRelatedIncidentsOnEpisodes types.Bool `tfsdk:"show_related_incidents_on_episodes"`
    ShowScheduledEventHistoryInDays types.Number `tfsdk:"show_scheduled_event_history_in_days"`
    ShowScheduledEventLabelsOnStatusPage types.Bool `tfsdk:"show_scheduled_event_labels_on_status_page"`
    ShowScheduledMaintenanceEventsOnStatusPage types.Bool `tfsdk:"show_scheduled_maintenance_events_on_status_page"`
    ShowSubscriberPageOnStatusPage types.Bool `tfsdk:"show_subscriber_page_on_status_page"`
    ShowUptimeHistoryInDays types.Number `tfsdk:"show_uptime_history_in_days"`
    SmtpConfigId types.String `tfsdk:"smtp_config_id"`
    SubscriberEmailNotificationFooterText types.String `tfsdk:"subscriber_email_notification_footer_text"`
    SubscriberTimezones JSONSubsetValue `tfsdk:"subscriber_timezones"`
    Theme types.String `tfsdk:"theme"`
    VisualTheme types.String `tfsdk:"visual_theme"`
    ArchivedAt RFC3339Value `tfsdk:"archived_at"`
    ArchivedByUserId types.String `tfsdk:"archived_by_user_id"`
    CreatedAt RFC3339Value `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    IsOwnerNotifiedOfResourceCreation types.Bool `tfsdk:"is_owner_notified_of_resource_creation"`
    LastModifiedAt RFC3339Value `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    Slug types.String `tfsdk:"slug"`
}

func (r *StatusPageResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_status_page"
}

func (r *StatusPageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = r.schemaDefinition()
}

func (r *StatusPageResource) schemaDefinition() schema.Schema {
    return schema.Schema{
        MarkdownDescription: "Manage status pages for your project.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Unique identifier for the resource.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "allow_subscribers_to_choose_event_types": schema.BoolAttribute{
                MarkdownDescription: "Can subscribers choose which event type like Announcements, Incidents, Maintenance Events to subscribe to?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "allow_subscribers_to_choose_resources": schema.BoolAttribute{
                MarkdownDescription: "Can subscribers choose which resources to subscribe to?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "allowed_subscriber_email_domains": schema.StringAttribute{
                MarkdownDescription: "The domains an email subscriber's address may be at, one a line, such as acme.com. An address at a subdomain of one matches too. Sign-ups and additions at any other domain are refused, and an email subscriber at another domain is sent nothing. Empty: any domain.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "call_sms_config_id": schema.StringAttribute{
                MarkdownDescription: "ID of your Call/SMS Config Resource which is used to send SMS to subscribers. The ID of a `oneuptime_call_and_sms_config`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_call_and_sms_config"),
            },
            "copyright_text": schema.StringAttribute{
                MarkdownDescription: "Copyright Text.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "cover_image_alt_text": schema.StringAttribute{
                MarkdownDescription: "Alternative text for the cover image, read by screen readers for accessibility. Leave blank if the cover image is purely decorative.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "cover_image_file_id": schema.StringAttribute{
                MarkdownDescription: "Status Page Cover Image ID. The ID of a `oneuptime_file`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_file"),
            },
            "custom_css": schema.StringAttribute{
                MarkdownDescription: "Status Page Custom CSS. Served only from a verified custom domain.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "custom_fields": schema.StringAttribute{
                MarkdownDescription: "Custom Fields on this resource. A JSON value: write it with `jsonencode()`.",
                CustomType: JSONSubsetType{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    JSONSubsetKeepImported(),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    JSONEnvelopeValidator(),
                },
            },
            "custom_java_script": schema.StringAttribute{
                MarkdownDescription: "Status Page Custom JavaScript. This runs when the status page is loaded from a verified custom domain.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "dark_theme_logo_file_id": schema.StringAttribute{
                MarkdownDescription: "Status Page Dark Theme Logo File ID. The ID of a `oneuptime_file`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_file"),
            },
            "default_bar_color": schema.StringAttribute{
                MarkdownDescription: "Default color of the bar on the overview page.",
                CustomType: JSONSubsetType{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    JSONEnvelopeValidator(),
                },
            },
            "default_language": schema.StringAttribute{
                MarkdownDescription: "Default language that the status page is shown in when a visitor arrives for the first time.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("en"),
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "description": schema.StringAttribute{
                MarkdownDescription: "Friendly description that will help you remember.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "downtime_monitor_statuses": schema.SetAttribute{
                MarkdownDescription: "List of monitors statuses that are considered as \"down\" for this status page. IDs of `oneuptime_monitor_status` resources.",
                Optional: true,
                Computed: true,
                ElementType: types.StringType,
                PlanModifiers: []planmodifier.Set{
                    setplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDSetValidators("oneuptime_monitor_status"),
            },
            "embedded_overall_status_token": schema.StringAttribute{
                MarkdownDescription: "Security token required to access the embedded overall status badge. This token must be provided in the URL.",
                Optional: true,
                Computed: true,
                Sensitive: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Secret"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_custom_subscriber_email_notification_footer_text": schema.BoolAttribute{
                MarkdownDescription: "Enable custom footer text in subscriber email notifications.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_email_subscribers": schema.BoolAttribute{
                MarkdownDescription: "Can email subscribers subscribe to this Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_embedded_overall_status": schema.BoolAttribute{
                MarkdownDescription: "Enable embedded overall status badge that can be displayed on external websites?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_magic_link_login": schema.BoolAttribute{
                MarkdownDescription: "Can private users sign in to this private status page with a one-time link emailed to them (a magic link), instead of typing a password? They can still sign in with their password. Not offered while SSO is required.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_master_password": schema.BoolAttribute{
                MarkdownDescription: "Require visitors to enter a master password before viewing a private status page.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_mcp_server": schema.BoolAttribute{
                MarkdownDescription: "Can AI agents read this status page over the public OneUptime MCP server? This does not affect the status page website, its RSS feed, or its public JSON API.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_microsoft_teams_subscribers": schema.BoolAttribute{
                MarkdownDescription: "Can Microsoft Teams subscribers subscribe to this Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_search_engine_indexing": schema.BoolAttribute{
                MarkdownDescription: "Should search engines like Google and Bing be allowed to index this status page? Turn this off to keep the page reachable by link but out of search results.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_slack_subscribers": schema.BoolAttribute{
                MarkdownDescription: "Can Slack subscribers subscribe to this Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_sms_subscribers": schema.BoolAttribute{
                MarkdownDescription: "Can SMS subscribers subscribe to this Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_webhook_subscribers": schema.BoolAttribute{
                MarkdownDescription: "Can Webhook subscribers subscribe to this Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enabled_languages": schema.StringAttribute{
                MarkdownDescription: "Languages offered in the footer language switcher. Leave empty to offer all supported languages. A JSON value: write it with `jsonencode()`.",
                CustomType: JSONSubsetType{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    JSONSubsetKeepImported(),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    JSONEnvelopeValidator(),
                },
            },
            "favicon_file_id": schema.StringAttribute{
                MarkdownDescription: "Status Page Favicon File ID. The ID of a `oneuptime_file`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_file"),
            },
            "footer_html": schema.StringAttribute{
                MarkdownDescription: "Status Page Custom HTML Footer. Served only from a verified custom domain.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "forms": schema.SetAttribute{
                MarkdownDescription: "Forms shown on this status page so visitors can submit requests and follow up on them. IDs of `oneuptime_form` resources.",
                Optional: true,
                Computed: true,
                ElementType: types.StringType,
                PlanModifiers: []planmodifier.Set{
                    setplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDSetValidators("oneuptime_form"),
            },
            "group_incidents_by_episode": schema.BoolAttribute{
                MarkdownDescription: "When on, an episode shows on the status page as one card that lists its incidents and the resources they affect, instead of a card for each of its incidents.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "header_html": schema.StringAttribute{
                MarkdownDescription: "Status Page Custom HTML Header. Served only from a verified custom domain.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "hide_powered_by_one_uptime_branding": schema.BoolAttribute{
                MarkdownDescription: "Hide Powered By OneUptime Branding?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "ip_whitelist": schema.StringAttribute{
                MarkdownDescription: "The networks this status page can be opened from, whoever it is open to: one IPv4 or IPv6 address, or one IPv4 or IPv6 range in CIDR notation (such as 10.0.0.0/8 or 2001:db8::/32), per line. Leave it empty to allow any network.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "is_archived": schema.BoolAttribute{
                MarkdownDescription: "Archived status pages are hidden from the Status Pages list, are not served to visitors, and send nothing to their subscribers. Unarchiving puts them back online.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "is_public_status_page": schema.BoolAttribute{
                MarkdownDescription: "Is this status page public?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "is_report_enabled": schema.BoolAttribute{
                MarkdownDescription: "Whether this status page's email subscribers get reports. Turned on without a schedule, reports go out on the 1st of every month at 09:00 in the report timezone, each covering the calendar month before it.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "labels": schema.SetAttribute{
                MarkdownDescription: "Labels to group and filter by. OneUptime adds to it too, on its own: the entries listed here are added and taken off, and every other entry stays. Left out, it keeps the entries OneUptime gives it. IDs of `oneuptime_label` resources.",
                Optional: true,
                Computed: true,
                ElementType: types.StringType,
                PlanModifiers: []planmodifier.Set{
                    setplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDSetValidators("oneuptime_label"),
            },
            "limit_subscribers_to_private_users": schema.BoolAttribute{
                MarkdownDescription: "Only people who can sign in to this status page can be its subscribers, each with the email address they sign in with: no other address, and no phone, Slack, Microsoft Teams or webhook. A subscriber whose address is not a private user of this page - one removed since, by SCIM or by hand - is sent nothing.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "logo_alt_text": schema.StringAttribute{
                MarkdownDescription: "Alternative text for the logo image, read by screen readers for accessibility.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "logo_file_id": schema.StringAttribute{
                MarkdownDescription: "Status Page Logo File ID. The ID of a `oneuptime_file`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_file"),
            },
            "master_password": schema.StringAttribute{
                MarkdownDescription: "Password required to unlock a private status page. This value is stored as a secure hash.",
                Optional: true,
                Computed: true,
                Sensitive: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Secret"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Any friendly name of this object.",
                Required: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                },
            },
            "only_show_scoped_incidents": schema.BoolAttribute{
                MarkdownDescription: "When on, this status page shows and notifies its subscribers about only the incidents limited to it. Incidents that are not limited to any status page never reach it.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "overall_uptime_percent_precision": schema.StringAttribute{
                MarkdownDescription: "Overall Precision of uptime percent for this status page.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("99.99% (Two Decimal)"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("99% (No Decimal)", "99.9% (One Decimal)", "99.99% (Two Decimal)", "99.999% (Three Decimal)"),
                },
            },
            "overview_page_description": schema.StringAttribute{
                MarkdownDescription: "Overview Page description for your status page. This is a markdown field.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "page_description": schema.StringAttribute{
                MarkdownDescription: "Description of your Status Page. This is used for SEO.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "page_title": schema.StringAttribute{
                MarkdownDescription: "Title of your Status Page. This is used for SEO.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "private_user_session_length_in_hours": schema.NumberAttribute{
                MarkdownDescription: "How long, in hours, a private user stays signed in to this private status page after signing in, however active they are - with a password, SSO or OIDC. When the time is up they sign in again. Applies to readers signed in now too. A whole number from 1 to 8760; empty for no limit, where a reader stays signed in while they open the page at least once every 30 days.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "project_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Project in which this object belongs. The ID of a `oneuptime_project`.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "report_data_in_days": schema.NumberAttribute{
                MarkdownDescription: "How many days of data should be included in the report?",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(30)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "report_period_type": schema.StringAttribute{
                MarkdownDescription: "Should the report cover a rolling number of days, or the previous whole calendar period?",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Rolling"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Rolling", "Previous Calendar Period"),
                },
            },
            "report_recurring_interval": schema.StringAttribute{
                MarkdownDescription: "How often a report goes out. Left out when reports are turned on, it is every month. A JSON value: write it with `jsonencode()`.",
                CustomType: JSONSubsetType{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    JSONSubsetKeepImported(),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    JSONEnvelopeValidator(),
                },
            },
            "report_start_date_time": schema.StringAttribute{
                MarkdownDescription: "When the first report goes out. Every later one follows it by the recurring interval, at the same time of day. Left out when reports are turned on, it is 09:00 in the report timezone at the start of the next period of the interval: the next 1st of the month for a monthly schedule (the default), the next Monday for a weekly one, the next day for a daily one and the next 1 January for a yearly one. An hourly schedule starts at the next full hour.",
                CustomType: RFC3339Type{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    RFC3339KeepSameInstant(),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "report_timezone": schema.StringAttribute{
                MarkdownDescription: "The timezone report periods and send times are resolved in. A monthly report in this timezone runs from the 1st at 00:00 to the last day at 23:59.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("UTC"),
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "require_sso_for_login": schema.BoolAttribute{
                MarkdownDescription: "Should SSO be required to login to Private Status Page.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "send_reports_to_new_subscribers": schema.BoolAttribute{
                MarkdownDescription: "Whether a new email subscriber gets this status page's reports when nobody chooses for them. Each subscriber can change it for themselves, and those who are subscribed already keep what they have.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "send_subscriber_notifications": schema.BoolAttribute{
                MarkdownDescription: "Does this status page tell its subscribers anything? Off, it sends them nothing - no message about an incident, an episode, scheduled maintenance or an announcement, and no report - however the event was created. Its subscribers are kept, and the channel switches still decide how visitors can sign up.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "service_hours": schema.StringAttribute{
                MarkdownDescription: "When the services on this status page are promised to work: daily or weekly windows, in the same form as an on-call schedule layer's restriction times, read in the time zone of the service hours. Only this time counts for the uptime the page shows, its percentages and daily bars, and for its report. Incidents, their updates and the current status show around the clock. Empty: around the clock. A JSON value: write it with `jsonencode()`.",
                CustomType: JSONSubsetType{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    JSONSubsetKeepImported(),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    JSONEnvelopeValidator(),
                },
            },
            "service_hours_holiday_calendar_id": schema.StringAttribute{
                MarkdownDescription: "The ID of a holiday calendar whose holidays are outside the service hours: nothing on them counts. Empty: the service hours of every day count. The ID of a `oneuptime_holiday_calendar`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_holiday_calendar"),
            },
            "service_hours_timezone": schema.StringAttribute{
                MarkdownDescription: "The IANA time zone the service hours are in: Europe/London. Written without the service hours, a new zone keeps them on its clock: 09:00 to 17:00 stays 09:00 to 17:00, on the same days.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "show_announcement_history_in_days": schema.NumberAttribute{
                MarkdownDescription: "How many days of announcement history should be shown on the status page (in days)?",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(14)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "show_announcements_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Announcements on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_episode_history_in_days": schema.NumberAttribute{
                MarkdownDescription: "How many days of episode history to show on the status page.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(14)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "show_episode_labels_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Episode Labels on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_episodes_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Incident Episodes on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_incident_history_in_days": schema.NumberAttribute{
                MarkdownDescription: "How many days of incident history should be shown on the status page (in days)?",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(14)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "show_incident_labels_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Incident Labels on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_incidents_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Incidents on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_overall_uptime_percent_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Overall Uptime Percent on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_related_incidents_on_episodes": schema.BoolAttribute{
                MarkdownDescription: "When on, an episode lists its individual incidents under Related incidents on its card, detail page, and RSS feed. Turn off to show only affected resources.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_scheduled_event_history_in_days": schema.NumberAttribute{
                MarkdownDescription: "How many days of scheduled event history should be shown on the status page (in days)?",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(14)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "show_scheduled_event_labels_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Maintenance Event Labels on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_scheduled_maintenance_events_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Maintenance Events on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_subscriber_page_on_status_page": schema.BoolAttribute{
                MarkdownDescription: "Show Subscriber Page on Status Page?",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "show_uptime_history_in_days": schema.NumberAttribute{
                MarkdownDescription: "How many days of uptime history should be shown on the status page? Maximum is 90 days.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(90)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "smtp_config_id": schema.StringAttribute{
                MarkdownDescription: "ID of your SMTP Config Resource which is used to send email to subscribers. The ID of a `oneuptime_smtp_config`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_smtp_config"),
            },
            "subscriber_email_notification_footer_text": schema.StringAttribute{
                MarkdownDescription: "Text to send to subscribers in the footer of the email.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "subscriber_timezones": schema.StringAttribute{
                MarkdownDescription: "Timezones of subscribers to this status page. A JSON value: write it with `jsonencode()`.",
                CustomType: JSONSubsetType{},
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    JSONSubsetKeepImported(),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    JSONEnvelopeValidator(),
                },
            },
            "theme": schema.StringAttribute{
                MarkdownDescription: "How the status page looks to visitors: Light, Dark, or System (light or dark, as each visitor's device is set). A status page created without a theme starts with System.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Light"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Light", "Dark", "System"),
                },
            },
            "visual_theme": schema.StringAttribute{
                MarkdownDescription: "The visual design theme of the public status page: Modern, Bold, Minimal, or Compact.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Modern"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Modern", "Bold", "Minimal", "Compact"),
                },
            },
            "archived_at": schema.StringAttribute{
                MarkdownDescription: "When this status page was archived. Empty while it is not archived.",
                CustomType: RFC3339Type{},
                Computed: true,
            },
            "archived_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who archived this object (if this object was archived by a User). The ID of a `oneuptime_user` (see the data source).",
                Computed: true,
            },
            "created_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was created.",
                CustomType: RFC3339Type{},
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "created_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that created this object. Empty when a person or OneUptime itself created it.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "created_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What created this object: User, ApiKey, Workflow, McpClient (for a person), MasterAdmin or System (OneUptime). Empty if made before it was recorded.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "created_by_user_id": schema.StringAttribute{
                MarkdownDescription: "User ID who created this object (if this object was created by a User). The ID of a `oneuptime_user` (see the data source).",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "is_owner_notified_of_resource_creation": schema.BoolAttribute{
                MarkdownDescription: "Are owners notified of when this resource is created?",
                Computed: true,
            },
            "last_modified_at": schema.StringAttribute{
                MarkdownDescription: "When a person, an API key, a workflow or an MCP client last changed this object. OneUptime's own updates do not count. Empty until it is changed.",
                CustomType: RFC3339Type{},
                Computed: true,
            },
            "last_modified_by_actor_id": schema.StringAttribute{
                MarkdownDescription: "ID of the API key, workflow or MCP client authorization that last changed this object. Empty when a person last changed it.",
                Computed: true,
            },
            "last_modified_by_actor_type": schema.StringAttribute{
                MarkdownDescription: "What last changed this object: User, ApiKey, Workflow, McpClient (for a person) or MasterAdmin. Empty until it is changed after it is created.",
                Computed: true,
            },
            "last_modified_by_user_id": schema.StringAttribute{
                MarkdownDescription: "ID of the person who last changed this object, or the member an MCP client changed it for. Empty when an API key or a workflow last changed it. The ID of a `oneuptime_user` (see the data source).",
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
        },
    }
}

// ModifyPlan keeps the state when nothing a configuration sets changes (see
// importsettle.go).
func (r *StatusPageResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
    // Destroying: nothing to plan.
    if req.Plan.Raw.IsNull() {
        return
    }

    // Under Crossplane, what a manifest leaves out is the record's (see crossplane.go).
    KeepLeftOutUnderCrossplane(ctx, req, resp)

    // What people and OneUptime both change: OneUptime's change is never one
    // to undo (see shared.go).
    PlanShared(ctx, req, resp, r.client, []SharedAttribute{
        {Name: "labels", Entries: true},
    })

    KeepStateWhenNothingChanges(ctx, req, resp)
}

func (r *StatusPageResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
    // Prevent panic if the provider has not been configured.
    if req.ProviderData == nil {
        return
    }

    client, ok := req.ProviderData.(*Client)

    if !ok {
        resp.Diagnostics.AddError(
            "Unexpected Resource Configure Type",
            fmt.Sprintf("Expected *Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
        )

        return
    }

    r.client = client
}


func (r *StatusPageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // A name another record has is refused with what to import (see client.go's ForResource).
    ctx = ForResource(ctx, "oneuptime_status_page")

    var data StatusPageResourceModel

    // Read Terraform plan data into the model
    resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // What the configuration sets, and what Terraform planned (see keepPlannedValues).
    var config StatusPageResourceModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    plan := data



    // Create API request body. Unset (null/unknown) optional fields are
    // omitted so server-side defaults apply instead of being overwritten
    // with zero values.
    statusPageRequest := map[string]interface{}{
        "data": map[string]interface{}{},
    }
    requestDataMap := statusPageRequest["data"].(map[string]interface{})

    if !data.AllowSubscribersToChooseEventTypes.IsNull() && !data.AllowSubscribersToChooseEventTypes.IsUnknown() {
        requestDataMap["allowSubscribersToChooseEventTypes"] = data.AllowSubscribersToChooseEventTypes.ValueBool()
    }
    if !data.AllowSubscribersToChooseResources.IsNull() && !data.AllowSubscribersToChooseResources.IsUnknown() {
        requestDataMap["allowSubscribersToChooseResources"] = data.AllowSubscribersToChooseResources.ValueBool()
    }
    if !data.AllowedSubscriberEmailDomains.IsNull() && !data.AllowedSubscriberEmailDomains.IsUnknown() {
        requestDataMap["allowedSubscriberEmailDomains"] = data.AllowedSubscriberEmailDomains.ValueString()
    }
    if !data.CallSmsConfigId.IsNull() && !data.CallSmsConfigId.IsUnknown() {
        requestDataMap["callSmsConfigId"] = data.CallSmsConfigId.ValueString()
    }
    if !data.CopyrightText.IsNull() && !data.CopyrightText.IsUnknown() {
        requestDataMap["copyrightText"] = data.CopyrightText.ValueString()
    }
    if !data.CoverImageAltText.IsNull() && !data.CoverImageAltText.IsUnknown() {
        requestDataMap["coverImageAltText"] = data.CoverImageAltText.ValueString()
    }
    if !data.CoverImageFileId.IsNull() && !data.CoverImageFileId.IsUnknown() {
        requestDataMap["coverImageFileId"] = data.CoverImageFileId.ValueString()
    }
    if !data.CustomCss.IsNull() && !data.CustomCss.IsUnknown() {
        requestDataMap["customCSS"] = data.CustomCss.ValueString()
    }
    if parsedCustomFields := r.parseJSONField(data.CustomFields); parsedCustomFields != nil {
        requestDataMap["customFields"] = parsedCustomFields
    }
    if !data.CustomJavaScript.IsNull() && !data.CustomJavaScript.IsUnknown() {
        requestDataMap["customJavaScript"] = data.CustomJavaScript.ValueString()
    }
    if !data.DarkThemeLogoFileId.IsNull() && !data.DarkThemeLogoFileId.IsUnknown() {
        requestDataMap["darkThemeLogoFileId"] = data.DarkThemeLogoFileId.ValueString()
    }
    if parsedDefaultBarColor := r.parseJSONField(data.DefaultBarColor); parsedDefaultBarColor != nil {
        requestDataMap["defaultBarColor"] = parsedDefaultBarColor
    }
    if !data.DefaultLanguage.IsNull() && !data.DefaultLanguage.IsUnknown() {
        requestDataMap["defaultLanguage"] = data.DefaultLanguage.ValueString()
    }
    if !data.Description.IsNull() && !data.Description.IsUnknown() {
        requestDataMap["description"] = data.Description.ValueString()
    }
    if !data.DowntimeMonitorStatuses.IsNull() && !data.DowntimeMonitorStatuses.IsUnknown() {
        requestDataMap["downtimeMonitorStatuses"] = r.convertTerraformSetToInterface(data.DowntimeMonitorStatuses)
    }
    if !data.EmbeddedOverallStatusToken.IsNull() && !data.EmbeddedOverallStatusToken.IsUnknown() {
        requestDataMap["embeddedOverallStatusToken"] = data.EmbeddedOverallStatusToken.ValueString()
    }
    if !data.EnableCustomSubscriberEmailNotificationFooterText.IsNull() && !data.EnableCustomSubscriberEmailNotificationFooterText.IsUnknown() {
        requestDataMap["enableCustomSubscriberEmailNotificationFooterText"] = data.EnableCustomSubscriberEmailNotificationFooterText.ValueBool()
    }
    if !data.EnableEmailSubscribers.IsNull() && !data.EnableEmailSubscribers.IsUnknown() {
        requestDataMap["enableEmailSubscribers"] = data.EnableEmailSubscribers.ValueBool()
    }
    if !data.EnableEmbeddedOverallStatus.IsNull() && !data.EnableEmbeddedOverallStatus.IsUnknown() {
        requestDataMap["enableEmbeddedOverallStatus"] = data.EnableEmbeddedOverallStatus.ValueBool()
    }
    if !data.EnableMagicLinkLogin.IsNull() && !data.EnableMagicLinkLogin.IsUnknown() {
        requestDataMap["enableMagicLinkLogin"] = data.EnableMagicLinkLogin.ValueBool()
    }
    if !data.EnableMasterPassword.IsNull() && !data.EnableMasterPassword.IsUnknown() {
        requestDataMap["enableMasterPassword"] = data.EnableMasterPassword.ValueBool()
    }
    if !data.EnableMcpServer.IsNull() && !data.EnableMcpServer.IsUnknown() {
        requestDataMap["enableMcpServer"] = data.EnableMcpServer.ValueBool()
    }
    if !data.EnableMicrosoftTeamsSubscribers.IsNull() && !data.EnableMicrosoftTeamsSubscribers.IsUnknown() {
        requestDataMap["enableMicrosoftTeamsSubscribers"] = data.EnableMicrosoftTeamsSubscribers.ValueBool()
    }
    if !data.EnableSearchEngineIndexing.IsNull() && !data.EnableSearchEngineIndexing.IsUnknown() {
        requestDataMap["enableSearchEngineIndexing"] = data.EnableSearchEngineIndexing.ValueBool()
    }
    if !data.EnableSlackSubscribers.IsNull() && !data.EnableSlackSubscribers.IsUnknown() {
        requestDataMap["enableSlackSubscribers"] = data.EnableSlackSubscribers.ValueBool()
    }
    if !data.EnableSmsSubscribers.IsNull() && !data.EnableSmsSubscribers.IsUnknown() {
        requestDataMap["enableSmsSubscribers"] = data.EnableSmsSubscribers.ValueBool()
    }
    if !data.EnableWebhookSubscribers.IsNull() && !data.EnableWebhookSubscribers.IsUnknown() {
        requestDataMap["enableWebhookSubscribers"] = data.EnableWebhookSubscribers.ValueBool()
    }
    if parsedEnabledLanguages := r.parseJSONField(data.EnabledLanguages); parsedEnabledLanguages != nil {
        requestDataMap["enabledLanguages"] = parsedEnabledLanguages
    }
    if !data.FaviconFileId.IsNull() && !data.FaviconFileId.IsUnknown() {
        requestDataMap["faviconFileId"] = data.FaviconFileId.ValueString()
    }
    if !data.FooterHtml.IsNull() && !data.FooterHtml.IsUnknown() {
        requestDataMap["footerHTML"] = data.FooterHtml.ValueString()
    }
    if !data.Forms.IsNull() && !data.Forms.IsUnknown() {
        requestDataMap["forms"] = r.convertTerraformSetToInterface(data.Forms)
    }
    if !data.GroupIncidentsByEpisode.IsNull() && !data.GroupIncidentsByEpisode.IsUnknown() {
        requestDataMap["groupIncidentsByEpisode"] = data.GroupIncidentsByEpisode.ValueBool()
    }
    if !data.HeaderHtml.IsNull() && !data.HeaderHtml.IsUnknown() {
        requestDataMap["headerHTML"] = data.HeaderHtml.ValueString()
    }
    if !data.HidePoweredByOneUptimeBranding.IsNull() && !data.HidePoweredByOneUptimeBranding.IsUnknown() {
        requestDataMap["hidePoweredByOneUptimeBranding"] = data.HidePoweredByOneUptimeBranding.ValueBool()
    }
    if !data.IpWhitelist.IsNull() && !data.IpWhitelist.IsUnknown() {
        requestDataMap["ipWhitelist"] = data.IpWhitelist.ValueString()
    }
    if !data.IsArchived.IsNull() && !data.IsArchived.IsUnknown() {
        requestDataMap["isArchived"] = data.IsArchived.ValueBool()
    }
    if !data.IsPublicStatusPage.IsNull() && !data.IsPublicStatusPage.IsUnknown() {
        requestDataMap["isPublicStatusPage"] = data.IsPublicStatusPage.ValueBool()
    }
    if !data.IsReportEnabled.IsNull() && !data.IsReportEnabled.IsUnknown() {
        requestDataMap["isReportEnabled"] = data.IsReportEnabled.ValueBool()
    }
    if !data.Labels.IsNull() && !data.Labels.IsUnknown() {
        requestDataMap["labels"] = r.convertTerraformSetToInterface(data.Labels)
    }
    if !data.LimitSubscribersToPrivateUsers.IsNull() && !data.LimitSubscribersToPrivateUsers.IsUnknown() {
        requestDataMap["limitSubscribersToPrivateUsers"] = data.LimitSubscribersToPrivateUsers.ValueBool()
    }
    if !data.LogoAltText.IsNull() && !data.LogoAltText.IsUnknown() {
        requestDataMap["logoAltText"] = data.LogoAltText.ValueString()
    }
    if !data.LogoFileId.IsNull() && !data.LogoFileId.IsUnknown() {
        requestDataMap["logoFileId"] = data.LogoFileId.ValueString()
    }
    if !data.MasterPassword.IsNull() && !data.MasterPassword.IsUnknown() {
        requestDataMap["masterPassword"] = data.MasterPassword.ValueString()
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        requestDataMap["name"] = data.Name.ValueString()
    }
    if !data.OnlyShowScopedIncidents.IsNull() && !data.OnlyShowScopedIncidents.IsUnknown() {
        requestDataMap["onlyShowScopedIncidents"] = data.OnlyShowScopedIncidents.ValueBool()
    }
    if !data.OverallUptimePercentPrecision.IsNull() && !data.OverallUptimePercentPrecision.IsUnknown() {
        requestDataMap["overallUptimePercentPrecision"] = data.OverallUptimePercentPrecision.ValueString()
    }
    if !data.OverviewPageDescription.IsNull() && !data.OverviewPageDescription.IsUnknown() {
        requestDataMap["overviewPageDescription"] = data.OverviewPageDescription.ValueString()
    }
    if !data.PageDescription.IsNull() && !data.PageDescription.IsUnknown() {
        requestDataMap["pageDescription"] = data.PageDescription.ValueString()
    }
    if !data.PageTitle.IsNull() && !data.PageTitle.IsUnknown() {
        requestDataMap["pageTitle"] = data.PageTitle.ValueString()
    }
    if !data.PrivateUserSessionLengthInHours.IsNull() && !data.PrivateUserSessionLengthInHours.IsUnknown() {
        requestDataMap["privateUserSessionLengthInHours"] = r.bigFloatToFloat64(data.PrivateUserSessionLengthInHours.ValueBigFloat())
    }
    if !data.ReportDataInDays.IsNull() && !data.ReportDataInDays.IsUnknown() {
        requestDataMap["reportDataInDays"] = r.bigFloatToFloat64(data.ReportDataInDays.ValueBigFloat())
    }
    if !data.ReportPeriodType.IsNull() && !data.ReportPeriodType.IsUnknown() {
        requestDataMap["reportPeriodType"] = data.ReportPeriodType.ValueString()
    }
    if parsedReportRecurringInterval := r.parseJSONField(data.ReportRecurringInterval); parsedReportRecurringInterval != nil {
        requestDataMap["reportRecurringInterval"] = parsedReportRecurringInterval
    }
    if !data.ReportStartDateTime.IsNull() && !data.ReportStartDateTime.IsUnknown() {
        requestDataMap["reportStartDateTime"] = data.ReportStartDateTime.ValueString()
    }
    if !data.ReportTimezone.IsNull() && !data.ReportTimezone.IsUnknown() {
        requestDataMap["reportTimezone"] = data.ReportTimezone.ValueString()
    }
    if !data.RequireSsoForLogin.IsNull() && !data.RequireSsoForLogin.IsUnknown() {
        requestDataMap["requireSsoForLogin"] = data.RequireSsoForLogin.ValueBool()
    }
    if !data.SendReportsToNewSubscribers.IsNull() && !data.SendReportsToNewSubscribers.IsUnknown() {
        requestDataMap["sendReportsToNewSubscribers"] = data.SendReportsToNewSubscribers.ValueBool()
    }
    if !data.SendSubscriberNotifications.IsNull() && !data.SendSubscriberNotifications.IsUnknown() {
        requestDataMap["sendSubscriberNotifications"] = data.SendSubscriberNotifications.ValueBool()
    }
    if parsedServiceHours := r.parseJSONField(data.ServiceHours); parsedServiceHours != nil {
        requestDataMap["serviceHours"] = parsedServiceHours
    }
    if !data.ServiceHoursHolidayCalendarId.IsNull() && !data.ServiceHoursHolidayCalendarId.IsUnknown() {
        requestDataMap["serviceHoursHolidayCalendarId"] = data.ServiceHoursHolidayCalendarId.ValueString()
    }
    if !data.ServiceHoursTimezone.IsNull() && !data.ServiceHoursTimezone.IsUnknown() {
        requestDataMap["serviceHoursTimezone"] = data.ServiceHoursTimezone.ValueString()
    }
    if !data.ShowAnnouncementHistoryInDays.IsNull() && !data.ShowAnnouncementHistoryInDays.IsUnknown() {
        requestDataMap["showAnnouncementHistoryInDays"] = r.bigFloatToFloat64(data.ShowAnnouncementHistoryInDays.ValueBigFloat())
    }
    if !data.ShowAnnouncementsOnStatusPage.IsNull() && !data.ShowAnnouncementsOnStatusPage.IsUnknown() {
        requestDataMap["showAnnouncementsOnStatusPage"] = data.ShowAnnouncementsOnStatusPage.ValueBool()
    }
    if !data.ShowEpisodeHistoryInDays.IsNull() && !data.ShowEpisodeHistoryInDays.IsUnknown() {
        requestDataMap["showEpisodeHistoryInDays"] = r.bigFloatToFloat64(data.ShowEpisodeHistoryInDays.ValueBigFloat())
    }
    if !data.ShowEpisodeLabelsOnStatusPage.IsNull() && !data.ShowEpisodeLabelsOnStatusPage.IsUnknown() {
        requestDataMap["showEpisodeLabelsOnStatusPage"] = data.ShowEpisodeLabelsOnStatusPage.ValueBool()
    }
    if !data.ShowEpisodesOnStatusPage.IsNull() && !data.ShowEpisodesOnStatusPage.IsUnknown() {
        requestDataMap["showEpisodesOnStatusPage"] = data.ShowEpisodesOnStatusPage.ValueBool()
    }
    if !data.ShowIncidentHistoryInDays.IsNull() && !data.ShowIncidentHistoryInDays.IsUnknown() {
        requestDataMap["showIncidentHistoryInDays"] = r.bigFloatToFloat64(data.ShowIncidentHistoryInDays.ValueBigFloat())
    }
    if !data.ShowIncidentLabelsOnStatusPage.IsNull() && !data.ShowIncidentLabelsOnStatusPage.IsUnknown() {
        requestDataMap["showIncidentLabelsOnStatusPage"] = data.ShowIncidentLabelsOnStatusPage.ValueBool()
    }
    if !data.ShowIncidentsOnStatusPage.IsNull() && !data.ShowIncidentsOnStatusPage.IsUnknown() {
        requestDataMap["showIncidentsOnStatusPage"] = data.ShowIncidentsOnStatusPage.ValueBool()
    }
    if !data.ShowOverallUptimePercentOnStatusPage.IsNull() && !data.ShowOverallUptimePercentOnStatusPage.IsUnknown() {
        requestDataMap["showOverallUptimePercentOnStatusPage"] = data.ShowOverallUptimePercentOnStatusPage.ValueBool()
    }
    if !data.ShowRelatedIncidentsOnEpisodes.IsNull() && !data.ShowRelatedIncidentsOnEpisodes.IsUnknown() {
        requestDataMap["showRelatedIncidentsOnEpisodes"] = data.ShowRelatedIncidentsOnEpisodes.ValueBool()
    }
    if !data.ShowScheduledEventHistoryInDays.IsNull() && !data.ShowScheduledEventHistoryInDays.IsUnknown() {
        requestDataMap["showScheduledEventHistoryInDays"] = r.bigFloatToFloat64(data.ShowScheduledEventHistoryInDays.ValueBigFloat())
    }
    if !data.ShowScheduledEventLabelsOnStatusPage.IsNull() && !data.ShowScheduledEventLabelsOnStatusPage.IsUnknown() {
        requestDataMap["showScheduledEventLabelsOnStatusPage"] = data.ShowScheduledEventLabelsOnStatusPage.ValueBool()
    }
    if !data.ShowScheduledMaintenanceEventsOnStatusPage.IsNull() && !data.ShowScheduledMaintenanceEventsOnStatusPage.IsUnknown() {
        requestDataMap["showScheduledMaintenanceEventsOnStatusPage"] = data.ShowScheduledMaintenanceEventsOnStatusPage.ValueBool()
    }
    if !data.ShowSubscriberPageOnStatusPage.IsNull() && !data.ShowSubscriberPageOnStatusPage.IsUnknown() {
        requestDataMap["showSubscriberPageOnStatusPage"] = data.ShowSubscriberPageOnStatusPage.ValueBool()
    }
    if !data.ShowUptimeHistoryInDays.IsNull() && !data.ShowUptimeHistoryInDays.IsUnknown() {
        requestDataMap["showUptimeHistoryInDays"] = r.bigFloatToFloat64(data.ShowUptimeHistoryInDays.ValueBigFloat())
    }
    if !data.SmtpConfigId.IsNull() && !data.SmtpConfigId.IsUnknown() {
        requestDataMap["smtpConfigId"] = data.SmtpConfigId.ValueString()
    }
    if !data.SubscriberEmailNotificationFooterText.IsNull() && !data.SubscriberEmailNotificationFooterText.IsUnknown() {
        requestDataMap["subscriberEmailNotificationFooterText"] = data.SubscriberEmailNotificationFooterText.ValueString()
    }
    if parsedSubscriberTimezones := r.parseJSONField(data.SubscriberTimezones); parsedSubscriberTimezones != nil {
        requestDataMap["subscriberTimezones"] = parsedSubscriberTimezones
    }
    if !data.Theme.IsNull() && !data.Theme.IsUnknown() {
        requestDataMap["theme"] = data.Theme.ValueString()
    }
    if !data.VisualTheme.IsNull() && !data.VisualTheme.IsUnknown() {
        requestDataMap["visualTheme"] = data.VisualTheme.ValueString()
    }

    // Make API call
    httpResp, err := r.client.Post(ctx, "/status-page", statusPageRequest)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create status_page, got error: %s", err))
        return
    }

    var statusPageResponse map[string]interface{}
    err = r.client.ParseResponse(httpResp, &statusPageResponse)
    if err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to create status_page: %s", err))
        return
    }

    // What OneUptime left out because only it writes it, if anything (see entries.go).
    resp.Diagnostics.Append(FieldsLeftOutWarning(httpResp, "status page")...)

    // What the write does that someone should know, if anything (see entries.go).
    resp.Diagnostics.Append(WriteWarnings(httpResp, "status page")...)

    // Extract the new resource id from the create response.
    createdId := ""
    if wrapper, ok := statusPageResponse["data"].(map[string]interface{}); ok {
        if val, ok := wrapper["_id"].(string); ok {
            createdId = val
        }
    } else if val, ok := statusPageResponse["_id"].(string); ok {
        createdId = val
    }
    if createdId == "" {
        resp.Diagnostics.AddError("OneUptime API Error", "Create response for status_page did not contain an id. This is a bug in the provider or the API; please report it.")
        return
    }
    data.Id = types.StringValue(createdId)


    /*
     * The server has committed the row. Persist what we know to state BEFORE
     * the read-back: if the read-back fails and we return without setting
     * state, Terraform never learns the resource exists and the created
     * status_page is orphaned server-side — never refreshed, never
     * destroyed. Delete already refuses to drop state on failure for the
     * same reason; Create must not either.
     */
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Re-read the resource so state reflects server-normalized values.
    selectParam := map[string]interface{}{
        "allowSubscribersToChooseEventTypes": true,
        "allowSubscribersToChooseResources": true,
        "allowedSubscriberEmailDomains": true,
        "callSmsConfigId": true,
        "copyrightText": true,
        "coverImageAltText": true,
        "coverImageFileId": true,
        "customCSS": true,
        "customFields": true,
        "customJavaScript": true,
        "darkThemeLogoFileId": true,
        "defaultBarColor": true,
        "defaultLanguage": true,
        "description": true,
        "downtimeMonitorStatuses": true,
        "embeddedOverallStatusToken": true,
        "enableCustomSubscriberEmailNotificationFooterText": true,
        "enableEmailSubscribers": true,
        "enableEmbeddedOverallStatus": true,
        "enableMagicLinkLogin": true,
        "enableMasterPassword": true,
        "enableMcpServer": true,
        "enableMicrosoftTeamsSubscribers": true,
        "enableSearchEngineIndexing": true,
        "enableSlackSubscribers": true,
        "enableSmsSubscribers": true,
        "enableWebhookSubscribers": true,
        "enabledLanguages": true,
        "faviconFileId": true,
        "footerHTML": true,
        "forms": true,
        "groupIncidentsByEpisode": true,
        "headerHTML": true,
        "hidePoweredByOneUptimeBranding": true,
        "ipWhitelist": true,
        "isArchived": true,
        "isPublicStatusPage": true,
        "isReportEnabled": true,
        "labels": true,
        "limitSubscribersToPrivateUsers": true,
        "logoAltText": true,
        "logoFileId": true,
        "masterPassword": true,
        "name": true,
        "onlyShowScopedIncidents": true,
        "overallUptimePercentPrecision": true,
        "overviewPageDescription": true,
        "pageDescription": true,
        "pageTitle": true,
        "privateUserSessionLengthInHours": true,
        "projectId": true,
        "reportDataInDays": true,
        "reportPeriodType": true,
        "reportRecurringInterval": true,
        "reportStartDateTime": true,
        "reportTimezone": true,
        "requireSsoForLogin": true,
        "sendReportsToNewSubscribers": true,
        "sendSubscriberNotifications": true,
        "serviceHours": true,
        "serviceHoursHolidayCalendarId": true,
        "serviceHoursTimezone": true,
        "showAnnouncementHistoryInDays": true,
        "showAnnouncementsOnStatusPage": true,
        "showEpisodeHistoryInDays": true,
        "showEpisodeLabelsOnStatusPage": true,
        "showEpisodesOnStatusPage": true,
        "showIncidentHistoryInDays": true,
        "showIncidentLabelsOnStatusPage": true,
        "showIncidentsOnStatusPage": true,
        "showOverallUptimePercentOnStatusPage": true,
        "showRelatedIncidentsOnEpisodes": true,
        "showScheduledEventHistoryInDays": true,
        "showScheduledEventLabelsOnStatusPage": true,
        "showScheduledMaintenanceEventsOnStatusPage": true,
        "showSubscriberPageOnStatusPage": true,
        "showUptimeHistoryInDays": true,
        "smtpConfigId": true,
        "subscriberEmailNotificationFooterText": true,
        "subscriberTimezones": true,
        "theme": true,
        "visualTheme": true,
        "archivedAt": true,
        "archivedByUserId": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "isOwnerNotifiedOfResourceCreation": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "slug": true,
        "_id": true,
    }

    readResp, err := r.client.PostWithSelect(ctx, "/status-page/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        /*
         * State already owns the id, so the resource is tracked and the next
         * refresh reconciles the remaining attributes. Warn rather than
         * error: erroring here would strand a real resource.
         */
        resp.Diagnostics.AddWarning("Read After Create Failed", fmt.Sprintf("Created status_page but could not read it back; state is incomplete until the next refresh: %s", err))
        return
    }

    var readResponse map[string]interface{}
    err = r.client.ParseResponse(readResp, &readResponse)
    if err != nil {
        resp.Diagnostics.AddWarning("Read After Create Failed", fmt.Sprintf("Created status_page but could not parse the read-back response; state is incomplete until the next refresh: %s", err))
        return
    }

    // Update the model with the authoritative read response
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := readResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = readResponse
    }

    if val, ok := dataMap["allowSubscribersToChooseEventTypes"].(bool); ok {
        data.AllowSubscribersToChooseEventTypes = types.BoolValue(val)
    }
    if val, ok := dataMap["allowSubscribersToChooseResources"].(bool); ok {
        data.AllowSubscribersToChooseResources = types.BoolValue(val)
    }
    if obj, ok := dataMap["allowedSubscriberEmailDomains"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AllowedSubscriberEmailDomains = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AllowedSubscriberEmailDomains = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
            } else {
                data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
            } else {
                data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
        } else {
            data.AllowedSubscriberEmailDomains = types.StringNull()
        }
    } else if arr, ok := dataMap["allowedSubscriberEmailDomains"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
        } else {
            data.AllowedSubscriberEmailDomains = types.StringNull()
        }
    } else if val, ok := dataMap["allowedSubscriberEmailDomains"].(string); ok {
        data.AllowedSubscriberEmailDomains = types.StringValue(val)
    } else {
        data.AllowedSubscriberEmailDomains = types.StringNull()
    }
    if obj, ok := dataMap["callSmsConfigId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallSmsConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallSmsConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CallSmsConfigId = types.StringNull()
        }
    } else if arr, ok := dataMap["callSmsConfigId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CallSmsConfigId = types.StringNull()
        }
    } else if val, ok := dataMap["callSmsConfigId"].(string); ok {
        data.CallSmsConfigId = types.StringValue(val)
    } else {
        data.CallSmsConfigId = types.StringNull()
    }
    if obj, ok := dataMap["copyrightText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CopyrightText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CopyrightText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CopyrightText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CopyrightText = types.StringValue(string(jsonBytes))
            } else {
                data.CopyrightText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CopyrightText = types.StringValue(string(jsonBytes))
            } else {
                data.CopyrightText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CopyrightText = types.StringValue(string(jsonBytes))
        } else {
            data.CopyrightText = types.StringNull()
        }
    } else if arr, ok := dataMap["copyrightText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CopyrightText = types.StringValue(string(jsonBytes))
        } else {
            data.CopyrightText = types.StringNull()
        }
    } else if val, ok := dataMap["copyrightText"].(string); ok {
        data.CopyrightText = types.StringValue(val)
    } else {
        data.CopyrightText = types.StringNull()
    }
    if obj, ok := dataMap["coverImageAltText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CoverImageAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CoverImageAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CoverImageAltText = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CoverImageAltText = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CoverImageAltText = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageAltText = types.StringNull()
        }
    } else if arr, ok := dataMap["coverImageAltText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CoverImageAltText = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageAltText = types.StringNull()
        }
    } else if val, ok := dataMap["coverImageAltText"].(string); ok {
        data.CoverImageAltText = types.StringValue(val)
    } else {
        data.CoverImageAltText = types.StringNull()
    }
    if obj, ok := dataMap["coverImageFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CoverImageFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CoverImageFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CoverImageFileId = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CoverImageFileId = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CoverImageFileId = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["coverImageFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CoverImageFileId = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageFileId = types.StringNull()
        }
    } else if val, ok := dataMap["coverImageFileId"].(string); ok {
        data.CoverImageFileId = types.StringValue(val)
    } else {
        data.CoverImageFileId = types.StringNull()
    }
    if obj, ok := dataMap["customCSS"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomCss = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomCss = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomCss = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomCss = types.StringValue(string(jsonBytes))
            } else {
                data.CustomCss = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomCss = types.StringValue(string(jsonBytes))
            } else {
                data.CustomCss = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomCss = types.StringValue(string(jsonBytes))
        } else {
            data.CustomCss = types.StringNull()
        }
    } else if arr, ok := dataMap["customCSS"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomCss = types.StringValue(string(jsonBytes))
        } else {
            data.CustomCss = types.StringNull()
        }
    } else if val, ok := dataMap["customCSS"].(string); ok {
        data.CustomCss = types.StringValue(val)
    } else {
        data.CustomCss = types.StringNull()
    }
    if obj, ok := dataMap["customFields"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomFields = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomFields = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.CustomFields = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["customFields"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.CustomFields = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["customFields"].(string); ok {
        data.CustomFields = NewJSONSubsetValue(val)
    } else {
        data.CustomFields = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["customJavaScript"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomJavaScript = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomJavaScript = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomJavaScript = types.StringValue(string(jsonBytes))
            } else {
                data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomJavaScript = types.StringValue(string(jsonBytes))
            } else {
                data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomJavaScript = types.StringValue(string(jsonBytes))
        } else {
            data.CustomJavaScript = types.StringNull()
        }
    } else if arr, ok := dataMap["customJavaScript"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomJavaScript = types.StringValue(string(jsonBytes))
        } else {
            data.CustomJavaScript = types.StringNull()
        }
    } else if val, ok := dataMap["customJavaScript"].(string); ok {
        data.CustomJavaScript = types.StringValue(val)
    } else {
        data.CustomJavaScript = types.StringNull()
    }
    if obj, ok := dataMap["darkThemeLogoFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DarkThemeLogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DarkThemeLogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.DarkThemeLogoFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["darkThemeLogoFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.DarkThemeLogoFileId = types.StringNull()
        }
    } else if val, ok := dataMap["darkThemeLogoFileId"].(string); ok {
        data.DarkThemeLogoFileId = types.StringValue(val)
    } else {
        data.DarkThemeLogoFileId = types.StringNull()
    }
    if obj, ok := dataMap["defaultBarColor"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultBarColor = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultBarColor = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultBarColor = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultBarColor"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultBarColor = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultBarColor"].(string); ok {
        data.DefaultBarColor = NewJSONSubsetValue(val)
    } else {
        data.DefaultBarColor = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultLanguage"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultLanguage = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultLanguage = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultLanguage = types.StringNull()
        }
    } else if arr, ok := dataMap["defaultLanguage"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultLanguage = types.StringNull()
        }
    } else if val, ok := dataMap["defaultLanguage"].(string); ok {
        data.DefaultLanguage = types.StringValue(val)
    } else {
        data.DefaultLanguage = types.StringNull()
    }
    if obj, ok := dataMap["description"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Description = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Description = types.StringValue(string(jsonBytes))
            } else {
                data.Description = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Description = types.StringValue(string(jsonBytes))
            } else {
                data.Description = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if arr, ok := dataMap["description"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if val, ok := dataMap["description"].(string); ok {
        data.Description = types.StringValue(val)
    } else {
        data.Description = types.StringNull()
    }
    if val, ok := dataMap["downtimeMonitorStatuses"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if obj, ok := dataMap["embeddedOverallStatusToken"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EmbeddedOverallStatusToken = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.EmbeddedOverallStatusToken = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
            } else {
                data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
            } else {
                data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
        } else {
            data.EmbeddedOverallStatusToken = types.StringNull()
        }
    } else if arr, ok := dataMap["embeddedOverallStatusToken"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
        } else {
            data.EmbeddedOverallStatusToken = types.StringNull()
        }
    } else if val, ok := dataMap["embeddedOverallStatusToken"].(string); ok {
        data.EmbeddedOverallStatusToken = types.StringValue(val)
    } else {
        data.EmbeddedOverallStatusToken = types.StringNull()
    }
    if val, ok := dataMap["enableCustomSubscriberEmailNotificationFooterText"].(bool); ok {
        data.EnableCustomSubscriberEmailNotificationFooterText = types.BoolValue(val)
    }
    if val, ok := dataMap["enableEmailSubscribers"].(bool); ok {
        data.EnableEmailSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableEmbeddedOverallStatus"].(bool); ok {
        data.EnableEmbeddedOverallStatus = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMagicLinkLogin"].(bool); ok {
        data.EnableMagicLinkLogin = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMasterPassword"].(bool); ok {
        data.EnableMasterPassword = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMcpServer"].(bool); ok {
        data.EnableMcpServer = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMicrosoftTeamsSubscribers"].(bool); ok {
        data.EnableMicrosoftTeamsSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSearchEngineIndexing"].(bool); ok {
        data.EnableSearchEngineIndexing = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSlackSubscribers"].(bool); ok {
        data.EnableSlackSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSmsSubscribers"].(bool); ok {
        data.EnableSmsSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableWebhookSubscribers"].(bool); ok {
        data.EnableWebhookSubscribers = types.BoolValue(val)
    }
    if obj, ok := dataMap["enabledLanguages"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EnabledLanguages = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.EnabledLanguages = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.EnabledLanguages = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["enabledLanguages"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.EnabledLanguages = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["enabledLanguages"].(string); ok {
        data.EnabledLanguages = NewJSONSubsetValue(val)
    } else {
        data.EnabledLanguages = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["faviconFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FaviconFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FaviconFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FaviconFileId = types.StringValue(string(jsonBytes))
            } else {
                data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FaviconFileId = types.StringValue(string(jsonBytes))
            } else {
                data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FaviconFileId = types.StringValue(string(jsonBytes))
        } else {
            data.FaviconFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["faviconFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FaviconFileId = types.StringValue(string(jsonBytes))
        } else {
            data.FaviconFileId = types.StringNull()
        }
    } else if val, ok := dataMap["faviconFileId"].(string); ok {
        data.FaviconFileId = types.StringValue(val)
    } else {
        data.FaviconFileId = types.StringNull()
    }
    if obj, ok := dataMap["footerHTML"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FooterHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FooterHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FooterHtml = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FooterHtml = types.StringValue(string(jsonBytes))
            } else {
                data.FooterHtml = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FooterHtml = types.StringValue(string(jsonBytes))
            } else {
                data.FooterHtml = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FooterHtml = types.StringValue(string(jsonBytes))
        } else {
            data.FooterHtml = types.StringNull()
        }
    } else if arr, ok := dataMap["footerHTML"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FooterHtml = types.StringValue(string(jsonBytes))
        } else {
            data.FooterHtml = types.StringNull()
        }
    } else if val, ok := dataMap["footerHTML"].(string); ok {
        data.FooterHtml = types.StringValue(val)
    } else {
        data.FooterHtml = types.StringNull()
    }
    if val, ok := dataMap["forms"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.Forms = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.Forms = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if val, ok := dataMap["groupIncidentsByEpisode"].(bool); ok {
        data.GroupIncidentsByEpisode = types.BoolValue(val)
    }
    if obj, ok := dataMap["headerHTML"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HeaderHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.HeaderHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.HeaderHtml = types.StringValue(string(jsonBytes))
            } else {
                data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.HeaderHtml = types.StringValue(string(jsonBytes))
            } else {
                data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.HeaderHtml = types.StringValue(string(jsonBytes))
        } else {
            data.HeaderHtml = types.StringNull()
        }
    } else if arr, ok := dataMap["headerHTML"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.HeaderHtml = types.StringValue(string(jsonBytes))
        } else {
            data.HeaderHtml = types.StringNull()
        }
    } else if val, ok := dataMap["headerHTML"].(string); ok {
        data.HeaderHtml = types.StringValue(val)
    } else {
        data.HeaderHtml = types.StringNull()
    }
    if val, ok := dataMap["hidePoweredByOneUptimeBranding"].(bool); ok {
        data.HidePoweredByOneUptimeBranding = types.BoolValue(val)
    }
    if obj, ok := dataMap["ipWhitelist"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IpWhitelist = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IpWhitelist = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IpWhitelist = types.StringValue(string(jsonBytes))
            } else {
                data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IpWhitelist = types.StringValue(string(jsonBytes))
            } else {
                data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IpWhitelist = types.StringValue(string(jsonBytes))
        } else {
            data.IpWhitelist = types.StringNull()
        }
    } else if arr, ok := dataMap["ipWhitelist"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IpWhitelist = types.StringValue(string(jsonBytes))
        } else {
            data.IpWhitelist = types.StringNull()
        }
    } else if val, ok := dataMap["ipWhitelist"].(string); ok {
        data.IpWhitelist = types.StringValue(val)
    } else {
        data.IpWhitelist = types.StringNull()
    }
    if val, ok := dataMap["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    }
    if val, ok := dataMap["isPublicStatusPage"].(bool); ok {
        data.IsPublicStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["isReportEnabled"].(bool); ok {
        data.IsReportEnabled = types.BoolValue(val)
    }
    if val, ok := dataMap["labels"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.Labels = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.Labels = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if val, ok := dataMap["limitSubscribersToPrivateUsers"].(bool); ok {
        data.LimitSubscribersToPrivateUsers = types.BoolValue(val)
    }
    if obj, ok := dataMap["logoAltText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LogoAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LogoAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LogoAltText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LogoAltText = types.StringValue(string(jsonBytes))
            } else {
                data.LogoAltText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LogoAltText = types.StringValue(string(jsonBytes))
            } else {
                data.LogoAltText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LogoAltText = types.StringValue(string(jsonBytes))
        } else {
            data.LogoAltText = types.StringNull()
        }
    } else if arr, ok := dataMap["logoAltText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LogoAltText = types.StringValue(string(jsonBytes))
        } else {
            data.LogoAltText = types.StringNull()
        }
    } else if val, ok := dataMap["logoAltText"].(string); ok {
        data.LogoAltText = types.StringValue(val)
    } else {
        data.LogoAltText = types.StringNull()
    }
    if obj, ok := dataMap["logoFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LogoFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.LogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.LogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.LogoFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["logoFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.LogoFileId = types.StringNull()
        }
    } else if val, ok := dataMap["logoFileId"].(string); ok {
        data.LogoFileId = types.StringValue(val)
    } else {
        data.LogoFileId = types.StringNull()
    }
    if obj, ok := dataMap["masterPassword"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MasterPassword = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.MasterPassword = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.MasterPassword = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.MasterPassword = types.StringValue(string(jsonBytes))
            } else {
                data.MasterPassword = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.MasterPassword = types.StringValue(string(jsonBytes))
            } else {
                data.MasterPassword = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.MasterPassword = types.StringValue(string(jsonBytes))
        } else {
            data.MasterPassword = types.StringNull()
        }
    } else if arr, ok := dataMap["masterPassword"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.MasterPassword = types.StringValue(string(jsonBytes))
        } else {
            data.MasterPassword = types.StringNull()
        }
    } else if val, ok := dataMap["masterPassword"].(string); ok {
        data.MasterPassword = types.StringValue(val)
    } else {
        data.MasterPassword = types.StringNull()
    }
    if obj, ok := dataMap["name"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Name = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Name = types.StringValue(string(jsonBytes))
            } else {
                data.Name = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Name = types.StringValue(string(jsonBytes))
            } else {
                data.Name = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if arr, ok := dataMap["name"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if val, ok := dataMap["name"].(string); ok {
        data.Name = types.StringValue(val)
    } else {
        data.Name = types.StringNull()
    }
    if val, ok := dataMap["onlyShowScopedIncidents"].(bool); ok {
        data.OnlyShowScopedIncidents = types.BoolValue(val)
    }
    if obj, ok := dataMap["overallUptimePercentPrecision"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OverallUptimePercentPrecision = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OverallUptimePercentPrecision = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
            } else {
                data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
            } else {
                data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
        } else {
            data.OverallUptimePercentPrecision = types.StringNull()
        }
    } else if arr, ok := dataMap["overallUptimePercentPrecision"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
        } else {
            data.OverallUptimePercentPrecision = types.StringNull()
        }
    } else if val, ok := dataMap["overallUptimePercentPrecision"].(string); ok {
        data.OverallUptimePercentPrecision = types.StringValue(val)
    } else {
        data.OverallUptimePercentPrecision = types.StringNull()
    }
    if obj, ok := dataMap["overviewPageDescription"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OverviewPageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OverviewPageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OverviewPageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OverviewPageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OverviewPageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.OverviewPageDescription = types.StringNull()
        }
    } else if arr, ok := dataMap["overviewPageDescription"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OverviewPageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.OverviewPageDescription = types.StringNull()
        }
    } else if val, ok := dataMap["overviewPageDescription"].(string); ok {
        data.OverviewPageDescription = types.StringValue(val)
    } else {
        data.OverviewPageDescription = types.StringNull()
    }
    if obj, ok := dataMap["pageDescription"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PageDescription = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.PageDescription = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.PageDescription = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.PageDescription = types.StringNull()
        }
    } else if arr, ok := dataMap["pageDescription"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.PageDescription = types.StringNull()
        }
    } else if val, ok := dataMap["pageDescription"].(string); ok {
        data.PageDescription = types.StringValue(val)
    } else {
        data.PageDescription = types.StringNull()
    }
    if obj, ok := dataMap["pageTitle"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageTitle = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PageTitle = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PageTitle = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PageTitle = types.StringValue(string(jsonBytes))
            } else {
                data.PageTitle = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PageTitle = types.StringValue(string(jsonBytes))
            } else {
                data.PageTitle = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PageTitle = types.StringValue(string(jsonBytes))
        } else {
            data.PageTitle = types.StringNull()
        }
    } else if arr, ok := dataMap["pageTitle"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PageTitle = types.StringValue(string(jsonBytes))
        } else {
            data.PageTitle = types.StringNull()
        }
    } else if val, ok := dataMap["pageTitle"].(string); ok {
        data.PageTitle = types.StringValue(val)
    } else {
        data.PageTitle = types.StringNull()
    }
    data.PrivateUserSessionLengthInHours = NumberFromAPI(data.PrivateUserSessionLengthInHours, dataMap["privateUserSessionLengthInHours"])
    if obj, ok := dataMap["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := dataMap["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.ReportDataInDays = NumberFromAPI(data.ReportDataInDays, dataMap["reportDataInDays"])
    if obj, ok := dataMap["reportPeriodType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportPeriodType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportPeriodType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportPeriodType = types.StringValue(string(jsonBytes))
            } else {
                data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportPeriodType = types.StringValue(string(jsonBytes))
            } else {
                data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportPeriodType = types.StringValue(string(jsonBytes))
        } else {
            data.ReportPeriodType = types.StringNull()
        }
    } else if arr, ok := dataMap["reportPeriodType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportPeriodType = types.StringValue(string(jsonBytes))
        } else {
            data.ReportPeriodType = types.StringNull()
        }
    } else if val, ok := dataMap["reportPeriodType"].(string); ok {
        data.ReportPeriodType = types.StringValue(val)
    } else {
        data.ReportPeriodType = types.StringNull()
    }
    if obj, ok := dataMap["reportRecurringInterval"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportRecurringInterval = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportRecurringInterval = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ReportRecurringInterval = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["reportRecurringInterval"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ReportRecurringInterval = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["reportRecurringInterval"].(string); ok {
        data.ReportRecurringInterval = NewJSONSubsetValue(val)
    } else {
        data.ReportRecurringInterval = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["reportStartDateTime"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.ReportStartDateTime = NewRFC3339Value(val)
        } else {
            data.ReportStartDateTime = NewRFC3339Null()
        }
    } else if val, ok := dataMap["reportStartDateTime"].(string); ok && val != "" {
        data.ReportStartDateTime = NewRFC3339Value(val)
    } else {
        data.ReportStartDateTime = NewRFC3339Null()
    }
    if obj, ok := dataMap["reportTimezone"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ReportTimezone = types.StringNull()
        }
    } else if arr, ok := dataMap["reportTimezone"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ReportTimezone = types.StringNull()
        }
    } else if val, ok := dataMap["reportTimezone"].(string); ok {
        data.ReportTimezone = types.StringValue(val)
    } else {
        data.ReportTimezone = types.StringNull()
    }
    if val, ok := dataMap["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    }
    if val, ok := dataMap["sendReportsToNewSubscribers"].(bool); ok {
        data.SendReportsToNewSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["sendSubscriberNotifications"].(bool); ok {
        data.SendSubscriberNotifications = types.BoolValue(val)
    }
    if obj, ok := dataMap["serviceHours"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHours = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHours = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ServiceHours = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["serviceHours"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ServiceHours = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["serviceHours"].(string); ok {
        data.ServiceHours = NewJSONSubsetValue(val)
    } else {
        data.ServiceHours = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["serviceHoursHolidayCalendarId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if arr, ok := dataMap["serviceHoursHolidayCalendarId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if val, ok := dataMap["serviceHoursHolidayCalendarId"].(string); ok {
        data.ServiceHoursHolidayCalendarId = types.StringValue(val)
    } else {
        data.ServiceHoursHolidayCalendarId = types.StringNull()
    }
    if obj, ok := dataMap["serviceHoursTimezone"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if arr, ok := dataMap["serviceHoursTimezone"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if val, ok := dataMap["serviceHoursTimezone"].(string); ok {
        data.ServiceHoursTimezone = types.StringValue(val)
    } else {
        data.ServiceHoursTimezone = types.StringNull()
    }
    data.ShowAnnouncementHistoryInDays = NumberFromAPI(data.ShowAnnouncementHistoryInDays, dataMap["showAnnouncementHistoryInDays"])
    if val, ok := dataMap["showAnnouncementsOnStatusPage"].(bool); ok {
        data.ShowAnnouncementsOnStatusPage = types.BoolValue(val)
    }
    data.ShowEpisodeHistoryInDays = NumberFromAPI(data.ShowEpisodeHistoryInDays, dataMap["showEpisodeHistoryInDays"])
    if val, ok := dataMap["showEpisodeLabelsOnStatusPage"].(bool); ok {
        data.ShowEpisodeLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showEpisodesOnStatusPage"].(bool); ok {
        data.ShowEpisodesOnStatusPage = types.BoolValue(val)
    }
    data.ShowIncidentHistoryInDays = NumberFromAPI(data.ShowIncidentHistoryInDays, dataMap["showIncidentHistoryInDays"])
    if val, ok := dataMap["showIncidentLabelsOnStatusPage"].(bool); ok {
        data.ShowIncidentLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showIncidentsOnStatusPage"].(bool); ok {
        data.ShowIncidentsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showOverallUptimePercentOnStatusPage"].(bool); ok {
        data.ShowOverallUptimePercentOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showRelatedIncidentsOnEpisodes"].(bool); ok {
        data.ShowRelatedIncidentsOnEpisodes = types.BoolValue(val)
    }
    data.ShowScheduledEventHistoryInDays = NumberFromAPI(data.ShowScheduledEventHistoryInDays, dataMap["showScheduledEventHistoryInDays"])
    if val, ok := dataMap["showScheduledEventLabelsOnStatusPage"].(bool); ok {
        data.ShowScheduledEventLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showScheduledMaintenanceEventsOnStatusPage"].(bool); ok {
        data.ShowScheduledMaintenanceEventsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showSubscriberPageOnStatusPage"].(bool); ok {
        data.ShowSubscriberPageOnStatusPage = types.BoolValue(val)
    }
    data.ShowUptimeHistoryInDays = NumberFromAPI(data.ShowUptimeHistoryInDays, dataMap["showUptimeHistoryInDays"])
    if obj, ok := dataMap["smtpConfigId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SmtpConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SmtpConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SmtpConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SmtpConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SmtpConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.SmtpConfigId = types.StringNull()
        }
    } else if arr, ok := dataMap["smtpConfigId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SmtpConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.SmtpConfigId = types.StringNull()
        }
    } else if val, ok := dataMap["smtpConfigId"].(string); ok {
        data.SmtpConfigId = types.StringValue(val)
    } else {
        data.SmtpConfigId = types.StringNull()
    }
    if obj, ok := dataMap["subscriberEmailNotificationFooterText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SubscriberEmailNotificationFooterText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SubscriberEmailNotificationFooterText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
            } else {
                data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
            } else {
                data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
        } else {
            data.SubscriberEmailNotificationFooterText = types.StringNull()
        }
    } else if arr, ok := dataMap["subscriberEmailNotificationFooterText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
        } else {
            data.SubscriberEmailNotificationFooterText = types.StringNull()
        }
    } else if val, ok := dataMap["subscriberEmailNotificationFooterText"].(string); ok {
        data.SubscriberEmailNotificationFooterText = types.StringValue(val)
    } else {
        data.SubscriberEmailNotificationFooterText = types.StringNull()
    }
    if obj, ok := dataMap["subscriberTimezones"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SubscriberTimezones = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SubscriberTimezones = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SubscriberTimezones = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["subscriberTimezones"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SubscriberTimezones = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["subscriberTimezones"].(string); ok {
        data.SubscriberTimezones = NewJSONSubsetValue(val)
    } else {
        data.SubscriberTimezones = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["theme"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Theme = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Theme = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Theme = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Theme = types.StringValue(string(jsonBytes))
            } else {
                data.Theme = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Theme = types.StringValue(string(jsonBytes))
            } else {
                data.Theme = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Theme = types.StringValue(string(jsonBytes))
        } else {
            data.Theme = types.StringNull()
        }
    } else if arr, ok := dataMap["theme"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Theme = types.StringValue(string(jsonBytes))
        } else {
            data.Theme = types.StringNull()
        }
    } else if val, ok := dataMap["theme"].(string); ok {
        data.Theme = types.StringValue(val)
    } else {
        data.Theme = types.StringNull()
    }
    if obj, ok := dataMap["visualTheme"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.VisualTheme = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.VisualTheme = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.VisualTheme = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.VisualTheme = types.StringValue(string(jsonBytes))
            } else {
                data.VisualTheme = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.VisualTheme = types.StringValue(string(jsonBytes))
            } else {
                data.VisualTheme = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.VisualTheme = types.StringValue(string(jsonBytes))
        } else {
            data.VisualTheme = types.StringNull()
        }
    } else if arr, ok := dataMap["visualTheme"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.VisualTheme = types.StringValue(string(jsonBytes))
        } else {
            data.VisualTheme = types.StringNull()
        }
    } else if val, ok := dataMap["visualTheme"].(string); ok {
        data.VisualTheme = types.StringValue(val)
    } else {
        data.VisualTheme = types.StringNull()
    }
    if obj, ok := dataMap["archivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.ArchivedAt = NewRFC3339Value(val)
        } else {
            data.ArchivedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["archivedAt"].(string); ok && val != "" {
        data.ArchivedAt = NewRFC3339Value(val)
    } else {
        data.ArchivedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["archivedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ArchivedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ArchivedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["archivedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["archivedByUserId"].(string); ok {
        data.ArchivedByUserId = types.StringValue(val)
    } else {
        data.ArchivedByUserId = types.StringNull()
    }
    if obj, ok := dataMap["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.CreatedAt = NewRFC3339Value(val)
        } else {
            data.CreatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["createdAt"].(string); ok && val != "" {
        data.CreatedAt = NewRFC3339Value(val)
    } else {
        data.CreatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["createdByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["createdByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["createdByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByUserId"].(string); ok {
        data.CreatedByUserId = types.StringValue(val)
    } else {
        data.CreatedByUserId = types.StringNull()
    }
    if val, ok := dataMap["isOwnerNotifiedOfResourceCreation"].(bool); ok {
        data.IsOwnerNotifiedOfResourceCreation = types.BoolValue(val)
    }
    if obj, ok := dataMap["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.LastModifiedAt = NewRFC3339Value(val)
        } else {
            data.LastModifiedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["lastModifiedAt"].(string); ok && val != "" {
        data.LastModifiedAt = NewRFC3339Value(val)
    } else {
        data.LastModifiedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["lastModifiedByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if obj, ok := dataMap["slug"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Slug = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Slug = types.StringValue(string(jsonBytes))
            } else {
                data.Slug = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Slug = types.StringValue(string(jsonBytes))
            } else {
                data.Slug = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if arr, ok := dataMap["slug"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if val, ok := dataMap["slug"].(string); ok {
        data.Slug = types.StringValue(val)
    } else {
        data.Slug = types.StringNull()
    }
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    // The read response is authoritative, but never let it clobber the id we just received.
    data.Id = types.StringValue(createdId)

    // Unconfigured attributes keep their planned value; see keepPlannedValues.
    r.keepPlannedValues(&data, &plan, &config)

    // A list OneUptime adds to as well holds the entries the configuration declares (see entries.go).
    resp.Diagnostics.Append(r.heldEntriesAfterWrite(ctx, nil, &data, &plan, &config, true).Write(ctx, resp.Private)...)

    // Write logs using the tflog package
    tflog.Trace(ctx, "created a resource")


    // Nothing a create made was imported (see importsettle.go).
    resp.Diagnostics.Append(ForgetImportedFromServer(ctx, resp.Private)...)
    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // A text OneUptime keeps in another spelling stays as the configuration writes it (see spelling.go).
    resp.Diagnostics.Append(KeepSpellingAfterWrite(ctx, req.Plan, nil, &resp.State, nil, resp.Private)...)
}

func (r *StatusPageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    var data StatusPageResourceModel

    // Read Terraform prior state data into the model
    resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // The state before the read: the entries the configuration declared (see entries.go).
    prior := data

    // Create select parameter to get full object
    selectParam := map[string]interface{}{
        "allowSubscribersToChooseEventTypes": true,
        "allowSubscribersToChooseResources": true,
        "allowedSubscriberEmailDomains": true,
        "callSmsConfigId": true,
        "copyrightText": true,
        "coverImageAltText": true,
        "coverImageFileId": true,
        "customCSS": true,
        "customFields": true,
        "customJavaScript": true,
        "darkThemeLogoFileId": true,
        "defaultBarColor": true,
        "defaultLanguage": true,
        "description": true,
        "downtimeMonitorStatuses": true,
        "embeddedOverallStatusToken": true,
        "enableCustomSubscriberEmailNotificationFooterText": true,
        "enableEmailSubscribers": true,
        "enableEmbeddedOverallStatus": true,
        "enableMagicLinkLogin": true,
        "enableMasterPassword": true,
        "enableMcpServer": true,
        "enableMicrosoftTeamsSubscribers": true,
        "enableSearchEngineIndexing": true,
        "enableSlackSubscribers": true,
        "enableSmsSubscribers": true,
        "enableWebhookSubscribers": true,
        "enabledLanguages": true,
        "faviconFileId": true,
        "footerHTML": true,
        "forms": true,
        "groupIncidentsByEpisode": true,
        "headerHTML": true,
        "hidePoweredByOneUptimeBranding": true,
        "ipWhitelist": true,
        "isArchived": true,
        "isPublicStatusPage": true,
        "isReportEnabled": true,
        "labels": true,
        "limitSubscribersToPrivateUsers": true,
        "logoAltText": true,
        "logoFileId": true,
        "masterPassword": true,
        "name": true,
        "onlyShowScopedIncidents": true,
        "overallUptimePercentPrecision": true,
        "overviewPageDescription": true,
        "pageDescription": true,
        "pageTitle": true,
        "privateUserSessionLengthInHours": true,
        "projectId": true,
        "reportDataInDays": true,
        "reportPeriodType": true,
        "reportRecurringInterval": true,
        "reportStartDateTime": true,
        "reportTimezone": true,
        "requireSsoForLogin": true,
        "sendReportsToNewSubscribers": true,
        "sendSubscriberNotifications": true,
        "serviceHours": true,
        "serviceHoursHolidayCalendarId": true,
        "serviceHoursTimezone": true,
        "showAnnouncementHistoryInDays": true,
        "showAnnouncementsOnStatusPage": true,
        "showEpisodeHistoryInDays": true,
        "showEpisodeLabelsOnStatusPage": true,
        "showEpisodesOnStatusPage": true,
        "showIncidentHistoryInDays": true,
        "showIncidentLabelsOnStatusPage": true,
        "showIncidentsOnStatusPage": true,
        "showOverallUptimePercentOnStatusPage": true,
        "showRelatedIncidentsOnEpisodes": true,
        "showScheduledEventHistoryInDays": true,
        "showScheduledEventLabelsOnStatusPage": true,
        "showScheduledMaintenanceEventsOnStatusPage": true,
        "showSubscriberPageOnStatusPage": true,
        "showUptimeHistoryInDays": true,
        "smtpConfigId": true,
        "subscriberEmailNotificationFooterText": true,
        "subscriberTimezones": true,
        "theme": true,
        "visualTheme": true,
        "archivedAt": true,
        "archivedByUserId": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "isOwnerNotifiedOfResourceCreation": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "slug": true,
        "_id": true,
    }

    // Make API call with select parameter
    httpResp, err := r.client.PostWithSelect(ctx, "/status-page/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read status_page, got error: %s", err))
        return
    }

    if httpResp.StatusCode == http.StatusNotFound {
        resp.State.RemoveResource(ctx)
        return
    }

    var statusPageResponse map[string]interface{}
    err = r.client.ParseResponse(httpResp, &statusPageResponse)
    if err != nil {
        resp.Diagnostics.AddError("Parse Error", fmt.Sprintf("Unable to parse status_page response, got error: %s", err))
        return
    }

    // Update the model with response data
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := statusPageResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = statusPageResponse
    }

    if val, ok := dataMap["allowSubscribersToChooseEventTypes"].(bool); ok {
        data.AllowSubscribersToChooseEventTypes = types.BoolValue(val)
    }
    if val, ok := dataMap["allowSubscribersToChooseResources"].(bool); ok {
        data.AllowSubscribersToChooseResources = types.BoolValue(val)
    }
    if obj, ok := dataMap["allowedSubscriberEmailDomains"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AllowedSubscriberEmailDomains = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AllowedSubscriberEmailDomains = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
            } else {
                data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
            } else {
                data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
        } else {
            data.AllowedSubscriberEmailDomains = types.StringNull()
        }
    } else if arr, ok := dataMap["allowedSubscriberEmailDomains"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
        } else {
            data.AllowedSubscriberEmailDomains = types.StringNull()
        }
    } else if val, ok := dataMap["allowedSubscriberEmailDomains"].(string); ok {
        data.AllowedSubscriberEmailDomains = types.StringValue(val)
    } else {
        data.AllowedSubscriberEmailDomains = types.StringNull()
    }
    if obj, ok := dataMap["callSmsConfigId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallSmsConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallSmsConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CallSmsConfigId = types.StringNull()
        }
    } else if arr, ok := dataMap["callSmsConfigId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CallSmsConfigId = types.StringNull()
        }
    } else if val, ok := dataMap["callSmsConfigId"].(string); ok {
        data.CallSmsConfigId = types.StringValue(val)
    } else {
        data.CallSmsConfigId = types.StringNull()
    }
    if obj, ok := dataMap["copyrightText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CopyrightText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CopyrightText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CopyrightText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CopyrightText = types.StringValue(string(jsonBytes))
            } else {
                data.CopyrightText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CopyrightText = types.StringValue(string(jsonBytes))
            } else {
                data.CopyrightText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CopyrightText = types.StringValue(string(jsonBytes))
        } else {
            data.CopyrightText = types.StringNull()
        }
    } else if arr, ok := dataMap["copyrightText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CopyrightText = types.StringValue(string(jsonBytes))
        } else {
            data.CopyrightText = types.StringNull()
        }
    } else if val, ok := dataMap["copyrightText"].(string); ok {
        data.CopyrightText = types.StringValue(val)
    } else {
        data.CopyrightText = types.StringNull()
    }
    if obj, ok := dataMap["coverImageAltText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CoverImageAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CoverImageAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CoverImageAltText = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CoverImageAltText = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CoverImageAltText = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageAltText = types.StringNull()
        }
    } else if arr, ok := dataMap["coverImageAltText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CoverImageAltText = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageAltText = types.StringNull()
        }
    } else if val, ok := dataMap["coverImageAltText"].(string); ok {
        data.CoverImageAltText = types.StringValue(val)
    } else {
        data.CoverImageAltText = types.StringNull()
    }
    if obj, ok := dataMap["coverImageFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CoverImageFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CoverImageFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CoverImageFileId = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CoverImageFileId = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CoverImageFileId = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["coverImageFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CoverImageFileId = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageFileId = types.StringNull()
        }
    } else if val, ok := dataMap["coverImageFileId"].(string); ok {
        data.CoverImageFileId = types.StringValue(val)
    } else {
        data.CoverImageFileId = types.StringNull()
    }
    if obj, ok := dataMap["customCSS"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomCss = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomCss = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomCss = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomCss = types.StringValue(string(jsonBytes))
            } else {
                data.CustomCss = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomCss = types.StringValue(string(jsonBytes))
            } else {
                data.CustomCss = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomCss = types.StringValue(string(jsonBytes))
        } else {
            data.CustomCss = types.StringNull()
        }
    } else if arr, ok := dataMap["customCSS"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomCss = types.StringValue(string(jsonBytes))
        } else {
            data.CustomCss = types.StringNull()
        }
    } else if val, ok := dataMap["customCSS"].(string); ok {
        data.CustomCss = types.StringValue(val)
    } else {
        data.CustomCss = types.StringNull()
    }
    if obj, ok := dataMap["customFields"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomFields = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomFields = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.CustomFields = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["customFields"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.CustomFields = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["customFields"].(string); ok {
        data.CustomFields = NewJSONSubsetValue(val)
    } else {
        data.CustomFields = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["customJavaScript"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomJavaScript = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomJavaScript = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomJavaScript = types.StringValue(string(jsonBytes))
            } else {
                data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomJavaScript = types.StringValue(string(jsonBytes))
            } else {
                data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomJavaScript = types.StringValue(string(jsonBytes))
        } else {
            data.CustomJavaScript = types.StringNull()
        }
    } else if arr, ok := dataMap["customJavaScript"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomJavaScript = types.StringValue(string(jsonBytes))
        } else {
            data.CustomJavaScript = types.StringNull()
        }
    } else if val, ok := dataMap["customJavaScript"].(string); ok {
        data.CustomJavaScript = types.StringValue(val)
    } else {
        data.CustomJavaScript = types.StringNull()
    }
    if obj, ok := dataMap["darkThemeLogoFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DarkThemeLogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DarkThemeLogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.DarkThemeLogoFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["darkThemeLogoFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.DarkThemeLogoFileId = types.StringNull()
        }
    } else if val, ok := dataMap["darkThemeLogoFileId"].(string); ok {
        data.DarkThemeLogoFileId = types.StringValue(val)
    } else {
        data.DarkThemeLogoFileId = types.StringNull()
    }
    if obj, ok := dataMap["defaultBarColor"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultBarColor = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultBarColor = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultBarColor = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultBarColor"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultBarColor = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultBarColor"].(string); ok {
        data.DefaultBarColor = NewJSONSubsetValue(val)
    } else {
        data.DefaultBarColor = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultLanguage"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultLanguage = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultLanguage = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultLanguage = types.StringNull()
        }
    } else if arr, ok := dataMap["defaultLanguage"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultLanguage = types.StringNull()
        }
    } else if val, ok := dataMap["defaultLanguage"].(string); ok {
        data.DefaultLanguage = types.StringValue(val)
    } else {
        data.DefaultLanguage = types.StringNull()
    }
    if obj, ok := dataMap["description"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Description = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Description = types.StringValue(string(jsonBytes))
            } else {
                data.Description = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Description = types.StringValue(string(jsonBytes))
            } else {
                data.Description = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if arr, ok := dataMap["description"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if val, ok := dataMap["description"].(string); ok {
        data.Description = types.StringValue(val)
    } else {
        data.Description = types.StringNull()
    }
    if val, ok := dataMap["downtimeMonitorStatuses"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if obj, ok := dataMap["embeddedOverallStatusToken"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EmbeddedOverallStatusToken = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.EmbeddedOverallStatusToken = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
            } else {
                data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
            } else {
                data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
        } else {
            data.EmbeddedOverallStatusToken = types.StringNull()
        }
    } else if arr, ok := dataMap["embeddedOverallStatusToken"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
        } else {
            data.EmbeddedOverallStatusToken = types.StringNull()
        }
    } else if val, ok := dataMap["embeddedOverallStatusToken"].(string); ok {
        data.EmbeddedOverallStatusToken = types.StringValue(val)
    } else {
        data.EmbeddedOverallStatusToken = types.StringNull()
    }
    if val, ok := dataMap["enableCustomSubscriberEmailNotificationFooterText"].(bool); ok {
        data.EnableCustomSubscriberEmailNotificationFooterText = types.BoolValue(val)
    }
    if val, ok := dataMap["enableEmailSubscribers"].(bool); ok {
        data.EnableEmailSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableEmbeddedOverallStatus"].(bool); ok {
        data.EnableEmbeddedOverallStatus = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMagicLinkLogin"].(bool); ok {
        data.EnableMagicLinkLogin = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMasterPassword"].(bool); ok {
        data.EnableMasterPassword = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMcpServer"].(bool); ok {
        data.EnableMcpServer = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMicrosoftTeamsSubscribers"].(bool); ok {
        data.EnableMicrosoftTeamsSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSearchEngineIndexing"].(bool); ok {
        data.EnableSearchEngineIndexing = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSlackSubscribers"].(bool); ok {
        data.EnableSlackSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSmsSubscribers"].(bool); ok {
        data.EnableSmsSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableWebhookSubscribers"].(bool); ok {
        data.EnableWebhookSubscribers = types.BoolValue(val)
    }
    if obj, ok := dataMap["enabledLanguages"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EnabledLanguages = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.EnabledLanguages = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.EnabledLanguages = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["enabledLanguages"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.EnabledLanguages = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["enabledLanguages"].(string); ok {
        data.EnabledLanguages = NewJSONSubsetValue(val)
    } else {
        data.EnabledLanguages = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["faviconFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FaviconFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FaviconFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FaviconFileId = types.StringValue(string(jsonBytes))
            } else {
                data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FaviconFileId = types.StringValue(string(jsonBytes))
            } else {
                data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FaviconFileId = types.StringValue(string(jsonBytes))
        } else {
            data.FaviconFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["faviconFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FaviconFileId = types.StringValue(string(jsonBytes))
        } else {
            data.FaviconFileId = types.StringNull()
        }
    } else if val, ok := dataMap["faviconFileId"].(string); ok {
        data.FaviconFileId = types.StringValue(val)
    } else {
        data.FaviconFileId = types.StringNull()
    }
    if obj, ok := dataMap["footerHTML"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FooterHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FooterHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FooterHtml = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FooterHtml = types.StringValue(string(jsonBytes))
            } else {
                data.FooterHtml = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FooterHtml = types.StringValue(string(jsonBytes))
            } else {
                data.FooterHtml = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FooterHtml = types.StringValue(string(jsonBytes))
        } else {
            data.FooterHtml = types.StringNull()
        }
    } else if arr, ok := dataMap["footerHTML"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FooterHtml = types.StringValue(string(jsonBytes))
        } else {
            data.FooterHtml = types.StringNull()
        }
    } else if val, ok := dataMap["footerHTML"].(string); ok {
        data.FooterHtml = types.StringValue(val)
    } else {
        data.FooterHtml = types.StringNull()
    }
    if val, ok := dataMap["forms"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.Forms = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.Forms = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if val, ok := dataMap["groupIncidentsByEpisode"].(bool); ok {
        data.GroupIncidentsByEpisode = types.BoolValue(val)
    }
    if obj, ok := dataMap["headerHTML"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HeaderHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.HeaderHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.HeaderHtml = types.StringValue(string(jsonBytes))
            } else {
                data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.HeaderHtml = types.StringValue(string(jsonBytes))
            } else {
                data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.HeaderHtml = types.StringValue(string(jsonBytes))
        } else {
            data.HeaderHtml = types.StringNull()
        }
    } else if arr, ok := dataMap["headerHTML"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.HeaderHtml = types.StringValue(string(jsonBytes))
        } else {
            data.HeaderHtml = types.StringNull()
        }
    } else if val, ok := dataMap["headerHTML"].(string); ok {
        data.HeaderHtml = types.StringValue(val)
    } else {
        data.HeaderHtml = types.StringNull()
    }
    if val, ok := dataMap["hidePoweredByOneUptimeBranding"].(bool); ok {
        data.HidePoweredByOneUptimeBranding = types.BoolValue(val)
    }
    if obj, ok := dataMap["ipWhitelist"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IpWhitelist = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IpWhitelist = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IpWhitelist = types.StringValue(string(jsonBytes))
            } else {
                data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IpWhitelist = types.StringValue(string(jsonBytes))
            } else {
                data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IpWhitelist = types.StringValue(string(jsonBytes))
        } else {
            data.IpWhitelist = types.StringNull()
        }
    } else if arr, ok := dataMap["ipWhitelist"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IpWhitelist = types.StringValue(string(jsonBytes))
        } else {
            data.IpWhitelist = types.StringNull()
        }
    } else if val, ok := dataMap["ipWhitelist"].(string); ok {
        data.IpWhitelist = types.StringValue(val)
    } else {
        data.IpWhitelist = types.StringNull()
    }
    if val, ok := dataMap["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    }
    if val, ok := dataMap["isPublicStatusPage"].(bool); ok {
        data.IsPublicStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["isReportEnabled"].(bool); ok {
        data.IsReportEnabled = types.BoolValue(val)
    }
    if val, ok := dataMap["labels"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.Labels = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.Labels = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if val, ok := dataMap["limitSubscribersToPrivateUsers"].(bool); ok {
        data.LimitSubscribersToPrivateUsers = types.BoolValue(val)
    }
    if obj, ok := dataMap["logoAltText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LogoAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LogoAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LogoAltText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LogoAltText = types.StringValue(string(jsonBytes))
            } else {
                data.LogoAltText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LogoAltText = types.StringValue(string(jsonBytes))
            } else {
                data.LogoAltText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LogoAltText = types.StringValue(string(jsonBytes))
        } else {
            data.LogoAltText = types.StringNull()
        }
    } else if arr, ok := dataMap["logoAltText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LogoAltText = types.StringValue(string(jsonBytes))
        } else {
            data.LogoAltText = types.StringNull()
        }
    } else if val, ok := dataMap["logoAltText"].(string); ok {
        data.LogoAltText = types.StringValue(val)
    } else {
        data.LogoAltText = types.StringNull()
    }
    if obj, ok := dataMap["logoFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LogoFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.LogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.LogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.LogoFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["logoFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.LogoFileId = types.StringNull()
        }
    } else if val, ok := dataMap["logoFileId"].(string); ok {
        data.LogoFileId = types.StringValue(val)
    } else {
        data.LogoFileId = types.StringNull()
    }
    if obj, ok := dataMap["masterPassword"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MasterPassword = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.MasterPassword = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.MasterPassword = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.MasterPassword = types.StringValue(string(jsonBytes))
            } else {
                data.MasterPassword = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.MasterPassword = types.StringValue(string(jsonBytes))
            } else {
                data.MasterPassword = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.MasterPassword = types.StringValue(string(jsonBytes))
        } else {
            data.MasterPassword = types.StringNull()
        }
    } else if arr, ok := dataMap["masterPassword"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.MasterPassword = types.StringValue(string(jsonBytes))
        } else {
            data.MasterPassword = types.StringNull()
        }
    } else if val, ok := dataMap["masterPassword"].(string); ok {
        data.MasterPassword = types.StringValue(val)
    } else {
        data.MasterPassword = types.StringNull()
    }
    if obj, ok := dataMap["name"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Name = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Name = types.StringValue(string(jsonBytes))
            } else {
                data.Name = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Name = types.StringValue(string(jsonBytes))
            } else {
                data.Name = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if arr, ok := dataMap["name"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if val, ok := dataMap["name"].(string); ok {
        data.Name = types.StringValue(val)
    } else {
        data.Name = types.StringNull()
    }
    if val, ok := dataMap["onlyShowScopedIncidents"].(bool); ok {
        data.OnlyShowScopedIncidents = types.BoolValue(val)
    }
    if obj, ok := dataMap["overallUptimePercentPrecision"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OverallUptimePercentPrecision = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OverallUptimePercentPrecision = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
            } else {
                data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
            } else {
                data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
        } else {
            data.OverallUptimePercentPrecision = types.StringNull()
        }
    } else if arr, ok := dataMap["overallUptimePercentPrecision"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
        } else {
            data.OverallUptimePercentPrecision = types.StringNull()
        }
    } else if val, ok := dataMap["overallUptimePercentPrecision"].(string); ok {
        data.OverallUptimePercentPrecision = types.StringValue(val)
    } else {
        data.OverallUptimePercentPrecision = types.StringNull()
    }
    if obj, ok := dataMap["overviewPageDescription"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OverviewPageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OverviewPageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OverviewPageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OverviewPageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OverviewPageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.OverviewPageDescription = types.StringNull()
        }
    } else if arr, ok := dataMap["overviewPageDescription"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OverviewPageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.OverviewPageDescription = types.StringNull()
        }
    } else if val, ok := dataMap["overviewPageDescription"].(string); ok {
        data.OverviewPageDescription = types.StringValue(val)
    } else {
        data.OverviewPageDescription = types.StringNull()
    }
    if obj, ok := dataMap["pageDescription"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PageDescription = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.PageDescription = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.PageDescription = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.PageDescription = types.StringNull()
        }
    } else if arr, ok := dataMap["pageDescription"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.PageDescription = types.StringNull()
        }
    } else if val, ok := dataMap["pageDescription"].(string); ok {
        data.PageDescription = types.StringValue(val)
    } else {
        data.PageDescription = types.StringNull()
    }
    if obj, ok := dataMap["pageTitle"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageTitle = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PageTitle = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PageTitle = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PageTitle = types.StringValue(string(jsonBytes))
            } else {
                data.PageTitle = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PageTitle = types.StringValue(string(jsonBytes))
            } else {
                data.PageTitle = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PageTitle = types.StringValue(string(jsonBytes))
        } else {
            data.PageTitle = types.StringNull()
        }
    } else if arr, ok := dataMap["pageTitle"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PageTitle = types.StringValue(string(jsonBytes))
        } else {
            data.PageTitle = types.StringNull()
        }
    } else if val, ok := dataMap["pageTitle"].(string); ok {
        data.PageTitle = types.StringValue(val)
    } else {
        data.PageTitle = types.StringNull()
    }
    data.PrivateUserSessionLengthInHours = NumberFromAPI(data.PrivateUserSessionLengthInHours, dataMap["privateUserSessionLengthInHours"])
    if obj, ok := dataMap["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := dataMap["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.ReportDataInDays = NumberFromAPI(data.ReportDataInDays, dataMap["reportDataInDays"])
    if obj, ok := dataMap["reportPeriodType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportPeriodType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportPeriodType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportPeriodType = types.StringValue(string(jsonBytes))
            } else {
                data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportPeriodType = types.StringValue(string(jsonBytes))
            } else {
                data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportPeriodType = types.StringValue(string(jsonBytes))
        } else {
            data.ReportPeriodType = types.StringNull()
        }
    } else if arr, ok := dataMap["reportPeriodType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportPeriodType = types.StringValue(string(jsonBytes))
        } else {
            data.ReportPeriodType = types.StringNull()
        }
    } else if val, ok := dataMap["reportPeriodType"].(string); ok {
        data.ReportPeriodType = types.StringValue(val)
    } else {
        data.ReportPeriodType = types.StringNull()
    }
    if obj, ok := dataMap["reportRecurringInterval"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportRecurringInterval = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportRecurringInterval = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ReportRecurringInterval = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["reportRecurringInterval"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ReportRecurringInterval = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["reportRecurringInterval"].(string); ok {
        data.ReportRecurringInterval = NewJSONSubsetValue(val)
    } else {
        data.ReportRecurringInterval = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["reportStartDateTime"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.ReportStartDateTime = NewRFC3339Value(val)
        } else {
            data.ReportStartDateTime = NewRFC3339Null()
        }
    } else if val, ok := dataMap["reportStartDateTime"].(string); ok && val != "" {
        data.ReportStartDateTime = NewRFC3339Value(val)
    } else {
        data.ReportStartDateTime = NewRFC3339Null()
    }
    if obj, ok := dataMap["reportTimezone"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ReportTimezone = types.StringNull()
        }
    } else if arr, ok := dataMap["reportTimezone"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ReportTimezone = types.StringNull()
        }
    } else if val, ok := dataMap["reportTimezone"].(string); ok {
        data.ReportTimezone = types.StringValue(val)
    } else {
        data.ReportTimezone = types.StringNull()
    }
    if val, ok := dataMap["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    }
    if val, ok := dataMap["sendReportsToNewSubscribers"].(bool); ok {
        data.SendReportsToNewSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["sendSubscriberNotifications"].(bool); ok {
        data.SendSubscriberNotifications = types.BoolValue(val)
    }
    if obj, ok := dataMap["serviceHours"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHours = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHours = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ServiceHours = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["serviceHours"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ServiceHours = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["serviceHours"].(string); ok {
        data.ServiceHours = NewJSONSubsetValue(val)
    } else {
        data.ServiceHours = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["serviceHoursHolidayCalendarId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if arr, ok := dataMap["serviceHoursHolidayCalendarId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if val, ok := dataMap["serviceHoursHolidayCalendarId"].(string); ok {
        data.ServiceHoursHolidayCalendarId = types.StringValue(val)
    } else {
        data.ServiceHoursHolidayCalendarId = types.StringNull()
    }
    if obj, ok := dataMap["serviceHoursTimezone"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if arr, ok := dataMap["serviceHoursTimezone"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if val, ok := dataMap["serviceHoursTimezone"].(string); ok {
        data.ServiceHoursTimezone = types.StringValue(val)
    } else {
        data.ServiceHoursTimezone = types.StringNull()
    }
    data.ShowAnnouncementHistoryInDays = NumberFromAPI(data.ShowAnnouncementHistoryInDays, dataMap["showAnnouncementHistoryInDays"])
    if val, ok := dataMap["showAnnouncementsOnStatusPage"].(bool); ok {
        data.ShowAnnouncementsOnStatusPage = types.BoolValue(val)
    }
    data.ShowEpisodeHistoryInDays = NumberFromAPI(data.ShowEpisodeHistoryInDays, dataMap["showEpisodeHistoryInDays"])
    if val, ok := dataMap["showEpisodeLabelsOnStatusPage"].(bool); ok {
        data.ShowEpisodeLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showEpisodesOnStatusPage"].(bool); ok {
        data.ShowEpisodesOnStatusPage = types.BoolValue(val)
    }
    data.ShowIncidentHistoryInDays = NumberFromAPI(data.ShowIncidentHistoryInDays, dataMap["showIncidentHistoryInDays"])
    if val, ok := dataMap["showIncidentLabelsOnStatusPage"].(bool); ok {
        data.ShowIncidentLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showIncidentsOnStatusPage"].(bool); ok {
        data.ShowIncidentsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showOverallUptimePercentOnStatusPage"].(bool); ok {
        data.ShowOverallUptimePercentOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showRelatedIncidentsOnEpisodes"].(bool); ok {
        data.ShowRelatedIncidentsOnEpisodes = types.BoolValue(val)
    }
    data.ShowScheduledEventHistoryInDays = NumberFromAPI(data.ShowScheduledEventHistoryInDays, dataMap["showScheduledEventHistoryInDays"])
    if val, ok := dataMap["showScheduledEventLabelsOnStatusPage"].(bool); ok {
        data.ShowScheduledEventLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showScheduledMaintenanceEventsOnStatusPage"].(bool); ok {
        data.ShowScheduledMaintenanceEventsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showSubscriberPageOnStatusPage"].(bool); ok {
        data.ShowSubscriberPageOnStatusPage = types.BoolValue(val)
    }
    data.ShowUptimeHistoryInDays = NumberFromAPI(data.ShowUptimeHistoryInDays, dataMap["showUptimeHistoryInDays"])
    if obj, ok := dataMap["smtpConfigId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SmtpConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SmtpConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SmtpConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SmtpConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SmtpConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.SmtpConfigId = types.StringNull()
        }
    } else if arr, ok := dataMap["smtpConfigId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SmtpConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.SmtpConfigId = types.StringNull()
        }
    } else if val, ok := dataMap["smtpConfigId"].(string); ok {
        data.SmtpConfigId = types.StringValue(val)
    } else {
        data.SmtpConfigId = types.StringNull()
    }
    if obj, ok := dataMap["subscriberEmailNotificationFooterText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SubscriberEmailNotificationFooterText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SubscriberEmailNotificationFooterText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
            } else {
                data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
            } else {
                data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
        } else {
            data.SubscriberEmailNotificationFooterText = types.StringNull()
        }
    } else if arr, ok := dataMap["subscriberEmailNotificationFooterText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
        } else {
            data.SubscriberEmailNotificationFooterText = types.StringNull()
        }
    } else if val, ok := dataMap["subscriberEmailNotificationFooterText"].(string); ok {
        data.SubscriberEmailNotificationFooterText = types.StringValue(val)
    } else {
        data.SubscriberEmailNotificationFooterText = types.StringNull()
    }
    if obj, ok := dataMap["subscriberTimezones"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SubscriberTimezones = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SubscriberTimezones = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SubscriberTimezones = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["subscriberTimezones"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SubscriberTimezones = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["subscriberTimezones"].(string); ok {
        data.SubscriberTimezones = NewJSONSubsetValue(val)
    } else {
        data.SubscriberTimezones = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["theme"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Theme = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Theme = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Theme = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Theme = types.StringValue(string(jsonBytes))
            } else {
                data.Theme = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Theme = types.StringValue(string(jsonBytes))
            } else {
                data.Theme = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Theme = types.StringValue(string(jsonBytes))
        } else {
            data.Theme = types.StringNull()
        }
    } else if arr, ok := dataMap["theme"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Theme = types.StringValue(string(jsonBytes))
        } else {
            data.Theme = types.StringNull()
        }
    } else if val, ok := dataMap["theme"].(string); ok {
        data.Theme = types.StringValue(val)
    } else {
        data.Theme = types.StringNull()
    }
    if obj, ok := dataMap["visualTheme"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.VisualTheme = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.VisualTheme = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.VisualTheme = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.VisualTheme = types.StringValue(string(jsonBytes))
            } else {
                data.VisualTheme = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.VisualTheme = types.StringValue(string(jsonBytes))
            } else {
                data.VisualTheme = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.VisualTheme = types.StringValue(string(jsonBytes))
        } else {
            data.VisualTheme = types.StringNull()
        }
    } else if arr, ok := dataMap["visualTheme"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.VisualTheme = types.StringValue(string(jsonBytes))
        } else {
            data.VisualTheme = types.StringNull()
        }
    } else if val, ok := dataMap["visualTheme"].(string); ok {
        data.VisualTheme = types.StringValue(val)
    } else {
        data.VisualTheme = types.StringNull()
    }
    if obj, ok := dataMap["archivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.ArchivedAt = NewRFC3339Value(val)
        } else {
            data.ArchivedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["archivedAt"].(string); ok && val != "" {
        data.ArchivedAt = NewRFC3339Value(val)
    } else {
        data.ArchivedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["archivedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ArchivedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ArchivedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["archivedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["archivedByUserId"].(string); ok {
        data.ArchivedByUserId = types.StringValue(val)
    } else {
        data.ArchivedByUserId = types.StringNull()
    }
    if obj, ok := dataMap["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.CreatedAt = NewRFC3339Value(val)
        } else {
            data.CreatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["createdAt"].(string); ok && val != "" {
        data.CreatedAt = NewRFC3339Value(val)
    } else {
        data.CreatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["createdByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["createdByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["createdByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByUserId"].(string); ok {
        data.CreatedByUserId = types.StringValue(val)
    } else {
        data.CreatedByUserId = types.StringNull()
    }
    if val, ok := dataMap["isOwnerNotifiedOfResourceCreation"].(bool); ok {
        data.IsOwnerNotifiedOfResourceCreation = types.BoolValue(val)
    }
    if obj, ok := dataMap["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.LastModifiedAt = NewRFC3339Value(val)
        } else {
            data.LastModifiedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["lastModifiedAt"].(string); ok && val != "" {
        data.LastModifiedAt = NewRFC3339Value(val)
    } else {
        data.LastModifiedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["lastModifiedByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if obj, ok := dataMap["slug"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Slug = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Slug = types.StringValue(string(jsonBytes))
            } else {
                data.Slug = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Slug = types.StringValue(string(jsonBytes))
            } else {
                data.Slug = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if arr, ok := dataMap["slug"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if val, ok := dataMap["slug"].(string); ok {
        data.Slug = types.StringValue(val)
    } else {
        data.Slug = types.StringNull()
    }
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }

    // A list OneUptime adds to as well holds the entries the configuration declares (see entries.go).
    r.heldEntriesAfterRead(ctx, req.Private, &data, &prior)

    // Save updated data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // A text OneUptime keeps in another spelling stays as the configuration writes it (see spelling.go).
    resp.Diagnostics.Append(KeepSpellingAfterRead(ctx, req.State, &resp.State, req.Private, resp.Private)...)
}

func (r *StatusPageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    // A name another record has is refused with what to import (see client.go's ForResource).
    ctx = ForResource(ctx, "oneuptime_status_page")

    var data StatusPageResourceModel
    var state StatusPageResourceModel

    // Read Terraform current state data to get the ID
    resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Read Terraform plan data to get the new values
    resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // Use the ID from the current state
    data.Id = state.Id

    // The attributes this update writes from the configuration (see importsettle.go).
    writtenFromConfig := map[string]bool{
        "custom_fields": !data.CustomFields.Equal(state.CustomFields),
        "enabled_languages": !data.EnabledLanguages.Equal(state.EnabledLanguages),
        "report_recurring_interval": !data.ReportRecurringInterval.Equal(state.ReportRecurringInterval),
        "service_hours": !data.ServiceHours.Equal(state.ServiceHours),
        "subscriber_timezones": !data.SubscriberTimezones.Equal(state.SubscriberTimezones),
    }

    // What the configuration sets, and what Terraform planned (see keepPlannedValues).
    var config StatusPageResourceModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    plan := data

    // Create API request body
    statusPageRequest := map[string]interface{}{
        "data": map[string]interface{}{},
    }
    requestDataMap := statusPageRequest["data"].(map[string]interface{})
    // The entries this update adds to a list OneUptime adds to as well, and takes off it (see entries.go).
    listChanges := NewEntryChanges()

    if !data.AllowSubscribersToChooseEventTypes.IsUnknown() && !state.AllowSubscribersToChooseEventTypes.IsUnknown() && !data.AllowSubscribersToChooseEventTypes.Equal(state.AllowSubscribersToChooseEventTypes) {
        requestDataMap["allowSubscribersToChooseEventTypes"] = data.AllowSubscribersToChooseEventTypes.ValueBool()
    }
    if !data.AllowSubscribersToChooseResources.IsUnknown() && !state.AllowSubscribersToChooseResources.IsUnknown() && !data.AllowSubscribersToChooseResources.Equal(state.AllowSubscribersToChooseResources) {
        requestDataMap["allowSubscribersToChooseResources"] = data.AllowSubscribersToChooseResources.ValueBool()
    }
    if !data.AllowedSubscriberEmailDomains.IsUnknown() && !state.AllowedSubscriberEmailDomains.IsUnknown() && !data.AllowedSubscriberEmailDomains.Equal(state.AllowedSubscriberEmailDomains) {
        requestDataMap["allowedSubscriberEmailDomains"] = data.AllowedSubscriberEmailDomains.ValueString()
    }
    if !data.CallSmsConfigId.IsUnknown() && !state.CallSmsConfigId.IsUnknown() && !data.CallSmsConfigId.Equal(state.CallSmsConfigId) {
        requestDataMap["callSmsConfigId"] = data.CallSmsConfigId.ValueString()
    }
    if !data.CopyrightText.IsUnknown() && !state.CopyrightText.IsUnknown() && !data.CopyrightText.Equal(state.CopyrightText) {
        requestDataMap["copyrightText"] = data.CopyrightText.ValueString()
    }
    if !data.CoverImageAltText.IsUnknown() && !state.CoverImageAltText.IsUnknown() && !data.CoverImageAltText.Equal(state.CoverImageAltText) {
        requestDataMap["coverImageAltText"] = data.CoverImageAltText.ValueString()
    }
    if !data.CoverImageFileId.IsUnknown() && !state.CoverImageFileId.IsUnknown() && !data.CoverImageFileId.Equal(state.CoverImageFileId) {
        requestDataMap["coverImageFileId"] = data.CoverImageFileId.ValueString()
    }
    if !data.CustomCss.IsUnknown() && !state.CustomCss.IsUnknown() && !data.CustomCss.Equal(state.CustomCss) {
        requestDataMap["customCSS"] = data.CustomCss.ValueString()
    }
    if !data.CustomFields.IsUnknown() && !state.CustomFields.IsUnknown() && !data.CustomFields.Equal(state.CustomFields) {
        var customfieldsData interface{}
        if err := json.Unmarshal([]byte(data.CustomFields.ValueString()), &customfieldsData); err == nil {
            requestDataMap["customFields"] = customfieldsData
        } else {
            requestDataMap["customFields"] = data.CustomFields.ValueString()
        }
    }
    if !data.CustomJavaScript.IsUnknown() && !state.CustomJavaScript.IsUnknown() && !data.CustomJavaScript.Equal(state.CustomJavaScript) {
        requestDataMap["customJavaScript"] = data.CustomJavaScript.ValueString()
    }
    if !data.DarkThemeLogoFileId.IsUnknown() && !state.DarkThemeLogoFileId.IsUnknown() && !data.DarkThemeLogoFileId.Equal(state.DarkThemeLogoFileId) {
        requestDataMap["darkThemeLogoFileId"] = data.DarkThemeLogoFileId.ValueString()
    }
    if !data.DefaultBarColor.IsUnknown() && !state.DefaultBarColor.IsUnknown() && !data.DefaultBarColor.Equal(state.DefaultBarColor) {
        var defaultbarcolorData interface{}
        if err := json.Unmarshal([]byte(data.DefaultBarColor.ValueString()), &defaultbarcolorData); err == nil {
            requestDataMap["defaultBarColor"] = defaultbarcolorData
        } else {
            requestDataMap["defaultBarColor"] = data.DefaultBarColor.ValueString()
        }
    }
    if !data.DefaultLanguage.IsUnknown() && !state.DefaultLanguage.IsUnknown() && !data.DefaultLanguage.Equal(state.DefaultLanguage) {
        requestDataMap["defaultLanguage"] = data.DefaultLanguage.ValueString()
    }
    if !data.Description.IsUnknown() && !state.Description.IsUnknown() && !data.Description.Equal(state.Description) {
        requestDataMap["description"] = data.Description.ValueString()
    }
    if !data.DowntimeMonitorStatuses.IsUnknown() && !state.DowntimeMonitorStatuses.IsUnknown() && !data.DowntimeMonitorStatuses.Equal(state.DowntimeMonitorStatuses) {
        requestDataMap["downtimeMonitorStatuses"] = r.convertTerraformSetToInterface(data.DowntimeMonitorStatuses)
    }
    if !data.EmbeddedOverallStatusToken.IsUnknown() && !state.EmbeddedOverallStatusToken.IsUnknown() && !data.EmbeddedOverallStatusToken.Equal(state.EmbeddedOverallStatusToken) {
        requestDataMap["embeddedOverallStatusToken"] = data.EmbeddedOverallStatusToken.ValueString()
    }
    if !data.EnableCustomSubscriberEmailNotificationFooterText.IsUnknown() && !state.EnableCustomSubscriberEmailNotificationFooterText.IsUnknown() && !data.EnableCustomSubscriberEmailNotificationFooterText.Equal(state.EnableCustomSubscriberEmailNotificationFooterText) {
        requestDataMap["enableCustomSubscriberEmailNotificationFooterText"] = data.EnableCustomSubscriberEmailNotificationFooterText.ValueBool()
    }
    if !data.EnableEmailSubscribers.IsUnknown() && !state.EnableEmailSubscribers.IsUnknown() && !data.EnableEmailSubscribers.Equal(state.EnableEmailSubscribers) {
        requestDataMap["enableEmailSubscribers"] = data.EnableEmailSubscribers.ValueBool()
    }
    if !data.EnableEmbeddedOverallStatus.IsUnknown() && !state.EnableEmbeddedOverallStatus.IsUnknown() && !data.EnableEmbeddedOverallStatus.Equal(state.EnableEmbeddedOverallStatus) {
        requestDataMap["enableEmbeddedOverallStatus"] = data.EnableEmbeddedOverallStatus.ValueBool()
    }
    if !data.EnableMagicLinkLogin.IsUnknown() && !state.EnableMagicLinkLogin.IsUnknown() && !data.EnableMagicLinkLogin.Equal(state.EnableMagicLinkLogin) {
        requestDataMap["enableMagicLinkLogin"] = data.EnableMagicLinkLogin.ValueBool()
    }
    if !data.EnableMasterPassword.IsUnknown() && !state.EnableMasterPassword.IsUnknown() && !data.EnableMasterPassword.Equal(state.EnableMasterPassword) {
        requestDataMap["enableMasterPassword"] = data.EnableMasterPassword.ValueBool()
    }
    if !data.EnableMcpServer.IsUnknown() && !state.EnableMcpServer.IsUnknown() && !data.EnableMcpServer.Equal(state.EnableMcpServer) {
        requestDataMap["enableMcpServer"] = data.EnableMcpServer.ValueBool()
    }
    if !data.EnableMicrosoftTeamsSubscribers.IsUnknown() && !state.EnableMicrosoftTeamsSubscribers.IsUnknown() && !data.EnableMicrosoftTeamsSubscribers.Equal(state.EnableMicrosoftTeamsSubscribers) {
        requestDataMap["enableMicrosoftTeamsSubscribers"] = data.EnableMicrosoftTeamsSubscribers.ValueBool()
    }
    if !data.EnableSearchEngineIndexing.IsUnknown() && !state.EnableSearchEngineIndexing.IsUnknown() && !data.EnableSearchEngineIndexing.Equal(state.EnableSearchEngineIndexing) {
        requestDataMap["enableSearchEngineIndexing"] = data.EnableSearchEngineIndexing.ValueBool()
    }
    if !data.EnableSlackSubscribers.IsUnknown() && !state.EnableSlackSubscribers.IsUnknown() && !data.EnableSlackSubscribers.Equal(state.EnableSlackSubscribers) {
        requestDataMap["enableSlackSubscribers"] = data.EnableSlackSubscribers.ValueBool()
    }
    if !data.EnableSmsSubscribers.IsUnknown() && !state.EnableSmsSubscribers.IsUnknown() && !data.EnableSmsSubscribers.Equal(state.EnableSmsSubscribers) {
        requestDataMap["enableSmsSubscribers"] = data.EnableSmsSubscribers.ValueBool()
    }
    if !data.EnableWebhookSubscribers.IsUnknown() && !state.EnableWebhookSubscribers.IsUnknown() && !data.EnableWebhookSubscribers.Equal(state.EnableWebhookSubscribers) {
        requestDataMap["enableWebhookSubscribers"] = data.EnableWebhookSubscribers.ValueBool()
    }
    if !data.EnabledLanguages.IsUnknown() && !state.EnabledLanguages.IsUnknown() && !data.EnabledLanguages.Equal(state.EnabledLanguages) {
        var enabledlanguagesData interface{}
        if err := json.Unmarshal([]byte(data.EnabledLanguages.ValueString()), &enabledlanguagesData); err == nil {
            requestDataMap["enabledLanguages"] = enabledlanguagesData
        } else {
            requestDataMap["enabledLanguages"] = data.EnabledLanguages.ValueString()
        }
    }
    if !data.FaviconFileId.IsUnknown() && !state.FaviconFileId.IsUnknown() && !data.FaviconFileId.Equal(state.FaviconFileId) {
        requestDataMap["faviconFileId"] = data.FaviconFileId.ValueString()
    }
    if !data.FooterHtml.IsUnknown() && !state.FooterHtml.IsUnknown() && !data.FooterHtml.Equal(state.FooterHtml) {
        requestDataMap["footerHTML"] = data.FooterHtml.ValueString()
    }
    if !data.Forms.IsUnknown() && !state.Forms.IsUnknown() && !data.Forms.Equal(state.Forms) {
        requestDataMap["forms"] = r.convertTerraformSetToInterface(data.Forms)
    }
    if !data.GroupIncidentsByEpisode.IsUnknown() && !state.GroupIncidentsByEpisode.IsUnknown() && !data.GroupIncidentsByEpisode.Equal(state.GroupIncidentsByEpisode) {
        requestDataMap["groupIncidentsByEpisode"] = data.GroupIncidentsByEpisode.ValueBool()
    }
    if !data.HeaderHtml.IsUnknown() && !state.HeaderHtml.IsUnknown() && !data.HeaderHtml.Equal(state.HeaderHtml) {
        requestDataMap["headerHTML"] = data.HeaderHtml.ValueString()
    }
    if !data.HidePoweredByOneUptimeBranding.IsUnknown() && !state.HidePoweredByOneUptimeBranding.IsUnknown() && !data.HidePoweredByOneUptimeBranding.Equal(state.HidePoweredByOneUptimeBranding) {
        requestDataMap["hidePoweredByOneUptimeBranding"] = data.HidePoweredByOneUptimeBranding.ValueBool()
    }
    if !data.IpWhitelist.IsUnknown() && !state.IpWhitelist.IsUnknown() && !data.IpWhitelist.Equal(state.IpWhitelist) {
        requestDataMap["ipWhitelist"] = data.IpWhitelist.ValueString()
    }
    if !data.IsArchived.IsUnknown() && !state.IsArchived.IsUnknown() && !data.IsArchived.Equal(state.IsArchived) {
        requestDataMap["isArchived"] = data.IsArchived.ValueBool()
    }
    if !data.IsPublicStatusPage.IsUnknown() && !state.IsPublicStatusPage.IsUnknown() && !data.IsPublicStatusPage.Equal(state.IsPublicStatusPage) {
        requestDataMap["isPublicStatusPage"] = data.IsPublicStatusPage.ValueBool()
    }
    if !data.IsReportEnabled.IsUnknown() && !state.IsReportEnabled.IsUnknown() && !data.IsReportEnabled.Equal(state.IsReportEnabled) {
        requestDataMap["isReportEnabled"] = data.IsReportEnabled.ValueBool()
    }
    if !data.Labels.IsUnknown() && !state.Labels.IsUnknown() && !data.Labels.Equal(state.Labels) {
        if r.client.ChangesEntriesOneByOne() {
            listChanges.Diff("labels", "labels", data.Labels, state.Labels)
        } else {
            requestDataMap["labels"] = r.convertTerraformSetToInterface(data.Labels)
        }
    }
    if !data.LimitSubscribersToPrivateUsers.IsUnknown() && !state.LimitSubscribersToPrivateUsers.IsUnknown() && !data.LimitSubscribersToPrivateUsers.Equal(state.LimitSubscribersToPrivateUsers) {
        requestDataMap["limitSubscribersToPrivateUsers"] = data.LimitSubscribersToPrivateUsers.ValueBool()
    }
    if !data.LogoAltText.IsUnknown() && !state.LogoAltText.IsUnknown() && !data.LogoAltText.Equal(state.LogoAltText) {
        requestDataMap["logoAltText"] = data.LogoAltText.ValueString()
    }
    if !data.LogoFileId.IsUnknown() && !state.LogoFileId.IsUnknown() && !data.LogoFileId.Equal(state.LogoFileId) {
        requestDataMap["logoFileId"] = data.LogoFileId.ValueString()
    }
    if !data.MasterPassword.IsUnknown() && !state.MasterPassword.IsUnknown() && !data.MasterPassword.Equal(state.MasterPassword) {
        requestDataMap["masterPassword"] = data.MasterPassword.ValueString()
    }
    if !data.Name.IsUnknown() && !state.Name.IsUnknown() && !data.Name.Equal(state.Name) {
        requestDataMap["name"] = data.Name.ValueString()
    }
    if !data.OnlyShowScopedIncidents.IsUnknown() && !state.OnlyShowScopedIncidents.IsUnknown() && !data.OnlyShowScopedIncidents.Equal(state.OnlyShowScopedIncidents) {
        requestDataMap["onlyShowScopedIncidents"] = data.OnlyShowScopedIncidents.ValueBool()
    }
    if !data.OverallUptimePercentPrecision.IsUnknown() && !state.OverallUptimePercentPrecision.IsUnknown() && !data.OverallUptimePercentPrecision.Equal(state.OverallUptimePercentPrecision) {
        requestDataMap["overallUptimePercentPrecision"] = data.OverallUptimePercentPrecision.ValueString()
    }
    if !data.OverviewPageDescription.IsUnknown() && !state.OverviewPageDescription.IsUnknown() && !data.OverviewPageDescription.Equal(state.OverviewPageDescription) {
        requestDataMap["overviewPageDescription"] = data.OverviewPageDescription.ValueString()
    }
    if !data.PageDescription.IsUnknown() && !state.PageDescription.IsUnknown() && !data.PageDescription.Equal(state.PageDescription) {
        requestDataMap["pageDescription"] = data.PageDescription.ValueString()
    }
    if !data.PageTitle.IsUnknown() && !state.PageTitle.IsUnknown() && !data.PageTitle.Equal(state.PageTitle) {
        requestDataMap["pageTitle"] = data.PageTitle.ValueString()
    }
    if !data.PrivateUserSessionLengthInHours.IsUnknown() && !state.PrivateUserSessionLengthInHours.IsUnknown() && !data.PrivateUserSessionLengthInHours.Equal(state.PrivateUserSessionLengthInHours) {
        requestDataMap["privateUserSessionLengthInHours"] = r.bigFloatToFloat64(data.PrivateUserSessionLengthInHours.ValueBigFloat())
    }
    if !data.ReportDataInDays.IsUnknown() && !state.ReportDataInDays.IsUnknown() && !data.ReportDataInDays.Equal(state.ReportDataInDays) {
        requestDataMap["reportDataInDays"] = r.bigFloatToFloat64(data.ReportDataInDays.ValueBigFloat())
    }
    if !data.ReportPeriodType.IsUnknown() && !state.ReportPeriodType.IsUnknown() && !data.ReportPeriodType.Equal(state.ReportPeriodType) {
        requestDataMap["reportPeriodType"] = data.ReportPeriodType.ValueString()
    }
    if !data.ReportRecurringInterval.IsUnknown() && !state.ReportRecurringInterval.IsUnknown() && !data.ReportRecurringInterval.Equal(state.ReportRecurringInterval) {
        var reportrecurringintervalData interface{}
        if err := json.Unmarshal([]byte(data.ReportRecurringInterval.ValueString()), &reportrecurringintervalData); err == nil {
            requestDataMap["reportRecurringInterval"] = reportrecurringintervalData
        } else {
            requestDataMap["reportRecurringInterval"] = data.ReportRecurringInterval.ValueString()
        }
    }
    if !data.ReportStartDateTime.IsUnknown() && !state.ReportStartDateTime.IsUnknown() && !data.ReportStartDateTime.Equal(state.ReportStartDateTime) {
        requestDataMap["reportStartDateTime"] = data.ReportStartDateTime.ValueString()
    }
    if !data.ReportTimezone.IsUnknown() && !state.ReportTimezone.IsUnknown() && !data.ReportTimezone.Equal(state.ReportTimezone) {
        requestDataMap["reportTimezone"] = data.ReportTimezone.ValueString()
    }
    if !data.RequireSsoForLogin.IsUnknown() && !state.RequireSsoForLogin.IsUnknown() && !data.RequireSsoForLogin.Equal(state.RequireSsoForLogin) {
        requestDataMap["requireSsoForLogin"] = data.RequireSsoForLogin.ValueBool()
    }
    if !data.SendReportsToNewSubscribers.IsUnknown() && !state.SendReportsToNewSubscribers.IsUnknown() && !data.SendReportsToNewSubscribers.Equal(state.SendReportsToNewSubscribers) {
        requestDataMap["sendReportsToNewSubscribers"] = data.SendReportsToNewSubscribers.ValueBool()
    }
    if !data.SendSubscriberNotifications.IsUnknown() && !state.SendSubscriberNotifications.IsUnknown() && !data.SendSubscriberNotifications.Equal(state.SendSubscriberNotifications) {
        requestDataMap["sendSubscriberNotifications"] = data.SendSubscriberNotifications.ValueBool()
    }
    if !data.ServiceHours.IsUnknown() && !state.ServiceHours.IsUnknown() && !data.ServiceHours.Equal(state.ServiceHours) {
        var servicehoursData interface{}
        if err := json.Unmarshal([]byte(data.ServiceHours.ValueString()), &servicehoursData); err == nil {
            requestDataMap["serviceHours"] = servicehoursData
        } else {
            requestDataMap["serviceHours"] = data.ServiceHours.ValueString()
        }
    }
    if !data.ServiceHoursHolidayCalendarId.IsUnknown() && !state.ServiceHoursHolidayCalendarId.IsUnknown() && !data.ServiceHoursHolidayCalendarId.Equal(state.ServiceHoursHolidayCalendarId) {
        requestDataMap["serviceHoursHolidayCalendarId"] = data.ServiceHoursHolidayCalendarId.ValueString()
    }
    if !data.ServiceHoursTimezone.IsUnknown() && !state.ServiceHoursTimezone.IsUnknown() && !data.ServiceHoursTimezone.Equal(state.ServiceHoursTimezone) {
        requestDataMap["serviceHoursTimezone"] = data.ServiceHoursTimezone.ValueString()
    }
    if !data.ShowAnnouncementHistoryInDays.IsUnknown() && !state.ShowAnnouncementHistoryInDays.IsUnknown() && !data.ShowAnnouncementHistoryInDays.Equal(state.ShowAnnouncementHistoryInDays) {
        requestDataMap["showAnnouncementHistoryInDays"] = r.bigFloatToFloat64(data.ShowAnnouncementHistoryInDays.ValueBigFloat())
    }
    if !data.ShowAnnouncementsOnStatusPage.IsUnknown() && !state.ShowAnnouncementsOnStatusPage.IsUnknown() && !data.ShowAnnouncementsOnStatusPage.Equal(state.ShowAnnouncementsOnStatusPage) {
        requestDataMap["showAnnouncementsOnStatusPage"] = data.ShowAnnouncementsOnStatusPage.ValueBool()
    }
    if !data.ShowEpisodeHistoryInDays.IsUnknown() && !state.ShowEpisodeHistoryInDays.IsUnknown() && !data.ShowEpisodeHistoryInDays.Equal(state.ShowEpisodeHistoryInDays) {
        requestDataMap["showEpisodeHistoryInDays"] = r.bigFloatToFloat64(data.ShowEpisodeHistoryInDays.ValueBigFloat())
    }
    if !data.ShowEpisodeLabelsOnStatusPage.IsUnknown() && !state.ShowEpisodeLabelsOnStatusPage.IsUnknown() && !data.ShowEpisodeLabelsOnStatusPage.Equal(state.ShowEpisodeLabelsOnStatusPage) {
        requestDataMap["showEpisodeLabelsOnStatusPage"] = data.ShowEpisodeLabelsOnStatusPage.ValueBool()
    }
    if !data.ShowEpisodesOnStatusPage.IsUnknown() && !state.ShowEpisodesOnStatusPage.IsUnknown() && !data.ShowEpisodesOnStatusPage.Equal(state.ShowEpisodesOnStatusPage) {
        requestDataMap["showEpisodesOnStatusPage"] = data.ShowEpisodesOnStatusPage.ValueBool()
    }
    if !data.ShowIncidentHistoryInDays.IsUnknown() && !state.ShowIncidentHistoryInDays.IsUnknown() && !data.ShowIncidentHistoryInDays.Equal(state.ShowIncidentHistoryInDays) {
        requestDataMap["showIncidentHistoryInDays"] = r.bigFloatToFloat64(data.ShowIncidentHistoryInDays.ValueBigFloat())
    }
    if !data.ShowIncidentLabelsOnStatusPage.IsUnknown() && !state.ShowIncidentLabelsOnStatusPage.IsUnknown() && !data.ShowIncidentLabelsOnStatusPage.Equal(state.ShowIncidentLabelsOnStatusPage) {
        requestDataMap["showIncidentLabelsOnStatusPage"] = data.ShowIncidentLabelsOnStatusPage.ValueBool()
    }
    if !data.ShowIncidentsOnStatusPage.IsUnknown() && !state.ShowIncidentsOnStatusPage.IsUnknown() && !data.ShowIncidentsOnStatusPage.Equal(state.ShowIncidentsOnStatusPage) {
        requestDataMap["showIncidentsOnStatusPage"] = data.ShowIncidentsOnStatusPage.ValueBool()
    }
    if !data.ShowOverallUptimePercentOnStatusPage.IsUnknown() && !state.ShowOverallUptimePercentOnStatusPage.IsUnknown() && !data.ShowOverallUptimePercentOnStatusPage.Equal(state.ShowOverallUptimePercentOnStatusPage) {
        requestDataMap["showOverallUptimePercentOnStatusPage"] = data.ShowOverallUptimePercentOnStatusPage.ValueBool()
    }
    if !data.ShowRelatedIncidentsOnEpisodes.IsUnknown() && !state.ShowRelatedIncidentsOnEpisodes.IsUnknown() && !data.ShowRelatedIncidentsOnEpisodes.Equal(state.ShowRelatedIncidentsOnEpisodes) {
        requestDataMap["showRelatedIncidentsOnEpisodes"] = data.ShowRelatedIncidentsOnEpisodes.ValueBool()
    }
    if !data.ShowScheduledEventHistoryInDays.IsUnknown() && !state.ShowScheduledEventHistoryInDays.IsUnknown() && !data.ShowScheduledEventHistoryInDays.Equal(state.ShowScheduledEventHistoryInDays) {
        requestDataMap["showScheduledEventHistoryInDays"] = r.bigFloatToFloat64(data.ShowScheduledEventHistoryInDays.ValueBigFloat())
    }
    if !data.ShowScheduledEventLabelsOnStatusPage.IsUnknown() && !state.ShowScheduledEventLabelsOnStatusPage.IsUnknown() && !data.ShowScheduledEventLabelsOnStatusPage.Equal(state.ShowScheduledEventLabelsOnStatusPage) {
        requestDataMap["showScheduledEventLabelsOnStatusPage"] = data.ShowScheduledEventLabelsOnStatusPage.ValueBool()
    }
    if !data.ShowScheduledMaintenanceEventsOnStatusPage.IsUnknown() && !state.ShowScheduledMaintenanceEventsOnStatusPage.IsUnknown() && !data.ShowScheduledMaintenanceEventsOnStatusPage.Equal(state.ShowScheduledMaintenanceEventsOnStatusPage) {
        requestDataMap["showScheduledMaintenanceEventsOnStatusPage"] = data.ShowScheduledMaintenanceEventsOnStatusPage.ValueBool()
    }
    if !data.ShowSubscriberPageOnStatusPage.IsUnknown() && !state.ShowSubscriberPageOnStatusPage.IsUnknown() && !data.ShowSubscriberPageOnStatusPage.Equal(state.ShowSubscriberPageOnStatusPage) {
        requestDataMap["showSubscriberPageOnStatusPage"] = data.ShowSubscriberPageOnStatusPage.ValueBool()
    }
    if !data.ShowUptimeHistoryInDays.IsUnknown() && !state.ShowUptimeHistoryInDays.IsUnknown() && !data.ShowUptimeHistoryInDays.Equal(state.ShowUptimeHistoryInDays) {
        requestDataMap["showUptimeHistoryInDays"] = r.bigFloatToFloat64(data.ShowUptimeHistoryInDays.ValueBigFloat())
    }
    if !data.SmtpConfigId.IsUnknown() && !state.SmtpConfigId.IsUnknown() && !data.SmtpConfigId.Equal(state.SmtpConfigId) {
        requestDataMap["smtpConfigId"] = data.SmtpConfigId.ValueString()
    }
    if !data.SubscriberEmailNotificationFooterText.IsUnknown() && !state.SubscriberEmailNotificationFooterText.IsUnknown() && !data.SubscriberEmailNotificationFooterText.Equal(state.SubscriberEmailNotificationFooterText) {
        requestDataMap["subscriberEmailNotificationFooterText"] = data.SubscriberEmailNotificationFooterText.ValueString()
    }
    if !data.SubscriberTimezones.IsUnknown() && !state.SubscriberTimezones.IsUnknown() && !data.SubscriberTimezones.Equal(state.SubscriberTimezones) {
        var subscribertimezonesData interface{}
        if err := json.Unmarshal([]byte(data.SubscriberTimezones.ValueString()), &subscribertimezonesData); err == nil {
            requestDataMap["subscriberTimezones"] = subscribertimezonesData
        } else {
            requestDataMap["subscriberTimezones"] = data.SubscriberTimezones.ValueString()
        }
    }
    if !data.Theme.IsUnknown() && !state.Theme.IsUnknown() && !data.Theme.Equal(state.Theme) {
        requestDataMap["theme"] = data.Theme.ValueString()
    }
    if !data.VisualTheme.IsUnknown() && !state.VisualTheme.IsUnknown() && !data.VisualTheme.Equal(state.VisualTheme) {
        requestDataMap["visualTheme"] = data.VisualTheme.ValueString()
    }
    listChanges.AddTo(statusPageRequest)

    // Only call the API when there are changed fields to send. An empty
    // update body is rejected by the API; state is still refreshed below so
    // this method never writes unverified plan values into state.
    if len(statusPageRequest["data"].(map[string]interface{})) > 0 || listChanges.Any() {
        httpResp, err := r.client.Put(ctx, "/status-page/" + data.Id.ValueString() + "", statusPageRequest)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update status_page, got error: %s", err))
            return
        }

        // Parse the update response
        var statusPageResponse map[string]interface{}
        err = r.client.ParseResponse(httpResp, &statusPageResponse)
        if err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to update status_page: %s", err))
            return
        }
        _ = statusPageResponse

        // What the write does that someone should know, if anything (see entries.go).
        resp.Diagnostics.Append(WriteWarnings(httpResp, "status page")...)
    }

    // After successful update, fetch the current state by calling Read with select parameter
    selectParam := map[string]interface{}{
        "allowSubscribersToChooseEventTypes": true,
        "allowSubscribersToChooseResources": true,
        "allowedSubscriberEmailDomains": true,
        "callSmsConfigId": true,
        "copyrightText": true,
        "coverImageAltText": true,
        "coverImageFileId": true,
        "customCSS": true,
        "customFields": true,
        "customJavaScript": true,
        "darkThemeLogoFileId": true,
        "defaultBarColor": true,
        "defaultLanguage": true,
        "description": true,
        "downtimeMonitorStatuses": true,
        "embeddedOverallStatusToken": true,
        "enableCustomSubscriberEmailNotificationFooterText": true,
        "enableEmailSubscribers": true,
        "enableEmbeddedOverallStatus": true,
        "enableMagicLinkLogin": true,
        "enableMasterPassword": true,
        "enableMcpServer": true,
        "enableMicrosoftTeamsSubscribers": true,
        "enableSearchEngineIndexing": true,
        "enableSlackSubscribers": true,
        "enableSmsSubscribers": true,
        "enableWebhookSubscribers": true,
        "enabledLanguages": true,
        "faviconFileId": true,
        "footerHTML": true,
        "forms": true,
        "groupIncidentsByEpisode": true,
        "headerHTML": true,
        "hidePoweredByOneUptimeBranding": true,
        "ipWhitelist": true,
        "isArchived": true,
        "isPublicStatusPage": true,
        "isReportEnabled": true,
        "labels": true,
        "limitSubscribersToPrivateUsers": true,
        "logoAltText": true,
        "logoFileId": true,
        "masterPassword": true,
        "name": true,
        "onlyShowScopedIncidents": true,
        "overallUptimePercentPrecision": true,
        "overviewPageDescription": true,
        "pageDescription": true,
        "pageTitle": true,
        "privateUserSessionLengthInHours": true,
        "projectId": true,
        "reportDataInDays": true,
        "reportPeriodType": true,
        "reportRecurringInterval": true,
        "reportStartDateTime": true,
        "reportTimezone": true,
        "requireSsoForLogin": true,
        "sendReportsToNewSubscribers": true,
        "sendSubscriberNotifications": true,
        "serviceHours": true,
        "serviceHoursHolidayCalendarId": true,
        "serviceHoursTimezone": true,
        "showAnnouncementHistoryInDays": true,
        "showAnnouncementsOnStatusPage": true,
        "showEpisodeHistoryInDays": true,
        "showEpisodeLabelsOnStatusPage": true,
        "showEpisodesOnStatusPage": true,
        "showIncidentHistoryInDays": true,
        "showIncidentLabelsOnStatusPage": true,
        "showIncidentsOnStatusPage": true,
        "showOverallUptimePercentOnStatusPage": true,
        "showRelatedIncidentsOnEpisodes": true,
        "showScheduledEventHistoryInDays": true,
        "showScheduledEventLabelsOnStatusPage": true,
        "showScheduledMaintenanceEventsOnStatusPage": true,
        "showSubscriberPageOnStatusPage": true,
        "showUptimeHistoryInDays": true,
        "smtpConfigId": true,
        "subscriberEmailNotificationFooterText": true,
        "subscriberTimezones": true,
        "theme": true,
        "visualTheme": true,
        "archivedAt": true,
        "archivedByUserId": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "isOwnerNotifiedOfResourceCreation": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "slug": true,
        "_id": true,
    }

    readResp, err := r.client.PostWithSelect(ctx, "/status-page/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read status_page after update, got error: %s", err))
        return
    }

    var readResponse map[string]interface{}
    err = r.client.ParseResponse(readResp, &readResponse)
    if err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read status_page after update: %s", err))
        return
    }

    // Update the model with response data from the Read operation
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := readResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = readResponse
    }

    if val, ok := dataMap["allowSubscribersToChooseEventTypes"].(bool); ok {
        data.AllowSubscribersToChooseEventTypes = types.BoolValue(val)
    }
    if val, ok := dataMap["allowSubscribersToChooseResources"].(bool); ok {
        data.AllowSubscribersToChooseResources = types.BoolValue(val)
    }
    if obj, ok := dataMap["allowedSubscriberEmailDomains"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AllowedSubscriberEmailDomains = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AllowedSubscriberEmailDomains = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
            } else {
                data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
            } else {
                data.AllowedSubscriberEmailDomains = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
        } else {
            data.AllowedSubscriberEmailDomains = types.StringNull()
        }
    } else if arr, ok := dataMap["allowedSubscriberEmailDomains"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AllowedSubscriberEmailDomains = types.StringValue(string(jsonBytes))
        } else {
            data.AllowedSubscriberEmailDomains = types.StringNull()
        }
    } else if val, ok := dataMap["allowedSubscriberEmailDomains"].(string); ok {
        data.AllowedSubscriberEmailDomains = types.StringValue(val)
    } else {
        data.AllowedSubscriberEmailDomains = types.StringNull()
    }
    if obj, ok := dataMap["callSmsConfigId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallSmsConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallSmsConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallSmsConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.CallSmsConfigId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CallSmsConfigId = types.StringNull()
        }
    } else if arr, ok := dataMap["callSmsConfigId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallSmsConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.CallSmsConfigId = types.StringNull()
        }
    } else if val, ok := dataMap["callSmsConfigId"].(string); ok {
        data.CallSmsConfigId = types.StringValue(val)
    } else {
        data.CallSmsConfigId = types.StringNull()
    }
    if obj, ok := dataMap["copyrightText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CopyrightText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CopyrightText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CopyrightText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CopyrightText = types.StringValue(string(jsonBytes))
            } else {
                data.CopyrightText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CopyrightText = types.StringValue(string(jsonBytes))
            } else {
                data.CopyrightText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CopyrightText = types.StringValue(string(jsonBytes))
        } else {
            data.CopyrightText = types.StringNull()
        }
    } else if arr, ok := dataMap["copyrightText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CopyrightText = types.StringValue(string(jsonBytes))
        } else {
            data.CopyrightText = types.StringNull()
        }
    } else if val, ok := dataMap["copyrightText"].(string); ok {
        data.CopyrightText = types.StringValue(val)
    } else {
        data.CopyrightText = types.StringNull()
    }
    if obj, ok := dataMap["coverImageAltText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CoverImageAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CoverImageAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CoverImageAltText = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CoverImageAltText = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageAltText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CoverImageAltText = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageAltText = types.StringNull()
        }
    } else if arr, ok := dataMap["coverImageAltText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CoverImageAltText = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageAltText = types.StringNull()
        }
    } else if val, ok := dataMap["coverImageAltText"].(string); ok {
        data.CoverImageAltText = types.StringValue(val)
    } else {
        data.CoverImageAltText = types.StringNull()
    }
    if obj, ok := dataMap["coverImageFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CoverImageFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CoverImageFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CoverImageFileId = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CoverImageFileId = types.StringValue(string(jsonBytes))
            } else {
                data.CoverImageFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CoverImageFileId = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["coverImageFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CoverImageFileId = types.StringValue(string(jsonBytes))
        } else {
            data.CoverImageFileId = types.StringNull()
        }
    } else if val, ok := dataMap["coverImageFileId"].(string); ok {
        data.CoverImageFileId = types.StringValue(val)
    } else {
        data.CoverImageFileId = types.StringNull()
    }
    if obj, ok := dataMap["customCSS"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomCss = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomCss = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomCss = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomCss = types.StringValue(string(jsonBytes))
            } else {
                data.CustomCss = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomCss = types.StringValue(string(jsonBytes))
            } else {
                data.CustomCss = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomCss = types.StringValue(string(jsonBytes))
        } else {
            data.CustomCss = types.StringNull()
        }
    } else if arr, ok := dataMap["customCSS"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomCss = types.StringValue(string(jsonBytes))
        } else {
            data.CustomCss = types.StringNull()
        }
    } else if val, ok := dataMap["customCSS"].(string); ok {
        data.CustomCss = types.StringValue(val)
    } else {
        data.CustomCss = types.StringNull()
    }
    if obj, ok := dataMap["customFields"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomFields = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomFields = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.CustomFields = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.CustomFields = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["customFields"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomFields = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.CustomFields = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["customFields"].(string); ok {
        data.CustomFields = NewJSONSubsetValue(val)
    } else {
        data.CustomFields = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["customJavaScript"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CustomJavaScript = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CustomJavaScript = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CustomJavaScript = types.StringValue(string(jsonBytes))
            } else {
                data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CustomJavaScript = types.StringValue(string(jsonBytes))
            } else {
                data.CustomJavaScript = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CustomJavaScript = types.StringValue(string(jsonBytes))
        } else {
            data.CustomJavaScript = types.StringNull()
        }
    } else if arr, ok := dataMap["customJavaScript"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CustomJavaScript = types.StringValue(string(jsonBytes))
        } else {
            data.CustomJavaScript = types.StringNull()
        }
    } else if val, ok := dataMap["customJavaScript"].(string); ok {
        data.CustomJavaScript = types.StringValue(val)
    } else {
        data.CustomJavaScript = types.StringNull()
    }
    if obj, ok := dataMap["darkThemeLogoFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DarkThemeLogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DarkThemeLogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.DarkThemeLogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.DarkThemeLogoFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["darkThemeLogoFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DarkThemeLogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.DarkThemeLogoFileId = types.StringNull()
        }
    } else if val, ok := dataMap["darkThemeLogoFileId"].(string); ok {
        data.DarkThemeLogoFileId = types.StringValue(val)
    } else {
        data.DarkThemeLogoFileId = types.StringNull()
    }
    if obj, ok := dataMap["defaultBarColor"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultBarColor = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultBarColor = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultBarColor = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultBarColor = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultBarColor"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultBarColor = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultBarColor = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultBarColor"].(string); ok {
        data.DefaultBarColor = NewJSONSubsetValue(val)
    } else {
        data.DefaultBarColor = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultLanguage"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultLanguage = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultLanguage = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultLanguage = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultLanguage = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultLanguage = types.StringNull()
        }
    } else if arr, ok := dataMap["defaultLanguage"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultLanguage = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultLanguage = types.StringNull()
        }
    } else if val, ok := dataMap["defaultLanguage"].(string); ok {
        data.DefaultLanguage = types.StringValue(val)
    } else {
        data.DefaultLanguage = types.StringNull()
    }
    if obj, ok := dataMap["description"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Description = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Description = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Description = types.StringValue(string(jsonBytes))
            } else {
                data.Description = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Description = types.StringValue(string(jsonBytes))
            } else {
                data.Description = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if arr, ok := dataMap["description"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Description = types.StringValue(string(jsonBytes))
        } else {
            data.Description = types.StringNull()
        }
    } else if val, ok := dataMap["description"].(string); ok {
        data.Description = types.StringValue(val)
    } else {
        data.Description = types.StringNull()
    }
    if val, ok := dataMap["downtimeMonitorStatuses"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.DowntimeMonitorStatuses = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if obj, ok := dataMap["embeddedOverallStatusToken"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EmbeddedOverallStatusToken = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.EmbeddedOverallStatusToken = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
            } else {
                data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
            } else {
                data.EmbeddedOverallStatusToken = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
        } else {
            data.EmbeddedOverallStatusToken = types.StringNull()
        }
    } else if arr, ok := dataMap["embeddedOverallStatusToken"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.EmbeddedOverallStatusToken = types.StringValue(string(jsonBytes))
        } else {
            data.EmbeddedOverallStatusToken = types.StringNull()
        }
    } else if val, ok := dataMap["embeddedOverallStatusToken"].(string); ok {
        data.EmbeddedOverallStatusToken = types.StringValue(val)
    } else {
        data.EmbeddedOverallStatusToken = types.StringNull()
    }
    if val, ok := dataMap["enableCustomSubscriberEmailNotificationFooterText"].(bool); ok {
        data.EnableCustomSubscriberEmailNotificationFooterText = types.BoolValue(val)
    }
    if val, ok := dataMap["enableEmailSubscribers"].(bool); ok {
        data.EnableEmailSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableEmbeddedOverallStatus"].(bool); ok {
        data.EnableEmbeddedOverallStatus = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMagicLinkLogin"].(bool); ok {
        data.EnableMagicLinkLogin = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMasterPassword"].(bool); ok {
        data.EnableMasterPassword = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMcpServer"].(bool); ok {
        data.EnableMcpServer = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMicrosoftTeamsSubscribers"].(bool); ok {
        data.EnableMicrosoftTeamsSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSearchEngineIndexing"].(bool); ok {
        data.EnableSearchEngineIndexing = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSlackSubscribers"].(bool); ok {
        data.EnableSlackSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSmsSubscribers"].(bool); ok {
        data.EnableSmsSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["enableWebhookSubscribers"].(bool); ok {
        data.EnableWebhookSubscribers = types.BoolValue(val)
    }
    if obj, ok := dataMap["enabledLanguages"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.EnabledLanguages = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.EnabledLanguages = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.EnabledLanguages = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.EnabledLanguages = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["enabledLanguages"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.EnabledLanguages = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.EnabledLanguages = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["enabledLanguages"].(string); ok {
        data.EnabledLanguages = NewJSONSubsetValue(val)
    } else {
        data.EnabledLanguages = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["faviconFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FaviconFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FaviconFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FaviconFileId = types.StringValue(string(jsonBytes))
            } else {
                data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FaviconFileId = types.StringValue(string(jsonBytes))
            } else {
                data.FaviconFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FaviconFileId = types.StringValue(string(jsonBytes))
        } else {
            data.FaviconFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["faviconFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FaviconFileId = types.StringValue(string(jsonBytes))
        } else {
            data.FaviconFileId = types.StringNull()
        }
    } else if val, ok := dataMap["faviconFileId"].(string); ok {
        data.FaviconFileId = types.StringValue(val)
    } else {
        data.FaviconFileId = types.StringNull()
    }
    if obj, ok := dataMap["footerHTML"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FooterHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FooterHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FooterHtml = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FooterHtml = types.StringValue(string(jsonBytes))
            } else {
                data.FooterHtml = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FooterHtml = types.StringValue(string(jsonBytes))
            } else {
                data.FooterHtml = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FooterHtml = types.StringValue(string(jsonBytes))
        } else {
            data.FooterHtml = types.StringNull()
        }
    } else if arr, ok := dataMap["footerHTML"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FooterHtml = types.StringValue(string(jsonBytes))
        } else {
            data.FooterHtml = types.StringNull()
        }
    } else if val, ok := dataMap["footerHTML"].(string); ok {
        data.FooterHtml = types.StringValue(val)
    } else {
        data.FooterHtml = types.StringNull()
    }
    if val, ok := dataMap["forms"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.Forms = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.Forms = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if val, ok := dataMap["groupIncidentsByEpisode"].(bool); ok {
        data.GroupIncidentsByEpisode = types.BoolValue(val)
    }
    if obj, ok := dataMap["headerHTML"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.HeaderHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.HeaderHtml = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.HeaderHtml = types.StringValue(string(jsonBytes))
            } else {
                data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.HeaderHtml = types.StringValue(string(jsonBytes))
            } else {
                data.HeaderHtml = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.HeaderHtml = types.StringValue(string(jsonBytes))
        } else {
            data.HeaderHtml = types.StringNull()
        }
    } else if arr, ok := dataMap["headerHTML"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.HeaderHtml = types.StringValue(string(jsonBytes))
        } else {
            data.HeaderHtml = types.StringNull()
        }
    } else if val, ok := dataMap["headerHTML"].(string); ok {
        data.HeaderHtml = types.StringValue(val)
    } else {
        data.HeaderHtml = types.StringNull()
    }
    if val, ok := dataMap["hidePoweredByOneUptimeBranding"].(bool); ok {
        data.HidePoweredByOneUptimeBranding = types.BoolValue(val)
    }
    if obj, ok := dataMap["ipWhitelist"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IpWhitelist = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IpWhitelist = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IpWhitelist = types.StringValue(string(jsonBytes))
            } else {
                data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IpWhitelist = types.StringValue(string(jsonBytes))
            } else {
                data.IpWhitelist = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IpWhitelist = types.StringValue(string(jsonBytes))
        } else {
            data.IpWhitelist = types.StringNull()
        }
    } else if arr, ok := dataMap["ipWhitelist"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IpWhitelist = types.StringValue(string(jsonBytes))
        } else {
            data.IpWhitelist = types.StringNull()
        }
    } else if val, ok := dataMap["ipWhitelist"].(string); ok {
        data.IpWhitelist = types.StringValue(val)
    } else {
        data.IpWhitelist = types.StringNull()
    }
    if val, ok := dataMap["isArchived"].(bool); ok {
        data.IsArchived = types.BoolValue(val)
    }
    if val, ok := dataMap["isPublicStatusPage"].(bool); ok {
        data.IsPublicStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["isReportEnabled"].(bool); ok {
        data.IsReportEnabled = types.BoolValue(val)
    }
    if val, ok := dataMap["labels"].([]interface{}); ok {
        // Convert API response list to Terraform set
        var setItems []attr.Value
        for _, item := range val {
            if itemMap, ok := item.(map[string]interface{}); ok {
                // Handle objects with _id field (OneUptime format)
                if id, ok := itemMap["_id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else if id, ok := itemMap["id"].(string); ok {
                    setItems = append(setItems, types.StringValue(id))
                } else {
                    // Convert entire object to JSON string if no id field
                    if jsonBytes, err := json.Marshal(itemMap); err == nil {
                        setItems = append(setItems, types.StringValue(string(jsonBytes)))
                    }
                }
            } else if str, ok := item.(string); ok {
                // Handle direct string values
                setItems = append(setItems, types.StringValue(str))
            }
        }
        // Sort set items for deterministic state representation
        sort.Slice(setItems, func(i, j int) bool {
            iStr := setItems[i].(types.String).ValueString()
            jStr := setItems[j].(types.String).ValueString()
            return iStr < jStr
        })
        data.Labels = types.SetValueMust(types.StringType, setItems)
    } else {
        // For sets, always use empty set instead of null to match default values
        data.Labels = types.SetValueMust(types.StringType, []attr.Value{})
    }
    if val, ok := dataMap["limitSubscribersToPrivateUsers"].(bool); ok {
        data.LimitSubscribersToPrivateUsers = types.BoolValue(val)
    }
    if obj, ok := dataMap["logoAltText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LogoAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LogoAltText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LogoAltText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LogoAltText = types.StringValue(string(jsonBytes))
            } else {
                data.LogoAltText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LogoAltText = types.StringValue(string(jsonBytes))
            } else {
                data.LogoAltText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LogoAltText = types.StringValue(string(jsonBytes))
        } else {
            data.LogoAltText = types.StringNull()
        }
    } else if arr, ok := dataMap["logoAltText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LogoAltText = types.StringValue(string(jsonBytes))
        } else {
            data.LogoAltText = types.StringNull()
        }
    } else if val, ok := dataMap["logoAltText"].(string); ok {
        data.LogoAltText = types.StringValue(val)
    } else {
        data.LogoAltText = types.StringNull()
    }
    if obj, ok := dataMap["logoFileId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LogoFileId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LogoFileId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.LogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LogoFileId = types.StringValue(string(jsonBytes))
            } else {
                data.LogoFileId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.LogoFileId = types.StringNull()
        }
    } else if arr, ok := dataMap["logoFileId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LogoFileId = types.StringValue(string(jsonBytes))
        } else {
            data.LogoFileId = types.StringNull()
        }
    } else if val, ok := dataMap["logoFileId"].(string); ok {
        data.LogoFileId = types.StringValue(val)
    } else {
        data.LogoFileId = types.StringNull()
    }
    if obj, ok := dataMap["masterPassword"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.MasterPassword = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.MasterPassword = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.MasterPassword = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.MasterPassword = types.StringValue(string(jsonBytes))
            } else {
                data.MasterPassword = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.MasterPassword = types.StringValue(string(jsonBytes))
            } else {
                data.MasterPassword = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.MasterPassword = types.StringValue(string(jsonBytes))
        } else {
            data.MasterPassword = types.StringNull()
        }
    } else if arr, ok := dataMap["masterPassword"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.MasterPassword = types.StringValue(string(jsonBytes))
        } else {
            data.MasterPassword = types.StringNull()
        }
    } else if val, ok := dataMap["masterPassword"].(string); ok {
        data.MasterPassword = types.StringValue(val)
    } else {
        data.MasterPassword = types.StringNull()
    }
    if obj, ok := dataMap["name"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Name = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Name = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Name = types.StringValue(string(jsonBytes))
            } else {
                data.Name = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Name = types.StringValue(string(jsonBytes))
            } else {
                data.Name = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if arr, ok := dataMap["name"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Name = types.StringValue(string(jsonBytes))
        } else {
            data.Name = types.StringNull()
        }
    } else if val, ok := dataMap["name"].(string); ok {
        data.Name = types.StringValue(val)
    } else {
        data.Name = types.StringNull()
    }
    if val, ok := dataMap["onlyShowScopedIncidents"].(bool); ok {
        data.OnlyShowScopedIncidents = types.BoolValue(val)
    }
    if obj, ok := dataMap["overallUptimePercentPrecision"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OverallUptimePercentPrecision = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OverallUptimePercentPrecision = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
            } else {
                data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
            } else {
                data.OverallUptimePercentPrecision = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
        } else {
            data.OverallUptimePercentPrecision = types.StringNull()
        }
    } else if arr, ok := dataMap["overallUptimePercentPrecision"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OverallUptimePercentPrecision = types.StringValue(string(jsonBytes))
        } else {
            data.OverallUptimePercentPrecision = types.StringNull()
        }
    } else if val, ok := dataMap["overallUptimePercentPrecision"].(string); ok {
        data.OverallUptimePercentPrecision = types.StringValue(val)
    } else {
        data.OverallUptimePercentPrecision = types.StringNull()
    }
    if obj, ok := dataMap["overviewPageDescription"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OverviewPageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OverviewPageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OverviewPageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OverviewPageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.OverviewPageDescription = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OverviewPageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.OverviewPageDescription = types.StringNull()
        }
    } else if arr, ok := dataMap["overviewPageDescription"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OverviewPageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.OverviewPageDescription = types.StringNull()
        }
    } else if val, ok := dataMap["overviewPageDescription"].(string); ok {
        data.OverviewPageDescription = types.StringValue(val)
    } else {
        data.OverviewPageDescription = types.StringNull()
    }
    if obj, ok := dataMap["pageDescription"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PageDescription = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PageDescription = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.PageDescription = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PageDescription = types.StringValue(string(jsonBytes))
            } else {
                data.PageDescription = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.PageDescription = types.StringNull()
        }
    } else if arr, ok := dataMap["pageDescription"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PageDescription = types.StringValue(string(jsonBytes))
        } else {
            data.PageDescription = types.StringNull()
        }
    } else if val, ok := dataMap["pageDescription"].(string); ok {
        data.PageDescription = types.StringValue(val)
    } else {
        data.PageDescription = types.StringNull()
    }
    if obj, ok := dataMap["pageTitle"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PageTitle = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PageTitle = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PageTitle = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PageTitle = types.StringValue(string(jsonBytes))
            } else {
                data.PageTitle = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PageTitle = types.StringValue(string(jsonBytes))
            } else {
                data.PageTitle = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PageTitle = types.StringValue(string(jsonBytes))
        } else {
            data.PageTitle = types.StringNull()
        }
    } else if arr, ok := dataMap["pageTitle"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PageTitle = types.StringValue(string(jsonBytes))
        } else {
            data.PageTitle = types.StringNull()
        }
    } else if val, ok := dataMap["pageTitle"].(string); ok {
        data.PageTitle = types.StringValue(val)
    } else {
        data.PageTitle = types.StringNull()
    }
    data.PrivateUserSessionLengthInHours = NumberFromAPI(data.PrivateUserSessionLengthInHours, dataMap["privateUserSessionLengthInHours"])
    if obj, ok := dataMap["projectId"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok {
            data.ProjectId = types.StringValue(val)
        } else {
            data.ProjectId = types.StringNull()
        }
    } else if val, ok := dataMap["projectId"].(string); ok {
        data.ProjectId = types.StringValue(val)
    } else {
        data.ProjectId = types.StringNull()
    }
    data.ReportDataInDays = NumberFromAPI(data.ReportDataInDays, dataMap["reportDataInDays"])
    if obj, ok := dataMap["reportPeriodType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportPeriodType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportPeriodType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportPeriodType = types.StringValue(string(jsonBytes))
            } else {
                data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportPeriodType = types.StringValue(string(jsonBytes))
            } else {
                data.ReportPeriodType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportPeriodType = types.StringValue(string(jsonBytes))
        } else {
            data.ReportPeriodType = types.StringNull()
        }
    } else if arr, ok := dataMap["reportPeriodType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportPeriodType = types.StringValue(string(jsonBytes))
        } else {
            data.ReportPeriodType = types.StringNull()
        }
    } else if val, ok := dataMap["reportPeriodType"].(string); ok {
        data.ReportPeriodType = types.StringValue(val)
    } else {
        data.ReportPeriodType = types.StringNull()
    }
    if obj, ok := dataMap["reportRecurringInterval"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportRecurringInterval = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportRecurringInterval = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ReportRecurringInterval = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ReportRecurringInterval = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["reportRecurringInterval"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportRecurringInterval = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ReportRecurringInterval = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["reportRecurringInterval"].(string); ok {
        data.ReportRecurringInterval = NewJSONSubsetValue(val)
    } else {
        data.ReportRecurringInterval = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["reportStartDateTime"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.ReportStartDateTime = NewRFC3339Value(val)
        } else {
            data.ReportStartDateTime = NewRFC3339Null()
        }
    } else if val, ok := dataMap["reportStartDateTime"].(string); ok && val != "" {
        data.ReportStartDateTime = NewRFC3339Value(val)
    } else {
        data.ReportStartDateTime = NewRFC3339Null()
    }
    if obj, ok := dataMap["reportTimezone"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ReportTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ReportTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ReportTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ReportTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ReportTimezone = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ReportTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ReportTimezone = types.StringNull()
        }
    } else if arr, ok := dataMap["reportTimezone"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ReportTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ReportTimezone = types.StringNull()
        }
    } else if val, ok := dataMap["reportTimezone"].(string); ok {
        data.ReportTimezone = types.StringValue(val)
    } else {
        data.ReportTimezone = types.StringNull()
    }
    if val, ok := dataMap["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    }
    if val, ok := dataMap["sendReportsToNewSubscribers"].(bool); ok {
        data.SendReportsToNewSubscribers = types.BoolValue(val)
    }
    if val, ok := dataMap["sendSubscriberNotifications"].(bool); ok {
        data.SendSubscriberNotifications = types.BoolValue(val)
    }
    if obj, ok := dataMap["serviceHours"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHours = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHours = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ServiceHours = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ServiceHours = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["serviceHours"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHours = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ServiceHours = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["serviceHours"].(string); ok {
        data.ServiceHours = NewJSONSubsetValue(val)
    } else {
        data.ServiceHours = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["serviceHoursHolidayCalendarId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHoursHolidayCalendarId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursHolidayCalendarId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if arr, ok := dataMap["serviceHoursHolidayCalendarId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHoursHolidayCalendarId = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursHolidayCalendarId = types.StringNull()
        }
    } else if val, ok := dataMap["serviceHoursHolidayCalendarId"].(string); ok {
        data.ServiceHoursHolidayCalendarId = types.StringValue(val)
    } else {
        data.ServiceHoursHolidayCalendarId = types.StringNull()
    }
    if obj, ok := dataMap["serviceHoursTimezone"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ServiceHoursTimezone = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
            } else {
                data.ServiceHoursTimezone = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if arr, ok := dataMap["serviceHoursTimezone"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ServiceHoursTimezone = types.StringValue(string(jsonBytes))
        } else {
            data.ServiceHoursTimezone = types.StringNull()
        }
    } else if val, ok := dataMap["serviceHoursTimezone"].(string); ok {
        data.ServiceHoursTimezone = types.StringValue(val)
    } else {
        data.ServiceHoursTimezone = types.StringNull()
    }
    data.ShowAnnouncementHistoryInDays = NumberFromAPI(data.ShowAnnouncementHistoryInDays, dataMap["showAnnouncementHistoryInDays"])
    if val, ok := dataMap["showAnnouncementsOnStatusPage"].(bool); ok {
        data.ShowAnnouncementsOnStatusPage = types.BoolValue(val)
    }
    data.ShowEpisodeHistoryInDays = NumberFromAPI(data.ShowEpisodeHistoryInDays, dataMap["showEpisodeHistoryInDays"])
    if val, ok := dataMap["showEpisodeLabelsOnStatusPage"].(bool); ok {
        data.ShowEpisodeLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showEpisodesOnStatusPage"].(bool); ok {
        data.ShowEpisodesOnStatusPage = types.BoolValue(val)
    }
    data.ShowIncidentHistoryInDays = NumberFromAPI(data.ShowIncidentHistoryInDays, dataMap["showIncidentHistoryInDays"])
    if val, ok := dataMap["showIncidentLabelsOnStatusPage"].(bool); ok {
        data.ShowIncidentLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showIncidentsOnStatusPage"].(bool); ok {
        data.ShowIncidentsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showOverallUptimePercentOnStatusPage"].(bool); ok {
        data.ShowOverallUptimePercentOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showRelatedIncidentsOnEpisodes"].(bool); ok {
        data.ShowRelatedIncidentsOnEpisodes = types.BoolValue(val)
    }
    data.ShowScheduledEventHistoryInDays = NumberFromAPI(data.ShowScheduledEventHistoryInDays, dataMap["showScheduledEventHistoryInDays"])
    if val, ok := dataMap["showScheduledEventLabelsOnStatusPage"].(bool); ok {
        data.ShowScheduledEventLabelsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showScheduledMaintenanceEventsOnStatusPage"].(bool); ok {
        data.ShowScheduledMaintenanceEventsOnStatusPage = types.BoolValue(val)
    }
    if val, ok := dataMap["showSubscriberPageOnStatusPage"].(bool); ok {
        data.ShowSubscriberPageOnStatusPage = types.BoolValue(val)
    }
    data.ShowUptimeHistoryInDays = NumberFromAPI(data.ShowUptimeHistoryInDays, dataMap["showUptimeHistoryInDays"])
    if obj, ok := dataMap["smtpConfigId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SmtpConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SmtpConfigId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SmtpConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SmtpConfigId = types.StringValue(string(jsonBytes))
            } else {
                data.SmtpConfigId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SmtpConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.SmtpConfigId = types.StringNull()
        }
    } else if arr, ok := dataMap["smtpConfigId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SmtpConfigId = types.StringValue(string(jsonBytes))
        } else {
            data.SmtpConfigId = types.StringNull()
        }
    } else if val, ok := dataMap["smtpConfigId"].(string); ok {
        data.SmtpConfigId = types.StringValue(val)
    } else {
        data.SmtpConfigId = types.StringNull()
    }
    if obj, ok := dataMap["subscriberEmailNotificationFooterText"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SubscriberEmailNotificationFooterText = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SubscriberEmailNotificationFooterText = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
            } else {
                data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
            } else {
                data.SubscriberEmailNotificationFooterText = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
        } else {
            data.SubscriberEmailNotificationFooterText = types.StringNull()
        }
    } else if arr, ok := dataMap["subscriberEmailNotificationFooterText"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SubscriberEmailNotificationFooterText = types.StringValue(string(jsonBytes))
        } else {
            data.SubscriberEmailNotificationFooterText = types.StringNull()
        }
    } else if val, ok := dataMap["subscriberEmailNotificationFooterText"].(string); ok {
        data.SubscriberEmailNotificationFooterText = types.StringValue(val)
    } else {
        data.SubscriberEmailNotificationFooterText = types.StringNull()
    }
    if obj, ok := dataMap["subscriberTimezones"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SubscriberTimezones = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SubscriberTimezones = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SubscriberTimezones = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SubscriberTimezones = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["subscriberTimezones"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SubscriberTimezones = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SubscriberTimezones = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["subscriberTimezones"].(string); ok {
        data.SubscriberTimezones = NewJSONSubsetValue(val)
    } else {
        data.SubscriberTimezones = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["theme"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Theme = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Theme = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Theme = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Theme = types.StringValue(string(jsonBytes))
            } else {
                data.Theme = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Theme = types.StringValue(string(jsonBytes))
            } else {
                data.Theme = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Theme = types.StringValue(string(jsonBytes))
        } else {
            data.Theme = types.StringNull()
        }
    } else if arr, ok := dataMap["theme"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Theme = types.StringValue(string(jsonBytes))
        } else {
            data.Theme = types.StringNull()
        }
    } else if val, ok := dataMap["theme"].(string); ok {
        data.Theme = types.StringValue(val)
    } else {
        data.Theme = types.StringNull()
    }
    if obj, ok := dataMap["visualTheme"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.VisualTheme = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.VisualTheme = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.VisualTheme = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.VisualTheme = types.StringValue(string(jsonBytes))
            } else {
                data.VisualTheme = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.VisualTheme = types.StringValue(string(jsonBytes))
            } else {
                data.VisualTheme = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.VisualTheme = types.StringValue(string(jsonBytes))
        } else {
            data.VisualTheme = types.StringNull()
        }
    } else if arr, ok := dataMap["visualTheme"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.VisualTheme = types.StringValue(string(jsonBytes))
        } else {
            data.VisualTheme = types.StringNull()
        }
    } else if val, ok := dataMap["visualTheme"].(string); ok {
        data.VisualTheme = types.StringValue(val)
    } else {
        data.VisualTheme = types.StringNull()
    }
    if obj, ok := dataMap["archivedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.ArchivedAt = NewRFC3339Value(val)
        } else {
            data.ArchivedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["archivedAt"].(string); ok && val != "" {
        data.ArchivedAt = NewRFC3339Value(val)
    } else {
        data.ArchivedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["archivedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ArchivedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ArchivedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ArchivedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.ArchivedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["archivedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ArchivedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.ArchivedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["archivedByUserId"].(string); ok {
        data.ArchivedByUserId = types.StringValue(val)
    } else {
        data.ArchivedByUserId = types.StringNull()
    }
    if obj, ok := dataMap["createdAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.CreatedAt = NewRFC3339Value(val)
        } else {
            data.CreatedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["createdAt"].(string); ok && val != "" {
        data.CreatedAt = NewRFC3339Value(val)
    } else {
        data.CreatedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["createdByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorId"].(string); ok {
        data.CreatedByActorId = types.StringValue(val)
    } else {
        data.CreatedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["createdByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["createdByActorType"].(string); ok {
        data.CreatedByActorType = types.StringValue(val)
    } else {
        data.CreatedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["createdByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CreatedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CreatedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CreatedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.CreatedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["createdByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CreatedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.CreatedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["createdByUserId"].(string); ok {
        data.CreatedByUserId = types.StringValue(val)
    } else {
        data.CreatedByUserId = types.StringNull()
    }
    if val, ok := dataMap["isOwnerNotifiedOfResourceCreation"].(bool); ok {
        data.IsOwnerNotifiedOfResourceCreation = types.BoolValue(val)
    }
    if obj, ok := dataMap["lastModifiedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.LastModifiedAt = NewRFC3339Value(val)
        } else {
            data.LastModifiedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["lastModifiedAt"].(string); ok && val != "" {
        data.LastModifiedAt = NewRFC3339Value(val)
    } else {
        data.LastModifiedAt = NewRFC3339Null()
    }
    if obj, ok := dataMap["lastModifiedByActorId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorId"].(string); ok {
        data.LastModifiedByActorId = types.StringValue(val)
    } else {
        data.LastModifiedByActorId = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByActorType"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByActorType = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByActorType = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByActorType"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByActorType = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByActorType = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByActorType"].(string); ok {
        data.LastModifiedByActorType = types.StringValue(val)
    } else {
        data.LastModifiedByActorType = types.StringNull()
    }
    if obj, ok := dataMap["lastModifiedByUserId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.LastModifiedByUserId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
            } else {
                data.LastModifiedByUserId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if arr, ok := dataMap["lastModifiedByUserId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.LastModifiedByUserId = types.StringValue(string(jsonBytes))
        } else {
            data.LastModifiedByUserId = types.StringNull()
        }
    } else if val, ok := dataMap["lastModifiedByUserId"].(string); ok {
        data.LastModifiedByUserId = types.StringValue(val)
    } else {
        data.LastModifiedByUserId = types.StringNull()
    }
    if obj, ok := dataMap["slug"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Slug = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Slug = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Slug = types.StringValue(string(jsonBytes))
            } else {
                data.Slug = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Slug = types.StringValue(string(jsonBytes))
            } else {
                data.Slug = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if arr, ok := dataMap["slug"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Slug = types.StringValue(string(jsonBytes))
        } else {
            data.Slug = types.StringNull()
        }
    } else if val, ok := dataMap["slug"].(string); ok {
        data.Slug = types.StringValue(val)
    } else {
        data.Slug = types.StringNull()
    }
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    data.Id = state.Id

    // Unconfigured attributes keep their planned value; see keepPlannedValues.
    r.keepPlannedValues(&data, &plan, &config)

    // What this update added to a list OneUptime adds to as well is there, and what it took off is gone (see entries.go).
    resp.Diagnostics.Append(listChanges.Check("labels", data.Labels)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // A list OneUptime adds to as well holds the entries the configuration declares (see entries.go).
    resp.Diagnostics.Append(r.heldEntriesAfterWrite(ctx, req.Private, &data, &plan, &config, false).Write(ctx, resp.Private)...)

    // What this update wrote is what the configuration says now (see importsettle.go).
    resp.Diagnostics.Append(KeepImportedFromServer(ctx, resp.Private, writtenFromConfig)...)

    // Save updated data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // A text OneUptime keeps in another spelling stays as the configuration writes it (see spelling.go).
    resp.Diagnostics.Append(KeepSpellingAfterWrite(ctx, req.Plan, &req.State, &resp.State, req.Private, resp.Private)...)
}

func (r *StatusPageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var data StatusPageResourceModel

    // Read Terraform prior state data into the model
    resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // Make API call
    httpResp, err := r.client.Delete(ctx, "/status-page/" + data.Id.ValueString() + "")
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete status_page, got error: %s", err))
        return
    }

    // A failed delete must keep the resource in state — silently dropping it
    // orphans real infrastructure. 404 means it is already gone.
    if httpResp.StatusCode >= 400 && httpResp.StatusCode != http.StatusNotFound {
        err = r.client.ParseResponse(httpResp, nil)
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to delete status_page: %s", err))
        return
    }
    if httpResp.Body != nil {
        httpResp.Body.Close()
    }

    // Nothing is remembered of a record that is gone (see spelling.go).
    ForgetSpellings(data.Id.ValueString())
}


func (r *StatusPageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
    // These hold the record as OneUptime keeps it, keys it fills in itself
    // included, until an update writes them (see importsettle.go).
    resp.Diagnostics.Append(MarkImportedFromServer(ctx, resp.Private, []string{"custom_fields", "enabled_languages", "report_recurring_interval", "service_hours", "subscriber_timezones"})...)

    // An import adopts the record's entries of each list OneUptime adds to as well (see entries.go).
    if r.client.HoldsDeclaredEntries() {
        resp.Diagnostics.Append(DeclaredEntries{"labels": true}.Write(ctx, resp.Private)...)
    }
}


// keepPlannedValues puts back, after a create or an update, the planned value
// of each optional attribute the configuration leaves out. The server keeps
// some of these up to date on its own (when it last checked a heartbeat, the
// status a probe last reported...), so the value read back after the write can
// already differ from the plan, and Terraform would fail the apply with
// "Provider produced inconsistent result after apply". The next refresh reads
// the server's value, which is never a diff for an attribute nobody configured.
func (r *StatusPageResource) keepPlannedValues(data *StatusPageResourceModel, plan *StatusPageResourceModel, config *StatusPageResourceModel) {
    if config.AllowSubscribersToChooseEventTypes.IsNull() && !plan.AllowSubscribersToChooseEventTypes.IsUnknown() {
        data.AllowSubscribersToChooseEventTypes = plan.AllowSubscribersToChooseEventTypes
    }
    if config.AllowSubscribersToChooseResources.IsNull() && !plan.AllowSubscribersToChooseResources.IsUnknown() {
        data.AllowSubscribersToChooseResources = plan.AllowSubscribersToChooseResources
    }
    if config.AllowedSubscriberEmailDomains.IsNull() && !plan.AllowedSubscriberEmailDomains.IsUnknown() {
        data.AllowedSubscriberEmailDomains = plan.AllowedSubscriberEmailDomains
    }
    if config.CallSmsConfigId.IsNull() && !plan.CallSmsConfigId.IsUnknown() {
        data.CallSmsConfigId = plan.CallSmsConfigId
    }
    if config.CopyrightText.IsNull() && !plan.CopyrightText.IsUnknown() {
        data.CopyrightText = plan.CopyrightText
    }
    if config.CoverImageAltText.IsNull() && !plan.CoverImageAltText.IsUnknown() {
        data.CoverImageAltText = plan.CoverImageAltText
    }
    if config.CoverImageFileId.IsNull() && !plan.CoverImageFileId.IsUnknown() {
        data.CoverImageFileId = plan.CoverImageFileId
    }
    if config.CustomCss.IsNull() && !plan.CustomCss.IsUnknown() {
        data.CustomCss = plan.CustomCss
    }
    if config.CustomFields.IsNull() && !plan.CustomFields.IsUnknown() {
        data.CustomFields = plan.CustomFields
    }
    if config.CustomJavaScript.IsNull() && !plan.CustomJavaScript.IsUnknown() {
        data.CustomJavaScript = plan.CustomJavaScript
    }
    if config.DarkThemeLogoFileId.IsNull() && !plan.DarkThemeLogoFileId.IsUnknown() {
        data.DarkThemeLogoFileId = plan.DarkThemeLogoFileId
    }
    if config.DefaultBarColor.IsNull() && !plan.DefaultBarColor.IsUnknown() {
        data.DefaultBarColor = plan.DefaultBarColor
    }
    if config.DefaultLanguage.IsNull() && !plan.DefaultLanguage.IsUnknown() {
        data.DefaultLanguage = plan.DefaultLanguage
    }
    if config.Description.IsNull() && !plan.Description.IsUnknown() {
        data.Description = plan.Description
    }
    if config.DowntimeMonitorStatuses.IsNull() && !plan.DowntimeMonitorStatuses.IsUnknown() {
        data.DowntimeMonitorStatuses = plan.DowntimeMonitorStatuses
    }
    if config.EmbeddedOverallStatusToken.IsNull() && !plan.EmbeddedOverallStatusToken.IsUnknown() {
        data.EmbeddedOverallStatusToken = plan.EmbeddedOverallStatusToken
    }
    if config.EnableCustomSubscriberEmailNotificationFooterText.IsNull() && !plan.EnableCustomSubscriberEmailNotificationFooterText.IsUnknown() {
        data.EnableCustomSubscriberEmailNotificationFooterText = plan.EnableCustomSubscriberEmailNotificationFooterText
    }
    if config.EnableEmailSubscribers.IsNull() && !plan.EnableEmailSubscribers.IsUnknown() {
        data.EnableEmailSubscribers = plan.EnableEmailSubscribers
    }
    if config.EnableEmbeddedOverallStatus.IsNull() && !plan.EnableEmbeddedOverallStatus.IsUnknown() {
        data.EnableEmbeddedOverallStatus = plan.EnableEmbeddedOverallStatus
    }
    if config.EnableMagicLinkLogin.IsNull() && !plan.EnableMagicLinkLogin.IsUnknown() {
        data.EnableMagicLinkLogin = plan.EnableMagicLinkLogin
    }
    if config.EnableMasterPassword.IsNull() && !plan.EnableMasterPassword.IsUnknown() {
        data.EnableMasterPassword = plan.EnableMasterPassword
    }
    if config.EnableMcpServer.IsNull() && !plan.EnableMcpServer.IsUnknown() {
        data.EnableMcpServer = plan.EnableMcpServer
    }
    if config.EnableMicrosoftTeamsSubscribers.IsNull() && !plan.EnableMicrosoftTeamsSubscribers.IsUnknown() {
        data.EnableMicrosoftTeamsSubscribers = plan.EnableMicrosoftTeamsSubscribers
    }
    if config.EnableSearchEngineIndexing.IsNull() && !plan.EnableSearchEngineIndexing.IsUnknown() {
        data.EnableSearchEngineIndexing = plan.EnableSearchEngineIndexing
    }
    if config.EnableSlackSubscribers.IsNull() && !plan.EnableSlackSubscribers.IsUnknown() {
        data.EnableSlackSubscribers = plan.EnableSlackSubscribers
    }
    if config.EnableSmsSubscribers.IsNull() && !plan.EnableSmsSubscribers.IsUnknown() {
        data.EnableSmsSubscribers = plan.EnableSmsSubscribers
    }
    if config.EnableWebhookSubscribers.IsNull() && !plan.EnableWebhookSubscribers.IsUnknown() {
        data.EnableWebhookSubscribers = plan.EnableWebhookSubscribers
    }
    if config.EnabledLanguages.IsNull() && !plan.EnabledLanguages.IsUnknown() {
        data.EnabledLanguages = plan.EnabledLanguages
    }
    if config.FaviconFileId.IsNull() && !plan.FaviconFileId.IsUnknown() {
        data.FaviconFileId = plan.FaviconFileId
    }
    if config.FooterHtml.IsNull() && !plan.FooterHtml.IsUnknown() {
        data.FooterHtml = plan.FooterHtml
    }
    if config.Forms.IsNull() && !plan.Forms.IsUnknown() {
        data.Forms = plan.Forms
    }
    if config.GroupIncidentsByEpisode.IsNull() && !plan.GroupIncidentsByEpisode.IsUnknown() {
        data.GroupIncidentsByEpisode = plan.GroupIncidentsByEpisode
    }
    if config.HeaderHtml.IsNull() && !plan.HeaderHtml.IsUnknown() {
        data.HeaderHtml = plan.HeaderHtml
    }
    if config.HidePoweredByOneUptimeBranding.IsNull() && !plan.HidePoweredByOneUptimeBranding.IsUnknown() {
        data.HidePoweredByOneUptimeBranding = plan.HidePoweredByOneUptimeBranding
    }
    if config.IpWhitelist.IsNull() && !plan.IpWhitelist.IsUnknown() {
        data.IpWhitelist = plan.IpWhitelist
    }
    if config.IsArchived.IsNull() && !plan.IsArchived.IsUnknown() {
        data.IsArchived = plan.IsArchived
    }
    if config.IsPublicStatusPage.IsNull() && !plan.IsPublicStatusPage.IsUnknown() {
        data.IsPublicStatusPage = plan.IsPublicStatusPage
    }
    if config.IsReportEnabled.IsNull() && !plan.IsReportEnabled.IsUnknown() {
        data.IsReportEnabled = plan.IsReportEnabled
    }
    if config.Labels.IsNull() && !plan.Labels.IsUnknown() {
        data.Labels = plan.Labels
    }
    if config.LimitSubscribersToPrivateUsers.IsNull() && !plan.LimitSubscribersToPrivateUsers.IsUnknown() {
        data.LimitSubscribersToPrivateUsers = plan.LimitSubscribersToPrivateUsers
    }
    if config.LogoAltText.IsNull() && !plan.LogoAltText.IsUnknown() {
        data.LogoAltText = plan.LogoAltText
    }
    if config.LogoFileId.IsNull() && !plan.LogoFileId.IsUnknown() {
        data.LogoFileId = plan.LogoFileId
    }
    if config.MasterPassword.IsNull() && !plan.MasterPassword.IsUnknown() {
        data.MasterPassword = plan.MasterPassword
    }
    if config.OnlyShowScopedIncidents.IsNull() && !plan.OnlyShowScopedIncidents.IsUnknown() {
        data.OnlyShowScopedIncidents = plan.OnlyShowScopedIncidents
    }
    if config.OverallUptimePercentPrecision.IsNull() && !plan.OverallUptimePercentPrecision.IsUnknown() {
        data.OverallUptimePercentPrecision = plan.OverallUptimePercentPrecision
    }
    if config.OverviewPageDescription.IsNull() && !plan.OverviewPageDescription.IsUnknown() {
        data.OverviewPageDescription = plan.OverviewPageDescription
    }
    if config.PageDescription.IsNull() && !plan.PageDescription.IsUnknown() {
        data.PageDescription = plan.PageDescription
    }
    if config.PageTitle.IsNull() && !plan.PageTitle.IsUnknown() {
        data.PageTitle = plan.PageTitle
    }
    if config.PrivateUserSessionLengthInHours.IsNull() && !plan.PrivateUserSessionLengthInHours.IsUnknown() {
        data.PrivateUserSessionLengthInHours = plan.PrivateUserSessionLengthInHours
    }
    if config.ReportDataInDays.IsNull() && !plan.ReportDataInDays.IsUnknown() {
        data.ReportDataInDays = plan.ReportDataInDays
    }
    if config.ReportPeriodType.IsNull() && !plan.ReportPeriodType.IsUnknown() {
        data.ReportPeriodType = plan.ReportPeriodType
    }
    if config.ReportRecurringInterval.IsNull() && !plan.ReportRecurringInterval.IsUnknown() {
        data.ReportRecurringInterval = plan.ReportRecurringInterval
    }
    if config.ReportStartDateTime.IsNull() && !plan.ReportStartDateTime.IsUnknown() {
        data.ReportStartDateTime = plan.ReportStartDateTime
    }
    if config.ReportTimezone.IsNull() && !plan.ReportTimezone.IsUnknown() {
        data.ReportTimezone = plan.ReportTimezone
    }
    if config.RequireSsoForLogin.IsNull() && !plan.RequireSsoForLogin.IsUnknown() {
        data.RequireSsoForLogin = plan.RequireSsoForLogin
    }
    if config.SendReportsToNewSubscribers.IsNull() && !plan.SendReportsToNewSubscribers.IsUnknown() {
        data.SendReportsToNewSubscribers = plan.SendReportsToNewSubscribers
    }
    if config.SendSubscriberNotifications.IsNull() && !plan.SendSubscriberNotifications.IsUnknown() {
        data.SendSubscriberNotifications = plan.SendSubscriberNotifications
    }
    if config.ServiceHours.IsNull() && !plan.ServiceHours.IsUnknown() {
        data.ServiceHours = plan.ServiceHours
    }
    if config.ServiceHoursHolidayCalendarId.IsNull() && !plan.ServiceHoursHolidayCalendarId.IsUnknown() {
        data.ServiceHoursHolidayCalendarId = plan.ServiceHoursHolidayCalendarId
    }
    if config.ServiceHoursTimezone.IsNull() && !plan.ServiceHoursTimezone.IsUnknown() {
        data.ServiceHoursTimezone = plan.ServiceHoursTimezone
    }
    if config.ShowAnnouncementHistoryInDays.IsNull() && !plan.ShowAnnouncementHistoryInDays.IsUnknown() {
        data.ShowAnnouncementHistoryInDays = plan.ShowAnnouncementHistoryInDays
    }
    if config.ShowAnnouncementsOnStatusPage.IsNull() && !plan.ShowAnnouncementsOnStatusPage.IsUnknown() {
        data.ShowAnnouncementsOnStatusPage = plan.ShowAnnouncementsOnStatusPage
    }
    if config.ShowEpisodeHistoryInDays.IsNull() && !plan.ShowEpisodeHistoryInDays.IsUnknown() {
        data.ShowEpisodeHistoryInDays = plan.ShowEpisodeHistoryInDays
    }
    if config.ShowEpisodeLabelsOnStatusPage.IsNull() && !plan.ShowEpisodeLabelsOnStatusPage.IsUnknown() {
        data.ShowEpisodeLabelsOnStatusPage = plan.ShowEpisodeLabelsOnStatusPage
    }
    if config.ShowEpisodesOnStatusPage.IsNull() && !plan.ShowEpisodesOnStatusPage.IsUnknown() {
        data.ShowEpisodesOnStatusPage = plan.ShowEpisodesOnStatusPage
    }
    if config.ShowIncidentHistoryInDays.IsNull() && !plan.ShowIncidentHistoryInDays.IsUnknown() {
        data.ShowIncidentHistoryInDays = plan.ShowIncidentHistoryInDays
    }
    if config.ShowIncidentLabelsOnStatusPage.IsNull() && !plan.ShowIncidentLabelsOnStatusPage.IsUnknown() {
        data.ShowIncidentLabelsOnStatusPage = plan.ShowIncidentLabelsOnStatusPage
    }
    if config.ShowIncidentsOnStatusPage.IsNull() && !plan.ShowIncidentsOnStatusPage.IsUnknown() {
        data.ShowIncidentsOnStatusPage = plan.ShowIncidentsOnStatusPage
    }
    if config.ShowOverallUptimePercentOnStatusPage.IsNull() && !plan.ShowOverallUptimePercentOnStatusPage.IsUnknown() {
        data.ShowOverallUptimePercentOnStatusPage = plan.ShowOverallUptimePercentOnStatusPage
    }
    if config.ShowRelatedIncidentsOnEpisodes.IsNull() && !plan.ShowRelatedIncidentsOnEpisodes.IsUnknown() {
        data.ShowRelatedIncidentsOnEpisodes = plan.ShowRelatedIncidentsOnEpisodes
    }
    if config.ShowScheduledEventHistoryInDays.IsNull() && !plan.ShowScheduledEventHistoryInDays.IsUnknown() {
        data.ShowScheduledEventHistoryInDays = plan.ShowScheduledEventHistoryInDays
    }
    if config.ShowScheduledEventLabelsOnStatusPage.IsNull() && !plan.ShowScheduledEventLabelsOnStatusPage.IsUnknown() {
        data.ShowScheduledEventLabelsOnStatusPage = plan.ShowScheduledEventLabelsOnStatusPage
    }
    if config.ShowScheduledMaintenanceEventsOnStatusPage.IsNull() && !plan.ShowScheduledMaintenanceEventsOnStatusPage.IsUnknown() {
        data.ShowScheduledMaintenanceEventsOnStatusPage = plan.ShowScheduledMaintenanceEventsOnStatusPage
    }
    if config.ShowSubscriberPageOnStatusPage.IsNull() && !plan.ShowSubscriberPageOnStatusPage.IsUnknown() {
        data.ShowSubscriberPageOnStatusPage = plan.ShowSubscriberPageOnStatusPage
    }
    if config.ShowUptimeHistoryInDays.IsNull() && !plan.ShowUptimeHistoryInDays.IsUnknown() {
        data.ShowUptimeHistoryInDays = plan.ShowUptimeHistoryInDays
    }
    if config.SmtpConfigId.IsNull() && !plan.SmtpConfigId.IsUnknown() {
        data.SmtpConfigId = plan.SmtpConfigId
    }
    if config.SubscriberEmailNotificationFooterText.IsNull() && !plan.SubscriberEmailNotificationFooterText.IsUnknown() {
        data.SubscriberEmailNotificationFooterText = plan.SubscriberEmailNotificationFooterText
    }
    if config.SubscriberTimezones.IsNull() && !plan.SubscriberTimezones.IsUnknown() {
        data.SubscriberTimezones = plan.SubscriberTimezones
    }
    if config.Theme.IsNull() && !plan.Theme.IsUnknown() {
        data.Theme = plan.Theme
    }
    if config.VisualTheme.IsNull() && !plan.VisualTheme.IsUnknown() {
        data.VisualTheme = plan.VisualTheme
    }
}

// heldEntriesAfterRead holds each list OneUptime adds to as well (labels) to
// the entries the configuration declares that the record still has, after
// a read (see entries.go).
func (r *StatusPageResource) heldEntriesAfterRead(ctx context.Context, private PrivateState, data *StatusPageResourceModel, prior *StatusPageResourceModel) {
    declared := ReadDeclaredEntries(ctx, private)
    data.Labels = SetEntriesAfterRead(r.client, declared, "labels", prior.Labels, data.Labels)
}

// heldEntriesAfterWrite is the state of each such list after a create or an
// update, and which of them the configuration declares from then on (see
// entries.go): the caller keeps them in the private state.
func (r *StatusPageResource) heldEntriesAfterWrite(ctx context.Context, before PrivateState, data *StatusPageResourceModel, plan *StatusPageResourceModel, config *StatusPageResourceModel, isCreate bool) DeclaredEntries {
    declared := DeclaredEntries{}
    if !isCreate {
        declared = ReadDeclaredEntries(ctx, before)
    }
    var isDeclared bool
    data.Labels, isDeclared = SetEntriesAfterWrite(r.client, isCreate, declared["labels"], config.Labels, plan.Labels, data.Labels)
    declared["labels"] = isDeclared
    return declared
}

// Helper method to convert Terraform map to Go interface{}
func (r *StatusPageResource) convertTerraformMapToInterface(terraformMap types.Map) interface{} {
    if terraformMap.IsNull() || terraformMap.IsUnknown() {
        return nil
    }
    
    result := make(map[string]string)
    terraformMap.ElementsAs(context.Background(), &result, false)
    
    // Convert map[string]string to map[string]interface{}
    interfaceResult := make(map[string]interface{})
    for key, value := range result {
        interfaceResult[key] = value
    }
    
    return interfaceResult
}

// Helper method to convert Terraform list to Go interface{}
func (r *StatusPageResource) convertTerraformListToInterface(terraformList types.List) interface{} {
    if terraformList.IsNull() || terraformList.IsUnknown() {
        return nil
    }

    var stringList []string
    terraformList.ElementsAs(context.Background(), &stringList, false)

    // Convert string array to OneUptime format with _id fields
    var result []interface{}
    for _, str := range stringList {
        if str != "" {
            result = append(result, map[string]interface{}{
                "_id": str,
            })
        }
    }
    return result
}

// Helper method to convert Terraform set to Go interface{}
func (r *StatusPageResource) convertTerraformSetToInterface(terraformSet types.Set) interface{} {
    if terraformSet.IsNull() || terraformSet.IsUnknown() {
        return nil
    }

    var stringList []string
    terraformSet.ElementsAs(context.Background(), &stringList, false)

    // Convert string array to OneUptime format with _id fields
    var result []interface{}
    for _, str := range stringList {
        if str != "" {
            result = append(result, map[string]interface{}{
                "_id": str,
            })
        }
    }
    return result
}


// Helper method to parse JSON field for complex objects
func (r *StatusPageResource) parseJSONField(terraformString basetypes.StringValuable) interface{} {
    sv, _ := terraformString.ToStringValue(context.Background())
    if sv.IsNull() || sv.IsUnknown() || sv.ValueString() == "" {
        return nil
    }

    var result interface{}
    if err := json.Unmarshal([]byte(sv.ValueString()), &result); err != nil {
        // If JSON parsing fails, return the raw string
        return sv.ValueString()
    }

    return result
}

// Normalize URL wrapper objects to avoid drift (e.g., trailing slash differences).
func (r *StatusPageResource) normalizeURLWrappers(value interface{}) interface{} {
    switch v := value.(type) {
    case map[string]interface{}:
        if typeStr, ok := v["_type"].(string); ok && typeStr == "URL" {
            if val, ok := v["value"].(string); ok {
                v["value"] = r.normalizeURLString(val)
            }
        }
        for key, child := range v {
            v[key] = r.normalizeURLWrappers(child)
        }
        return v
    case []interface{}:
        for i, child := range v {
            v[i] = r.normalizeURLWrappers(child)
        }
        return v
    default:
        return v
    }
}

func (r *StatusPageResource) normalizeURLString(value string) string {
    parsed, err := url.Parse(value)
    if err != nil {
        return value
    }
    if parsed.Path == "/" && parsed.RawQuery == "" && parsed.Fragment == "" {
        return strings.TrimSuffix(value, "/")
    }
    return value
}

// Helper method to convert *big.Float to float64 for JSON serialization
func (r *StatusPageResource) bigFloatToFloat64(bf *big.Float) interface{} {
    if bf == nil {
        return nil
    }
    f, _ := bf.Float64()
    return f
}

// Helper method to check if a type string is a valid OneUptime ObjectType.
// The registry itself lives in objecttypes.go, shared across the package.
func (r *StatusPageResource) isValidOneUptimeObjectType(typeStr string) bool {
    return ValidOneUptimeObjectTypes[typeStr]
}
