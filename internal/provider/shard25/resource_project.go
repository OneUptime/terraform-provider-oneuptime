package shard25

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
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
    "github.com/hashicorp/terraform-plugin-framework/schema/validator"
    "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &ProjectResource{}
var _ resource.ResourceWithImportState = &ProjectResource{}
var _ resource.ResourceWithModifyPlan = &ProjectResource{}

func NewProjectResource() resource.Resource {
    return &ProjectResource{}
}

// ProjectResource defines the resource implementation.
type ProjectResource struct {
    client *Client
}

// ProjectResourceModel describes the resource data model.
type ProjectResourceModel struct {
    Id types.String `tfsdk:"id"`
    AlertEpisodeNumberPrefix types.String `tfsdk:"alert_episode_number_prefix"`
    AlertEpisodeNumbersStartAt types.Number `tfsdk:"alert_episode_numbers_start_at"`
    AlertNumberPrefix types.String `tfsdk:"alert_number_prefix"`
    AlertNumbersStartAt types.Number `tfsdk:"alert_numbers_start_at"`
    AuditLogsRetentionInDays types.Number `tfsdk:"audit_logs_retention_in_days"`
    AutoArchiveNonActionableExceptions types.Bool `tfsdk:"auto_archive_non_actionable_exceptions"`
    BusinessDetails types.String `tfsdk:"business_details"`
    BusinessDetailsCountry types.String `tfsdk:"business_details_country"`
    EnableAiInsights types.Bool `tfsdk:"enable_ai_insights"`
    EnableAuditLogs types.Bool `tfsdk:"enable_audit_logs"`
    EnableAutomaticAlertInvestigation types.Bool `tfsdk:"enable_automatic_alert_investigation"`
    EnableAutomaticAlertRemediation types.Bool `tfsdk:"enable_automatic_alert_remediation"`
    EnableAutomaticDataSecurityAi types.Bool `tfsdk:"enable_automatic_data_security_ai"`
    EnableAutomaticExceptionRemediation types.Bool `tfsdk:"enable_automatic_exception_remediation"`
    EnableAutomaticIncidentInvestigation types.Bool `tfsdk:"enable_automatic_incident_investigation"`
    EnableAutomaticIncidentRemediation types.Bool `tfsdk:"enable_automatic_incident_remediation"`
    EnableAutomaticLogRemediation types.Bool `tfsdk:"enable_automatic_log_remediation"`
    EnableAutomaticMetricRemediation types.Bool `tfsdk:"enable_automatic_metric_remediation"`
    EnableAutomaticPostmortemDraft types.Bool `tfsdk:"enable_automatic_postmortem_draft"`
    EnableAutomaticProfileRemediation types.Bool `tfsdk:"enable_automatic_profile_remediation"`
    EnableAutomaticSecurityCaseResponse types.Bool `tfsdk:"enable_automatic_security_case_response"`
    EnableAutomaticSecurityCaseTriage types.Bool `tfsdk:"enable_automatic_security_case_triage"`
    EnableAutomaticTraceRemediation types.Bool `tfsdk:"enable_automatic_trace_remediation"`
    EnableExceptionInsights types.Bool `tfsdk:"enable_exception_insights"`
    EnableInsightFixTasks types.Bool `tfsdk:"enable_insight_fix_tasks"`
    EnableLogInsights types.Bool `tfsdk:"enable_log_insights"`
    EnableMetricInsights types.Bool `tfsdk:"enable_metric_insights"`
    EnableProfileInsights types.Bool `tfsdk:"enable_profile_insights"`
    EnableSecurityCaseAiRespondsFirst types.Bool `tfsdk:"enable_security_case_ai_responds_first"`
    EnableSecurityRiskCases types.Bool `tfsdk:"enable_security_risk_cases"`
    EnableTraceInsights types.Bool `tfsdk:"enable_trace_insights"`
    FinanceAccountingEmail types.String `tfsdk:"finance_accounting_email"`
    IncidentEpisodeNumberPrefix types.String `tfsdk:"incident_episode_number_prefix"`
    IncidentEpisodeNumbersStartAt types.Number `tfsdk:"incident_episode_numbers_start_at"`
    IncidentNumberPrefix types.String `tfsdk:"incident_number_prefix"`
    IncidentNumbersStartAt types.Number `tfsdk:"incident_numbers_start_at"`
    IsFeatureFlagMonitorGroupsEnabled types.Bool `tfsdk:"is_feature_flag_monitor_groups_enabled"`
    IsSessionReplayAllowed types.Bool `tfsdk:"is_session_replay_allowed"`
    MarkSecurityCaseContainedWhenVerified types.Bool `tfsdk:"mark_security_case_contained_when_verified"`
    Name types.String `tfsdk:"name"`
    PaymentProviderPlanId types.String `tfsdk:"payment_provider_plan_id"`
    PaymentProviderPromoCode types.String `tfsdk:"payment_provider_promo_code"`
    RecordAndTranscribeIncidentCalls types.Bool `tfsdk:"record_and_transcribe_incident_calls"`
    RequireUniqueNames types.Bool `tfsdk:"require_unique_names"`
    ScheduledMaintenanceNumberPrefix types.String `tfsdk:"scheduled_maintenance_number_prefix"`
    ScheduledMaintenanceNumbersStartAt types.Number `tfsdk:"scheduled_maintenance_numbers_start_at"`
    SecurityAccessLogFormat types.String `tfsdk:"security_access_log_format"`
    SecurityAutomaticResponseMaxBlocksPerHour types.Number `tfsdk:"security_automatic_response_max_blocks_per_hour"`
    SecurityCaseAiAccountsMode types.String `tfsdk:"security_case_ai_accounts_mode"`
    SecurityCaseAiCaseMode types.String `tfsdk:"security_case_ai_case_mode"`
    SecurityCaseAiCloseMode types.String `tfsdk:"security_case_ai_close_mode"`
    SecurityCaseAiCodeMode types.String `tfsdk:"security_case_ai_code_mode"`
    SecurityCaseAiEdgeMode types.String `tfsdk:"security_case_ai_edge_mode"`
    SecurityCaseAiHoldBelowPriorityId types.String `tfsdk:"security_case_ai_hold_below_priority_id"`
    SecurityCaseAiHoldMinutes types.Number `tfsdk:"security_case_ai_hold_minutes"`
    SecurityCaseAiHostsMode types.String `tfsdk:"security_case_ai_hosts_mode"`
    SecurityCaseNumberPrefix types.String `tfsdk:"security_case_number_prefix"`
    SecurityCaseNumbersStartAt types.Number `tfsdk:"security_case_numbers_start_at"`
    SecurityReadAccessLogForwardedFor types.Bool `tfsdk:"security_read_access_log_forwarded_for"`
    SecurityRiskCaseThreshold types.Number `tfsdk:"security_risk_case_threshold"`
    SecurityTrustOwnLoadBalancers types.Bool `tfsdk:"security_trust_own_load_balancers"`
    SecurityTrustPrivateAddresses types.Bool `tfsdk:"security_trust_private_addresses"`
    SecurityTrustedProxies types.String `tfsdk:"security_trusted_proxies"`
    SendInvoicesByEmail types.Bool `tfsdk:"send_invoices_by_email"`
    StoreSystemEventsInAuditLogs types.Bool `tfsdk:"store_system_events_in_audit_logs"`
    UseGlobalRunners types.Bool `tfsdk:"use_global_runners"`
    UtmContent types.String `tfsdk:"utm_content"`
    AcknowledgeLinkedAlertsWhenIncidentAcknowledged types.Bool `tfsdk:"acknowledge_linked_alerts_when_incident_acknowledged"`
    AiContext types.String `tfsdk:"ai_context"`
    AiDailyAutonomousTokenLimit types.Number `tfsdk:"ai_daily_autonomous_token_limit"`
    AiDailyFixTaskLimit types.Number `tfsdk:"ai_daily_fix_task_limit"`
    AiDailySpendLimitInUsd types.Number `tfsdk:"ai_daily_spend_limit_in_usd"`
    AiDailyTokenLimit types.Number `tfsdk:"ai_daily_token_limit"`
    AiMaxConcurrentInvestigations types.Number `tfsdk:"ai_max_concurrent_investigations"`
    AiRunCommandTimeLimitInMinutes types.Number `tfsdk:"ai_run_command_time_limit_in_minutes"`
    AiRunMaxModelCalls types.Number `tfsdk:"ai_run_max_model_calls"`
    AiRunMaxTokens types.Number `tfsdk:"ai_run_max_tokens"`
    AiRunMaxToolCalls types.Number `tfsdk:"ai_run_max_tool_calls"`
    AiRunTimeLimitInMinutes types.Number `tfsdk:"ai_run_time_limit_in_minutes"`
    AlertAiDailyAutonomousTokenLimit types.Number `tfsdk:"alert_ai_daily_autonomous_token_limit"`
    AlertAiDailyFixTaskLimit types.Number `tfsdk:"alert_ai_daily_fix_task_limit"`
    AlertAiInvestigationTimeLimitInMinutes types.Number `tfsdk:"alert_ai_investigation_time_limit_in_minutes"`
    AlertAiMaxConcurrentInvestigations types.Number `tfsdk:"alert_ai_max_concurrent_investigations"`
    AlertInvestigationDedupeWindowMinutes types.Number `tfsdk:"alert_investigation_dedupe_window_minutes"`
    AlertInvestigationMinimumSeverityId types.String `tfsdk:"alert_investigation_minimum_severity_id"`
    AlertRetentionInDays types.Number `tfsdk:"alert_retention_in_days"`
    AutoAiRechargeByBalanceInUsd types.Number `tfsdk:"auto_ai_recharge_by_balance_in_usd"`
    AutoRechargeAiWhenCurrentBalanceFallsInUsd types.Number `tfsdk:"auto_recharge_ai_when_current_balance_falls_in_usd"`
    AutoRechargeSmsOrCallByBalanceInUsd types.Number `tfsdk:"auto_recharge_sms_or_call_by_balance_in_usd"`
    AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd types.Number `tfsdk:"auto_recharge_sms_or_call_when_current_balance_falls_in_usd"`
    CallMessageTemplate types.String `tfsdk:"call_message_template"`
    CallVoice types.String `tfsdk:"call_voice"`
    DefaultMetricCardinalityBudget types.Number `tfsdk:"default_metric_cardinality_budget"`
    DefaultMetricDownsamplingRetentionDays JSONSubsetValue `tfsdk:"default_metric_downsampling_retention_days"`
    DefaultNetworkTopologyLayout types.String `tfsdk:"default_network_topology_layout"`
    DefaultPagingLadder JSONSubsetValue `tfsdk:"default_paging_ladder"`
    DefaultTableColumns JSONSubsetValue `tfsdk:"default_table_columns"`
    DefaultTelemetryRetentionInDays types.Number `tfsdk:"default_telemetry_retention_in_days"`
    DetectVoicemailOnCalls types.Bool `tfsdk:"detect_voicemail_on_calls"`
    DisableDashboardRecording types.Bool `tfsdk:"disable_dashboard_recording"`
    DisableOnCallNotificationFallback types.Bool `tfsdk:"disable_on_call_notification_fallback"`
    DiscoveredDeviceRetentionInDays types.Number `tfsdk:"discovered_device_retention_in_days"`
    DoNotAddGlobalProbesByDefaultOnNewMonitors types.Bool `tfsdk:"do_not_add_global_probes_by_default_on_new_monitors"`
    EnableAi types.Bool `tfsdk:"enable_ai"`
    EnableAutoRechargeAiBalance types.Bool `tfsdk:"enable_auto_recharge_ai_balance"`
    EnableAutoRechargeSmsOrCallBalance types.Bool `tfsdk:"enable_auto_recharge_sms_or_call_balance"`
    EnableCallNotifications types.Bool `tfsdk:"enable_call_notifications"`
    EnableSmsNotifications types.Bool `tfsdk:"enable_sms_notifications"`
    EnableTelegramNotifications types.Bool `tfsdk:"enable_telegram_notifications"`
    EnableWhatsAppNotifications types.Bool `tfsdk:"enable_whats_app_notifications"`
    IncidentAiDailyAutonomousTokenLimit types.Number `tfsdk:"incident_ai_daily_autonomous_token_limit"`
    IncidentAiDailyFixTaskLimit types.Number `tfsdk:"incident_ai_daily_fix_task_limit"`
    IncidentAiInvestigationTimeLimitInMinutes types.Number `tfsdk:"incident_ai_investigation_time_limit_in_minutes"`
    IncidentAiMaxConcurrentInvestigations types.Number `tfsdk:"incident_ai_max_concurrent_investigations"`
    IncidentInvestigationDedupeWindowMinutes types.Number `tfsdk:"incident_investigation_dedupe_window_minutes"`
    IncidentInvestigationMinimumSeverityId types.String `tfsdk:"incident_investigation_minimum_severity_id"`
    IncidentRetentionInDays types.Number `tfsdk:"incident_retention_in_days"`
    KeepIncidentsInPostmortemStatusIds JSONSubsetValue `tfsdk:"keep_incidents_in_postmortem_status_ids"`
    KeepIncidentsWithCompletedPostmortem types.Bool `tfsdk:"keep_incidents_with_completed_postmortem"`
    LimitAlertsToOneEpisode types.Bool `tfsdk:"limit_alerts_to_one_episode"`
    LimitIncidentsToOneEpisode types.Bool `tfsdk:"limit_incidents_to_one_episode"`
    LimitOnCallSmsAndCalls types.Bool `tfsdk:"limit_on_call_sms_and_calls"`
    ManageSignInWithSso types.Bool `tfsdk:"manage_sign_in_with_sso"`
    NotifyStatusPageSubscribersOfNewIncidentsByDefault types.Bool `tfsdk:"notify_status_page_subscribers_of_new_incidents_by_default"`
    OnCallLimitExemptSeverityIds JSONSubsetValue `tfsdk:"on_call_limit_exempt_severity_ids"`
    OnCallLimitMinutes types.Number `tfsdk:"on_call_limit_minutes"`
    OnCallPhoneCallLimit types.Number `tfsdk:"on_call_phone_call_limit"`
    OnCallSmsLimit types.Number `tfsdk:"on_call_sms_limit"`
    ProjectLogsDailyIngestionBudgetInGb types.Number `tfsdk:"project_logs_daily_ingestion_budget_in_gb"`
    ProjectMetricsDailyIngestionBudgetInGb types.Number `tfsdk:"project_metrics_daily_ingestion_budget_in_gb"`
    ProjectProfilesDailyIngestionBudgetInGb types.Number `tfsdk:"project_profiles_daily_ingestion_budget_in_gb"`
    ProjectSecurityEventsDailyIngestionBudgetInGb types.Number `tfsdk:"project_security_events_daily_ingestion_budget_in_gb"`
    ProjectTracesDailyIngestionBudgetInGb types.Number `tfsdk:"project_traces_daily_ingestion_budget_in_gb"`
    PublishTelemetryUsageMetrics types.Bool `tfsdk:"publish_telemetry_usage_metrics"`
    RequireApprovalForIncidentPublicNotes types.Bool `tfsdk:"require_approval_for_incident_public_notes"`
    RequireApprovalForScheduledMaintenancePublicNotes types.Bool `tfsdk:"require_approval_for_scheduled_maintenance_public_notes"`
    RequireIncomingRequestSecret types.Bool `tfsdk:"require_incoming_request_secret"`
    RequireOnCallPolicyWhenDeclaringIncident types.Bool `tfsdk:"require_on_call_policy_when_declaring_incident"`
    RequirePhoneMethodForOnCall types.Bool `tfsdk:"require_phone_method_for_on_call"`
    RequireSsoForLogin types.Bool `tfsdk:"require_sso_for_login"`
    RequireSsoWithSsoProviderId types.String `tfsdk:"require_sso_with_sso_provider_id"`
    RequireTwoApprovalsForRiskierFixes types.Bool `tfsdk:"require_two_approvals_for_riskier_fixes"`
    ResolveIncidentWhenAllLinkedAlertsResolved types.Bool `tfsdk:"resolve_incident_when_all_linked_alerts_resolved"`
    ResolveLinkedAlertsWhenIncidentResolved types.Bool `tfsdk:"resolve_linked_alerts_when_incident_resolved"`
    StartIncidentsDeclaredByHandAcknowledged types.Bool `tfsdk:"start_incidents_declared_by_hand_acknowledged"`
    TelemetryRetentionConfig JSONSubsetValue `tfsdk:"telemetry_retention_config"`
    AiCurrentBalanceInUsdCents types.Number `tfsdk:"ai_current_balance_in_usd_cents"`
    BillingMarketplace types.String `tfsdk:"billing_marketplace"`
    CreatedAt RFC3339Value `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    DataResidency types.String `tfsdk:"data_residency"`
    GitHubAppInstallationId types.String `tfsdk:"git_hub_app_installation_id"`
    Goals JSONSubsetValue `tfsdk:"goals"`
    LastModifiedAt RFC3339Value `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    LetCustomerSupportAccessProject types.Bool `tfsdk:"let_customer_support_access_project"`
    LogsDailyIngestionBudgetInGb types.Number `tfsdk:"logs_daily_ingestion_budget_in_gb"`
    LogsIngestionRateLimitInMbPerSecond types.Number `tfsdk:"logs_ingestion_rate_limit_in_mb_per_second"`
    MaxTelemetryRetentionInDays types.Number `tfsdk:"max_telemetry_retention_in_days"`
    MetricsDailyIngestionBudgetInGb types.Number `tfsdk:"metrics_daily_ingestion_budget_in_gb"`
    MetricsIngestionRateLimitInMbPerSecond types.Number `tfsdk:"metrics_ingestion_rate_limit_in_mb_per_second"`
    PaymentProviderCustomerId types.String `tfsdk:"payment_provider_customer_id"`
    PaymentProviderMeteredSubscriptionId types.String `tfsdk:"payment_provider_metered_subscription_id"`
    PaymentProviderMeteredSubscriptionStatus types.String `tfsdk:"payment_provider_metered_subscription_status"`
    PaymentProviderSubscriptionId types.String `tfsdk:"payment_provider_subscription_id"`
    PaymentProviderSubscriptionSeats types.Number `tfsdk:"payment_provider_subscription_seats"`
    PaymentProviderSubscriptionStatus types.String `tfsdk:"payment_provider_subscription_status"`
    PlanName types.String `tfsdk:"plan_name"`
    ProductSettings JSONSubsetValue `tfsdk:"product_settings"`
    ProfilesDailyIngestionBudgetInGb types.Number `tfsdk:"profiles_daily_ingestion_budget_in_gb"`
    ProfilesIngestionRateLimitInMbPerSecond types.Number `tfsdk:"profiles_ingestion_rate_limit_in_mb_per_second"`
    ResellerId types.String `tfsdk:"reseller_id"`
    ResellerPlanId types.String `tfsdk:"reseller_plan_id"`
    SecurityCaseAiOnItsOwnStamps JSONSubsetValue `tfsdk:"security_case_ai_on_its_own_stamps"`
    SecurityEventsDailyIngestionBudgetInGb types.Number `tfsdk:"security_events_daily_ingestion_budget_in_gb"`
    SecurityEventsIngestionRateLimitInMbPerSecond types.Number `tfsdk:"security_events_ingestion_rate_limit_in_mb_per_second"`
    SecurityPrivateAddressesNoticeDismissedAt RFC3339Value `tfsdk:"security_private_addresses_notice_dismissed_at"`
    Slug types.String `tfsdk:"slug"`
    SmsOrCallCurrentBalanceInUsdCents types.Number `tfsdk:"sms_or_call_current_balance_in_usd_cents"`
    TotalDailyIngestionBudgetInGb types.Number `tfsdk:"total_daily_ingestion_budget_in_gb"`
    TotalIngestionRateLimitInMbPerSecond types.Number `tfsdk:"total_ingestion_rate_limit_in_mb_per_second"`
    TracesDailyIngestionBudgetInGb types.Number `tfsdk:"traces_daily_ingestion_budget_in_gb"`
    TracesIngestionRateLimitInMbPerSecond types.Number `tfsdk:"traces_ingestion_rate_limit_in_mb_per_second"`
    TrialEndsAt RFC3339Value `tfsdk:"trial_ends_at"`
    WorkflowRunsInLast30Days types.Number `tfsdk:"workflow_runs_in_last30_days"`
}

func (r *ProjectResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_project"
}

func (r *ProjectResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = r.schemaDefinition()
}

func (r *ProjectResource) schemaDefinition() schema.Schema {
    return schema.Schema{
        MarkdownDescription: "OneUptime Project, and everything happens inside it",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Unique identifier for the resource.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_episode_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for alert episode numbers (e.g., 'AE-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber alert episodes that already exist.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_episode_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where alert episode numbers start: the next alert episode gets this number if no alert episode has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every alert episode number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing alert episodes keep their numbers.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for alert numbers (e.g., 'ALT-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber alerts that already exist.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where alert numbers start: the next alert gets this number if no alert has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every alert number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing alerts keep their numbers.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "audit_logs_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Number of days to retain audit log entries. Minimum 7, maximum 180.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(7)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "auto_archive_non_actionable_exceptions": schema.BoolAttribute{
                MarkdownDescription: "When enabled, exception groups the AI triage classifies as expected denials (auth failures, plan/paywall rejections, scanner probes tripping intentional validation) are automatically archived so they stop surfacing in the unresolved list and never queue AI fix tasks. Groups classified as user errors or infrastructure conditions are NOT auto-archived — only clear expected denials are. Archiving is reversible from the Archived tab. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "business_details": schema.StringAttribute{
                MarkdownDescription: "Business legal name, address and any tax information to appear on invoices.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "business_details_country": schema.StringAttribute{
                MarkdownDescription: "Two-letter ISO country code for billing address (e.g., US, GB, DE).",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_ai_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI continuously watches this project's telemetry with deterministic statistical sensors (error-log spikes, exception novelty and spikes, trace-latency regressions, week-over-week metric drift) and files quiet Insights — never pages, never opens incidents. Each new insight also gets a budgeted, read-only AI triage analysis when an LLM provider is configured. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_audit_logs": schema.BoolAttribute{
                MarkdownDescription: "When enabled, changes to resources in this project are recorded as audit log entries.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_alert_investigation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime's AI SRE automatically investigates every new alert and posts a cited root cause analysis to the alert timeline. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_alert_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime fixes new alerts automatically: OneUptime AI fixes each one on the Kubernetes clusters and infrastructure it is linked to, the way each one's AI agent page allows, and AI rules - when there are any - choose which alerts are fixed, which runbooks run and whether a person approves first. Off by default, for new projects too. Any AI investigation of the alert settles first. Requires AI to be enabled. Fix and telemetry pull requests open only while this is on, as each AI Rule says (openCodeFixPullRequests, openTelemetryPullRequests - on by default, and on with no rule).",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_data_security_ai": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI works on every new and reopened Data Security issue the way the project's Data Security AI rules say: with no rule, it analyzes Critical and High issues and proposes the rest for one-click approval. Everything it does is on the issue's timeline and can be undone. Off, nothing runs on its own, and Explain with AI, Fix with AI and Scrub It still work. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_exception_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Exception Insights, OneUptime AI opens pull requests in a repository connected in Code: one that fixes the code when the investigation finds the code at fault, one that improves how the code handles an expected error such as invalid input, or one that makes the service record stack traces. An exception's pull request opens only for an exception raised in your own code. Pull requests are never merged automatically, and honor the repository's open pull request cap. Exception AI rules, when there are any, choose which services' exceptions are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_incident_investigation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime's AI SRE automatically investigates every new incident and posts a cited root cause analysis to the incident timeline; any auto-remediation for the incident waits until that investigation settles. On for new projects created in OneUptime; projects that existed before keep their setting. Drafting a postmortem when an incident resolves is a separate setting (Enable Automatic Postmortem Draft). Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_incident_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime fixes new incidents automatically: OneUptime AI fixes each one on the Kubernetes clusters and infrastructure it is linked to, the way each one's AI agent page allows, and AI rules - when there are any - choose which incidents are fixed, which runbooks run and whether a person approves first. Off by default, for new projects too. Any AI investigation of the incident settles first. Requires AI to be enabled. Fix and telemetry pull requests open only while this is on, as each AI Rule says (openCodeFixPullRequests, openTelemetryPullRequests - on by default, and on with no rule).",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_log_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Log Insights, OneUptime AI opens pull requests that fix the code behind repeated error logs, add missing logging, or turn down noisy log lines, in a repository connected in Code. An error log's pull request opens on its own only once the investigation finds the code at fault. Pull requests never copy log lines, are never merged automatically, and honor the repository's open pull request cap. Log AI rules, when there are any, choose which services' problems are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_metric_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Metric Insights, OneUptime AI opens pull requests that improve metrics or add missing ones, in a repository connected in Code. Pull requests are never merged automatically, and honor the repository's open pull request cap. Metric AI rules, when there are any, choose which services' problems are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_postmortem_draft": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime's AI SRE drafts a postmortem from the incident's timeline and telemetry when an incident is resolved, for a human to review and edit. It never overwrites a postmortem that already exists. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_profile_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Profile Insights, OneUptime AI opens pull requests to make slow functions found in your profiles faster, in a repository connected in Code. Pull requests are never merged automatically, and honor the repository's open pull request cap. Profile AI rules, when there are any, choose which services' slow code is worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_security_case_response": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI works each case its triage reads as Likely Malicious, and any case a person asks it to: it takes the case, contains it, checks that each step holds, asks for the fix and closes the case with a report, within what the project's Security Case AI settings allow. Everything it does is on the case's timeline as OneUptime AI's, and can be undone. On for new projects created in OneUptime; projects that existed before keep it off until someone turns it on. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_security_case_triage": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI triages every new security case a detection opens: it posts what happened, how likely it is to be real, the priority it deserves and the playbook that fits to the case's timeline. It changes nothing: a person decides the verdict and priority and runs the playbook. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_automatic_trace_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Trace Insights, OneUptime AI opens pull requests that fix slow or failing operations or add missing tracing, in a repository connected in Code. A failing operation's pull request opens on its own only once the investigation finds the code at fault. Pull requests are never merged automatically, and honor the repository's open pull request cap. Trace AI rules, when there are any, choose which services' problems are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_exception_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime looks every 15 minutes for new exceptions, exceptions that suddenly happen far more often than usual, and services whose exceptions carry no stack trace, and files each as an insight in Exceptions → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Exception AI rules say. While this is off, new and spiking exceptions are left to AI Insights' own settings. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_insight_fix_tasks": schema.BoolAttribute{
                MarkdownDescription: "When enabled, insights whose deterministic evidence points at code (new or spiking exceptions with a resolvable repository, trace-latency regressions with span-tree findings) automatically queue an AI agent task that opens a pull request with a proposed fix, ready for review. Honors any open-PR cap set on the repository. Pull requests are always human-reviewed — nothing merges automatically. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_log_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each service's logs once an hour for repeated errors (without an exception), requests that fail without writing a log line, logs that carry no trace context, and noisy lines that flood them, and files each as an insight in Logs → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Log AI rules say. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_metric_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each hour's metrics for attributes that take too many values (and metric names with IDs in them), for histograms whose buckets do not fit their values, and for busy services that send traces but no metrics for their requests, and files each as an insight in Metrics → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Metric AI rules say. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_profile_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each service's profiles once an hour for functions of its own code that take a large or growing share of its time and files each as an insight in Profiles → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Profile AI rules say. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_security_case_ai_responds_first": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a security case a detection opens below the priority in securityCaseAiHoldBelowPriorityId waits, for at most securityCaseAiHoldMinutes, before anyone is alerted, while OneUptime AI works it. If it contains the case, nobody is alerted and the case's Slack and Microsoft Teams rules get one summary; if it needs a person, everyone is alerted at once with why. Takes effect only while OneUptime AI triages new cases and works them end to end.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_security_risk_cases": schema.BoolAttribute{
                MarkdownDescription: "When on, a security case opens about a user, host or IP address whose risk reaches the threshold. On for new projects.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_trace_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each service's traces once an hour for operations that are slow, operations that fail, and operations or services whose traces cannot say why, and files each as an insight in Traces → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Trace AI rules say. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "finance_accounting_email": schema.StringAttribute{
                MarkdownDescription: "Invoices, receipts and billing related notifications will be sent to these emails in addition to Project Owner. Separate multiple emails with a comma.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_episode_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for incident episode numbers (e.g., 'IE-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber incident episodes that already exist.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_episode_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where incident episode numbers start: the next incident episode gets this number if no incident episode has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every incident episode number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing incident episodes keep their numbers.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for incident numbers (e.g., 'INC-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber incidents that already exist.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where incident numbers start: the next incident gets this number if no incident has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every incident number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing incidents keep their numbers.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "is_feature_flag_monitor_groups_enabled": schema.BoolAttribute{
                MarkdownDescription: "Is Feature Flag Monitor Groups Enabled.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "is_session_replay_allowed": schema.BoolAttribute{
                MarkdownDescription: "When enabled, RUM applications in this project may record session replays if they are individually enabled too. On by default; switch it off here to stop session replay across the entire project in one place.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "mark_security_case_contained_when_verified": schema.BoolAttribute{
                MarkdownDescription: "When on, a security case moves to Contained once OneUptime has verified every step that contains it, and its time to contain is recorded. On unless changed.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Any friendly name of this object.",
                Required: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                },
            },
            "payment_provider_plan_id": schema.StringAttribute{
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "payment_provider_promo_code": schema.StringAttribute{
                MarkdownDescription: "The promotion code the project's subscription was started with.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                    stringplanmodifier.RequiresReplace(),
                },
            },
            "record_and_transcribe_incident_calls": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime asks Zoom, Google Meet and Microsoft Teams to record and transcribe every incident call it starts, and adds each call's transcript to its incident once the call is over. Slack huddles and meeting links are not recorded; their transcripts can be added by hand. Off by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_unique_names": schema.BoolAttribute{
                MarkdownDescription: "When on, two monitors, templates or other records of one kind cannot share a name in this project, case and spacing aside. On for new projects.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "scheduled_maintenance_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for scheduled maintenance numbers (e.g., 'SM-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber maintenance events that already exist.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "scheduled_maintenance_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where maintenance event numbers start: the next maintenance event gets this number if no maintenance event has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every maintenance event number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing maintenance events keep their numbers.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "security_access_log_format": schema.StringAttribute{
                MarkdownDescription: "The nginx log_format your web servers write their access logs in, so Security Events reads X-Forwarded-For wherever the format puts it. Empty unless given.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "security_automatic_response_max_blocks_per_hour": schema.NumberAttribute{
                MarkdownDescription: "The most automatic blocks the project's automatic response policies make in an hour: a whole number from 1 to 500, 50 unless changed. Past it, they stop blocking and page the project's security owners.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(50)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "security_case_ai_accounts_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may suspend a case's user or end their sessions, through the project's identity provider connection: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Ask"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Off", "Ask", "OnItsOwn"),
                },
            },
            "security_case_ai_case_mode": schema.StringAttribute{
                MarkdownDescription: "What OneUptime AI may do to the case itself - take it, set its priority, mark steps done with their evidence, and move it to Contained once every containment step is verified: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("OnItsOwn"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Off", "Ask", "OnItsOwn"),
                },
            },
            "security_case_ai_close_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may close a case with a verdict and a closing report once every step is done and its detection has been quiet for 24 hours: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Ask"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Off", "Ask", "OnItsOwn"),
                },
            },
            "security_case_ai_code_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may ask Fix With AI for a pull request that fixes the route a case's attack reached: Off, Ask or OnItsOwn. A person always merges the pull request.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("OnItsOwn"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Off", "Ask", "OnItsOwn"),
                },
            },
            "security_case_ai_edge_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may block a case's address at the edge, for at most 24 hours: Off, Ask or OnItsOwn. OnItsOwn takes effect only once a Project Owner or Project Admin confirms it; until then OneUptime AI asks.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Ask"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Off", "Ask", "OnItsOwn"),
                },
            },
            "security_case_ai_hold_below_priority_id": schema.StringAttribute{
                MarkdownDescription: "The security case priority OneUptime AI responds first below: cases at it or above alert people at once. Empty for the project's built-in High priority.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "security_case_ai_hold_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a security case OneUptime AI responds first to waits at most before people are alerted: a whole number from 1 to 30, 10 unless changed.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(10)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "security_case_ai_hosts_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may contain or isolate a case's host, through the project's EDR connection: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("Ask"),
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Off", "Ask", "OnItsOwn"),
                },
            },
            "security_case_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for security case numbers (e.g., 'CASE-', the default). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber security cases that already exist.",
                Optional: true,
                Computed: true,
                Default: stringdefault.StaticString("CASE-"),
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "security_case_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where security case numbers start: the next security case gets this number if no security case has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every security case number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing security cases keep their numbers.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "security_read_access_log_forwarded_for": schema.BoolAttribute{
                MarkdownDescription: "Whether your access logs end with X-Forwarded-For, as nginx's main format does, so the client a trusted proxy forwarded is read. Off unless turned on.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "security_risk_case_threshold": schema.NumberAttribute{
                MarkdownDescription: "The risk score at which a case opens about a user, host or IP address: a whole number from 10 to 10000, 100 unless changed.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(100)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "security_trust_own_load_balancers": schema.BoolAttribute{
                MarkdownDescription: "Whether Security Events trusts the client address your own application load balancers forward. On unless turned off.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "security_trust_private_addresses": schema.BoolAttribute{
                MarkdownDescription: "Whether Security Events trusts private, loopback and link-local addresses as proxies without your listing them. Off for a new project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "security_trusted_proxies": schema.StringAttribute{
                MarkdownDescription: "The proxies your apps sit behind, such as a CDN or a load balancer: Security Events trusts the client address they forward in X-Forwarded-For. One IP address or range a line. Private addresses are trusted without being listed.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "send_invoices_by_email": schema.BoolAttribute{
                MarkdownDescription: "When enabled, invoices will be automatically sent to the finance/accounting email when they are generated.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "store_system_events_in_audit_logs": schema.BoolAttribute{
                MarkdownDescription: "When enabled, audit logs will also include events triggered by the system. By default, only events triggered by users are recorded.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "use_global_runners": schema.BoolAttribute{
                MarkdownDescription: "When enabled, runbook steps that do not pick a Runner of their own run on OneUptime's global Runners, in a sandbox that can reach the internet but not your network. Turn it off to keep every step on the Runners you install. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "utm_content": schema.StringAttribute{
                MarkdownDescription: "The utm_content of the link the project was signed up from.",
                Optional: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.RequiresReplace(),
                },
            },
            "acknowledge_linked_alerts_when_incident_acknowledged": schema.BoolAttribute{
                MarkdownDescription: "When enabled, acknowledging an incident also acknowledges every alert linked to it. This stops those alerts' on-call escalations, and their reminders only when the alert reminder rule is set to stop on Acknowledged. Alerts linked to an incident that is already acknowledged are acknowledged as they are linked. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_context": schema.StringAttribute{
                MarkdownDescription: "Notes for OneUptime AI about your systems: what depends on what, who owns which symptom, where the logs are. Markdown, at most 20,000 characters.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_daily_autonomous_token_limit": schema.NumberAttribute{
                MarkdownDescription: "Legacy setting, no longer enforced: autonomous AI work that is not associated with an incident or alert has no daily token limit. Use the Daily Incident AI Token Limit and Daily Alert AI Token Limit instead.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_daily_fix_task_limit": schema.NumberAttribute{
                MarkdownDescription: "Legacy setting, no longer enforced: AI fix tasks that are not associated with an incident or alert have no daily limit. Use the Daily Incident AI Fix Task Limit and Daily Alert AI Fix Task Limit instead.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_daily_spend_limit_in_usd": schema.NumberAttribute{
                MarkdownDescription: "OneUptime Cloud: the most AI credits, in whole US dollars, OneUptime AI may spend in this project each UTC day. Only calls billed to the project's AI credits count, so it never stops AI that runs on the project's own LLM provider. Once it is reached, billed AI work is refused until midnight UTC. Ignored where AI is not billed (self-hosted). Unset means no limit; a limit is at least 1 (to turn AI off, use Enable AI).",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_daily_token_limit": schema.NumberAttribute{
                MarkdownDescription: "The most tokens OneUptime AI may use in this project each UTC day, across every AI feature: Ask AI, investigations, postmortem drafts, fix pull requests, insight triage, workflows, runbooks and Slack or Microsoft Teams questions. Once it is reached, new AI work is refused until midnight UTC. The incident and alert daily limits still apply under it. Unset means no limit; a limit is a whole number of at least 1 (to turn AI off, use Enable AI).",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_max_concurrent_investigations": schema.NumberAttribute{
                MarkdownDescription: "Legacy setting, no longer enforced: AI investigations that are not associated with an incident or alert have no concurrency limit. Use the Max Concurrent Incident Investigations and Max Concurrent Alert Investigations instead.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_run_command_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How long one command a code task runs on a Runner of the project's own may take, such as a slow install, build or test suite: at most 120 minutes, and never past the run's time limit. Unset means the default, 10 minutes.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_run_max_model_calls": schema.NumberAttribute{
                MarkdownDescription: "The most model (LLM) calls one OneUptime AI run may make: an investigation, an Ask AI answer, a Slack or Microsoft Teams answer, a triage, a remediation or a code task. The run answers with what it found when it gets there. Unset means no limit.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_run_max_tokens": schema.NumberAttribute{
                MarkdownDescription: "The most tokens one OneUptime AI run may use, counted as the AI Logs count them. The run stops when it gets there and says so. Unset means no limit.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_run_max_tool_calls": schema.NumberAttribute{
                MarkdownDescription: "The most tool calls (queries, commands, file reads and edits) one OneUptime AI run may make. The run answers with what it found when it gets there. Unset means no limit.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "ai_run_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How long one OneUptime AI run may take before it answers with what it found. An incident or alert investigation uses its own lane's time limit when that is set. Unset means the default, 120 minutes.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_ai_daily_autonomous_token_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum tokens per UTC day that autonomous alert-linked AI work may consume for this project, including investigations, remediation, and follow-up fix tasks. When the limit is reached, new alert-linked AI work is skipped until the next day — interactive AI chat is never blocked. Unset means no limit.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_ai_daily_fix_task_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum AI fix tasks derived from alerts that may be created per UTC day for this project. Unset means no limit; 0 pauses alert AI fix tasks entirely.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_ai_investigation_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "Stop an alert AI investigation after this many minutes and report what it found. Unset (the default) means the project's AI Run Time Limit, which is 120 minutes unless it is set.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_ai_max_concurrent_investigations": schema.NumberAttribute{
                MarkdownDescription: "How many alert AI investigations may run at the same time for this project. Unset means no limit — every alert investigation starts right away. Minimum 1 — pause alert investigations with the Enable Automatic Alert Investigation toggle or a daily token limit of 0 instead.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_investigation_dedupe_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Repeat alerts from the same monitor within this many minutes are not re-investigated by AI — the first analysis stands. Unset or 0 means no cooldown, so every alert is investigated; at most 1440 minutes (a day).",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "alert_investigation_minimum_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the minimum AlertSeverity that triggers automatic investigation. The ID of a `oneuptime_alert_severity`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_alert_severity"),
            },
            "alert_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Days a resolved alert is kept once resolved: 30, 60, 90, 180, 365, 730 or 1095, or 0 to keep every alert (the default). Alerts that are not resolved are never deleted.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "auto_ai_recharge_by_balance_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge amount in USD for AI services.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(20)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "auto_recharge_ai_when_current_balance_falls_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge is triggered when current balance falls to this amount in USD for AI services.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(10)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "auto_recharge_sms_or_call_by_balance_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge amount in USD for SMS, Call, and WhatsApp.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(20)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "auto_recharge_sms_or_call_when_current_balance_falls_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge is triggered when current balance falls to this amount in USD for SMS, Call, and WhatsApp.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(10)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "call_message_template": schema.StringAttribute{
                MarkdownDescription: "What on-call calls say about the incident or alert after the keys, in place of its title, with its title, severity, resources affected, state, number and description filled in. Leave it empty to say the title.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("Text"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "call_voice": schema.StringAttribute{
                MarkdownDescription: "The voice the project's calls speak with through this server's Twilio account, when the server lets projects choose: a neural Amazon Polly or Google voice. Leave it empty for the server's voice.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("Polly.Joanna-Neural", "Polly.Matthew-Neural", "Polly.Amy-Neural", "Polly.Brian-Neural", "Google.en-US-Neural2-F", "Google.en-US-Neural2-J"),
                },
            },
            "default_metric_cardinality_budget": schema.NumberAttribute{
                MarkdownDescription: "Not enforced: OneUptime does not limit how many series a service sends of one metric. Use metric pipeline rules to remove an attribute that has too many values, or to drop a metric.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "default_metric_downsampling_retention_days": schema.StringAttribute{
                MarkdownDescription: "Not enforced: every resolution of a metric (raw, 1m, 5m, 1h, 1d) is kept equally long. Use Telemetry Data Retention Overrides or Default Telemetry Data Retention (Days) to set how long. A JSON value: write it with `jsonencode()`.",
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
            "default_network_topology_layout": schema.StringAttribute{
                MarkdownDescription: "The layout network topology maps open on: force, tiered, radial, star or parentChild. Empty: Automatic for all devices, By network layer for a site.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: []validator.String{
                    stringvalidator.OneOf("force", "tiered", "radial", "star", "parentChild"),
                },
            },
            "default_paging_ladder": schema.StringAttribute{
                MarkdownDescription: "How a member is paged once they verify a way to be reached: steps of a channel and a wait in minutes. A channel it leaves out gets no on-call rules. It changes nobody's existing rules. Empty: every verified method pages at once. A JSON value: write it with `jsonencode()`.",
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
            "default_table_columns": schema.StringAttribute{
                MarkdownDescription: "The columns each list shows, and their order, for everyone in the project who has not chosen their own: a list's key to its column ids in order and the ones hidden. Empty: every list shows its own columns. A JSON value: write it with `jsonencode()`.",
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
            "default_telemetry_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Project-wide default number of days to retain telemetry data (logs, traces, metrics). Services without a per-service override use this value.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "detect_voicemail_on_calls": schema.BoolAttribute{
                MarkdownDescription: "When on, Twilio checks whether a person or voicemail answered each on-call call. A call voicemail answered counts as not answered, and leaves a short message. Twilio charges for each answered call it checks.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "disable_dashboard_recording": schema.BoolAttribute{
                MarkdownDescription: "When true, OneUptime never records how members use the dashboard while working in this project. Recording happens only on OneUptime Cloud, only for members who accepted analytics, and only on the setup pages, with what they type or store masked.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "disable_on_call_notification_fallback": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a page routed to a responder with no matching notification rule fails instead of falling back to their verified notification methods.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "discovered_device_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Days a discovered device stays once no longer seen: 7, 14, 30, 60, 90, 180 or 365, or 0 to keep all. Monitored and classified devices always stay.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(30)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "do_not_add_global_probes_by_default_on_new_monitors": schema.BoolAttribute{
                MarkdownDescription: "If enabled, global probes will NOT be automatically added to new monitors. Enable this only if you are using ONLY custom probes to monitor your resources.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_ai": schema.BoolAttribute{
                MarkdownDescription: "Master switch for AI in this project. When disabled, every AI feature stops: Ask AI, investigations, postmortem drafts, auto-remediation and AI commands on Runners.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_auto_recharge_ai_balance": schema.BoolAttribute{
                MarkdownDescription: "Enable auto recharge for AI balance for this project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_auto_recharge_sms_or_call_balance": schema.BoolAttribute{
                MarkdownDescription: "Enable auto recharge for SMS, Call, and WhatsApp balance for this project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_call_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable call notifications for this project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_sms_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable SMS notifications for this project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_telegram_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable Telegram notifications for this project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "enable_whats_app_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable WhatsApp notifications for this project.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_ai_daily_autonomous_token_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum tokens per UTC day that autonomous incident-linked AI work may consume for this project, including investigations, remediation, and follow-up fix tasks. When the limit is reached, new incident-linked AI work is skipped until the next day — interactive AI chat is never blocked. Unset means no limit.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_ai_daily_fix_task_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum AI fix tasks derived from incidents that may be created per UTC day for this project. Unset means no limit; 0 pauses incident AI fix tasks entirely.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_ai_investigation_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "Stop an incident AI investigation after this many minutes and report what it found. Unset (the default) means the project's AI Run Time Limit, which is 120 minutes unless it is set.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_ai_max_concurrent_investigations": schema.NumberAttribute{
                MarkdownDescription: "How many incident AI investigations may run at the same time for this project. Unset means no limit — every incident investigation starts right away. Minimum 1 — pause incident investigations with the Enable Automatic Incident Investigation toggle or a daily token limit of 0 instead.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_investigation_dedupe_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Incidents affecting a monitor that AI investigated within this many minutes are not re-investigated — the first analysis stands. Unset or 0 means no cooldown, so every incident is investigated; at most 1440 minutes (a day).",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "incident_investigation_minimum_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the minimum incident severity that is investigated automatically by AI. The ID of a `oneuptime_incident_severity`.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
                Validators: RecordIDValidators("oneuptime_incident_severity"),
            },
            "incident_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Days a resolved incident is kept once resolved: 30, 60, 90, 180, 365, 730 or 1095, or 0 to keep every incident (the default). Incidents that are not resolved are never deleted.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(0)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "keep_incidents_in_postmortem_status_ids": schema.StringAttribute{
                MarkdownDescription: "The ids of the postmortem statuses whose incidents the incident retention never deletes while Keep Incidents With a Completed Postmortem is on. Empty (the default) is the project's Completed status. A JSON value: write it with `jsonencode()`.",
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
            "keep_incidents_with_completed_postmortem": schema.BoolAttribute{
                MarkdownDescription: "When on (the default), an incident whose postmortem is completed is never deleted by the incident retention, however long ago it was resolved.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "limit_alerts_to_one_episode": schema.BoolAttribute{
                MarkdownDescription: "When enabled, an alert can be in only one alert episode: adding an alert that is already in an episode to another one is refused, by hand, through the API, workflows and grouping rules alike. Remove it from its episode first to move it. Alerts that are already in several episodes stay in them. Off by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "limit_incidents_to_one_episode": schema.BoolAttribute{
                MarkdownDescription: "When enabled, an incident can be in only one incident episode: adding an incident that is already in an episode to another one is refused, by hand, through the API, workflows and grouping rules alike. Remove it from its episode first to move it. Incidents that are already in several episodes stay in them. Off by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "limit_on_call_sms_and_calls": schema.BoolAttribute{
                MarkdownDescription: "Whether an alert storm may send one person only so many on-call SMS messages and calls. When on, a person gets at most On-Call SMS Limit SMS messages, and On-Call Phone Call Limit calls, within On-Call Limit Window. Further ones are held, and one summary goes out in their place once the window is over. Escalation, acknowledgement, push notifications, email and chat messages are not affected. Off by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "manage_sign_in_with_sso": schema.BoolAttribute{
                MarkdownDescription: "When on, while the project requires SSO, people whose every project requires SSO and has this on set no password, passkeys or two-factor authentication in OneUptime.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "notify_status_page_subscribers_of_new_incidents_by_default": schema.BoolAttribute{
                MarkdownDescription: "Whether the Notify Status Page Subscribers box starts ticked when someone declares an incident in the dashboard, Slack or Microsoft Teams. When enabled, status page subscribers are notified of a new incident unless the person declaring it unticks the box. When disabled, the box starts unticked and subscribers are notified only if it is ticked. Incidents declared by OneUptime AI, where nothing asks, follow it too: while it is disabled they are declared without notifying. Incidents created by monitors, the API and workflows are not affected: each keeps its own Notify Status Page Subscribers value. On by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "on_call_limit_exempt_severity_ids": schema.StringAttribute{
                MarkdownDescription: "The ids of the incident severities and alert severities whose pages Limit On-Call SMS and Calls never holds. Not set (the default) is the project's most severe incident severity and alert severity. An empty list lets none through. A JSON value: write it with `jsonencode()`.",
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
            "on_call_limit_minutes": schema.NumberAttribute{
                MarkdownDescription: "Within how many minutes the SMS messages and calls of one person are counted while Limit On-Call SMS and Calls is on, and how long one that is held waits for its summary at most: a whole number from 1 to 30, 5 unless changed.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(5)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "on_call_phone_call_limit": schema.NumberAttribute{
                MarkdownDescription: "The most on-call calls one person gets within On-Call Limit Window while Limit On-Call SMS and Calls is on: a whole number from 1 to 100, 5 unless changed.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(5)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "on_call_sms_limit": schema.NumberAttribute{
                MarkdownDescription: "The most on-call SMS messages one person gets within On-Call Limit Window while Limit On-Call SMS and Calls is on: a whole number from 1 to 100, 10 unless changed.",
                Optional: true,
                Computed: true,
                Default: numberdefault.StaticBigFloat(big.NewFloat(10)),
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "project_logs_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most logs this project may send in a budget day, in GB, within the project's total and admin-set logs budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "project_metrics_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most metrics this project may send in a budget day, in GB, within the project's total and admin-set metrics budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "project_profiles_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most profiles this project may send in a budget day, in GB, within the project's total and admin-set profiles budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "project_security_events_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most security events this project may send in a budget day, in GB, within the project's total and admin-set security events budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "project_traces_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most traces this project may send in a budget day, in GB, within the project's total and admin-set traces budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.Number{
                    NumberKeepSameAPINumber(),
                    numberplanmodifier.UseStateForUnknown(),
                },
            },
            "publish_telemetry_usage_metrics": schema.BoolAttribute{
                MarkdownDescription: "Publish the project's telemetry usage as the metric oneuptime.telemetry.usage.bytes every 5 minutes, per signal and per service or resource, so usage can be charted and alerted on. These metrics are not counted as usage or billed.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_approval_for_incident_public_notes": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a public note on an incident or an incident episode is published - shown on status pages, sent to subscribers and posted to chat channels - only once the project's incident approvers approve it (PublicNoteApprovalStep). Edits of published notes wait for approval too. Off by default. Turning it on needs at least one approval step.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_approval_for_scheduled_maintenance_public_notes": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a public note on a maintenance event is published - shown on status pages, sent to subscribers and posted to chat channels - only once the project's scheduled maintenance approvers approve it (PublicNoteApprovalStep). Edits of published notes wait for approval too. Off by default. Turning it on needs at least one approval step.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_incoming_request_secret": schema.BoolAttribute{
                MarkdownDescription: "When on, requests to this project's Incoming Request monitors are refused with 401 unless they send one of the project's incoming request secrets, in the X-OneUptime-Secret header or as a Bearer token. Needs at least one incoming request secret to turn on.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_on_call_policy_when_declaring_incident": schema.BoolAttribute{
                MarkdownDescription: "Whether anyone declaring an open incident in the dashboard, Slack or Microsoft Teams must select at least one on-call policy. When enabled, open incidents declared by hand are refused unless at least one on-call policy is picked (or set by the template). Incidents that start acknowledged or resolved, and incidents created by monitors, rules, the API and workflows, are not affected. Off by default. Turning it on needs at least one active on-call policy.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_phone_method_for_on_call": schema.BoolAttribute{
                MarkdownDescription: "When on, On-Call Readiness and Setup health name everyone on an on-call policy who has no verified SMS, phone call or WhatsApp number, and a setup reminder asks them to add one. Nobody is locked out.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_sso_for_login": schema.BoolAttribute{
                MarkdownDescription: "When on, the project's members sign in to it with the project's SSO only.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "require_sso_with_sso_provider_id": schema.StringAttribute{
                MarkdownDescription: "If set, SSO-enforced login for this project is only satisfied by an SSO token issued by this specific provider id (a Project SSO/OIDC or a Global SSO/OIDC). When null, any trusted SSO provider satisfies enforcement.",
                Optional: true,
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    KeepSpelling("ID"),
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "require_two_approvals_for_riskier_fixes": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a fix OneUptime AI proposes that holds a riskier change runs only once two different people approve it. Off by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "resolve_incident_when_all_linked_alerts_resolved": schema.BoolAttribute{
                MarkdownDescription: "When enabled, an open incident with linked alerts is resolved automatically once every alert linked to it is resolved. Off by default, because resolving an incident can also update status pages and notify subscribers.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "resolve_linked_alerts_when_incident_resolved": schema.BoolAttribute{
                MarkdownDescription: "When enabled, resolving an incident also resolves every alert linked to it, except alerts that are still linked to another incident that is not resolved yet. Alerts linked to an incident that is already resolved are resolved as they are linked. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(true),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "start_incidents_declared_by_hand_acknowledged": schema.BoolAttribute{
                MarkdownDescription: "Whether an incident someone declares in the dashboard, Slack or Microsoft Teams starts acknowledged, since whoever declares it is already on it. When enabled, such an incident starts in the project's acknowledged state, so no one is paged, unless a state is picked for it (by the person or its template) or it pages an on-call policy: then it starts as it always did. On-call rules do not page an incident that starts acknowledged. Incidents created by monitors, rules, the API and workflows are not affected. Off by default.",
                Optional: true,
                Computed: true,
                Default: booldefault.StaticBool(false),
                PlanModifiers: []planmodifier.Bool{
                    boolplanmodifier.UseStateForUnknown(),
                },
            },
            "telemetry_retention_config": schema.StringAttribute{
                MarkdownDescription: "Project-wide per-pillar retention overrides for telemetry data (logs by severity, traces by status, metrics, profiles). Falls back to defaultTelemetryRetentionInDays when a pillar or bucket is not set. A JSON value: write it with `jsonencode()`.",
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
            "ai_current_balance_in_usd_cents": schema.NumberAttribute{
                MarkdownDescription: "Balance in USD for AI services.",
                Computed: true,
            },
            "billing_marketplace": schema.StringAttribute{
                MarkdownDescription: "The cloud marketplace that bills this project (AWS, Azure or GoogleCloud). Empty when the project is billed by a card on file.",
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
            "data_residency": schema.StringAttribute{
                MarkdownDescription: "Where this project's data is hosted. Set by OneUptime staff on OneUptime Cloud.",
                Computed: true,
            },
            "git_hub_app_installation_id": schema.StringAttribute{
                MarkdownDescription: "The GitHub App installation ID for this project. This is set when the GitHub App is installed on the organization.",
                Computed: true,
            },
            "goals": schema.StringAttribute{
                MarkdownDescription: "What the project came to do, as its owner answered on Home: uptime, on_call, status_page, telemetry, infrastructure, import or explore. Empty: the question was skipped. Not set: never answered. A JSON value: read it with `jsondecode()`.",
                CustomType: JSONSubsetType{},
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
            "let_customer_support_access_project": schema.BoolAttribute{
                MarkdownDescription: "OneUptime customer support can access this project. This is used for debugging purposes.",
                Computed: true,
            },
            "logs_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most logs this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "logs_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send logs, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "max_telemetry_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The longest this project may keep telemetry (logs, traces, metrics, profiles and security events), in days. Empty: the server-wide maximum. 0: no limit for this project.",
                Computed: true,
            },
            "metrics_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most metrics this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "metrics_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send metrics, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "payment_provider_customer_id": schema.StringAttribute{
                Computed: true,
            },
            "payment_provider_metered_subscription_id": schema.StringAttribute{
                Computed: true,
            },
            "payment_provider_metered_subscription_status": schema.StringAttribute{
                Computed: true,
            },
            "payment_provider_subscription_id": schema.StringAttribute{
                Computed: true,
            },
            "payment_provider_subscription_seats": schema.NumberAttribute{
                Computed: true,
            },
            "payment_provider_subscription_status": schema.StringAttribute{
                Computed: true,
            },
            "plan_name": schema.StringAttribute{
                MarkdownDescription: "Name of the plan this project is subscribed to.",
                Computed: true,
            },
            "product_settings": schema.StringAttribute{
                MarkdownDescription: "The products a member hid from this project's menu, Home and Search's list on Project Settings > Products. A hidden product still works and is found by Search. Not set: every product is shown. A JSON value: read it with `jsondecode()`.",
                CustomType: JSONSubsetType{},
                Computed: true,
            },
            "profiles_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most profiles this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "profiles_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send profiles, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "reseller_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Reseller in which this object belongs.",
                Computed: true,
            },
            "reseller_plan_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Reseller Plan in which this object belongs.",
                Computed: true,
            },
            "security_case_ai_on_its_own_stamps": schema.StringAttribute{
                MarkdownDescription: "Who set each kind of containment OneUptime AI does on security cases (Edge, Accounts, Hosts) to On its own, and when. Written by OneUptime. A JSON value: read it with `jsondecode()`.",
                CustomType: JSONSubsetType{},
                Computed: true,
            },
            "security_events_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most security events this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "security_events_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send security events, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "security_private_addresses_notice_dismissed_at": schema.StringAttribute{
                MarkdownDescription: "When someone dismissed the notice that Security Events trusts every private address as a proxy. Unset while nobody has.",
                CustomType: RFC3339Type{},
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Computed: true,
                PlanModifiers: []planmodifier.String{
                    stringplanmodifier.UseStateForUnknown(),
                },
            },
            "sms_or_call_current_balance_in_usd_cents": schema.NumberAttribute{
                MarkdownDescription: "Balance in USD for SMS, Call, and WhatsApp.",
                Computed: true,
            },
            "total_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most telemetry across all signals combined this project may send in a budget day, in GB, counted at the size it is stored in; once used up telemetry is refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "total_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send telemetry across all signals combined, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "traces_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most traces this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "traces_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send traces, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Computed: true,
            },
            "trial_ends_at": schema.StringAttribute{
                CustomType: RFC3339Type{},
                Computed: true,
            },
            "workflow_runs_in_last30_days": schema.NumberAttribute{
                Computed: true,
            },
        },
    }
}

// ModifyPlan keeps the state when nothing a configuration sets changes (see
// importsettle.go).
func (r *ProjectResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
    // Destroying: nothing to plan.
    if req.Plan.Raw.IsNull() {
        return
    }

    // Under Crossplane, what a manifest leaves out is the record's (see crossplane.go).
    KeepLeftOutUnderCrossplane(ctx, req, resp)

    KeepStateWhenNothingChanges(ctx, req, resp)
}

func (r *ProjectResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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


func (r *ProjectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // A name another record has is refused with what to import (see client.go's ForResource).
    ctx = ForResource(ctx, "oneuptime_project")

    var data ProjectResourceModel

    // Read Terraform plan data into the model
    resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // What the configuration sets, and what Terraform planned (see keepPlannedValues).
    var config ProjectResourceModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    plan := data



    // Create API request body. Unset (null/unknown) optional fields are
    // omitted so server-side defaults apply instead of being overwritten
    // with zero values.
    projectRequest := map[string]interface{}{
        "data": map[string]interface{}{},
    }
    requestDataMap := projectRequest["data"].(map[string]interface{})

    if !data.AlertEpisodeNumberPrefix.IsNull() && !data.AlertEpisodeNumberPrefix.IsUnknown() {
        requestDataMap["alertEpisodeNumberPrefix"] = data.AlertEpisodeNumberPrefix.ValueString()
    }
    if !data.AlertEpisodeNumbersStartAt.IsNull() && !data.AlertEpisodeNumbersStartAt.IsUnknown() {
        requestDataMap["alertEpisodeNumbersStartAt"] = r.bigFloatToFloat64(data.AlertEpisodeNumbersStartAt.ValueBigFloat())
    }
    if !data.AlertNumberPrefix.IsNull() && !data.AlertNumberPrefix.IsUnknown() {
        requestDataMap["alertNumberPrefix"] = data.AlertNumberPrefix.ValueString()
    }
    if !data.AlertNumbersStartAt.IsNull() && !data.AlertNumbersStartAt.IsUnknown() {
        requestDataMap["alertNumbersStartAt"] = r.bigFloatToFloat64(data.AlertNumbersStartAt.ValueBigFloat())
    }
    if !data.AuditLogsRetentionInDays.IsNull() && !data.AuditLogsRetentionInDays.IsUnknown() {
        requestDataMap["auditLogsRetentionInDays"] = r.bigFloatToFloat64(data.AuditLogsRetentionInDays.ValueBigFloat())
    }
    if !data.AutoArchiveNonActionableExceptions.IsNull() && !data.AutoArchiveNonActionableExceptions.IsUnknown() {
        requestDataMap["autoArchiveNonActionableExceptions"] = data.AutoArchiveNonActionableExceptions.ValueBool()
    }
    if !data.BusinessDetails.IsNull() && !data.BusinessDetails.IsUnknown() {
        requestDataMap["businessDetails"] = data.BusinessDetails.ValueString()
    }
    if !data.BusinessDetailsCountry.IsNull() && !data.BusinessDetailsCountry.IsUnknown() {
        requestDataMap["businessDetailsCountry"] = data.BusinessDetailsCountry.ValueString()
    }
    if !data.EnableAiInsights.IsNull() && !data.EnableAiInsights.IsUnknown() {
        requestDataMap["enableAiInsights"] = data.EnableAiInsights.ValueBool()
    }
    if !data.EnableAuditLogs.IsNull() && !data.EnableAuditLogs.IsUnknown() {
        requestDataMap["enableAuditLogs"] = data.EnableAuditLogs.ValueBool()
    }
    if !data.EnableAutomaticAlertInvestigation.IsNull() && !data.EnableAutomaticAlertInvestigation.IsUnknown() {
        requestDataMap["enableAutomaticAlertInvestigation"] = data.EnableAutomaticAlertInvestigation.ValueBool()
    }
    if !data.EnableAutomaticAlertRemediation.IsNull() && !data.EnableAutomaticAlertRemediation.IsUnknown() {
        requestDataMap["enableAutomaticAlertRemediation"] = data.EnableAutomaticAlertRemediation.ValueBool()
    }
    if !data.EnableAutomaticDataSecurityAi.IsNull() && !data.EnableAutomaticDataSecurityAi.IsUnknown() {
        requestDataMap["enableAutomaticDataSecurityAi"] = data.EnableAutomaticDataSecurityAi.ValueBool()
    }
    if !data.EnableAutomaticExceptionRemediation.IsNull() && !data.EnableAutomaticExceptionRemediation.IsUnknown() {
        requestDataMap["enableAutomaticExceptionRemediation"] = data.EnableAutomaticExceptionRemediation.ValueBool()
    }
    if !data.EnableAutomaticIncidentInvestigation.IsNull() && !data.EnableAutomaticIncidentInvestigation.IsUnknown() {
        requestDataMap["enableAutomaticIncidentInvestigation"] = data.EnableAutomaticIncidentInvestigation.ValueBool()
    }
    if !data.EnableAutomaticIncidentRemediation.IsNull() && !data.EnableAutomaticIncidentRemediation.IsUnknown() {
        requestDataMap["enableAutomaticIncidentRemediation"] = data.EnableAutomaticIncidentRemediation.ValueBool()
    }
    if !data.EnableAutomaticLogRemediation.IsNull() && !data.EnableAutomaticLogRemediation.IsUnknown() {
        requestDataMap["enableAutomaticLogRemediation"] = data.EnableAutomaticLogRemediation.ValueBool()
    }
    if !data.EnableAutomaticMetricRemediation.IsNull() && !data.EnableAutomaticMetricRemediation.IsUnknown() {
        requestDataMap["enableAutomaticMetricRemediation"] = data.EnableAutomaticMetricRemediation.ValueBool()
    }
    if !data.EnableAutomaticPostmortemDraft.IsNull() && !data.EnableAutomaticPostmortemDraft.IsUnknown() {
        requestDataMap["enableAutomaticPostmortemDraft"] = data.EnableAutomaticPostmortemDraft.ValueBool()
    }
    if !data.EnableAutomaticProfileRemediation.IsNull() && !data.EnableAutomaticProfileRemediation.IsUnknown() {
        requestDataMap["enableAutomaticProfileRemediation"] = data.EnableAutomaticProfileRemediation.ValueBool()
    }
    if !data.EnableAutomaticSecurityCaseResponse.IsNull() && !data.EnableAutomaticSecurityCaseResponse.IsUnknown() {
        requestDataMap["enableAutomaticSecurityCaseResponse"] = data.EnableAutomaticSecurityCaseResponse.ValueBool()
    }
    if !data.EnableAutomaticSecurityCaseTriage.IsNull() && !data.EnableAutomaticSecurityCaseTriage.IsUnknown() {
        requestDataMap["enableAutomaticSecurityCaseTriage"] = data.EnableAutomaticSecurityCaseTriage.ValueBool()
    }
    if !data.EnableAutomaticTraceRemediation.IsNull() && !data.EnableAutomaticTraceRemediation.IsUnknown() {
        requestDataMap["enableAutomaticTraceRemediation"] = data.EnableAutomaticTraceRemediation.ValueBool()
    }
    if !data.EnableExceptionInsights.IsNull() && !data.EnableExceptionInsights.IsUnknown() {
        requestDataMap["enableExceptionInsights"] = data.EnableExceptionInsights.ValueBool()
    }
    if !data.EnableInsightFixTasks.IsNull() && !data.EnableInsightFixTasks.IsUnknown() {
        requestDataMap["enableInsightFixTasks"] = data.EnableInsightFixTasks.ValueBool()
    }
    if !data.EnableLogInsights.IsNull() && !data.EnableLogInsights.IsUnknown() {
        requestDataMap["enableLogInsights"] = data.EnableLogInsights.ValueBool()
    }
    if !data.EnableMetricInsights.IsNull() && !data.EnableMetricInsights.IsUnknown() {
        requestDataMap["enableMetricInsights"] = data.EnableMetricInsights.ValueBool()
    }
    if !data.EnableProfileInsights.IsNull() && !data.EnableProfileInsights.IsUnknown() {
        requestDataMap["enableProfileInsights"] = data.EnableProfileInsights.ValueBool()
    }
    if !data.EnableSecurityCaseAiRespondsFirst.IsNull() && !data.EnableSecurityCaseAiRespondsFirst.IsUnknown() {
        requestDataMap["enableSecurityCaseAiRespondsFirst"] = data.EnableSecurityCaseAiRespondsFirst.ValueBool()
    }
    if !data.EnableSecurityRiskCases.IsNull() && !data.EnableSecurityRiskCases.IsUnknown() {
        requestDataMap["enableSecurityRiskCases"] = data.EnableSecurityRiskCases.ValueBool()
    }
    if !data.EnableTraceInsights.IsNull() && !data.EnableTraceInsights.IsUnknown() {
        requestDataMap["enableTraceInsights"] = data.EnableTraceInsights.ValueBool()
    }
    if !data.FinanceAccountingEmail.IsNull() && !data.FinanceAccountingEmail.IsUnknown() {
        requestDataMap["financeAccountingEmail"] = data.FinanceAccountingEmail.ValueString()
    }
    if !data.IncidentEpisodeNumberPrefix.IsNull() && !data.IncidentEpisodeNumberPrefix.IsUnknown() {
        requestDataMap["incidentEpisodeNumberPrefix"] = data.IncidentEpisodeNumberPrefix.ValueString()
    }
    if !data.IncidentEpisodeNumbersStartAt.IsNull() && !data.IncidentEpisodeNumbersStartAt.IsUnknown() {
        requestDataMap["incidentEpisodeNumbersStartAt"] = r.bigFloatToFloat64(data.IncidentEpisodeNumbersStartAt.ValueBigFloat())
    }
    if !data.IncidentNumberPrefix.IsNull() && !data.IncidentNumberPrefix.IsUnknown() {
        requestDataMap["incidentNumberPrefix"] = data.IncidentNumberPrefix.ValueString()
    }
    if !data.IncidentNumbersStartAt.IsNull() && !data.IncidentNumbersStartAt.IsUnknown() {
        requestDataMap["incidentNumbersStartAt"] = r.bigFloatToFloat64(data.IncidentNumbersStartAt.ValueBigFloat())
    }
    if !data.IsFeatureFlagMonitorGroupsEnabled.IsNull() && !data.IsFeatureFlagMonitorGroupsEnabled.IsUnknown() {
        requestDataMap["isFeatureFlagMonitorGroupsEnabled"] = data.IsFeatureFlagMonitorGroupsEnabled.ValueBool()
    }
    if !data.IsSessionReplayAllowed.IsNull() && !data.IsSessionReplayAllowed.IsUnknown() {
        requestDataMap["isSessionReplayAllowed"] = data.IsSessionReplayAllowed.ValueBool()
    }
    if !data.MarkSecurityCaseContainedWhenVerified.IsNull() && !data.MarkSecurityCaseContainedWhenVerified.IsUnknown() {
        requestDataMap["markSecurityCaseContainedWhenVerified"] = data.MarkSecurityCaseContainedWhenVerified.ValueBool()
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        requestDataMap["name"] = data.Name.ValueString()
    }
    if !data.PaymentProviderPlanId.IsNull() && !data.PaymentProviderPlanId.IsUnknown() {
        requestDataMap["paymentProviderPlanId"] = data.PaymentProviderPlanId.ValueString()
    }
    if !data.PaymentProviderPromoCode.IsNull() && !data.PaymentProviderPromoCode.IsUnknown() {
        requestDataMap["paymentProviderPromoCode"] = data.PaymentProviderPromoCode.ValueString()
    }
    if !data.RecordAndTranscribeIncidentCalls.IsNull() && !data.RecordAndTranscribeIncidentCalls.IsUnknown() {
        requestDataMap["recordAndTranscribeIncidentCalls"] = data.RecordAndTranscribeIncidentCalls.ValueBool()
    }
    if !data.RequireUniqueNames.IsNull() && !data.RequireUniqueNames.IsUnknown() {
        requestDataMap["requireUniqueNames"] = data.RequireUniqueNames.ValueBool()
    }
    if !data.ScheduledMaintenanceNumberPrefix.IsNull() && !data.ScheduledMaintenanceNumberPrefix.IsUnknown() {
        requestDataMap["scheduledMaintenanceNumberPrefix"] = data.ScheduledMaintenanceNumberPrefix.ValueString()
    }
    if !data.ScheduledMaintenanceNumbersStartAt.IsNull() && !data.ScheduledMaintenanceNumbersStartAt.IsUnknown() {
        requestDataMap["scheduledMaintenanceNumbersStartAt"] = r.bigFloatToFloat64(data.ScheduledMaintenanceNumbersStartAt.ValueBigFloat())
    }
    if !data.SecurityAccessLogFormat.IsNull() && !data.SecurityAccessLogFormat.IsUnknown() {
        requestDataMap["securityAccessLogFormat"] = data.SecurityAccessLogFormat.ValueString()
    }
    if !data.SecurityAutomaticResponseMaxBlocksPerHour.IsNull() && !data.SecurityAutomaticResponseMaxBlocksPerHour.IsUnknown() {
        requestDataMap["securityAutomaticResponseMaxBlocksPerHour"] = r.bigFloatToFloat64(data.SecurityAutomaticResponseMaxBlocksPerHour.ValueBigFloat())
    }
    if !data.SecurityCaseAiAccountsMode.IsNull() && !data.SecurityCaseAiAccountsMode.IsUnknown() {
        requestDataMap["securityCaseAiAccountsMode"] = data.SecurityCaseAiAccountsMode.ValueString()
    }
    if !data.SecurityCaseAiCaseMode.IsNull() && !data.SecurityCaseAiCaseMode.IsUnknown() {
        requestDataMap["securityCaseAiCaseMode"] = data.SecurityCaseAiCaseMode.ValueString()
    }
    if !data.SecurityCaseAiCloseMode.IsNull() && !data.SecurityCaseAiCloseMode.IsUnknown() {
        requestDataMap["securityCaseAiCloseMode"] = data.SecurityCaseAiCloseMode.ValueString()
    }
    if !data.SecurityCaseAiCodeMode.IsNull() && !data.SecurityCaseAiCodeMode.IsUnknown() {
        requestDataMap["securityCaseAiCodeMode"] = data.SecurityCaseAiCodeMode.ValueString()
    }
    if !data.SecurityCaseAiEdgeMode.IsNull() && !data.SecurityCaseAiEdgeMode.IsUnknown() {
        requestDataMap["securityCaseAiEdgeMode"] = data.SecurityCaseAiEdgeMode.ValueString()
    }
    if !data.SecurityCaseAiHoldBelowPriorityId.IsNull() && !data.SecurityCaseAiHoldBelowPriorityId.IsUnknown() {
        requestDataMap["securityCaseAiHoldBelowPriorityId"] = data.SecurityCaseAiHoldBelowPriorityId.ValueString()
    }
    if !data.SecurityCaseAiHoldMinutes.IsNull() && !data.SecurityCaseAiHoldMinutes.IsUnknown() {
        requestDataMap["securityCaseAiHoldMinutes"] = r.bigFloatToFloat64(data.SecurityCaseAiHoldMinutes.ValueBigFloat())
    }
    if !data.SecurityCaseAiHostsMode.IsNull() && !data.SecurityCaseAiHostsMode.IsUnknown() {
        requestDataMap["securityCaseAiHostsMode"] = data.SecurityCaseAiHostsMode.ValueString()
    }
    if !data.SecurityCaseNumberPrefix.IsNull() && !data.SecurityCaseNumberPrefix.IsUnknown() {
        requestDataMap["securityCaseNumberPrefix"] = data.SecurityCaseNumberPrefix.ValueString()
    }
    if !data.SecurityCaseNumbersStartAt.IsNull() && !data.SecurityCaseNumbersStartAt.IsUnknown() {
        requestDataMap["securityCaseNumbersStartAt"] = r.bigFloatToFloat64(data.SecurityCaseNumbersStartAt.ValueBigFloat())
    }
    if !data.SecurityReadAccessLogForwardedFor.IsNull() && !data.SecurityReadAccessLogForwardedFor.IsUnknown() {
        requestDataMap["securityReadAccessLogForwardedFor"] = data.SecurityReadAccessLogForwardedFor.ValueBool()
    }
    if !data.SecurityRiskCaseThreshold.IsNull() && !data.SecurityRiskCaseThreshold.IsUnknown() {
        requestDataMap["securityRiskCaseThreshold"] = r.bigFloatToFloat64(data.SecurityRiskCaseThreshold.ValueBigFloat())
    }
    if !data.SecurityTrustOwnLoadBalancers.IsNull() && !data.SecurityTrustOwnLoadBalancers.IsUnknown() {
        requestDataMap["securityTrustOwnLoadBalancers"] = data.SecurityTrustOwnLoadBalancers.ValueBool()
    }
    if !data.SecurityTrustPrivateAddresses.IsNull() && !data.SecurityTrustPrivateAddresses.IsUnknown() {
        requestDataMap["securityTrustPrivateAddresses"] = data.SecurityTrustPrivateAddresses.ValueBool()
    }
    if !data.SecurityTrustedProxies.IsNull() && !data.SecurityTrustedProxies.IsUnknown() {
        requestDataMap["securityTrustedProxies"] = data.SecurityTrustedProxies.ValueString()
    }
    if !data.SendInvoicesByEmail.IsNull() && !data.SendInvoicesByEmail.IsUnknown() {
        requestDataMap["sendInvoicesByEmail"] = data.SendInvoicesByEmail.ValueBool()
    }
    if !data.StoreSystemEventsInAuditLogs.IsNull() && !data.StoreSystemEventsInAuditLogs.IsUnknown() {
        requestDataMap["storeSystemEventsInAuditLogs"] = data.StoreSystemEventsInAuditLogs.ValueBool()
    }
    if !data.UseGlobalRunners.IsNull() && !data.UseGlobalRunners.IsUnknown() {
        requestDataMap["useGlobalRunners"] = data.UseGlobalRunners.ValueBool()
    }
    if !data.UtmContent.IsNull() && !data.UtmContent.IsUnknown() {
        requestDataMap["utmContent"] = data.UtmContent.ValueString()
    }

    // Make API call
    httpResp, err := r.client.Post(ctx, "/project", projectRequest)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create project, got error: %s", err))
        return
    }

    var projectResponse map[string]interface{}
    err = r.client.ParseResponse(httpResp, &projectResponse)
    if err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to create project: %s", err))
        return
    }

    // What OneUptime left out because only it writes it, if anything (see entries.go).
    resp.Diagnostics.Append(FieldsLeftOutWarning(httpResp, "project")...)

    // What the write does that someone should know, if anything (see entries.go).
    resp.Diagnostics.Append(WriteWarnings(httpResp, "project")...)

    // Extract the new resource id from the create response.
    createdId := ""
    if wrapper, ok := projectResponse["data"].(map[string]interface{}); ok {
        if val, ok := wrapper["_id"].(string); ok {
            createdId = val
        }
    } else if val, ok := projectResponse["_id"].(string); ok {
        createdId = val
    }
    if createdId == "" {
        resp.Diagnostics.AddError("OneUptime API Error", "Create response for project did not contain an id. This is a bug in the provider or the API; please report it.")
        return
    }
    data.Id = types.StringValue(createdId)


    /*
     * The server has committed the row. Persist what we know to state BEFORE
     * the read-back: if the read-back fails and we return without setting
     * state, Terraform never learns the resource exists and the created
     * project is orphaned server-side — never refreshed, never
     * destroyed. Delete already refuses to drop state on failure for the
     * same reason; Create must not either.
     */
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    if err := r.writeWhatNoCreateTakes(ctx, &data, &config); err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Created the project, and could not write what only an update of it takes: %s", err))
        return
    }

    // Re-read the resource so state reflects server-normalized values.
    selectParam := map[string]interface{}{
        "alertEpisodeNumberPrefix": true,
        "alertEpisodeNumbersStartAt": true,
        "alertNumberPrefix": true,
        "alertNumbersStartAt": true,
        "auditLogsRetentionInDays": true,
        "autoArchiveNonActionableExceptions": true,
        "businessDetails": true,
        "businessDetailsCountry": true,
        "enableAiInsights": true,
        "enableAuditLogs": true,
        "enableAutomaticAlertInvestigation": true,
        "enableAutomaticAlertRemediation": true,
        "enableAutomaticDataSecurityAi": true,
        "enableAutomaticExceptionRemediation": true,
        "enableAutomaticIncidentInvestigation": true,
        "enableAutomaticIncidentRemediation": true,
        "enableAutomaticLogRemediation": true,
        "enableAutomaticMetricRemediation": true,
        "enableAutomaticPostmortemDraft": true,
        "enableAutomaticProfileRemediation": true,
        "enableAutomaticSecurityCaseResponse": true,
        "enableAutomaticSecurityCaseTriage": true,
        "enableAutomaticTraceRemediation": true,
        "enableExceptionInsights": true,
        "enableInsightFixTasks": true,
        "enableLogInsights": true,
        "enableMetricInsights": true,
        "enableProfileInsights": true,
        "enableSecurityCaseAiRespondsFirst": true,
        "enableSecurityRiskCases": true,
        "enableTraceInsights": true,
        "financeAccountingEmail": true,
        "incidentEpisodeNumberPrefix": true,
        "incidentEpisodeNumbersStartAt": true,
        "incidentNumberPrefix": true,
        "incidentNumbersStartAt": true,
        "isFeatureFlagMonitorGroupsEnabled": true,
        "isSessionReplayAllowed": true,
        "markSecurityCaseContainedWhenVerified": true,
        "name": true,
        "paymentProviderPlanId": true,
        "paymentProviderPromoCode": true,
        "recordAndTranscribeIncidentCalls": true,
        "requireUniqueNames": true,
        "scheduledMaintenanceNumberPrefix": true,
        "scheduledMaintenanceNumbersStartAt": true,
        "securityAccessLogFormat": true,
        "securityAutomaticResponseMaxBlocksPerHour": true,
        "securityCaseAiAccountsMode": true,
        "securityCaseAiCaseMode": true,
        "securityCaseAiCloseMode": true,
        "securityCaseAiCodeMode": true,
        "securityCaseAiEdgeMode": true,
        "securityCaseAiHoldBelowPriorityId": true,
        "securityCaseAiHoldMinutes": true,
        "securityCaseAiHostsMode": true,
        "securityCaseNumberPrefix": true,
        "securityCaseNumbersStartAt": true,
        "securityReadAccessLogForwardedFor": true,
        "securityRiskCaseThreshold": true,
        "securityTrustOwnLoadBalancers": true,
        "securityTrustPrivateAddresses": true,
        "securityTrustedProxies": true,
        "sendInvoicesByEmail": true,
        "storeSystemEventsInAuditLogs": true,
        "useGlobalRunners": true,
        "acknowledgeLinkedAlertsWhenIncidentAcknowledged": true,
        "aiContext": true,
        "aiDailyAutonomousTokenLimit": true,
        "aiDailyFixTaskLimit": true,
        "aiDailySpendLimitInUSD": true,
        "aiDailyTokenLimit": true,
        "aiMaxConcurrentInvestigations": true,
        "aiRunCommandTimeLimitInMinutes": true,
        "aiRunMaxModelCalls": true,
        "aiRunMaxTokens": true,
        "aiRunMaxToolCalls": true,
        "aiRunTimeLimitInMinutes": true,
        "alertAiDailyAutonomousTokenLimit": true,
        "alertAiDailyFixTaskLimit": true,
        "alertAiInvestigationTimeLimitInMinutes": true,
        "alertAiMaxConcurrentInvestigations": true,
        "alertInvestigationDedupeWindowMinutes": true,
        "alertInvestigationMinimumSeverityId": true,
        "alertRetentionInDays": true,
        "autoAiRechargeByBalanceInUSD": true,
        "autoRechargeAiWhenCurrentBalanceFallsInUSD": true,
        "autoRechargeSmsOrCallByBalanceInUSD": true,
        "autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD": true,
        "callMessageTemplate": true,
        "callVoice": true,
        "defaultMetricCardinalityBudget": true,
        "defaultMetricDownsamplingRetentionDays": true,
        "defaultNetworkTopologyLayout": true,
        "defaultPagingLadder": true,
        "defaultTableColumns": true,
        "defaultTelemetryRetentionInDays": true,
        "detectVoicemailOnCalls": true,
        "disableDashboardRecording": true,
        "disableOnCallNotificationFallback": true,
        "discoveredDeviceRetentionInDays": true,
        "doNotAddGlobalProbesByDefaultOnNewMonitors": true,
        "enableAi": true,
        "enableAutoRechargeAiBalance": true,
        "enableAutoRechargeSmsOrCallBalance": true,
        "enableCallNotifications": true,
        "enableSmsNotifications": true,
        "enableTelegramNotifications": true,
        "enableWhatsAppNotifications": true,
        "incidentAiDailyAutonomousTokenLimit": true,
        "incidentAiDailyFixTaskLimit": true,
        "incidentAiInvestigationTimeLimitInMinutes": true,
        "incidentAiMaxConcurrentInvestigations": true,
        "incidentInvestigationDedupeWindowMinutes": true,
        "incidentInvestigationMinimumSeverityId": true,
        "incidentRetentionInDays": true,
        "keepIncidentsInPostmortemStatusIds": true,
        "keepIncidentsWithCompletedPostmortem": true,
        "limitAlertsToOneEpisode": true,
        "limitIncidentsToOneEpisode": true,
        "limitOnCallSmsAndCalls": true,
        "manageSignInWithSso": true,
        "notifyStatusPageSubscribersOfNewIncidentsByDefault": true,
        "onCallLimitExemptSeverityIds": true,
        "onCallLimitMinutes": true,
        "onCallPhoneCallLimit": true,
        "onCallSmsLimit": true,
        "projectLogsDailyIngestionBudgetInGB": true,
        "projectMetricsDailyIngestionBudgetInGB": true,
        "projectProfilesDailyIngestionBudgetInGB": true,
        "projectSecurityEventsDailyIngestionBudgetInGB": true,
        "projectTracesDailyIngestionBudgetInGB": true,
        "publishTelemetryUsageMetrics": true,
        "requireApprovalForIncidentPublicNotes": true,
        "requireApprovalForScheduledMaintenancePublicNotes": true,
        "requireIncomingRequestSecret": true,
        "requireOnCallPolicyWhenDeclaringIncident": true,
        "requirePhoneMethodForOnCall": true,
        "requireSsoForLogin": true,
        "requireSsoWithSsoProviderId": true,
        "requireTwoApprovalsForRiskierFixes": true,
        "resolveIncidentWhenAllLinkedAlertsResolved": true,
        "resolveLinkedAlertsWhenIncidentResolved": true,
        "startIncidentsDeclaredByHandAcknowledged": true,
        "telemetryRetentionConfig": true,
        "aiCurrentBalanceInUSDCents": true,
        "billingMarketplace": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "dataResidency": true,
        "gitHubAppInstallationId": true,
        "goals": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "letCustomerSupportAccessProject": true,
        "logsDailyIngestionBudgetInGB": true,
        "logsIngestionRateLimitInMBPerSecond": true,
        "maxTelemetryRetentionInDays": true,
        "metricsDailyIngestionBudgetInGB": true,
        "metricsIngestionRateLimitInMBPerSecond": true,
        "paymentProviderCustomerId": true,
        "paymentProviderMeteredSubscriptionId": true,
        "paymentProviderMeteredSubscriptionStatus": true,
        "paymentProviderSubscriptionId": true,
        "paymentProviderSubscriptionSeats": true,
        "paymentProviderSubscriptionStatus": true,
        "planName": true,
        "productSettings": true,
        "profilesDailyIngestionBudgetInGB": true,
        "profilesIngestionRateLimitInMBPerSecond": true,
        "resellerId": true,
        "resellerPlanId": true,
        "securityCaseAiOnItsOwnStamps": true,
        "securityEventsDailyIngestionBudgetInGB": true,
        "securityEventsIngestionRateLimitInMBPerSecond": true,
        "securityPrivateAddressesNoticeDismissedAt": true,
        "slug": true,
        "smsOrCallCurrentBalanceInUSDCents": true,
        "totalDailyIngestionBudgetInGB": true,
        "totalIngestionRateLimitInMBPerSecond": true,
        "tracesDailyIngestionBudgetInGB": true,
        "tracesIngestionRateLimitInMBPerSecond": true,
        "trialEndsAt": true,
        "workflowRunsInLast30Days": true,
        "_id": true,
    }

    readResp, err := r.client.PostWithSelect(ctx, "/project/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        /*
         * State already owns the id, so the resource is tracked and the next
         * refresh reconciles the remaining attributes. Warn rather than
         * error: erroring here would strand a real resource.
         */
        resp.Diagnostics.AddWarning("Read After Create Failed", fmt.Sprintf("Created project but could not read it back; state is incomplete until the next refresh: %s", err))
        return
    }

    var readResponse map[string]interface{}
    err = r.client.ParseResponse(readResp, &readResponse)
    if err != nil {
        resp.Diagnostics.AddWarning("Read After Create Failed", fmt.Sprintf("Created project but could not parse the read-back response; state is incomplete until the next refresh: %s", err))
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

    if obj, ok := dataMap["alertEpisodeNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["alertEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["alertEpisodeNumberPrefix"].(string); ok {
        data.AlertEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.AlertEpisodeNumberPrefix = types.StringNull()
    }
    data.AlertEpisodeNumbersStartAt = NumberFromAPI(data.AlertEpisodeNumbersStartAt, dataMap["alertEpisodeNumbersStartAt"])
    if obj, ok := dataMap["alertNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["alertNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["alertNumberPrefix"].(string); ok {
        data.AlertNumberPrefix = types.StringValue(val)
    } else {
        data.AlertNumberPrefix = types.StringNull()
    }
    data.AlertNumbersStartAt = NumberFromAPI(data.AlertNumbersStartAt, dataMap["alertNumbersStartAt"])
    data.AuditLogsRetentionInDays = NumberFromAPI(data.AuditLogsRetentionInDays, dataMap["auditLogsRetentionInDays"])
    if val, ok := dataMap["autoArchiveNonActionableExceptions"].(bool); ok {
        data.AutoArchiveNonActionableExceptions = types.BoolValue(val)
    }
    if obj, ok := dataMap["businessDetails"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BusinessDetails = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BusinessDetails = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if arr, ok := dataMap["businessDetails"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if val, ok := dataMap["businessDetails"].(string); ok {
        data.BusinessDetails = types.StringValue(val)
    } else {
        data.BusinessDetails = types.StringNull()
    }
    if obj, ok := dataMap["businessDetailsCountry"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if arr, ok := dataMap["businessDetailsCountry"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if val, ok := dataMap["businessDetailsCountry"].(string); ok {
        data.BusinessDetailsCountry = types.StringValue(val)
    } else {
        data.BusinessDetailsCountry = types.StringNull()
    }
    if val, ok := dataMap["enableAiInsights"].(bool); ok {
        data.EnableAiInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAuditLogs"].(bool); ok {
        data.EnableAuditLogs = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticAlertInvestigation"].(bool); ok {
        data.EnableAutomaticAlertInvestigation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticAlertRemediation"].(bool); ok {
        data.EnableAutomaticAlertRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticDataSecurityAi"].(bool); ok {
        data.EnableAutomaticDataSecurityAi = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticExceptionRemediation"].(bool); ok {
        data.EnableAutomaticExceptionRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticIncidentInvestigation"].(bool); ok {
        data.EnableAutomaticIncidentInvestigation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticIncidentRemediation"].(bool); ok {
        data.EnableAutomaticIncidentRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticLogRemediation"].(bool); ok {
        data.EnableAutomaticLogRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticMetricRemediation"].(bool); ok {
        data.EnableAutomaticMetricRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticPostmortemDraft"].(bool); ok {
        data.EnableAutomaticPostmortemDraft = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticProfileRemediation"].(bool); ok {
        data.EnableAutomaticProfileRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticSecurityCaseResponse"].(bool); ok {
        data.EnableAutomaticSecurityCaseResponse = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticSecurityCaseTriage"].(bool); ok {
        data.EnableAutomaticSecurityCaseTriage = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticTraceRemediation"].(bool); ok {
        data.EnableAutomaticTraceRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableExceptionInsights"].(bool); ok {
        data.EnableExceptionInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableInsightFixTasks"].(bool); ok {
        data.EnableInsightFixTasks = types.BoolValue(val)
    }
    if val, ok := dataMap["enableLogInsights"].(bool); ok {
        data.EnableLogInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMetricInsights"].(bool); ok {
        data.EnableMetricInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableProfileInsights"].(bool); ok {
        data.EnableProfileInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSecurityCaseAiRespondsFirst"].(bool); ok {
        data.EnableSecurityCaseAiRespondsFirst = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSecurityRiskCases"].(bool); ok {
        data.EnableSecurityRiskCases = types.BoolValue(val)
    }
    if val, ok := dataMap["enableTraceInsights"].(bool); ok {
        data.EnableTraceInsights = types.BoolValue(val)
    }
    if obj, ok := dataMap["financeAccountingEmail"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
            } else {
                data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
            } else {
                data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if arr, ok := dataMap["financeAccountingEmail"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if val, ok := dataMap["financeAccountingEmail"].(string); ok {
        data.FinanceAccountingEmail = types.StringValue(val)
    } else {
        data.FinanceAccountingEmail = types.StringNull()
    }
    if obj, ok := dataMap["incidentEpisodeNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["incidentEpisodeNumberPrefix"].(string); ok {
        data.IncidentEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentEpisodeNumberPrefix = types.StringNull()
    }
    data.IncidentEpisodeNumbersStartAt = NumberFromAPI(data.IncidentEpisodeNumbersStartAt, dataMap["incidentEpisodeNumbersStartAt"])
    if obj, ok := dataMap["incidentNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["incidentNumberPrefix"].(string); ok {
        data.IncidentNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentNumberPrefix = types.StringNull()
    }
    data.IncidentNumbersStartAt = NumberFromAPI(data.IncidentNumbersStartAt, dataMap["incidentNumbersStartAt"])
    if val, ok := dataMap["isFeatureFlagMonitorGroupsEnabled"].(bool); ok {
        data.IsFeatureFlagMonitorGroupsEnabled = types.BoolValue(val)
    }
    if val, ok := dataMap["isSessionReplayAllowed"].(bool); ok {
        data.IsSessionReplayAllowed = types.BoolValue(val)
    }
    if val, ok := dataMap["markSecurityCaseContainedWhenVerified"].(bool); ok {
        data.MarkSecurityCaseContainedWhenVerified = types.BoolValue(val)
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
    if obj, ok := dataMap["paymentProviderPlanId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderPlanId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderPlanId"].(string); ok {
        data.PaymentProviderPlanId = types.StringValue(val)
    } else {
        data.PaymentProviderPlanId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderPromoCode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderPromoCode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderPromoCode"].(string); ok {
        data.PaymentProviderPromoCode = types.StringValue(val)
    } else {
        data.PaymentProviderPromoCode = types.StringNull()
    }
    if val, ok := dataMap["recordAndTranscribeIncidentCalls"].(bool); ok {
        data.RecordAndTranscribeIncidentCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["requireUniqueNames"].(bool); ok {
        data.RequireUniqueNames = types.BoolValue(val)
    }
    if obj, ok := dataMap["scheduledMaintenanceNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["scheduledMaintenanceNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["scheduledMaintenanceNumberPrefix"].(string); ok {
        data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
    } else {
        data.ScheduledMaintenanceNumberPrefix = types.StringNull()
    }
    data.ScheduledMaintenanceNumbersStartAt = NumberFromAPI(data.ScheduledMaintenanceNumbersStartAt, dataMap["scheduledMaintenanceNumbersStartAt"])
    if obj, ok := dataMap["securityAccessLogFormat"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if arr, ok := dataMap["securityAccessLogFormat"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if val, ok := dataMap["securityAccessLogFormat"].(string); ok {
        data.SecurityAccessLogFormat = types.StringValue(val)
    } else {
        data.SecurityAccessLogFormat = types.StringNull()
    }
    data.SecurityAutomaticResponseMaxBlocksPerHour = NumberFromAPI(data.SecurityAutomaticResponseMaxBlocksPerHour, dataMap["securityAutomaticResponseMaxBlocksPerHour"])
    if obj, ok := dataMap["securityCaseAiAccountsMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiAccountsMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiAccountsMode"].(string); ok {
        data.SecurityCaseAiAccountsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiAccountsMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCaseMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCaseMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCaseMode"].(string); ok {
        data.SecurityCaseAiCaseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCaseMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCloseMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCloseMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCloseMode"].(string); ok {
        data.SecurityCaseAiCloseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCloseMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCodeMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCodeMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCodeMode"].(string); ok {
        data.SecurityCaseAiCodeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCodeMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiEdgeMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiEdgeMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiEdgeMode"].(string); ok {
        data.SecurityCaseAiEdgeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiEdgeMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiHoldBelowPriorityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiHoldBelowPriorityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiHoldBelowPriorityId"].(string); ok {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
    } else {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
    }
    data.SecurityCaseAiHoldMinutes = NumberFromAPI(data.SecurityCaseAiHoldMinutes, dataMap["securityCaseAiHoldMinutes"])
    if obj, ok := dataMap["securityCaseAiHostsMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiHostsMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiHostsMode"].(string); ok {
        data.SecurityCaseAiHostsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiHostsMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseNumberPrefix"].(string); ok {
        data.SecurityCaseNumberPrefix = types.StringValue(val)
    } else {
        data.SecurityCaseNumberPrefix = types.StringNull()
    }
    data.SecurityCaseNumbersStartAt = NumberFromAPI(data.SecurityCaseNumbersStartAt, dataMap["securityCaseNumbersStartAt"])
    if val, ok := dataMap["securityReadAccessLogForwardedFor"].(bool); ok {
        data.SecurityReadAccessLogForwardedFor = types.BoolValue(val)
    }
    data.SecurityRiskCaseThreshold = NumberFromAPI(data.SecurityRiskCaseThreshold, dataMap["securityRiskCaseThreshold"])
    if val, ok := dataMap["securityTrustOwnLoadBalancers"].(bool); ok {
        data.SecurityTrustOwnLoadBalancers = types.BoolValue(val)
    }
    if val, ok := dataMap["securityTrustPrivateAddresses"].(bool); ok {
        data.SecurityTrustPrivateAddresses = types.BoolValue(val)
    }
    if obj, ok := dataMap["securityTrustedProxies"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if arr, ok := dataMap["securityTrustedProxies"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if val, ok := dataMap["securityTrustedProxies"].(string); ok {
        data.SecurityTrustedProxies = types.StringValue(val)
    } else {
        data.SecurityTrustedProxies = types.StringNull()
    }
    if val, ok := dataMap["sendInvoicesByEmail"].(bool); ok {
        data.SendInvoicesByEmail = types.BoolValue(val)
    }
    if val, ok := dataMap["storeSystemEventsInAuditLogs"].(bool); ok {
        data.StoreSystemEventsInAuditLogs = types.BoolValue(val)
    }
    if val, ok := dataMap["useGlobalRunners"].(bool); ok {
        data.UseGlobalRunners = types.BoolValue(val)
    }
    if val, ok := dataMap["acknowledgeLinkedAlertsWhenIncidentAcknowledged"].(bool); ok {
        data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged = types.BoolValue(val)
    }
    if obj, ok := dataMap["aiContext"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AiContext = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AiContext = types.StringValue(string(jsonBytes))
            } else {
                data.AiContext = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AiContext = types.StringValue(string(jsonBytes))
            } else {
                data.AiContext = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if arr, ok := dataMap["aiContext"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if val, ok := dataMap["aiContext"].(string); ok {
        data.AiContext = types.StringValue(val)
    } else {
        data.AiContext = types.StringNull()
    }
    data.AiDailyAutonomousTokenLimit = NumberFromAPI(data.AiDailyAutonomousTokenLimit, dataMap["aiDailyAutonomousTokenLimit"])
    data.AiDailyFixTaskLimit = NumberFromAPI(data.AiDailyFixTaskLimit, dataMap["aiDailyFixTaskLimit"])
    data.AiDailySpendLimitInUsd = NumberFromAPI(data.AiDailySpendLimitInUsd, dataMap["aiDailySpendLimitInUSD"])
    data.AiDailyTokenLimit = NumberFromAPI(data.AiDailyTokenLimit, dataMap["aiDailyTokenLimit"])
    data.AiMaxConcurrentInvestigations = NumberFromAPI(data.AiMaxConcurrentInvestigations, dataMap["aiMaxConcurrentInvestigations"])
    data.AiRunCommandTimeLimitInMinutes = NumberFromAPI(data.AiRunCommandTimeLimitInMinutes, dataMap["aiRunCommandTimeLimitInMinutes"])
    data.AiRunMaxModelCalls = NumberFromAPI(data.AiRunMaxModelCalls, dataMap["aiRunMaxModelCalls"])
    data.AiRunMaxTokens = NumberFromAPI(data.AiRunMaxTokens, dataMap["aiRunMaxTokens"])
    data.AiRunMaxToolCalls = NumberFromAPI(data.AiRunMaxToolCalls, dataMap["aiRunMaxToolCalls"])
    data.AiRunTimeLimitInMinutes = NumberFromAPI(data.AiRunTimeLimitInMinutes, dataMap["aiRunTimeLimitInMinutes"])
    data.AlertAiDailyAutonomousTokenLimit = NumberFromAPI(data.AlertAiDailyAutonomousTokenLimit, dataMap["alertAiDailyAutonomousTokenLimit"])
    data.AlertAiDailyFixTaskLimit = NumberFromAPI(data.AlertAiDailyFixTaskLimit, dataMap["alertAiDailyFixTaskLimit"])
    data.AlertAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.AlertAiInvestigationTimeLimitInMinutes, dataMap["alertAiInvestigationTimeLimitInMinutes"])
    data.AlertAiMaxConcurrentInvestigations = NumberFromAPI(data.AlertAiMaxConcurrentInvestigations, dataMap["alertAiMaxConcurrentInvestigations"])
    data.AlertInvestigationDedupeWindowMinutes = NumberFromAPI(data.AlertInvestigationDedupeWindowMinutes, dataMap["alertInvestigationDedupeWindowMinutes"])
    if obj, ok := dataMap["alertInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := dataMap["alertInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := dataMap["alertInvestigationMinimumSeverityId"].(string); ok {
        data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.AlertInvestigationMinimumSeverityId = types.StringNull()
    }
    data.AlertRetentionInDays = NumberFromAPI(data.AlertRetentionInDays, dataMap["alertRetentionInDays"])
    data.AutoAiRechargeByBalanceInUsd = NumberFromAPI(data.AutoAiRechargeByBalanceInUsd, dataMap["autoAiRechargeByBalanceInUSD"])
    data.AutoRechargeAiWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd, dataMap["autoRechargeAiWhenCurrentBalanceFallsInUSD"])
    data.AutoRechargeSmsOrCallByBalanceInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallByBalanceInUsd, dataMap["autoRechargeSmsOrCallByBalanceInUSD"])
    data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd, dataMap["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"])
    if obj, ok := dataMap["callMessageTemplate"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallMessageTemplate = types.StringValue(string(jsonBytes))
            } else {
                data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallMessageTemplate = types.StringValue(string(jsonBytes))
            } else {
                data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if arr, ok := dataMap["callMessageTemplate"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if val, ok := dataMap["callMessageTemplate"].(string); ok {
        data.CallMessageTemplate = types.StringValue(val)
    } else {
        data.CallMessageTemplate = types.StringNull()
    }
    if obj, ok := dataMap["callVoice"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallVoice = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallVoice = types.StringValue(string(jsonBytes))
            } else {
                data.CallVoice = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallVoice = types.StringValue(string(jsonBytes))
            } else {
                data.CallVoice = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if arr, ok := dataMap["callVoice"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if val, ok := dataMap["callVoice"].(string); ok {
        data.CallVoice = types.StringValue(val)
    } else {
        data.CallVoice = types.StringNull()
    }
    data.DefaultMetricCardinalityBudget = NumberFromAPI(data.DefaultMetricCardinalityBudget, dataMap["defaultMetricCardinalityBudget"])
    if obj, ok := dataMap["defaultMetricDownsamplingRetentionDays"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultMetricDownsamplingRetentionDays"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultMetricDownsamplingRetentionDays"].(string); ok {
        data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
    } else {
        data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultNetworkTopologyLayout"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if arr, ok := dataMap["defaultNetworkTopologyLayout"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if val, ok := dataMap["defaultNetworkTopologyLayout"].(string); ok {
        data.DefaultNetworkTopologyLayout = types.StringValue(val)
    } else {
        data.DefaultNetworkTopologyLayout = types.StringNull()
    }
    if obj, ok := dataMap["defaultPagingLadder"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultPagingLadder = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultPagingLadder = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultPagingLadder"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultPagingLadder"].(string); ok {
        data.DefaultPagingLadder = NewJSONSubsetValue(val)
    } else {
        data.DefaultPagingLadder = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultTableColumns"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultTableColumns = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultTableColumns = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultTableColumns"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultTableColumns"].(string); ok {
        data.DefaultTableColumns = NewJSONSubsetValue(val)
    } else {
        data.DefaultTableColumns = NewJSONSubsetNull()
    }
    data.DefaultTelemetryRetentionInDays = NumberFromAPI(data.DefaultTelemetryRetentionInDays, dataMap["defaultTelemetryRetentionInDays"])
    if val, ok := dataMap["detectVoicemailOnCalls"].(bool); ok {
        data.DetectVoicemailOnCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["disableDashboardRecording"].(bool); ok {
        data.DisableDashboardRecording = types.BoolValue(val)
    }
    if val, ok := dataMap["disableOnCallNotificationFallback"].(bool); ok {
        data.DisableOnCallNotificationFallback = types.BoolValue(val)
    }
    data.DiscoveredDeviceRetentionInDays = NumberFromAPI(data.DiscoveredDeviceRetentionInDays, dataMap["discoveredDeviceRetentionInDays"])
    if val, ok := dataMap["doNotAddGlobalProbesByDefaultOnNewMonitors"].(bool); ok {
        data.DoNotAddGlobalProbesByDefaultOnNewMonitors = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAi"].(bool); ok {
        data.EnableAi = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutoRechargeAiBalance"].(bool); ok {
        data.EnableAutoRechargeAiBalance = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutoRechargeSmsOrCallBalance"].(bool); ok {
        data.EnableAutoRechargeSmsOrCallBalance = types.BoolValue(val)
    }
    if val, ok := dataMap["enableCallNotifications"].(bool); ok {
        data.EnableCallNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSmsNotifications"].(bool); ok {
        data.EnableSmsNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableTelegramNotifications"].(bool); ok {
        data.EnableTelegramNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableWhatsAppNotifications"].(bool); ok {
        data.EnableWhatsAppNotifications = types.BoolValue(val)
    }
    data.IncidentAiDailyAutonomousTokenLimit = NumberFromAPI(data.IncidentAiDailyAutonomousTokenLimit, dataMap["incidentAiDailyAutonomousTokenLimit"])
    data.IncidentAiDailyFixTaskLimit = NumberFromAPI(data.IncidentAiDailyFixTaskLimit, dataMap["incidentAiDailyFixTaskLimit"])
    data.IncidentAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.IncidentAiInvestigationTimeLimitInMinutes, dataMap["incidentAiInvestigationTimeLimitInMinutes"])
    data.IncidentAiMaxConcurrentInvestigations = NumberFromAPI(data.IncidentAiMaxConcurrentInvestigations, dataMap["incidentAiMaxConcurrentInvestigations"])
    data.IncidentInvestigationDedupeWindowMinutes = NumberFromAPI(data.IncidentInvestigationDedupeWindowMinutes, dataMap["incidentInvestigationDedupeWindowMinutes"])
    if obj, ok := dataMap["incidentInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := dataMap["incidentInvestigationMinimumSeverityId"].(string); ok {
        data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.IncidentInvestigationMinimumSeverityId = types.StringNull()
    }
    data.IncidentRetentionInDays = NumberFromAPI(data.IncidentRetentionInDays, dataMap["incidentRetentionInDays"])
    if obj, ok := dataMap["keepIncidentsInPostmortemStatusIds"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["keepIncidentsInPostmortemStatusIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["keepIncidentsInPostmortemStatusIds"].(string); ok {
        data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
    } else {
        data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
    }
    if val, ok := dataMap["keepIncidentsWithCompletedPostmortem"].(bool); ok {
        data.KeepIncidentsWithCompletedPostmortem = types.BoolValue(val)
    }
    if val, ok := dataMap["limitAlertsToOneEpisode"].(bool); ok {
        data.LimitAlertsToOneEpisode = types.BoolValue(val)
    }
    if val, ok := dataMap["limitIncidentsToOneEpisode"].(bool); ok {
        data.LimitIncidentsToOneEpisode = types.BoolValue(val)
    }
    if val, ok := dataMap["limitOnCallSmsAndCalls"].(bool); ok {
        data.LimitOnCallSmsAndCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["manageSignInWithSso"].(bool); ok {
        data.ManageSignInWithSso = types.BoolValue(val)
    }
    if val, ok := dataMap["notifyStatusPageSubscribersOfNewIncidentsByDefault"].(bool); ok {
        data.NotifyStatusPageSubscribersOfNewIncidentsByDefault = types.BoolValue(val)
    }
    if obj, ok := dataMap["onCallLimitExemptSeverityIds"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["onCallLimitExemptSeverityIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["onCallLimitExemptSeverityIds"].(string); ok {
        data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
    } else {
        data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
    }
    data.OnCallLimitMinutes = NumberFromAPI(data.OnCallLimitMinutes, dataMap["onCallLimitMinutes"])
    data.OnCallPhoneCallLimit = NumberFromAPI(data.OnCallPhoneCallLimit, dataMap["onCallPhoneCallLimit"])
    data.OnCallSmsLimit = NumberFromAPI(data.OnCallSmsLimit, dataMap["onCallSmsLimit"])
    data.ProjectLogsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectLogsDailyIngestionBudgetInGb, dataMap["projectLogsDailyIngestionBudgetInGB"])
    data.ProjectMetricsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectMetricsDailyIngestionBudgetInGb, dataMap["projectMetricsDailyIngestionBudgetInGB"])
    data.ProjectProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectProfilesDailyIngestionBudgetInGb, dataMap["projectProfilesDailyIngestionBudgetInGB"])
    data.ProjectSecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectSecurityEventsDailyIngestionBudgetInGb, dataMap["projectSecurityEventsDailyIngestionBudgetInGB"])
    data.ProjectTracesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectTracesDailyIngestionBudgetInGb, dataMap["projectTracesDailyIngestionBudgetInGB"])
    if val, ok := dataMap["publishTelemetryUsageMetrics"].(bool); ok {
        data.PublishTelemetryUsageMetrics = types.BoolValue(val)
    }
    if val, ok := dataMap["requireApprovalForIncidentPublicNotes"].(bool); ok {
        data.RequireApprovalForIncidentPublicNotes = types.BoolValue(val)
    }
    if val, ok := dataMap["requireApprovalForScheduledMaintenancePublicNotes"].(bool); ok {
        data.RequireApprovalForScheduledMaintenancePublicNotes = types.BoolValue(val)
    }
    if val, ok := dataMap["requireIncomingRequestSecret"].(bool); ok {
        data.RequireIncomingRequestSecret = types.BoolValue(val)
    }
    if val, ok := dataMap["requireOnCallPolicyWhenDeclaringIncident"].(bool); ok {
        data.RequireOnCallPolicyWhenDeclaringIncident = types.BoolValue(val)
    }
    if val, ok := dataMap["requirePhoneMethodForOnCall"].(bool); ok {
        data.RequirePhoneMethodForOnCall = types.BoolValue(val)
    }
    if val, ok := dataMap["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    }
    if obj, ok := dataMap["requireSsoWithSsoProviderId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
            } else {
                data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
            } else {
                data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if arr, ok := dataMap["requireSsoWithSsoProviderId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if val, ok := dataMap["requireSsoWithSsoProviderId"].(string); ok {
        data.RequireSsoWithSsoProviderId = types.StringValue(val)
    } else {
        data.RequireSsoWithSsoProviderId = types.StringNull()
    }
    if val, ok := dataMap["requireTwoApprovalsForRiskierFixes"].(bool); ok {
        data.RequireTwoApprovalsForRiskierFixes = types.BoolValue(val)
    }
    if val, ok := dataMap["resolveIncidentWhenAllLinkedAlertsResolved"].(bool); ok {
        data.ResolveIncidentWhenAllLinkedAlertsResolved = types.BoolValue(val)
    }
    if val, ok := dataMap["resolveLinkedAlertsWhenIncidentResolved"].(bool); ok {
        data.ResolveLinkedAlertsWhenIncidentResolved = types.BoolValue(val)
    }
    if val, ok := dataMap["startIncidentsDeclaredByHandAcknowledged"].(bool); ok {
        data.StartIncidentsDeclaredByHandAcknowledged = types.BoolValue(val)
    }
    if obj, ok := dataMap["telemetryRetentionConfig"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["telemetryRetentionConfig"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["telemetryRetentionConfig"].(string); ok {
        data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
    } else {
        data.TelemetryRetentionConfig = NewJSONSubsetNull()
    }
    data.AiCurrentBalanceInUsdCents = NumberFromAPI(data.AiCurrentBalanceInUsdCents, dataMap["aiCurrentBalanceInUSDCents"])
    if obj, ok := dataMap["billingMarketplace"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BillingMarketplace = types.StringValue(string(jsonBytes))
            } else {
                data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BillingMarketplace = types.StringValue(string(jsonBytes))
            } else {
                data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if arr, ok := dataMap["billingMarketplace"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if val, ok := dataMap["billingMarketplace"].(string); ok {
        data.BillingMarketplace = types.StringValue(val)
    } else {
        data.BillingMarketplace = types.StringNull()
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
    if obj, ok := dataMap["dataResidency"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DataResidency = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DataResidency = types.StringValue(string(jsonBytes))
            } else {
                data.DataResidency = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DataResidency = types.StringValue(string(jsonBytes))
            } else {
                data.DataResidency = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if arr, ok := dataMap["dataResidency"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if val, ok := dataMap["dataResidency"].(string); ok {
        data.DataResidency = types.StringValue(val)
    } else {
        data.DataResidency = types.StringNull()
    }
    if obj, ok := dataMap["gitHubAppInstallationId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
            } else {
                data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
            } else {
                data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if arr, ok := dataMap["gitHubAppInstallationId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if val, ok := dataMap["gitHubAppInstallationId"].(string); ok {
        data.GitHubAppInstallationId = types.StringValue(val)
    } else {
        data.GitHubAppInstallationId = types.StringNull()
    }
    if obj, ok := dataMap["goals"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Goals = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Goals = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Goals = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Goals = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Goals = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.Goals = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["goals"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Goals = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.Goals = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["goals"].(string); ok {
        data.Goals = NewJSONSubsetValue(val)
    } else {
        data.Goals = NewJSONSubsetNull()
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
    if val, ok := dataMap["letCustomerSupportAccessProject"].(bool); ok {
        data.LetCustomerSupportAccessProject = types.BoolValue(val)
    }
    data.LogsDailyIngestionBudgetInGb = NumberFromAPI(data.LogsDailyIngestionBudgetInGb, dataMap["logsDailyIngestionBudgetInGB"])
    data.LogsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.LogsIngestionRateLimitInMbPerSecond, dataMap["logsIngestionRateLimitInMBPerSecond"])
    data.MaxTelemetryRetentionInDays = NumberFromAPI(data.MaxTelemetryRetentionInDays, dataMap["maxTelemetryRetentionInDays"])
    data.MetricsDailyIngestionBudgetInGb = NumberFromAPI(data.MetricsDailyIngestionBudgetInGb, dataMap["metricsDailyIngestionBudgetInGB"])
    data.MetricsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.MetricsIngestionRateLimitInMbPerSecond, dataMap["metricsIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["paymentProviderCustomerId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderCustomerId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderCustomerId"].(string); ok {
        data.PaymentProviderCustomerId = types.StringValue(val)
    } else {
        data.PaymentProviderCustomerId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderMeteredSubscriptionId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderMeteredSubscriptionId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderMeteredSubscriptionId"].(string); ok {
        data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].(string); ok {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderSubscriptionId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderSubscriptionId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderSubscriptionId"].(string); ok {
        data.PaymentProviderSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionId = types.StringNull()
    }
    data.PaymentProviderSubscriptionSeats = NumberFromAPI(data.PaymentProviderSubscriptionSeats, dataMap["paymentProviderSubscriptionSeats"])
    if obj, ok := dataMap["paymentProviderSubscriptionStatus"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderSubscriptionStatus"].(string); ok {
        data.PaymentProviderSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionStatus = types.StringNull()
    }
    if obj, ok := dataMap["planName"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PlanName = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PlanName = types.StringValue(string(jsonBytes))
            } else {
                data.PlanName = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PlanName = types.StringValue(string(jsonBytes))
            } else {
                data.PlanName = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if arr, ok := dataMap["planName"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if val, ok := dataMap["planName"].(string); ok {
        data.PlanName = types.StringValue(val)
    } else {
        data.PlanName = types.StringNull()
    }
    if obj, ok := dataMap["productSettings"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductSettings = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ProductSettings = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ProductSettings = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["productSettings"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ProductSettings = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["productSettings"].(string); ok {
        data.ProductSettings = NewJSONSubsetValue(val)
    } else {
        data.ProductSettings = NewJSONSubsetNull()
    }
    data.ProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProfilesDailyIngestionBudgetInGb, dataMap["profilesDailyIngestionBudgetInGB"])
    data.ProfilesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.ProfilesIngestionRateLimitInMbPerSecond, dataMap["profilesIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["resellerId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ResellerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ResellerId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ResellerId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if arr, ok := dataMap["resellerId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if val, ok := dataMap["resellerId"].(string); ok {
        data.ResellerId = types.StringValue(val)
    } else {
        data.ResellerId = types.StringNull()
    }
    if obj, ok := dataMap["resellerPlanId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ResellerPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ResellerPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if arr, ok := dataMap["resellerPlanId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if val, ok := dataMap["resellerPlanId"].(string); ok {
        data.ResellerPlanId = types.StringValue(val)
    } else {
        data.ResellerPlanId = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiOnItsOwnStamps"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["securityCaseAiOnItsOwnStamps"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["securityCaseAiOnItsOwnStamps"].(string); ok {
        data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
    } else {
        data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
    }
    data.SecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.SecurityEventsDailyIngestionBudgetInGb, dataMap["securityEventsDailyIngestionBudgetInGB"])
    data.SecurityEventsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.SecurityEventsIngestionRateLimitInMbPerSecond, dataMap["securityEventsIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["securityPrivateAddressesNoticeDismissedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Value(val)
        } else {
            data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["securityPrivateAddressesNoticeDismissedAt"].(string); ok && val != "" {
        data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Value(val)
    } else {
        data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Null()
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
    data.SmsOrCallCurrentBalanceInUsdCents = NumberFromAPI(data.SmsOrCallCurrentBalanceInUsdCents, dataMap["smsOrCallCurrentBalanceInUSDCents"])
    data.TotalDailyIngestionBudgetInGb = NumberFromAPI(data.TotalDailyIngestionBudgetInGb, dataMap["totalDailyIngestionBudgetInGB"])
    data.TotalIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TotalIngestionRateLimitInMbPerSecond, dataMap["totalIngestionRateLimitInMBPerSecond"])
    data.TracesDailyIngestionBudgetInGb = NumberFromAPI(data.TracesDailyIngestionBudgetInGb, dataMap["tracesDailyIngestionBudgetInGB"])
    data.TracesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TracesIngestionRateLimitInMbPerSecond, dataMap["tracesIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["trialEndsAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.TrialEndsAt = NewRFC3339Value(val)
        } else {
            data.TrialEndsAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["trialEndsAt"].(string); ok && val != "" {
        data.TrialEndsAt = NewRFC3339Value(val)
    } else {
        data.TrialEndsAt = NewRFC3339Null()
    }
    data.WorkflowRunsInLast30Days = NumberFromAPI(data.WorkflowRunsInLast30Days, dataMap["workflowRunsInLast30Days"])
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    // The read response is authoritative, but never let it clobber the id we just received.
    data.Id = types.StringValue(createdId)

    // Unconfigured attributes keep their planned value; see keepPlannedValues.
    r.keepPlannedValues(&data, &plan, &config)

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

func (r *ProjectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
    var data ProjectResourceModel

    // Read Terraform prior state data into the model
    resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // Create select parameter to get full object
    selectParam := map[string]interface{}{
        "alertEpisodeNumberPrefix": true,
        "alertEpisodeNumbersStartAt": true,
        "alertNumberPrefix": true,
        "alertNumbersStartAt": true,
        "auditLogsRetentionInDays": true,
        "autoArchiveNonActionableExceptions": true,
        "businessDetails": true,
        "businessDetailsCountry": true,
        "enableAiInsights": true,
        "enableAuditLogs": true,
        "enableAutomaticAlertInvestigation": true,
        "enableAutomaticAlertRemediation": true,
        "enableAutomaticDataSecurityAi": true,
        "enableAutomaticExceptionRemediation": true,
        "enableAutomaticIncidentInvestigation": true,
        "enableAutomaticIncidentRemediation": true,
        "enableAutomaticLogRemediation": true,
        "enableAutomaticMetricRemediation": true,
        "enableAutomaticPostmortemDraft": true,
        "enableAutomaticProfileRemediation": true,
        "enableAutomaticSecurityCaseResponse": true,
        "enableAutomaticSecurityCaseTriage": true,
        "enableAutomaticTraceRemediation": true,
        "enableExceptionInsights": true,
        "enableInsightFixTasks": true,
        "enableLogInsights": true,
        "enableMetricInsights": true,
        "enableProfileInsights": true,
        "enableSecurityCaseAiRespondsFirst": true,
        "enableSecurityRiskCases": true,
        "enableTraceInsights": true,
        "financeAccountingEmail": true,
        "incidentEpisodeNumberPrefix": true,
        "incidentEpisodeNumbersStartAt": true,
        "incidentNumberPrefix": true,
        "incidentNumbersStartAt": true,
        "isFeatureFlagMonitorGroupsEnabled": true,
        "isSessionReplayAllowed": true,
        "markSecurityCaseContainedWhenVerified": true,
        "name": true,
        "paymentProviderPlanId": true,
        "paymentProviderPromoCode": true,
        "recordAndTranscribeIncidentCalls": true,
        "requireUniqueNames": true,
        "scheduledMaintenanceNumberPrefix": true,
        "scheduledMaintenanceNumbersStartAt": true,
        "securityAccessLogFormat": true,
        "securityAutomaticResponseMaxBlocksPerHour": true,
        "securityCaseAiAccountsMode": true,
        "securityCaseAiCaseMode": true,
        "securityCaseAiCloseMode": true,
        "securityCaseAiCodeMode": true,
        "securityCaseAiEdgeMode": true,
        "securityCaseAiHoldBelowPriorityId": true,
        "securityCaseAiHoldMinutes": true,
        "securityCaseAiHostsMode": true,
        "securityCaseNumberPrefix": true,
        "securityCaseNumbersStartAt": true,
        "securityReadAccessLogForwardedFor": true,
        "securityRiskCaseThreshold": true,
        "securityTrustOwnLoadBalancers": true,
        "securityTrustPrivateAddresses": true,
        "securityTrustedProxies": true,
        "sendInvoicesByEmail": true,
        "storeSystemEventsInAuditLogs": true,
        "useGlobalRunners": true,
        "acknowledgeLinkedAlertsWhenIncidentAcknowledged": true,
        "aiContext": true,
        "aiDailyAutonomousTokenLimit": true,
        "aiDailyFixTaskLimit": true,
        "aiDailySpendLimitInUSD": true,
        "aiDailyTokenLimit": true,
        "aiMaxConcurrentInvestigations": true,
        "aiRunCommandTimeLimitInMinutes": true,
        "aiRunMaxModelCalls": true,
        "aiRunMaxTokens": true,
        "aiRunMaxToolCalls": true,
        "aiRunTimeLimitInMinutes": true,
        "alertAiDailyAutonomousTokenLimit": true,
        "alertAiDailyFixTaskLimit": true,
        "alertAiInvestigationTimeLimitInMinutes": true,
        "alertAiMaxConcurrentInvestigations": true,
        "alertInvestigationDedupeWindowMinutes": true,
        "alertInvestigationMinimumSeverityId": true,
        "alertRetentionInDays": true,
        "autoAiRechargeByBalanceInUSD": true,
        "autoRechargeAiWhenCurrentBalanceFallsInUSD": true,
        "autoRechargeSmsOrCallByBalanceInUSD": true,
        "autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD": true,
        "callMessageTemplate": true,
        "callVoice": true,
        "defaultMetricCardinalityBudget": true,
        "defaultMetricDownsamplingRetentionDays": true,
        "defaultNetworkTopologyLayout": true,
        "defaultPagingLadder": true,
        "defaultTableColumns": true,
        "defaultTelemetryRetentionInDays": true,
        "detectVoicemailOnCalls": true,
        "disableDashboardRecording": true,
        "disableOnCallNotificationFallback": true,
        "discoveredDeviceRetentionInDays": true,
        "doNotAddGlobalProbesByDefaultOnNewMonitors": true,
        "enableAi": true,
        "enableAutoRechargeAiBalance": true,
        "enableAutoRechargeSmsOrCallBalance": true,
        "enableCallNotifications": true,
        "enableSmsNotifications": true,
        "enableTelegramNotifications": true,
        "enableWhatsAppNotifications": true,
        "incidentAiDailyAutonomousTokenLimit": true,
        "incidentAiDailyFixTaskLimit": true,
        "incidentAiInvestigationTimeLimitInMinutes": true,
        "incidentAiMaxConcurrentInvestigations": true,
        "incidentInvestigationDedupeWindowMinutes": true,
        "incidentInvestigationMinimumSeverityId": true,
        "incidentRetentionInDays": true,
        "keepIncidentsInPostmortemStatusIds": true,
        "keepIncidentsWithCompletedPostmortem": true,
        "limitAlertsToOneEpisode": true,
        "limitIncidentsToOneEpisode": true,
        "limitOnCallSmsAndCalls": true,
        "manageSignInWithSso": true,
        "notifyStatusPageSubscribersOfNewIncidentsByDefault": true,
        "onCallLimitExemptSeverityIds": true,
        "onCallLimitMinutes": true,
        "onCallPhoneCallLimit": true,
        "onCallSmsLimit": true,
        "projectLogsDailyIngestionBudgetInGB": true,
        "projectMetricsDailyIngestionBudgetInGB": true,
        "projectProfilesDailyIngestionBudgetInGB": true,
        "projectSecurityEventsDailyIngestionBudgetInGB": true,
        "projectTracesDailyIngestionBudgetInGB": true,
        "publishTelemetryUsageMetrics": true,
        "requireApprovalForIncidentPublicNotes": true,
        "requireApprovalForScheduledMaintenancePublicNotes": true,
        "requireIncomingRequestSecret": true,
        "requireOnCallPolicyWhenDeclaringIncident": true,
        "requirePhoneMethodForOnCall": true,
        "requireSsoForLogin": true,
        "requireSsoWithSsoProviderId": true,
        "requireTwoApprovalsForRiskierFixes": true,
        "resolveIncidentWhenAllLinkedAlertsResolved": true,
        "resolveLinkedAlertsWhenIncidentResolved": true,
        "startIncidentsDeclaredByHandAcknowledged": true,
        "telemetryRetentionConfig": true,
        "aiCurrentBalanceInUSDCents": true,
        "billingMarketplace": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "dataResidency": true,
        "gitHubAppInstallationId": true,
        "goals": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "letCustomerSupportAccessProject": true,
        "logsDailyIngestionBudgetInGB": true,
        "logsIngestionRateLimitInMBPerSecond": true,
        "maxTelemetryRetentionInDays": true,
        "metricsDailyIngestionBudgetInGB": true,
        "metricsIngestionRateLimitInMBPerSecond": true,
        "paymentProviderCustomerId": true,
        "paymentProviderMeteredSubscriptionId": true,
        "paymentProviderMeteredSubscriptionStatus": true,
        "paymentProviderSubscriptionId": true,
        "paymentProviderSubscriptionSeats": true,
        "paymentProviderSubscriptionStatus": true,
        "planName": true,
        "productSettings": true,
        "profilesDailyIngestionBudgetInGB": true,
        "profilesIngestionRateLimitInMBPerSecond": true,
        "resellerId": true,
        "resellerPlanId": true,
        "securityCaseAiOnItsOwnStamps": true,
        "securityEventsDailyIngestionBudgetInGB": true,
        "securityEventsIngestionRateLimitInMBPerSecond": true,
        "securityPrivateAddressesNoticeDismissedAt": true,
        "slug": true,
        "smsOrCallCurrentBalanceInUSDCents": true,
        "totalDailyIngestionBudgetInGB": true,
        "totalIngestionRateLimitInMBPerSecond": true,
        "tracesDailyIngestionBudgetInGB": true,
        "tracesIngestionRateLimitInMBPerSecond": true,
        "trialEndsAt": true,
        "workflowRunsInLast30Days": true,
        "_id": true,
    }

    // Make API call with select parameter
    httpResp, err := r.client.PostWithSelect(ctx, "/project/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read project, got error: %s", err))
        return
    }

    if httpResp.StatusCode == http.StatusNotFound {
        resp.State.RemoveResource(ctx)
        return
    }

    var projectResponse map[string]interface{}
    err = r.client.ParseResponse(httpResp, &projectResponse)
    if err != nil {
        resp.Diagnostics.AddError("Parse Error", fmt.Sprintf("Unable to parse project response, got error: %s", err))
        return
    }

    // Update the model with response data
    // Extract data from response wrapper
    var dataMap map[string]interface{}
    if wrapper, ok := projectResponse["data"].(map[string]interface{}); ok {
        // Response is wrapped in a data field
        dataMap = wrapper
    } else {
        // Response is the direct object
        dataMap = projectResponse
    }

    if obj, ok := dataMap["alertEpisodeNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["alertEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["alertEpisodeNumberPrefix"].(string); ok {
        data.AlertEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.AlertEpisodeNumberPrefix = types.StringNull()
    }
    data.AlertEpisodeNumbersStartAt = NumberFromAPI(data.AlertEpisodeNumbersStartAt, dataMap["alertEpisodeNumbersStartAt"])
    if obj, ok := dataMap["alertNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["alertNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["alertNumberPrefix"].(string); ok {
        data.AlertNumberPrefix = types.StringValue(val)
    } else {
        data.AlertNumberPrefix = types.StringNull()
    }
    data.AlertNumbersStartAt = NumberFromAPI(data.AlertNumbersStartAt, dataMap["alertNumbersStartAt"])
    data.AuditLogsRetentionInDays = NumberFromAPI(data.AuditLogsRetentionInDays, dataMap["auditLogsRetentionInDays"])
    if val, ok := dataMap["autoArchiveNonActionableExceptions"].(bool); ok {
        data.AutoArchiveNonActionableExceptions = types.BoolValue(val)
    }
    if obj, ok := dataMap["businessDetails"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BusinessDetails = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BusinessDetails = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if arr, ok := dataMap["businessDetails"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if val, ok := dataMap["businessDetails"].(string); ok {
        data.BusinessDetails = types.StringValue(val)
    } else {
        data.BusinessDetails = types.StringNull()
    }
    if obj, ok := dataMap["businessDetailsCountry"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if arr, ok := dataMap["businessDetailsCountry"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if val, ok := dataMap["businessDetailsCountry"].(string); ok {
        data.BusinessDetailsCountry = types.StringValue(val)
    } else {
        data.BusinessDetailsCountry = types.StringNull()
    }
    if val, ok := dataMap["enableAiInsights"].(bool); ok {
        data.EnableAiInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAuditLogs"].(bool); ok {
        data.EnableAuditLogs = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticAlertInvestigation"].(bool); ok {
        data.EnableAutomaticAlertInvestigation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticAlertRemediation"].(bool); ok {
        data.EnableAutomaticAlertRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticDataSecurityAi"].(bool); ok {
        data.EnableAutomaticDataSecurityAi = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticExceptionRemediation"].(bool); ok {
        data.EnableAutomaticExceptionRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticIncidentInvestigation"].(bool); ok {
        data.EnableAutomaticIncidentInvestigation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticIncidentRemediation"].(bool); ok {
        data.EnableAutomaticIncidentRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticLogRemediation"].(bool); ok {
        data.EnableAutomaticLogRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticMetricRemediation"].(bool); ok {
        data.EnableAutomaticMetricRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticPostmortemDraft"].(bool); ok {
        data.EnableAutomaticPostmortemDraft = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticProfileRemediation"].(bool); ok {
        data.EnableAutomaticProfileRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticSecurityCaseResponse"].(bool); ok {
        data.EnableAutomaticSecurityCaseResponse = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticSecurityCaseTriage"].(bool); ok {
        data.EnableAutomaticSecurityCaseTriage = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticTraceRemediation"].(bool); ok {
        data.EnableAutomaticTraceRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableExceptionInsights"].(bool); ok {
        data.EnableExceptionInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableInsightFixTasks"].(bool); ok {
        data.EnableInsightFixTasks = types.BoolValue(val)
    }
    if val, ok := dataMap["enableLogInsights"].(bool); ok {
        data.EnableLogInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMetricInsights"].(bool); ok {
        data.EnableMetricInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableProfileInsights"].(bool); ok {
        data.EnableProfileInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSecurityCaseAiRespondsFirst"].(bool); ok {
        data.EnableSecurityCaseAiRespondsFirst = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSecurityRiskCases"].(bool); ok {
        data.EnableSecurityRiskCases = types.BoolValue(val)
    }
    if val, ok := dataMap["enableTraceInsights"].(bool); ok {
        data.EnableTraceInsights = types.BoolValue(val)
    }
    if obj, ok := dataMap["financeAccountingEmail"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
            } else {
                data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
            } else {
                data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if arr, ok := dataMap["financeAccountingEmail"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if val, ok := dataMap["financeAccountingEmail"].(string); ok {
        data.FinanceAccountingEmail = types.StringValue(val)
    } else {
        data.FinanceAccountingEmail = types.StringNull()
    }
    if obj, ok := dataMap["incidentEpisodeNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["incidentEpisodeNumberPrefix"].(string); ok {
        data.IncidentEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentEpisodeNumberPrefix = types.StringNull()
    }
    data.IncidentEpisodeNumbersStartAt = NumberFromAPI(data.IncidentEpisodeNumbersStartAt, dataMap["incidentEpisodeNumbersStartAt"])
    if obj, ok := dataMap["incidentNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["incidentNumberPrefix"].(string); ok {
        data.IncidentNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentNumberPrefix = types.StringNull()
    }
    data.IncidentNumbersStartAt = NumberFromAPI(data.IncidentNumbersStartAt, dataMap["incidentNumbersStartAt"])
    if val, ok := dataMap["isFeatureFlagMonitorGroupsEnabled"].(bool); ok {
        data.IsFeatureFlagMonitorGroupsEnabled = types.BoolValue(val)
    }
    if val, ok := dataMap["isSessionReplayAllowed"].(bool); ok {
        data.IsSessionReplayAllowed = types.BoolValue(val)
    }
    if val, ok := dataMap["markSecurityCaseContainedWhenVerified"].(bool); ok {
        data.MarkSecurityCaseContainedWhenVerified = types.BoolValue(val)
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
    if obj, ok := dataMap["paymentProviderPlanId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderPlanId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderPlanId"].(string); ok {
        data.PaymentProviderPlanId = types.StringValue(val)
    } else {
        data.PaymentProviderPlanId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderPromoCode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderPromoCode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderPromoCode"].(string); ok {
        data.PaymentProviderPromoCode = types.StringValue(val)
    } else {
        data.PaymentProviderPromoCode = types.StringNull()
    }
    if val, ok := dataMap["recordAndTranscribeIncidentCalls"].(bool); ok {
        data.RecordAndTranscribeIncidentCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["requireUniqueNames"].(bool); ok {
        data.RequireUniqueNames = types.BoolValue(val)
    }
    if obj, ok := dataMap["scheduledMaintenanceNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["scheduledMaintenanceNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["scheduledMaintenanceNumberPrefix"].(string); ok {
        data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
    } else {
        data.ScheduledMaintenanceNumberPrefix = types.StringNull()
    }
    data.ScheduledMaintenanceNumbersStartAt = NumberFromAPI(data.ScheduledMaintenanceNumbersStartAt, dataMap["scheduledMaintenanceNumbersStartAt"])
    if obj, ok := dataMap["securityAccessLogFormat"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if arr, ok := dataMap["securityAccessLogFormat"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if val, ok := dataMap["securityAccessLogFormat"].(string); ok {
        data.SecurityAccessLogFormat = types.StringValue(val)
    } else {
        data.SecurityAccessLogFormat = types.StringNull()
    }
    data.SecurityAutomaticResponseMaxBlocksPerHour = NumberFromAPI(data.SecurityAutomaticResponseMaxBlocksPerHour, dataMap["securityAutomaticResponseMaxBlocksPerHour"])
    if obj, ok := dataMap["securityCaseAiAccountsMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiAccountsMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiAccountsMode"].(string); ok {
        data.SecurityCaseAiAccountsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiAccountsMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCaseMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCaseMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCaseMode"].(string); ok {
        data.SecurityCaseAiCaseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCaseMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCloseMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCloseMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCloseMode"].(string); ok {
        data.SecurityCaseAiCloseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCloseMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCodeMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCodeMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCodeMode"].(string); ok {
        data.SecurityCaseAiCodeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCodeMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiEdgeMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiEdgeMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiEdgeMode"].(string); ok {
        data.SecurityCaseAiEdgeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiEdgeMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiHoldBelowPriorityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiHoldBelowPriorityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiHoldBelowPriorityId"].(string); ok {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
    } else {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
    }
    data.SecurityCaseAiHoldMinutes = NumberFromAPI(data.SecurityCaseAiHoldMinutes, dataMap["securityCaseAiHoldMinutes"])
    if obj, ok := dataMap["securityCaseAiHostsMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiHostsMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiHostsMode"].(string); ok {
        data.SecurityCaseAiHostsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiHostsMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseNumberPrefix"].(string); ok {
        data.SecurityCaseNumberPrefix = types.StringValue(val)
    } else {
        data.SecurityCaseNumberPrefix = types.StringNull()
    }
    data.SecurityCaseNumbersStartAt = NumberFromAPI(data.SecurityCaseNumbersStartAt, dataMap["securityCaseNumbersStartAt"])
    if val, ok := dataMap["securityReadAccessLogForwardedFor"].(bool); ok {
        data.SecurityReadAccessLogForwardedFor = types.BoolValue(val)
    }
    data.SecurityRiskCaseThreshold = NumberFromAPI(data.SecurityRiskCaseThreshold, dataMap["securityRiskCaseThreshold"])
    if val, ok := dataMap["securityTrustOwnLoadBalancers"].(bool); ok {
        data.SecurityTrustOwnLoadBalancers = types.BoolValue(val)
    }
    if val, ok := dataMap["securityTrustPrivateAddresses"].(bool); ok {
        data.SecurityTrustPrivateAddresses = types.BoolValue(val)
    }
    if obj, ok := dataMap["securityTrustedProxies"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if arr, ok := dataMap["securityTrustedProxies"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if val, ok := dataMap["securityTrustedProxies"].(string); ok {
        data.SecurityTrustedProxies = types.StringValue(val)
    } else {
        data.SecurityTrustedProxies = types.StringNull()
    }
    if val, ok := dataMap["sendInvoicesByEmail"].(bool); ok {
        data.SendInvoicesByEmail = types.BoolValue(val)
    }
    if val, ok := dataMap["storeSystemEventsInAuditLogs"].(bool); ok {
        data.StoreSystemEventsInAuditLogs = types.BoolValue(val)
    }
    if val, ok := dataMap["useGlobalRunners"].(bool); ok {
        data.UseGlobalRunners = types.BoolValue(val)
    }
    if val, ok := dataMap["acknowledgeLinkedAlertsWhenIncidentAcknowledged"].(bool); ok {
        data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged = types.BoolValue(val)
    }
    if obj, ok := dataMap["aiContext"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AiContext = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AiContext = types.StringValue(string(jsonBytes))
            } else {
                data.AiContext = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AiContext = types.StringValue(string(jsonBytes))
            } else {
                data.AiContext = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if arr, ok := dataMap["aiContext"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if val, ok := dataMap["aiContext"].(string); ok {
        data.AiContext = types.StringValue(val)
    } else {
        data.AiContext = types.StringNull()
    }
    data.AiDailyAutonomousTokenLimit = NumberFromAPI(data.AiDailyAutonomousTokenLimit, dataMap["aiDailyAutonomousTokenLimit"])
    data.AiDailyFixTaskLimit = NumberFromAPI(data.AiDailyFixTaskLimit, dataMap["aiDailyFixTaskLimit"])
    data.AiDailySpendLimitInUsd = NumberFromAPI(data.AiDailySpendLimitInUsd, dataMap["aiDailySpendLimitInUSD"])
    data.AiDailyTokenLimit = NumberFromAPI(data.AiDailyTokenLimit, dataMap["aiDailyTokenLimit"])
    data.AiMaxConcurrentInvestigations = NumberFromAPI(data.AiMaxConcurrentInvestigations, dataMap["aiMaxConcurrentInvestigations"])
    data.AiRunCommandTimeLimitInMinutes = NumberFromAPI(data.AiRunCommandTimeLimitInMinutes, dataMap["aiRunCommandTimeLimitInMinutes"])
    data.AiRunMaxModelCalls = NumberFromAPI(data.AiRunMaxModelCalls, dataMap["aiRunMaxModelCalls"])
    data.AiRunMaxTokens = NumberFromAPI(data.AiRunMaxTokens, dataMap["aiRunMaxTokens"])
    data.AiRunMaxToolCalls = NumberFromAPI(data.AiRunMaxToolCalls, dataMap["aiRunMaxToolCalls"])
    data.AiRunTimeLimitInMinutes = NumberFromAPI(data.AiRunTimeLimitInMinutes, dataMap["aiRunTimeLimitInMinutes"])
    data.AlertAiDailyAutonomousTokenLimit = NumberFromAPI(data.AlertAiDailyAutonomousTokenLimit, dataMap["alertAiDailyAutonomousTokenLimit"])
    data.AlertAiDailyFixTaskLimit = NumberFromAPI(data.AlertAiDailyFixTaskLimit, dataMap["alertAiDailyFixTaskLimit"])
    data.AlertAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.AlertAiInvestigationTimeLimitInMinutes, dataMap["alertAiInvestigationTimeLimitInMinutes"])
    data.AlertAiMaxConcurrentInvestigations = NumberFromAPI(data.AlertAiMaxConcurrentInvestigations, dataMap["alertAiMaxConcurrentInvestigations"])
    data.AlertInvestigationDedupeWindowMinutes = NumberFromAPI(data.AlertInvestigationDedupeWindowMinutes, dataMap["alertInvestigationDedupeWindowMinutes"])
    if obj, ok := dataMap["alertInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := dataMap["alertInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := dataMap["alertInvestigationMinimumSeverityId"].(string); ok {
        data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.AlertInvestigationMinimumSeverityId = types.StringNull()
    }
    data.AlertRetentionInDays = NumberFromAPI(data.AlertRetentionInDays, dataMap["alertRetentionInDays"])
    data.AutoAiRechargeByBalanceInUsd = NumberFromAPI(data.AutoAiRechargeByBalanceInUsd, dataMap["autoAiRechargeByBalanceInUSD"])
    data.AutoRechargeAiWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd, dataMap["autoRechargeAiWhenCurrentBalanceFallsInUSD"])
    data.AutoRechargeSmsOrCallByBalanceInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallByBalanceInUsd, dataMap["autoRechargeSmsOrCallByBalanceInUSD"])
    data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd, dataMap["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"])
    if obj, ok := dataMap["callMessageTemplate"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallMessageTemplate = types.StringValue(string(jsonBytes))
            } else {
                data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallMessageTemplate = types.StringValue(string(jsonBytes))
            } else {
                data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if arr, ok := dataMap["callMessageTemplate"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if val, ok := dataMap["callMessageTemplate"].(string); ok {
        data.CallMessageTemplate = types.StringValue(val)
    } else {
        data.CallMessageTemplate = types.StringNull()
    }
    if obj, ok := dataMap["callVoice"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallVoice = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallVoice = types.StringValue(string(jsonBytes))
            } else {
                data.CallVoice = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallVoice = types.StringValue(string(jsonBytes))
            } else {
                data.CallVoice = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if arr, ok := dataMap["callVoice"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if val, ok := dataMap["callVoice"].(string); ok {
        data.CallVoice = types.StringValue(val)
    } else {
        data.CallVoice = types.StringNull()
    }
    data.DefaultMetricCardinalityBudget = NumberFromAPI(data.DefaultMetricCardinalityBudget, dataMap["defaultMetricCardinalityBudget"])
    if obj, ok := dataMap["defaultMetricDownsamplingRetentionDays"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultMetricDownsamplingRetentionDays"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultMetricDownsamplingRetentionDays"].(string); ok {
        data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
    } else {
        data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultNetworkTopologyLayout"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if arr, ok := dataMap["defaultNetworkTopologyLayout"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if val, ok := dataMap["defaultNetworkTopologyLayout"].(string); ok {
        data.DefaultNetworkTopologyLayout = types.StringValue(val)
    } else {
        data.DefaultNetworkTopologyLayout = types.StringNull()
    }
    if obj, ok := dataMap["defaultPagingLadder"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultPagingLadder = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultPagingLadder = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultPagingLadder"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultPagingLadder"].(string); ok {
        data.DefaultPagingLadder = NewJSONSubsetValue(val)
    } else {
        data.DefaultPagingLadder = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultTableColumns"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultTableColumns = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultTableColumns = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultTableColumns"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultTableColumns"].(string); ok {
        data.DefaultTableColumns = NewJSONSubsetValue(val)
    } else {
        data.DefaultTableColumns = NewJSONSubsetNull()
    }
    data.DefaultTelemetryRetentionInDays = NumberFromAPI(data.DefaultTelemetryRetentionInDays, dataMap["defaultTelemetryRetentionInDays"])
    if val, ok := dataMap["detectVoicemailOnCalls"].(bool); ok {
        data.DetectVoicemailOnCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["disableDashboardRecording"].(bool); ok {
        data.DisableDashboardRecording = types.BoolValue(val)
    }
    if val, ok := dataMap["disableOnCallNotificationFallback"].(bool); ok {
        data.DisableOnCallNotificationFallback = types.BoolValue(val)
    }
    data.DiscoveredDeviceRetentionInDays = NumberFromAPI(data.DiscoveredDeviceRetentionInDays, dataMap["discoveredDeviceRetentionInDays"])
    if val, ok := dataMap["doNotAddGlobalProbesByDefaultOnNewMonitors"].(bool); ok {
        data.DoNotAddGlobalProbesByDefaultOnNewMonitors = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAi"].(bool); ok {
        data.EnableAi = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutoRechargeAiBalance"].(bool); ok {
        data.EnableAutoRechargeAiBalance = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutoRechargeSmsOrCallBalance"].(bool); ok {
        data.EnableAutoRechargeSmsOrCallBalance = types.BoolValue(val)
    }
    if val, ok := dataMap["enableCallNotifications"].(bool); ok {
        data.EnableCallNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSmsNotifications"].(bool); ok {
        data.EnableSmsNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableTelegramNotifications"].(bool); ok {
        data.EnableTelegramNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableWhatsAppNotifications"].(bool); ok {
        data.EnableWhatsAppNotifications = types.BoolValue(val)
    }
    data.IncidentAiDailyAutonomousTokenLimit = NumberFromAPI(data.IncidentAiDailyAutonomousTokenLimit, dataMap["incidentAiDailyAutonomousTokenLimit"])
    data.IncidentAiDailyFixTaskLimit = NumberFromAPI(data.IncidentAiDailyFixTaskLimit, dataMap["incidentAiDailyFixTaskLimit"])
    data.IncidentAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.IncidentAiInvestigationTimeLimitInMinutes, dataMap["incidentAiInvestigationTimeLimitInMinutes"])
    data.IncidentAiMaxConcurrentInvestigations = NumberFromAPI(data.IncidentAiMaxConcurrentInvestigations, dataMap["incidentAiMaxConcurrentInvestigations"])
    data.IncidentInvestigationDedupeWindowMinutes = NumberFromAPI(data.IncidentInvestigationDedupeWindowMinutes, dataMap["incidentInvestigationDedupeWindowMinutes"])
    if obj, ok := dataMap["incidentInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := dataMap["incidentInvestigationMinimumSeverityId"].(string); ok {
        data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.IncidentInvestigationMinimumSeverityId = types.StringNull()
    }
    data.IncidentRetentionInDays = NumberFromAPI(data.IncidentRetentionInDays, dataMap["incidentRetentionInDays"])
    if obj, ok := dataMap["keepIncidentsInPostmortemStatusIds"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["keepIncidentsInPostmortemStatusIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["keepIncidentsInPostmortemStatusIds"].(string); ok {
        data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
    } else {
        data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
    }
    if val, ok := dataMap["keepIncidentsWithCompletedPostmortem"].(bool); ok {
        data.KeepIncidentsWithCompletedPostmortem = types.BoolValue(val)
    }
    if val, ok := dataMap["limitAlertsToOneEpisode"].(bool); ok {
        data.LimitAlertsToOneEpisode = types.BoolValue(val)
    }
    if val, ok := dataMap["limitIncidentsToOneEpisode"].(bool); ok {
        data.LimitIncidentsToOneEpisode = types.BoolValue(val)
    }
    if val, ok := dataMap["limitOnCallSmsAndCalls"].(bool); ok {
        data.LimitOnCallSmsAndCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["manageSignInWithSso"].(bool); ok {
        data.ManageSignInWithSso = types.BoolValue(val)
    }
    if val, ok := dataMap["notifyStatusPageSubscribersOfNewIncidentsByDefault"].(bool); ok {
        data.NotifyStatusPageSubscribersOfNewIncidentsByDefault = types.BoolValue(val)
    }
    if obj, ok := dataMap["onCallLimitExemptSeverityIds"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["onCallLimitExemptSeverityIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["onCallLimitExemptSeverityIds"].(string); ok {
        data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
    } else {
        data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
    }
    data.OnCallLimitMinutes = NumberFromAPI(data.OnCallLimitMinutes, dataMap["onCallLimitMinutes"])
    data.OnCallPhoneCallLimit = NumberFromAPI(data.OnCallPhoneCallLimit, dataMap["onCallPhoneCallLimit"])
    data.OnCallSmsLimit = NumberFromAPI(data.OnCallSmsLimit, dataMap["onCallSmsLimit"])
    data.ProjectLogsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectLogsDailyIngestionBudgetInGb, dataMap["projectLogsDailyIngestionBudgetInGB"])
    data.ProjectMetricsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectMetricsDailyIngestionBudgetInGb, dataMap["projectMetricsDailyIngestionBudgetInGB"])
    data.ProjectProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectProfilesDailyIngestionBudgetInGb, dataMap["projectProfilesDailyIngestionBudgetInGB"])
    data.ProjectSecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectSecurityEventsDailyIngestionBudgetInGb, dataMap["projectSecurityEventsDailyIngestionBudgetInGB"])
    data.ProjectTracesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectTracesDailyIngestionBudgetInGb, dataMap["projectTracesDailyIngestionBudgetInGB"])
    if val, ok := dataMap["publishTelemetryUsageMetrics"].(bool); ok {
        data.PublishTelemetryUsageMetrics = types.BoolValue(val)
    }
    if val, ok := dataMap["requireApprovalForIncidentPublicNotes"].(bool); ok {
        data.RequireApprovalForIncidentPublicNotes = types.BoolValue(val)
    }
    if val, ok := dataMap["requireApprovalForScheduledMaintenancePublicNotes"].(bool); ok {
        data.RequireApprovalForScheduledMaintenancePublicNotes = types.BoolValue(val)
    }
    if val, ok := dataMap["requireIncomingRequestSecret"].(bool); ok {
        data.RequireIncomingRequestSecret = types.BoolValue(val)
    }
    if val, ok := dataMap["requireOnCallPolicyWhenDeclaringIncident"].(bool); ok {
        data.RequireOnCallPolicyWhenDeclaringIncident = types.BoolValue(val)
    }
    if val, ok := dataMap["requirePhoneMethodForOnCall"].(bool); ok {
        data.RequirePhoneMethodForOnCall = types.BoolValue(val)
    }
    if val, ok := dataMap["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    }
    if obj, ok := dataMap["requireSsoWithSsoProviderId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
            } else {
                data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
            } else {
                data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if arr, ok := dataMap["requireSsoWithSsoProviderId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if val, ok := dataMap["requireSsoWithSsoProviderId"].(string); ok {
        data.RequireSsoWithSsoProviderId = types.StringValue(val)
    } else {
        data.RequireSsoWithSsoProviderId = types.StringNull()
    }
    if val, ok := dataMap["requireTwoApprovalsForRiskierFixes"].(bool); ok {
        data.RequireTwoApprovalsForRiskierFixes = types.BoolValue(val)
    }
    if val, ok := dataMap["resolveIncidentWhenAllLinkedAlertsResolved"].(bool); ok {
        data.ResolveIncidentWhenAllLinkedAlertsResolved = types.BoolValue(val)
    }
    if val, ok := dataMap["resolveLinkedAlertsWhenIncidentResolved"].(bool); ok {
        data.ResolveLinkedAlertsWhenIncidentResolved = types.BoolValue(val)
    }
    if val, ok := dataMap["startIncidentsDeclaredByHandAcknowledged"].(bool); ok {
        data.StartIncidentsDeclaredByHandAcknowledged = types.BoolValue(val)
    }
    if obj, ok := dataMap["telemetryRetentionConfig"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["telemetryRetentionConfig"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["telemetryRetentionConfig"].(string); ok {
        data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
    } else {
        data.TelemetryRetentionConfig = NewJSONSubsetNull()
    }
    data.AiCurrentBalanceInUsdCents = NumberFromAPI(data.AiCurrentBalanceInUsdCents, dataMap["aiCurrentBalanceInUSDCents"])
    if obj, ok := dataMap["billingMarketplace"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BillingMarketplace = types.StringValue(string(jsonBytes))
            } else {
                data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BillingMarketplace = types.StringValue(string(jsonBytes))
            } else {
                data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if arr, ok := dataMap["billingMarketplace"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if val, ok := dataMap["billingMarketplace"].(string); ok {
        data.BillingMarketplace = types.StringValue(val)
    } else {
        data.BillingMarketplace = types.StringNull()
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
    if obj, ok := dataMap["dataResidency"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DataResidency = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DataResidency = types.StringValue(string(jsonBytes))
            } else {
                data.DataResidency = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DataResidency = types.StringValue(string(jsonBytes))
            } else {
                data.DataResidency = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if arr, ok := dataMap["dataResidency"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if val, ok := dataMap["dataResidency"].(string); ok {
        data.DataResidency = types.StringValue(val)
    } else {
        data.DataResidency = types.StringNull()
    }
    if obj, ok := dataMap["gitHubAppInstallationId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
            } else {
                data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
            } else {
                data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if arr, ok := dataMap["gitHubAppInstallationId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if val, ok := dataMap["gitHubAppInstallationId"].(string); ok {
        data.GitHubAppInstallationId = types.StringValue(val)
    } else {
        data.GitHubAppInstallationId = types.StringNull()
    }
    if obj, ok := dataMap["goals"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Goals = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Goals = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Goals = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Goals = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Goals = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.Goals = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["goals"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Goals = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.Goals = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["goals"].(string); ok {
        data.Goals = NewJSONSubsetValue(val)
    } else {
        data.Goals = NewJSONSubsetNull()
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
    if val, ok := dataMap["letCustomerSupportAccessProject"].(bool); ok {
        data.LetCustomerSupportAccessProject = types.BoolValue(val)
    }
    data.LogsDailyIngestionBudgetInGb = NumberFromAPI(data.LogsDailyIngestionBudgetInGb, dataMap["logsDailyIngestionBudgetInGB"])
    data.LogsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.LogsIngestionRateLimitInMbPerSecond, dataMap["logsIngestionRateLimitInMBPerSecond"])
    data.MaxTelemetryRetentionInDays = NumberFromAPI(data.MaxTelemetryRetentionInDays, dataMap["maxTelemetryRetentionInDays"])
    data.MetricsDailyIngestionBudgetInGb = NumberFromAPI(data.MetricsDailyIngestionBudgetInGb, dataMap["metricsDailyIngestionBudgetInGB"])
    data.MetricsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.MetricsIngestionRateLimitInMbPerSecond, dataMap["metricsIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["paymentProviderCustomerId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderCustomerId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderCustomerId"].(string); ok {
        data.PaymentProviderCustomerId = types.StringValue(val)
    } else {
        data.PaymentProviderCustomerId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderMeteredSubscriptionId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderMeteredSubscriptionId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderMeteredSubscriptionId"].(string); ok {
        data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].(string); ok {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderSubscriptionId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderSubscriptionId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderSubscriptionId"].(string); ok {
        data.PaymentProviderSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionId = types.StringNull()
    }
    data.PaymentProviderSubscriptionSeats = NumberFromAPI(data.PaymentProviderSubscriptionSeats, dataMap["paymentProviderSubscriptionSeats"])
    if obj, ok := dataMap["paymentProviderSubscriptionStatus"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderSubscriptionStatus"].(string); ok {
        data.PaymentProviderSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionStatus = types.StringNull()
    }
    if obj, ok := dataMap["planName"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PlanName = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PlanName = types.StringValue(string(jsonBytes))
            } else {
                data.PlanName = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PlanName = types.StringValue(string(jsonBytes))
            } else {
                data.PlanName = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if arr, ok := dataMap["planName"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if val, ok := dataMap["planName"].(string); ok {
        data.PlanName = types.StringValue(val)
    } else {
        data.PlanName = types.StringNull()
    }
    if obj, ok := dataMap["productSettings"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductSettings = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ProductSettings = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ProductSettings = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["productSettings"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ProductSettings = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["productSettings"].(string); ok {
        data.ProductSettings = NewJSONSubsetValue(val)
    } else {
        data.ProductSettings = NewJSONSubsetNull()
    }
    data.ProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProfilesDailyIngestionBudgetInGb, dataMap["profilesDailyIngestionBudgetInGB"])
    data.ProfilesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.ProfilesIngestionRateLimitInMbPerSecond, dataMap["profilesIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["resellerId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ResellerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ResellerId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ResellerId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if arr, ok := dataMap["resellerId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if val, ok := dataMap["resellerId"].(string); ok {
        data.ResellerId = types.StringValue(val)
    } else {
        data.ResellerId = types.StringNull()
    }
    if obj, ok := dataMap["resellerPlanId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ResellerPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ResellerPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if arr, ok := dataMap["resellerPlanId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if val, ok := dataMap["resellerPlanId"].(string); ok {
        data.ResellerPlanId = types.StringValue(val)
    } else {
        data.ResellerPlanId = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiOnItsOwnStamps"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["securityCaseAiOnItsOwnStamps"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["securityCaseAiOnItsOwnStamps"].(string); ok {
        data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
    } else {
        data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
    }
    data.SecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.SecurityEventsDailyIngestionBudgetInGb, dataMap["securityEventsDailyIngestionBudgetInGB"])
    data.SecurityEventsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.SecurityEventsIngestionRateLimitInMbPerSecond, dataMap["securityEventsIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["securityPrivateAddressesNoticeDismissedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Value(val)
        } else {
            data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["securityPrivateAddressesNoticeDismissedAt"].(string); ok && val != "" {
        data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Value(val)
    } else {
        data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Null()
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
    data.SmsOrCallCurrentBalanceInUsdCents = NumberFromAPI(data.SmsOrCallCurrentBalanceInUsdCents, dataMap["smsOrCallCurrentBalanceInUSDCents"])
    data.TotalDailyIngestionBudgetInGb = NumberFromAPI(data.TotalDailyIngestionBudgetInGb, dataMap["totalDailyIngestionBudgetInGB"])
    data.TotalIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TotalIngestionRateLimitInMbPerSecond, dataMap["totalIngestionRateLimitInMBPerSecond"])
    data.TracesDailyIngestionBudgetInGb = NumberFromAPI(data.TracesDailyIngestionBudgetInGb, dataMap["tracesDailyIngestionBudgetInGB"])
    data.TracesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TracesIngestionRateLimitInMbPerSecond, dataMap["tracesIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["trialEndsAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.TrialEndsAt = NewRFC3339Value(val)
        } else {
            data.TrialEndsAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["trialEndsAt"].(string); ok && val != "" {
        data.TrialEndsAt = NewRFC3339Value(val)
    } else {
        data.TrialEndsAt = NewRFC3339Null()
    }
    data.WorkflowRunsInLast30Days = NumberFromAPI(data.WorkflowRunsInLast30Days, dataMap["workflowRunsInLast30Days"])
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }

    // Save updated data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
    if resp.Diagnostics.HasError() {
        return
    }

    // A text OneUptime keeps in another spelling stays as the configuration writes it (see spelling.go).
    resp.Diagnostics.Append(KeepSpellingAfterRead(ctx, req.State, &resp.State, req.Private, resp.Private)...)
}

func (r *ProjectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
    // A name another record has is refused with what to import (see client.go's ForResource).
    ctx = ForResource(ctx, "oneuptime_project")

    var data ProjectResourceModel
    var state ProjectResourceModel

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
        "default_metric_downsampling_retention_days": !data.DefaultMetricDownsamplingRetentionDays.Equal(state.DefaultMetricDownsamplingRetentionDays),
        "default_paging_ladder": !data.DefaultPagingLadder.Equal(state.DefaultPagingLadder),
        "default_table_columns": !data.DefaultTableColumns.Equal(state.DefaultTableColumns),
        "keep_incidents_in_postmortem_status_ids": !data.KeepIncidentsInPostmortemStatusIds.Equal(state.KeepIncidentsInPostmortemStatusIds),
        "on_call_limit_exempt_severity_ids": !data.OnCallLimitExemptSeverityIds.Equal(state.OnCallLimitExemptSeverityIds),
        "telemetry_retention_config": !data.TelemetryRetentionConfig.Equal(state.TelemetryRetentionConfig),
    }

    // What the configuration sets, and what Terraform planned (see keepPlannedValues).
    var config ProjectResourceModel
    resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
    if resp.Diagnostics.HasError() {
        return
    }
    plan := data

    // Create API request body
    projectRequest := map[string]interface{}{
        "data": map[string]interface{}{},
    }
    requestDataMap := projectRequest["data"].(map[string]interface{})

    if !data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsUnknown() && !state.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsUnknown() && !data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.Equal(state.AcknowledgeLinkedAlertsWhenIncidentAcknowledged) {
        requestDataMap["acknowledgeLinkedAlertsWhenIncidentAcknowledged"] = data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.ValueBool()
    }
    if !data.AiContext.IsUnknown() && !state.AiContext.IsUnknown() && !data.AiContext.Equal(state.AiContext) {
        requestDataMap["aiContext"] = data.AiContext.ValueString()
    }
    if !data.AiDailyAutonomousTokenLimit.IsUnknown() && !state.AiDailyAutonomousTokenLimit.IsUnknown() && !data.AiDailyAutonomousTokenLimit.Equal(state.AiDailyAutonomousTokenLimit) {
        requestDataMap["aiDailyAutonomousTokenLimit"] = r.bigFloatToFloat64(data.AiDailyAutonomousTokenLimit.ValueBigFloat())
    }
    if !data.AiDailyFixTaskLimit.IsUnknown() && !state.AiDailyFixTaskLimit.IsUnknown() && !data.AiDailyFixTaskLimit.Equal(state.AiDailyFixTaskLimit) {
        requestDataMap["aiDailyFixTaskLimit"] = r.bigFloatToFloat64(data.AiDailyFixTaskLimit.ValueBigFloat())
    }
    if !data.AiDailySpendLimitInUsd.IsUnknown() && !state.AiDailySpendLimitInUsd.IsUnknown() && !data.AiDailySpendLimitInUsd.Equal(state.AiDailySpendLimitInUsd) {
        requestDataMap["aiDailySpendLimitInUSD"] = r.bigFloatToFloat64(data.AiDailySpendLimitInUsd.ValueBigFloat())
    }
    if !data.AiDailyTokenLimit.IsUnknown() && !state.AiDailyTokenLimit.IsUnknown() && !data.AiDailyTokenLimit.Equal(state.AiDailyTokenLimit) {
        requestDataMap["aiDailyTokenLimit"] = r.bigFloatToFloat64(data.AiDailyTokenLimit.ValueBigFloat())
    }
    if !data.AiMaxConcurrentInvestigations.IsUnknown() && !state.AiMaxConcurrentInvestigations.IsUnknown() && !data.AiMaxConcurrentInvestigations.Equal(state.AiMaxConcurrentInvestigations) {
        requestDataMap["aiMaxConcurrentInvestigations"] = r.bigFloatToFloat64(data.AiMaxConcurrentInvestigations.ValueBigFloat())
    }
    if !data.AiRunCommandTimeLimitInMinutes.IsUnknown() && !state.AiRunCommandTimeLimitInMinutes.IsUnknown() && !data.AiRunCommandTimeLimitInMinutes.Equal(state.AiRunCommandTimeLimitInMinutes) {
        requestDataMap["aiRunCommandTimeLimitInMinutes"] = r.bigFloatToFloat64(data.AiRunCommandTimeLimitInMinutes.ValueBigFloat())
    }
    if !data.AiRunMaxModelCalls.IsUnknown() && !state.AiRunMaxModelCalls.IsUnknown() && !data.AiRunMaxModelCalls.Equal(state.AiRunMaxModelCalls) {
        requestDataMap["aiRunMaxModelCalls"] = r.bigFloatToFloat64(data.AiRunMaxModelCalls.ValueBigFloat())
    }
    if !data.AiRunMaxTokens.IsUnknown() && !state.AiRunMaxTokens.IsUnknown() && !data.AiRunMaxTokens.Equal(state.AiRunMaxTokens) {
        requestDataMap["aiRunMaxTokens"] = r.bigFloatToFloat64(data.AiRunMaxTokens.ValueBigFloat())
    }
    if !data.AiRunMaxToolCalls.IsUnknown() && !state.AiRunMaxToolCalls.IsUnknown() && !data.AiRunMaxToolCalls.Equal(state.AiRunMaxToolCalls) {
        requestDataMap["aiRunMaxToolCalls"] = r.bigFloatToFloat64(data.AiRunMaxToolCalls.ValueBigFloat())
    }
    if !data.AiRunTimeLimitInMinutes.IsUnknown() && !state.AiRunTimeLimitInMinutes.IsUnknown() && !data.AiRunTimeLimitInMinutes.Equal(state.AiRunTimeLimitInMinutes) {
        requestDataMap["aiRunTimeLimitInMinutes"] = r.bigFloatToFloat64(data.AiRunTimeLimitInMinutes.ValueBigFloat())
    }
    if !data.AlertAiDailyAutonomousTokenLimit.IsUnknown() && !state.AlertAiDailyAutonomousTokenLimit.IsUnknown() && !data.AlertAiDailyAutonomousTokenLimit.Equal(state.AlertAiDailyAutonomousTokenLimit) {
        requestDataMap["alertAiDailyAutonomousTokenLimit"] = r.bigFloatToFloat64(data.AlertAiDailyAutonomousTokenLimit.ValueBigFloat())
    }
    if !data.AlertAiDailyFixTaskLimit.IsUnknown() && !state.AlertAiDailyFixTaskLimit.IsUnknown() && !data.AlertAiDailyFixTaskLimit.Equal(state.AlertAiDailyFixTaskLimit) {
        requestDataMap["alertAiDailyFixTaskLimit"] = r.bigFloatToFloat64(data.AlertAiDailyFixTaskLimit.ValueBigFloat())
    }
    if !data.AlertAiInvestigationTimeLimitInMinutes.IsUnknown() && !state.AlertAiInvestigationTimeLimitInMinutes.IsUnknown() && !data.AlertAiInvestigationTimeLimitInMinutes.Equal(state.AlertAiInvestigationTimeLimitInMinutes) {
        requestDataMap["alertAiInvestigationTimeLimitInMinutes"] = r.bigFloatToFloat64(data.AlertAiInvestigationTimeLimitInMinutes.ValueBigFloat())
    }
    if !data.AlertAiMaxConcurrentInvestigations.IsUnknown() && !state.AlertAiMaxConcurrentInvestigations.IsUnknown() && !data.AlertAiMaxConcurrentInvestigations.Equal(state.AlertAiMaxConcurrentInvestigations) {
        requestDataMap["alertAiMaxConcurrentInvestigations"] = r.bigFloatToFloat64(data.AlertAiMaxConcurrentInvestigations.ValueBigFloat())
    }
    if !data.AlertEpisodeNumberPrefix.IsUnknown() && !state.AlertEpisodeNumberPrefix.IsUnknown() && !data.AlertEpisodeNumberPrefix.Equal(state.AlertEpisodeNumberPrefix) {
        requestDataMap["alertEpisodeNumberPrefix"] = data.AlertEpisodeNumberPrefix.ValueString()
    }
    if !data.AlertEpisodeNumbersStartAt.IsUnknown() && !state.AlertEpisodeNumbersStartAt.IsUnknown() && !data.AlertEpisodeNumbersStartAt.Equal(state.AlertEpisodeNumbersStartAt) {
        requestDataMap["alertEpisodeNumbersStartAt"] = r.bigFloatToFloat64(data.AlertEpisodeNumbersStartAt.ValueBigFloat())
    }
    if !data.AlertInvestigationDedupeWindowMinutes.IsUnknown() && !state.AlertInvestigationDedupeWindowMinutes.IsUnknown() && !data.AlertInvestigationDedupeWindowMinutes.Equal(state.AlertInvestigationDedupeWindowMinutes) {
        requestDataMap["alertInvestigationDedupeWindowMinutes"] = r.bigFloatToFloat64(data.AlertInvestigationDedupeWindowMinutes.ValueBigFloat())
    }
    if !data.AlertInvestigationMinimumSeverityId.IsUnknown() && !state.AlertInvestigationMinimumSeverityId.IsUnknown() && !data.AlertInvestigationMinimumSeverityId.Equal(state.AlertInvestigationMinimumSeverityId) {
        requestDataMap["alertInvestigationMinimumSeverityId"] = data.AlertInvestigationMinimumSeverityId.ValueString()
    }
    if !data.AlertNumberPrefix.IsUnknown() && !state.AlertNumberPrefix.IsUnknown() && !data.AlertNumberPrefix.Equal(state.AlertNumberPrefix) {
        requestDataMap["alertNumberPrefix"] = data.AlertNumberPrefix.ValueString()
    }
    if !data.AlertNumbersStartAt.IsUnknown() && !state.AlertNumbersStartAt.IsUnknown() && !data.AlertNumbersStartAt.Equal(state.AlertNumbersStartAt) {
        requestDataMap["alertNumbersStartAt"] = r.bigFloatToFloat64(data.AlertNumbersStartAt.ValueBigFloat())
    }
    if !data.AlertRetentionInDays.IsUnknown() && !state.AlertRetentionInDays.IsUnknown() && !data.AlertRetentionInDays.Equal(state.AlertRetentionInDays) {
        requestDataMap["alertRetentionInDays"] = r.bigFloatToFloat64(data.AlertRetentionInDays.ValueBigFloat())
    }
    if !data.AuditLogsRetentionInDays.IsUnknown() && !state.AuditLogsRetentionInDays.IsUnknown() && !data.AuditLogsRetentionInDays.Equal(state.AuditLogsRetentionInDays) {
        requestDataMap["auditLogsRetentionInDays"] = r.bigFloatToFloat64(data.AuditLogsRetentionInDays.ValueBigFloat())
    }
    if !data.AutoAiRechargeByBalanceInUsd.IsUnknown() && !state.AutoAiRechargeByBalanceInUsd.IsUnknown() && !data.AutoAiRechargeByBalanceInUsd.Equal(state.AutoAiRechargeByBalanceInUsd) {
        requestDataMap["autoAiRechargeByBalanceInUSD"] = r.bigFloatToFloat64(data.AutoAiRechargeByBalanceInUsd.ValueBigFloat())
    }
    if !data.AutoArchiveNonActionableExceptions.IsUnknown() && !state.AutoArchiveNonActionableExceptions.IsUnknown() && !data.AutoArchiveNonActionableExceptions.Equal(state.AutoArchiveNonActionableExceptions) {
        requestDataMap["autoArchiveNonActionableExceptions"] = data.AutoArchiveNonActionableExceptions.ValueBool()
    }
    if !data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsUnknown() && !state.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsUnknown() && !data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.Equal(state.AutoRechargeAiWhenCurrentBalanceFallsInUsd) {
        requestDataMap["autoRechargeAiWhenCurrentBalanceFallsInUSD"] = r.bigFloatToFloat64(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.ValueBigFloat())
    }
    if !data.AutoRechargeSmsOrCallByBalanceInUsd.IsUnknown() && !state.AutoRechargeSmsOrCallByBalanceInUsd.IsUnknown() && !data.AutoRechargeSmsOrCallByBalanceInUsd.Equal(state.AutoRechargeSmsOrCallByBalanceInUsd) {
        requestDataMap["autoRechargeSmsOrCallByBalanceInUSD"] = r.bigFloatToFloat64(data.AutoRechargeSmsOrCallByBalanceInUsd.ValueBigFloat())
    }
    if !data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsUnknown() && !state.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsUnknown() && !data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.Equal(state.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd) {
        requestDataMap["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"] = r.bigFloatToFloat64(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.ValueBigFloat())
    }
    if !data.BusinessDetails.IsUnknown() && !state.BusinessDetails.IsUnknown() && !data.BusinessDetails.Equal(state.BusinessDetails) {
        requestDataMap["businessDetails"] = data.BusinessDetails.ValueString()
    }
    if !data.BusinessDetailsCountry.IsUnknown() && !state.BusinessDetailsCountry.IsUnknown() && !data.BusinessDetailsCountry.Equal(state.BusinessDetailsCountry) {
        requestDataMap["businessDetailsCountry"] = data.BusinessDetailsCountry.ValueString()
    }
    if !data.CallMessageTemplate.IsUnknown() && !state.CallMessageTemplate.IsUnknown() && !data.CallMessageTemplate.Equal(state.CallMessageTemplate) {
        requestDataMap["callMessageTemplate"] = data.CallMessageTemplate.ValueString()
    }
    if !data.CallVoice.IsUnknown() && !state.CallVoice.IsUnknown() && !data.CallVoice.Equal(state.CallVoice) {
        requestDataMap["callVoice"] = data.CallVoice.ValueString()
    }
    if !data.DefaultMetricCardinalityBudget.IsUnknown() && !state.DefaultMetricCardinalityBudget.IsUnknown() && !data.DefaultMetricCardinalityBudget.Equal(state.DefaultMetricCardinalityBudget) {
        requestDataMap["defaultMetricCardinalityBudget"] = r.bigFloatToFloat64(data.DefaultMetricCardinalityBudget.ValueBigFloat())
    }
    if !data.DefaultMetricDownsamplingRetentionDays.IsUnknown() && !state.DefaultMetricDownsamplingRetentionDays.IsUnknown() && !data.DefaultMetricDownsamplingRetentionDays.Equal(state.DefaultMetricDownsamplingRetentionDays) {
        var defaultmetricdownsamplingretentiondaysData interface{}
        if err := json.Unmarshal([]byte(data.DefaultMetricDownsamplingRetentionDays.ValueString()), &defaultmetricdownsamplingretentiondaysData); err == nil {
            requestDataMap["defaultMetricDownsamplingRetentionDays"] = defaultmetricdownsamplingretentiondaysData
        } else {
            requestDataMap["defaultMetricDownsamplingRetentionDays"] = data.DefaultMetricDownsamplingRetentionDays.ValueString()
        }
    }
    if !data.DefaultNetworkTopologyLayout.IsUnknown() && !state.DefaultNetworkTopologyLayout.IsUnknown() && !data.DefaultNetworkTopologyLayout.Equal(state.DefaultNetworkTopologyLayout) {
        requestDataMap["defaultNetworkTopologyLayout"] = data.DefaultNetworkTopologyLayout.ValueString()
    }
    if !data.DefaultPagingLadder.IsUnknown() && !state.DefaultPagingLadder.IsUnknown() && !data.DefaultPagingLadder.Equal(state.DefaultPagingLadder) {
        var defaultpagingladderData interface{}
        if err := json.Unmarshal([]byte(data.DefaultPagingLadder.ValueString()), &defaultpagingladderData); err == nil {
            requestDataMap["defaultPagingLadder"] = defaultpagingladderData
        } else {
            requestDataMap["defaultPagingLadder"] = data.DefaultPagingLadder.ValueString()
        }
    }
    if !data.DefaultTableColumns.IsUnknown() && !state.DefaultTableColumns.IsUnknown() && !data.DefaultTableColumns.Equal(state.DefaultTableColumns) {
        var defaulttablecolumnsData interface{}
        if err := json.Unmarshal([]byte(data.DefaultTableColumns.ValueString()), &defaulttablecolumnsData); err == nil {
            requestDataMap["defaultTableColumns"] = defaulttablecolumnsData
        } else {
            requestDataMap["defaultTableColumns"] = data.DefaultTableColumns.ValueString()
        }
    }
    if !data.DefaultTelemetryRetentionInDays.IsUnknown() && !state.DefaultTelemetryRetentionInDays.IsUnknown() && !data.DefaultTelemetryRetentionInDays.Equal(state.DefaultTelemetryRetentionInDays) {
        requestDataMap["defaultTelemetryRetentionInDays"] = r.bigFloatToFloat64(data.DefaultTelemetryRetentionInDays.ValueBigFloat())
    }
    if !data.DetectVoicemailOnCalls.IsUnknown() && !state.DetectVoicemailOnCalls.IsUnknown() && !data.DetectVoicemailOnCalls.Equal(state.DetectVoicemailOnCalls) {
        requestDataMap["detectVoicemailOnCalls"] = data.DetectVoicemailOnCalls.ValueBool()
    }
    if !data.DisableDashboardRecording.IsUnknown() && !state.DisableDashboardRecording.IsUnknown() && !data.DisableDashboardRecording.Equal(state.DisableDashboardRecording) {
        requestDataMap["disableDashboardRecording"] = data.DisableDashboardRecording.ValueBool()
    }
    if !data.DisableOnCallNotificationFallback.IsUnknown() && !state.DisableOnCallNotificationFallback.IsUnknown() && !data.DisableOnCallNotificationFallback.Equal(state.DisableOnCallNotificationFallback) {
        requestDataMap["disableOnCallNotificationFallback"] = data.DisableOnCallNotificationFallback.ValueBool()
    }
    if !data.DiscoveredDeviceRetentionInDays.IsUnknown() && !state.DiscoveredDeviceRetentionInDays.IsUnknown() && !data.DiscoveredDeviceRetentionInDays.Equal(state.DiscoveredDeviceRetentionInDays) {
        requestDataMap["discoveredDeviceRetentionInDays"] = r.bigFloatToFloat64(data.DiscoveredDeviceRetentionInDays.ValueBigFloat())
    }
    if !data.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsUnknown() && !state.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsUnknown() && !data.DoNotAddGlobalProbesByDefaultOnNewMonitors.Equal(state.DoNotAddGlobalProbesByDefaultOnNewMonitors) {
        requestDataMap["doNotAddGlobalProbesByDefaultOnNewMonitors"] = data.DoNotAddGlobalProbesByDefaultOnNewMonitors.ValueBool()
    }
    if !data.EnableAi.IsUnknown() && !state.EnableAi.IsUnknown() && !data.EnableAi.Equal(state.EnableAi) {
        requestDataMap["enableAi"] = data.EnableAi.ValueBool()
    }
    if !data.EnableAiInsights.IsUnknown() && !state.EnableAiInsights.IsUnknown() && !data.EnableAiInsights.Equal(state.EnableAiInsights) {
        requestDataMap["enableAiInsights"] = data.EnableAiInsights.ValueBool()
    }
    if !data.EnableAuditLogs.IsUnknown() && !state.EnableAuditLogs.IsUnknown() && !data.EnableAuditLogs.Equal(state.EnableAuditLogs) {
        requestDataMap["enableAuditLogs"] = data.EnableAuditLogs.ValueBool()
    }
    if !data.EnableAutoRechargeAiBalance.IsUnknown() && !state.EnableAutoRechargeAiBalance.IsUnknown() && !data.EnableAutoRechargeAiBalance.Equal(state.EnableAutoRechargeAiBalance) {
        requestDataMap["enableAutoRechargeAiBalance"] = data.EnableAutoRechargeAiBalance.ValueBool()
    }
    if !data.EnableAutoRechargeSmsOrCallBalance.IsUnknown() && !state.EnableAutoRechargeSmsOrCallBalance.IsUnknown() && !data.EnableAutoRechargeSmsOrCallBalance.Equal(state.EnableAutoRechargeSmsOrCallBalance) {
        requestDataMap["enableAutoRechargeSmsOrCallBalance"] = data.EnableAutoRechargeSmsOrCallBalance.ValueBool()
    }
    if !data.EnableAutomaticAlertInvestigation.IsUnknown() && !state.EnableAutomaticAlertInvestigation.IsUnknown() && !data.EnableAutomaticAlertInvestigation.Equal(state.EnableAutomaticAlertInvestigation) {
        requestDataMap["enableAutomaticAlertInvestigation"] = data.EnableAutomaticAlertInvestigation.ValueBool()
    }
    if !data.EnableAutomaticAlertRemediation.IsUnknown() && !state.EnableAutomaticAlertRemediation.IsUnknown() && !data.EnableAutomaticAlertRemediation.Equal(state.EnableAutomaticAlertRemediation) {
        requestDataMap["enableAutomaticAlertRemediation"] = data.EnableAutomaticAlertRemediation.ValueBool()
    }
    if !data.EnableAutomaticDataSecurityAi.IsUnknown() && !state.EnableAutomaticDataSecurityAi.IsUnknown() && !data.EnableAutomaticDataSecurityAi.Equal(state.EnableAutomaticDataSecurityAi) {
        requestDataMap["enableAutomaticDataSecurityAi"] = data.EnableAutomaticDataSecurityAi.ValueBool()
    }
    if !data.EnableAutomaticExceptionRemediation.IsUnknown() && !state.EnableAutomaticExceptionRemediation.IsUnknown() && !data.EnableAutomaticExceptionRemediation.Equal(state.EnableAutomaticExceptionRemediation) {
        requestDataMap["enableAutomaticExceptionRemediation"] = data.EnableAutomaticExceptionRemediation.ValueBool()
    }
    if !data.EnableAutomaticIncidentInvestigation.IsUnknown() && !state.EnableAutomaticIncidentInvestigation.IsUnknown() && !data.EnableAutomaticIncidentInvestigation.Equal(state.EnableAutomaticIncidentInvestigation) {
        requestDataMap["enableAutomaticIncidentInvestigation"] = data.EnableAutomaticIncidentInvestigation.ValueBool()
    }
    if !data.EnableAutomaticIncidentRemediation.IsUnknown() && !state.EnableAutomaticIncidentRemediation.IsUnknown() && !data.EnableAutomaticIncidentRemediation.Equal(state.EnableAutomaticIncidentRemediation) {
        requestDataMap["enableAutomaticIncidentRemediation"] = data.EnableAutomaticIncidentRemediation.ValueBool()
    }
    if !data.EnableAutomaticLogRemediation.IsUnknown() && !state.EnableAutomaticLogRemediation.IsUnknown() && !data.EnableAutomaticLogRemediation.Equal(state.EnableAutomaticLogRemediation) {
        requestDataMap["enableAutomaticLogRemediation"] = data.EnableAutomaticLogRemediation.ValueBool()
    }
    if !data.EnableAutomaticMetricRemediation.IsUnknown() && !state.EnableAutomaticMetricRemediation.IsUnknown() && !data.EnableAutomaticMetricRemediation.Equal(state.EnableAutomaticMetricRemediation) {
        requestDataMap["enableAutomaticMetricRemediation"] = data.EnableAutomaticMetricRemediation.ValueBool()
    }
    if !data.EnableAutomaticPostmortemDraft.IsUnknown() && !state.EnableAutomaticPostmortemDraft.IsUnknown() && !data.EnableAutomaticPostmortemDraft.Equal(state.EnableAutomaticPostmortemDraft) {
        requestDataMap["enableAutomaticPostmortemDraft"] = data.EnableAutomaticPostmortemDraft.ValueBool()
    }
    if !data.EnableAutomaticProfileRemediation.IsUnknown() && !state.EnableAutomaticProfileRemediation.IsUnknown() && !data.EnableAutomaticProfileRemediation.Equal(state.EnableAutomaticProfileRemediation) {
        requestDataMap["enableAutomaticProfileRemediation"] = data.EnableAutomaticProfileRemediation.ValueBool()
    }
    if !data.EnableAutomaticSecurityCaseResponse.IsUnknown() && !state.EnableAutomaticSecurityCaseResponse.IsUnknown() && !data.EnableAutomaticSecurityCaseResponse.Equal(state.EnableAutomaticSecurityCaseResponse) {
        requestDataMap["enableAutomaticSecurityCaseResponse"] = data.EnableAutomaticSecurityCaseResponse.ValueBool()
    }
    if !data.EnableAutomaticSecurityCaseTriage.IsUnknown() && !state.EnableAutomaticSecurityCaseTriage.IsUnknown() && !data.EnableAutomaticSecurityCaseTriage.Equal(state.EnableAutomaticSecurityCaseTriage) {
        requestDataMap["enableAutomaticSecurityCaseTriage"] = data.EnableAutomaticSecurityCaseTriage.ValueBool()
    }
    if !data.EnableAutomaticTraceRemediation.IsUnknown() && !state.EnableAutomaticTraceRemediation.IsUnknown() && !data.EnableAutomaticTraceRemediation.Equal(state.EnableAutomaticTraceRemediation) {
        requestDataMap["enableAutomaticTraceRemediation"] = data.EnableAutomaticTraceRemediation.ValueBool()
    }
    if !data.EnableCallNotifications.IsUnknown() && !state.EnableCallNotifications.IsUnknown() && !data.EnableCallNotifications.Equal(state.EnableCallNotifications) {
        requestDataMap["enableCallNotifications"] = data.EnableCallNotifications.ValueBool()
    }
    if !data.EnableExceptionInsights.IsUnknown() && !state.EnableExceptionInsights.IsUnknown() && !data.EnableExceptionInsights.Equal(state.EnableExceptionInsights) {
        requestDataMap["enableExceptionInsights"] = data.EnableExceptionInsights.ValueBool()
    }
    if !data.EnableInsightFixTasks.IsUnknown() && !state.EnableInsightFixTasks.IsUnknown() && !data.EnableInsightFixTasks.Equal(state.EnableInsightFixTasks) {
        requestDataMap["enableInsightFixTasks"] = data.EnableInsightFixTasks.ValueBool()
    }
    if !data.EnableLogInsights.IsUnknown() && !state.EnableLogInsights.IsUnknown() && !data.EnableLogInsights.Equal(state.EnableLogInsights) {
        requestDataMap["enableLogInsights"] = data.EnableLogInsights.ValueBool()
    }
    if !data.EnableMetricInsights.IsUnknown() && !state.EnableMetricInsights.IsUnknown() && !data.EnableMetricInsights.Equal(state.EnableMetricInsights) {
        requestDataMap["enableMetricInsights"] = data.EnableMetricInsights.ValueBool()
    }
    if !data.EnableProfileInsights.IsUnknown() && !state.EnableProfileInsights.IsUnknown() && !data.EnableProfileInsights.Equal(state.EnableProfileInsights) {
        requestDataMap["enableProfileInsights"] = data.EnableProfileInsights.ValueBool()
    }
    if !data.EnableSecurityCaseAiRespondsFirst.IsUnknown() && !state.EnableSecurityCaseAiRespondsFirst.IsUnknown() && !data.EnableSecurityCaseAiRespondsFirst.Equal(state.EnableSecurityCaseAiRespondsFirst) {
        requestDataMap["enableSecurityCaseAiRespondsFirst"] = data.EnableSecurityCaseAiRespondsFirst.ValueBool()
    }
    if !data.EnableSecurityRiskCases.IsUnknown() && !state.EnableSecurityRiskCases.IsUnknown() && !data.EnableSecurityRiskCases.Equal(state.EnableSecurityRiskCases) {
        requestDataMap["enableSecurityRiskCases"] = data.EnableSecurityRiskCases.ValueBool()
    }
    if !data.EnableSmsNotifications.IsUnknown() && !state.EnableSmsNotifications.IsUnknown() && !data.EnableSmsNotifications.Equal(state.EnableSmsNotifications) {
        requestDataMap["enableSmsNotifications"] = data.EnableSmsNotifications.ValueBool()
    }
    if !data.EnableTelegramNotifications.IsUnknown() && !state.EnableTelegramNotifications.IsUnknown() && !data.EnableTelegramNotifications.Equal(state.EnableTelegramNotifications) {
        requestDataMap["enableTelegramNotifications"] = data.EnableTelegramNotifications.ValueBool()
    }
    if !data.EnableTraceInsights.IsUnknown() && !state.EnableTraceInsights.IsUnknown() && !data.EnableTraceInsights.Equal(state.EnableTraceInsights) {
        requestDataMap["enableTraceInsights"] = data.EnableTraceInsights.ValueBool()
    }
    if !data.EnableWhatsAppNotifications.IsUnknown() && !state.EnableWhatsAppNotifications.IsUnknown() && !data.EnableWhatsAppNotifications.Equal(state.EnableWhatsAppNotifications) {
        requestDataMap["enableWhatsAppNotifications"] = data.EnableWhatsAppNotifications.ValueBool()
    }
    if !data.FinanceAccountingEmail.IsUnknown() && !state.FinanceAccountingEmail.IsUnknown() && !data.FinanceAccountingEmail.Equal(state.FinanceAccountingEmail) {
        requestDataMap["financeAccountingEmail"] = data.FinanceAccountingEmail.ValueString()
    }
    if !data.IncidentAiDailyAutonomousTokenLimit.IsUnknown() && !state.IncidentAiDailyAutonomousTokenLimit.IsUnknown() && !data.IncidentAiDailyAutonomousTokenLimit.Equal(state.IncidentAiDailyAutonomousTokenLimit) {
        requestDataMap["incidentAiDailyAutonomousTokenLimit"] = r.bigFloatToFloat64(data.IncidentAiDailyAutonomousTokenLimit.ValueBigFloat())
    }
    if !data.IncidentAiDailyFixTaskLimit.IsUnknown() && !state.IncidentAiDailyFixTaskLimit.IsUnknown() && !data.IncidentAiDailyFixTaskLimit.Equal(state.IncidentAiDailyFixTaskLimit) {
        requestDataMap["incidentAiDailyFixTaskLimit"] = r.bigFloatToFloat64(data.IncidentAiDailyFixTaskLimit.ValueBigFloat())
    }
    if !data.IncidentAiInvestigationTimeLimitInMinutes.IsUnknown() && !state.IncidentAiInvestigationTimeLimitInMinutes.IsUnknown() && !data.IncidentAiInvestigationTimeLimitInMinutes.Equal(state.IncidentAiInvestigationTimeLimitInMinutes) {
        requestDataMap["incidentAiInvestigationTimeLimitInMinutes"] = r.bigFloatToFloat64(data.IncidentAiInvestigationTimeLimitInMinutes.ValueBigFloat())
    }
    if !data.IncidentAiMaxConcurrentInvestigations.IsUnknown() && !state.IncidentAiMaxConcurrentInvestigations.IsUnknown() && !data.IncidentAiMaxConcurrentInvestigations.Equal(state.IncidentAiMaxConcurrentInvestigations) {
        requestDataMap["incidentAiMaxConcurrentInvestigations"] = r.bigFloatToFloat64(data.IncidentAiMaxConcurrentInvestigations.ValueBigFloat())
    }
    if !data.IncidentEpisodeNumberPrefix.IsUnknown() && !state.IncidentEpisodeNumberPrefix.IsUnknown() && !data.IncidentEpisodeNumberPrefix.Equal(state.IncidentEpisodeNumberPrefix) {
        requestDataMap["incidentEpisodeNumberPrefix"] = data.IncidentEpisodeNumberPrefix.ValueString()
    }
    if !data.IncidentEpisodeNumbersStartAt.IsUnknown() && !state.IncidentEpisodeNumbersStartAt.IsUnknown() && !data.IncidentEpisodeNumbersStartAt.Equal(state.IncidentEpisodeNumbersStartAt) {
        requestDataMap["incidentEpisodeNumbersStartAt"] = r.bigFloatToFloat64(data.IncidentEpisodeNumbersStartAt.ValueBigFloat())
    }
    if !data.IncidentInvestigationDedupeWindowMinutes.IsUnknown() && !state.IncidentInvestigationDedupeWindowMinutes.IsUnknown() && !data.IncidentInvestigationDedupeWindowMinutes.Equal(state.IncidentInvestigationDedupeWindowMinutes) {
        requestDataMap["incidentInvestigationDedupeWindowMinutes"] = r.bigFloatToFloat64(data.IncidentInvestigationDedupeWindowMinutes.ValueBigFloat())
    }
    if !data.IncidentInvestigationMinimumSeverityId.IsUnknown() && !state.IncidentInvestigationMinimumSeverityId.IsUnknown() && !data.IncidentInvestigationMinimumSeverityId.Equal(state.IncidentInvestigationMinimumSeverityId) {
        requestDataMap["incidentInvestigationMinimumSeverityId"] = data.IncidentInvestigationMinimumSeverityId.ValueString()
    }
    if !data.IncidentNumberPrefix.IsUnknown() && !state.IncidentNumberPrefix.IsUnknown() && !data.IncidentNumberPrefix.Equal(state.IncidentNumberPrefix) {
        requestDataMap["incidentNumberPrefix"] = data.IncidentNumberPrefix.ValueString()
    }
    if !data.IncidentNumbersStartAt.IsUnknown() && !state.IncidentNumbersStartAt.IsUnknown() && !data.IncidentNumbersStartAt.Equal(state.IncidentNumbersStartAt) {
        requestDataMap["incidentNumbersStartAt"] = r.bigFloatToFloat64(data.IncidentNumbersStartAt.ValueBigFloat())
    }
    if !data.IncidentRetentionInDays.IsUnknown() && !state.IncidentRetentionInDays.IsUnknown() && !data.IncidentRetentionInDays.Equal(state.IncidentRetentionInDays) {
        requestDataMap["incidentRetentionInDays"] = r.bigFloatToFloat64(data.IncidentRetentionInDays.ValueBigFloat())
    }
    if !data.IsFeatureFlagMonitorGroupsEnabled.IsUnknown() && !state.IsFeatureFlagMonitorGroupsEnabled.IsUnknown() && !data.IsFeatureFlagMonitorGroupsEnabled.Equal(state.IsFeatureFlagMonitorGroupsEnabled) {
        requestDataMap["isFeatureFlagMonitorGroupsEnabled"] = data.IsFeatureFlagMonitorGroupsEnabled.ValueBool()
    }
    if !data.IsSessionReplayAllowed.IsUnknown() && !state.IsSessionReplayAllowed.IsUnknown() && !data.IsSessionReplayAllowed.Equal(state.IsSessionReplayAllowed) {
        requestDataMap["isSessionReplayAllowed"] = data.IsSessionReplayAllowed.ValueBool()
    }
    if !data.KeepIncidentsInPostmortemStatusIds.IsUnknown() && !state.KeepIncidentsInPostmortemStatusIds.IsUnknown() && !data.KeepIncidentsInPostmortemStatusIds.Equal(state.KeepIncidentsInPostmortemStatusIds) {
        var keepincidentsinpostmortemstatusidsData interface{}
        if err := json.Unmarshal([]byte(data.KeepIncidentsInPostmortemStatusIds.ValueString()), &keepincidentsinpostmortemstatusidsData); err == nil {
            requestDataMap["keepIncidentsInPostmortemStatusIds"] = keepincidentsinpostmortemstatusidsData
        } else {
            requestDataMap["keepIncidentsInPostmortemStatusIds"] = data.KeepIncidentsInPostmortemStatusIds.ValueString()
        }
    }
    if !data.KeepIncidentsWithCompletedPostmortem.IsUnknown() && !state.KeepIncidentsWithCompletedPostmortem.IsUnknown() && !data.KeepIncidentsWithCompletedPostmortem.Equal(state.KeepIncidentsWithCompletedPostmortem) {
        requestDataMap["keepIncidentsWithCompletedPostmortem"] = data.KeepIncidentsWithCompletedPostmortem.ValueBool()
    }
    if !data.LimitAlertsToOneEpisode.IsUnknown() && !state.LimitAlertsToOneEpisode.IsUnknown() && !data.LimitAlertsToOneEpisode.Equal(state.LimitAlertsToOneEpisode) {
        requestDataMap["limitAlertsToOneEpisode"] = data.LimitAlertsToOneEpisode.ValueBool()
    }
    if !data.LimitIncidentsToOneEpisode.IsUnknown() && !state.LimitIncidentsToOneEpisode.IsUnknown() && !data.LimitIncidentsToOneEpisode.Equal(state.LimitIncidentsToOneEpisode) {
        requestDataMap["limitIncidentsToOneEpisode"] = data.LimitIncidentsToOneEpisode.ValueBool()
    }
    if !data.LimitOnCallSmsAndCalls.IsUnknown() && !state.LimitOnCallSmsAndCalls.IsUnknown() && !data.LimitOnCallSmsAndCalls.Equal(state.LimitOnCallSmsAndCalls) {
        requestDataMap["limitOnCallSmsAndCalls"] = data.LimitOnCallSmsAndCalls.ValueBool()
    }
    if !data.ManageSignInWithSso.IsUnknown() && !state.ManageSignInWithSso.IsUnknown() && !data.ManageSignInWithSso.Equal(state.ManageSignInWithSso) {
        requestDataMap["manageSignInWithSso"] = data.ManageSignInWithSso.ValueBool()
    }
    if !data.MarkSecurityCaseContainedWhenVerified.IsUnknown() && !state.MarkSecurityCaseContainedWhenVerified.IsUnknown() && !data.MarkSecurityCaseContainedWhenVerified.Equal(state.MarkSecurityCaseContainedWhenVerified) {
        requestDataMap["markSecurityCaseContainedWhenVerified"] = data.MarkSecurityCaseContainedWhenVerified.ValueBool()
    }
    if !data.Name.IsUnknown() && !state.Name.IsUnknown() && !data.Name.Equal(state.Name) {
        requestDataMap["name"] = data.Name.ValueString()
    }
    if !data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsUnknown() && !state.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsUnknown() && !data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.Equal(state.NotifyStatusPageSubscribersOfNewIncidentsByDefault) {
        requestDataMap["notifyStatusPageSubscribersOfNewIncidentsByDefault"] = data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.ValueBool()
    }
    if !data.OnCallLimitExemptSeverityIds.IsUnknown() && !state.OnCallLimitExemptSeverityIds.IsUnknown() && !data.OnCallLimitExemptSeverityIds.Equal(state.OnCallLimitExemptSeverityIds) {
        var oncalllimitexemptseverityidsData interface{}
        if err := json.Unmarshal([]byte(data.OnCallLimitExemptSeverityIds.ValueString()), &oncalllimitexemptseverityidsData); err == nil {
            requestDataMap["onCallLimitExemptSeverityIds"] = oncalllimitexemptseverityidsData
        } else {
            requestDataMap["onCallLimitExemptSeverityIds"] = data.OnCallLimitExemptSeverityIds.ValueString()
        }
    }
    if !data.OnCallLimitMinutes.IsUnknown() && !state.OnCallLimitMinutes.IsUnknown() && !data.OnCallLimitMinutes.Equal(state.OnCallLimitMinutes) {
        requestDataMap["onCallLimitMinutes"] = r.bigFloatToFloat64(data.OnCallLimitMinutes.ValueBigFloat())
    }
    if !data.OnCallPhoneCallLimit.IsUnknown() && !state.OnCallPhoneCallLimit.IsUnknown() && !data.OnCallPhoneCallLimit.Equal(state.OnCallPhoneCallLimit) {
        requestDataMap["onCallPhoneCallLimit"] = r.bigFloatToFloat64(data.OnCallPhoneCallLimit.ValueBigFloat())
    }
    if !data.OnCallSmsLimit.IsUnknown() && !state.OnCallSmsLimit.IsUnknown() && !data.OnCallSmsLimit.Equal(state.OnCallSmsLimit) {
        requestDataMap["onCallSmsLimit"] = r.bigFloatToFloat64(data.OnCallSmsLimit.ValueBigFloat())
    }
    if !data.PaymentProviderPlanId.IsUnknown() && !state.PaymentProviderPlanId.IsUnknown() && !data.PaymentProviderPlanId.Equal(state.PaymentProviderPlanId) {
        requestDataMap["paymentProviderPlanId"] = data.PaymentProviderPlanId.ValueString()
    }
    if !data.ProjectLogsDailyIngestionBudgetInGb.IsUnknown() && !state.ProjectLogsDailyIngestionBudgetInGb.IsUnknown() && !data.ProjectLogsDailyIngestionBudgetInGb.Equal(state.ProjectLogsDailyIngestionBudgetInGb) {
        requestDataMap["projectLogsDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectLogsDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !data.ProjectMetricsDailyIngestionBudgetInGb.IsUnknown() && !state.ProjectMetricsDailyIngestionBudgetInGb.IsUnknown() && !data.ProjectMetricsDailyIngestionBudgetInGb.Equal(state.ProjectMetricsDailyIngestionBudgetInGb) {
        requestDataMap["projectMetricsDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectMetricsDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !data.ProjectProfilesDailyIngestionBudgetInGb.IsUnknown() && !state.ProjectProfilesDailyIngestionBudgetInGb.IsUnknown() && !data.ProjectProfilesDailyIngestionBudgetInGb.Equal(state.ProjectProfilesDailyIngestionBudgetInGb) {
        requestDataMap["projectProfilesDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectProfilesDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !data.ProjectSecurityEventsDailyIngestionBudgetInGb.IsUnknown() && !state.ProjectSecurityEventsDailyIngestionBudgetInGb.IsUnknown() && !data.ProjectSecurityEventsDailyIngestionBudgetInGb.Equal(state.ProjectSecurityEventsDailyIngestionBudgetInGb) {
        requestDataMap["projectSecurityEventsDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectSecurityEventsDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !data.ProjectTracesDailyIngestionBudgetInGb.IsUnknown() && !state.ProjectTracesDailyIngestionBudgetInGb.IsUnknown() && !data.ProjectTracesDailyIngestionBudgetInGb.Equal(state.ProjectTracesDailyIngestionBudgetInGb) {
        requestDataMap["projectTracesDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectTracesDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !data.PublishTelemetryUsageMetrics.IsUnknown() && !state.PublishTelemetryUsageMetrics.IsUnknown() && !data.PublishTelemetryUsageMetrics.Equal(state.PublishTelemetryUsageMetrics) {
        requestDataMap["publishTelemetryUsageMetrics"] = data.PublishTelemetryUsageMetrics.ValueBool()
    }
    if !data.RecordAndTranscribeIncidentCalls.IsUnknown() && !state.RecordAndTranscribeIncidentCalls.IsUnknown() && !data.RecordAndTranscribeIncidentCalls.Equal(state.RecordAndTranscribeIncidentCalls) {
        requestDataMap["recordAndTranscribeIncidentCalls"] = data.RecordAndTranscribeIncidentCalls.ValueBool()
    }
    if !data.RequireApprovalForIncidentPublicNotes.IsUnknown() && !state.RequireApprovalForIncidentPublicNotes.IsUnknown() && !data.RequireApprovalForIncidentPublicNotes.Equal(state.RequireApprovalForIncidentPublicNotes) {
        requestDataMap["requireApprovalForIncidentPublicNotes"] = data.RequireApprovalForIncidentPublicNotes.ValueBool()
    }
    if !data.RequireApprovalForScheduledMaintenancePublicNotes.IsUnknown() && !state.RequireApprovalForScheduledMaintenancePublicNotes.IsUnknown() && !data.RequireApprovalForScheduledMaintenancePublicNotes.Equal(state.RequireApprovalForScheduledMaintenancePublicNotes) {
        requestDataMap["requireApprovalForScheduledMaintenancePublicNotes"] = data.RequireApprovalForScheduledMaintenancePublicNotes.ValueBool()
    }
    if !data.RequireIncomingRequestSecret.IsUnknown() && !state.RequireIncomingRequestSecret.IsUnknown() && !data.RequireIncomingRequestSecret.Equal(state.RequireIncomingRequestSecret) {
        requestDataMap["requireIncomingRequestSecret"] = data.RequireIncomingRequestSecret.ValueBool()
    }
    if !data.RequireOnCallPolicyWhenDeclaringIncident.IsUnknown() && !state.RequireOnCallPolicyWhenDeclaringIncident.IsUnknown() && !data.RequireOnCallPolicyWhenDeclaringIncident.Equal(state.RequireOnCallPolicyWhenDeclaringIncident) {
        requestDataMap["requireOnCallPolicyWhenDeclaringIncident"] = data.RequireOnCallPolicyWhenDeclaringIncident.ValueBool()
    }
    if !data.RequirePhoneMethodForOnCall.IsUnknown() && !state.RequirePhoneMethodForOnCall.IsUnknown() && !data.RequirePhoneMethodForOnCall.Equal(state.RequirePhoneMethodForOnCall) {
        requestDataMap["requirePhoneMethodForOnCall"] = data.RequirePhoneMethodForOnCall.ValueBool()
    }
    if !data.RequireSsoForLogin.IsUnknown() && !state.RequireSsoForLogin.IsUnknown() && !data.RequireSsoForLogin.Equal(state.RequireSsoForLogin) {
        requestDataMap["requireSsoForLogin"] = data.RequireSsoForLogin.ValueBool()
    }
    if !data.RequireSsoWithSsoProviderId.IsUnknown() && !state.RequireSsoWithSsoProviderId.IsUnknown() && !data.RequireSsoWithSsoProviderId.Equal(state.RequireSsoWithSsoProviderId) {
        requestDataMap["requireSsoWithSsoProviderId"] = data.RequireSsoWithSsoProviderId.ValueString()
    }
    if !data.RequireTwoApprovalsForRiskierFixes.IsUnknown() && !state.RequireTwoApprovalsForRiskierFixes.IsUnknown() && !data.RequireTwoApprovalsForRiskierFixes.Equal(state.RequireTwoApprovalsForRiskierFixes) {
        requestDataMap["requireTwoApprovalsForRiskierFixes"] = data.RequireTwoApprovalsForRiskierFixes.ValueBool()
    }
    if !data.RequireUniqueNames.IsUnknown() && !state.RequireUniqueNames.IsUnknown() && !data.RequireUniqueNames.Equal(state.RequireUniqueNames) {
        requestDataMap["requireUniqueNames"] = data.RequireUniqueNames.ValueBool()
    }
    if !data.ResolveIncidentWhenAllLinkedAlertsResolved.IsUnknown() && !state.ResolveIncidentWhenAllLinkedAlertsResolved.IsUnknown() && !data.ResolveIncidentWhenAllLinkedAlertsResolved.Equal(state.ResolveIncidentWhenAllLinkedAlertsResolved) {
        requestDataMap["resolveIncidentWhenAllLinkedAlertsResolved"] = data.ResolveIncidentWhenAllLinkedAlertsResolved.ValueBool()
    }
    if !data.ResolveLinkedAlertsWhenIncidentResolved.IsUnknown() && !state.ResolveLinkedAlertsWhenIncidentResolved.IsUnknown() && !data.ResolveLinkedAlertsWhenIncidentResolved.Equal(state.ResolveLinkedAlertsWhenIncidentResolved) {
        requestDataMap["resolveLinkedAlertsWhenIncidentResolved"] = data.ResolveLinkedAlertsWhenIncidentResolved.ValueBool()
    }
    if !data.ScheduledMaintenanceNumberPrefix.IsUnknown() && !state.ScheduledMaintenanceNumberPrefix.IsUnknown() && !data.ScheduledMaintenanceNumberPrefix.Equal(state.ScheduledMaintenanceNumberPrefix) {
        requestDataMap["scheduledMaintenanceNumberPrefix"] = data.ScheduledMaintenanceNumberPrefix.ValueString()
    }
    if !data.ScheduledMaintenanceNumbersStartAt.IsUnknown() && !state.ScheduledMaintenanceNumbersStartAt.IsUnknown() && !data.ScheduledMaintenanceNumbersStartAt.Equal(state.ScheduledMaintenanceNumbersStartAt) {
        requestDataMap["scheduledMaintenanceNumbersStartAt"] = r.bigFloatToFloat64(data.ScheduledMaintenanceNumbersStartAt.ValueBigFloat())
    }
    if !data.SecurityAccessLogFormat.IsUnknown() && !state.SecurityAccessLogFormat.IsUnknown() && !data.SecurityAccessLogFormat.Equal(state.SecurityAccessLogFormat) {
        requestDataMap["securityAccessLogFormat"] = data.SecurityAccessLogFormat.ValueString()
    }
    if !data.SecurityAutomaticResponseMaxBlocksPerHour.IsUnknown() && !state.SecurityAutomaticResponseMaxBlocksPerHour.IsUnknown() && !data.SecurityAutomaticResponseMaxBlocksPerHour.Equal(state.SecurityAutomaticResponseMaxBlocksPerHour) {
        requestDataMap["securityAutomaticResponseMaxBlocksPerHour"] = r.bigFloatToFloat64(data.SecurityAutomaticResponseMaxBlocksPerHour.ValueBigFloat())
    }
    if !data.SecurityCaseAiAccountsMode.IsUnknown() && !state.SecurityCaseAiAccountsMode.IsUnknown() && !data.SecurityCaseAiAccountsMode.Equal(state.SecurityCaseAiAccountsMode) {
        requestDataMap["securityCaseAiAccountsMode"] = data.SecurityCaseAiAccountsMode.ValueString()
    }
    if !data.SecurityCaseAiCaseMode.IsUnknown() && !state.SecurityCaseAiCaseMode.IsUnknown() && !data.SecurityCaseAiCaseMode.Equal(state.SecurityCaseAiCaseMode) {
        requestDataMap["securityCaseAiCaseMode"] = data.SecurityCaseAiCaseMode.ValueString()
    }
    if !data.SecurityCaseAiCloseMode.IsUnknown() && !state.SecurityCaseAiCloseMode.IsUnknown() && !data.SecurityCaseAiCloseMode.Equal(state.SecurityCaseAiCloseMode) {
        requestDataMap["securityCaseAiCloseMode"] = data.SecurityCaseAiCloseMode.ValueString()
    }
    if !data.SecurityCaseAiCodeMode.IsUnknown() && !state.SecurityCaseAiCodeMode.IsUnknown() && !data.SecurityCaseAiCodeMode.Equal(state.SecurityCaseAiCodeMode) {
        requestDataMap["securityCaseAiCodeMode"] = data.SecurityCaseAiCodeMode.ValueString()
    }
    if !data.SecurityCaseAiEdgeMode.IsUnknown() && !state.SecurityCaseAiEdgeMode.IsUnknown() && !data.SecurityCaseAiEdgeMode.Equal(state.SecurityCaseAiEdgeMode) {
        requestDataMap["securityCaseAiEdgeMode"] = data.SecurityCaseAiEdgeMode.ValueString()
    }
    if !data.SecurityCaseAiHoldBelowPriorityId.IsUnknown() && !state.SecurityCaseAiHoldBelowPriorityId.IsUnknown() && !data.SecurityCaseAiHoldBelowPriorityId.Equal(state.SecurityCaseAiHoldBelowPriorityId) {
        requestDataMap["securityCaseAiHoldBelowPriorityId"] = data.SecurityCaseAiHoldBelowPriorityId.ValueString()
    }
    if !data.SecurityCaseAiHoldMinutes.IsUnknown() && !state.SecurityCaseAiHoldMinutes.IsUnknown() && !data.SecurityCaseAiHoldMinutes.Equal(state.SecurityCaseAiHoldMinutes) {
        requestDataMap["securityCaseAiHoldMinutes"] = r.bigFloatToFloat64(data.SecurityCaseAiHoldMinutes.ValueBigFloat())
    }
    if !data.SecurityCaseAiHostsMode.IsUnknown() && !state.SecurityCaseAiHostsMode.IsUnknown() && !data.SecurityCaseAiHostsMode.Equal(state.SecurityCaseAiHostsMode) {
        requestDataMap["securityCaseAiHostsMode"] = data.SecurityCaseAiHostsMode.ValueString()
    }
    if !data.SecurityCaseNumberPrefix.IsUnknown() && !state.SecurityCaseNumberPrefix.IsUnknown() && !data.SecurityCaseNumberPrefix.Equal(state.SecurityCaseNumberPrefix) {
        requestDataMap["securityCaseNumberPrefix"] = data.SecurityCaseNumberPrefix.ValueString()
    }
    if !data.SecurityCaseNumbersStartAt.IsUnknown() && !state.SecurityCaseNumbersStartAt.IsUnknown() && !data.SecurityCaseNumbersStartAt.Equal(state.SecurityCaseNumbersStartAt) {
        requestDataMap["securityCaseNumbersStartAt"] = r.bigFloatToFloat64(data.SecurityCaseNumbersStartAt.ValueBigFloat())
    }
    if !data.SecurityReadAccessLogForwardedFor.IsUnknown() && !state.SecurityReadAccessLogForwardedFor.IsUnknown() && !data.SecurityReadAccessLogForwardedFor.Equal(state.SecurityReadAccessLogForwardedFor) {
        requestDataMap["securityReadAccessLogForwardedFor"] = data.SecurityReadAccessLogForwardedFor.ValueBool()
    }
    if !data.SecurityRiskCaseThreshold.IsUnknown() && !state.SecurityRiskCaseThreshold.IsUnknown() && !data.SecurityRiskCaseThreshold.Equal(state.SecurityRiskCaseThreshold) {
        requestDataMap["securityRiskCaseThreshold"] = r.bigFloatToFloat64(data.SecurityRiskCaseThreshold.ValueBigFloat())
    }
    if !data.SecurityTrustOwnLoadBalancers.IsUnknown() && !state.SecurityTrustOwnLoadBalancers.IsUnknown() && !data.SecurityTrustOwnLoadBalancers.Equal(state.SecurityTrustOwnLoadBalancers) {
        requestDataMap["securityTrustOwnLoadBalancers"] = data.SecurityTrustOwnLoadBalancers.ValueBool()
    }
    if !data.SecurityTrustPrivateAddresses.IsUnknown() && !state.SecurityTrustPrivateAddresses.IsUnknown() && !data.SecurityTrustPrivateAddresses.Equal(state.SecurityTrustPrivateAddresses) {
        requestDataMap["securityTrustPrivateAddresses"] = data.SecurityTrustPrivateAddresses.ValueBool()
    }
    if !data.SecurityTrustedProxies.IsUnknown() && !state.SecurityTrustedProxies.IsUnknown() && !data.SecurityTrustedProxies.Equal(state.SecurityTrustedProxies) {
        requestDataMap["securityTrustedProxies"] = data.SecurityTrustedProxies.ValueString()
    }
    if !data.SendInvoicesByEmail.IsUnknown() && !state.SendInvoicesByEmail.IsUnknown() && !data.SendInvoicesByEmail.Equal(state.SendInvoicesByEmail) {
        requestDataMap["sendInvoicesByEmail"] = data.SendInvoicesByEmail.ValueBool()
    }
    if !data.StartIncidentsDeclaredByHandAcknowledged.IsUnknown() && !state.StartIncidentsDeclaredByHandAcknowledged.IsUnknown() && !data.StartIncidentsDeclaredByHandAcknowledged.Equal(state.StartIncidentsDeclaredByHandAcknowledged) {
        requestDataMap["startIncidentsDeclaredByHandAcknowledged"] = data.StartIncidentsDeclaredByHandAcknowledged.ValueBool()
    }
    if !data.StoreSystemEventsInAuditLogs.IsUnknown() && !state.StoreSystemEventsInAuditLogs.IsUnknown() && !data.StoreSystemEventsInAuditLogs.Equal(state.StoreSystemEventsInAuditLogs) {
        requestDataMap["storeSystemEventsInAuditLogs"] = data.StoreSystemEventsInAuditLogs.ValueBool()
    }
    if !data.TelemetryRetentionConfig.IsUnknown() && !state.TelemetryRetentionConfig.IsUnknown() && !data.TelemetryRetentionConfig.Equal(state.TelemetryRetentionConfig) {
        var telemetryretentionconfigData interface{}
        if err := json.Unmarshal([]byte(data.TelemetryRetentionConfig.ValueString()), &telemetryretentionconfigData); err == nil {
            requestDataMap["telemetryRetentionConfig"] = telemetryretentionconfigData
        } else {
            requestDataMap["telemetryRetentionConfig"] = data.TelemetryRetentionConfig.ValueString()
        }
    }
    if !data.UseGlobalRunners.IsUnknown() && !state.UseGlobalRunners.IsUnknown() && !data.UseGlobalRunners.Equal(state.UseGlobalRunners) {
        requestDataMap["useGlobalRunners"] = data.UseGlobalRunners.ValueBool()
    }

    // Only call the API when there are changed fields to send. An empty
    // update body is rejected by the API; state is still refreshed below so
    // this method never writes unverified plan values into state.
    if len(projectRequest["data"].(map[string]interface{})) > 0 {
        httpResp, err := r.client.Put(ctx, "/project/" + data.Id.ValueString() + "", projectRequest)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update project, got error: %s", err))
            return
        }

        // Parse the update response
        var projectResponse map[string]interface{}
        err = r.client.ParseResponse(httpResp, &projectResponse)
        if err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to update project: %s", err))
            return
        }
        _ = projectResponse

        // What the write does that someone should know, if anything (see entries.go).
        resp.Diagnostics.Append(WriteWarnings(httpResp, "project")...)
    }

    // After successful update, fetch the current state by calling Read with select parameter
    selectParam := map[string]interface{}{
        "alertEpisodeNumberPrefix": true,
        "alertEpisodeNumbersStartAt": true,
        "alertNumberPrefix": true,
        "alertNumbersStartAt": true,
        "auditLogsRetentionInDays": true,
        "autoArchiveNonActionableExceptions": true,
        "businessDetails": true,
        "businessDetailsCountry": true,
        "enableAiInsights": true,
        "enableAuditLogs": true,
        "enableAutomaticAlertInvestigation": true,
        "enableAutomaticAlertRemediation": true,
        "enableAutomaticDataSecurityAi": true,
        "enableAutomaticExceptionRemediation": true,
        "enableAutomaticIncidentInvestigation": true,
        "enableAutomaticIncidentRemediation": true,
        "enableAutomaticLogRemediation": true,
        "enableAutomaticMetricRemediation": true,
        "enableAutomaticPostmortemDraft": true,
        "enableAutomaticProfileRemediation": true,
        "enableAutomaticSecurityCaseResponse": true,
        "enableAutomaticSecurityCaseTriage": true,
        "enableAutomaticTraceRemediation": true,
        "enableExceptionInsights": true,
        "enableInsightFixTasks": true,
        "enableLogInsights": true,
        "enableMetricInsights": true,
        "enableProfileInsights": true,
        "enableSecurityCaseAiRespondsFirst": true,
        "enableSecurityRiskCases": true,
        "enableTraceInsights": true,
        "financeAccountingEmail": true,
        "incidentEpisodeNumberPrefix": true,
        "incidentEpisodeNumbersStartAt": true,
        "incidentNumberPrefix": true,
        "incidentNumbersStartAt": true,
        "isFeatureFlagMonitorGroupsEnabled": true,
        "isSessionReplayAllowed": true,
        "markSecurityCaseContainedWhenVerified": true,
        "name": true,
        "paymentProviderPlanId": true,
        "paymentProviderPromoCode": true,
        "recordAndTranscribeIncidentCalls": true,
        "requireUniqueNames": true,
        "scheduledMaintenanceNumberPrefix": true,
        "scheduledMaintenanceNumbersStartAt": true,
        "securityAccessLogFormat": true,
        "securityAutomaticResponseMaxBlocksPerHour": true,
        "securityCaseAiAccountsMode": true,
        "securityCaseAiCaseMode": true,
        "securityCaseAiCloseMode": true,
        "securityCaseAiCodeMode": true,
        "securityCaseAiEdgeMode": true,
        "securityCaseAiHoldBelowPriorityId": true,
        "securityCaseAiHoldMinutes": true,
        "securityCaseAiHostsMode": true,
        "securityCaseNumberPrefix": true,
        "securityCaseNumbersStartAt": true,
        "securityReadAccessLogForwardedFor": true,
        "securityRiskCaseThreshold": true,
        "securityTrustOwnLoadBalancers": true,
        "securityTrustPrivateAddresses": true,
        "securityTrustedProxies": true,
        "sendInvoicesByEmail": true,
        "storeSystemEventsInAuditLogs": true,
        "useGlobalRunners": true,
        "acknowledgeLinkedAlertsWhenIncidentAcknowledged": true,
        "aiContext": true,
        "aiDailyAutonomousTokenLimit": true,
        "aiDailyFixTaskLimit": true,
        "aiDailySpendLimitInUSD": true,
        "aiDailyTokenLimit": true,
        "aiMaxConcurrentInvestigations": true,
        "aiRunCommandTimeLimitInMinutes": true,
        "aiRunMaxModelCalls": true,
        "aiRunMaxTokens": true,
        "aiRunMaxToolCalls": true,
        "aiRunTimeLimitInMinutes": true,
        "alertAiDailyAutonomousTokenLimit": true,
        "alertAiDailyFixTaskLimit": true,
        "alertAiInvestigationTimeLimitInMinutes": true,
        "alertAiMaxConcurrentInvestigations": true,
        "alertInvestigationDedupeWindowMinutes": true,
        "alertInvestigationMinimumSeverityId": true,
        "alertRetentionInDays": true,
        "autoAiRechargeByBalanceInUSD": true,
        "autoRechargeAiWhenCurrentBalanceFallsInUSD": true,
        "autoRechargeSmsOrCallByBalanceInUSD": true,
        "autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD": true,
        "callMessageTemplate": true,
        "callVoice": true,
        "defaultMetricCardinalityBudget": true,
        "defaultMetricDownsamplingRetentionDays": true,
        "defaultNetworkTopologyLayout": true,
        "defaultPagingLadder": true,
        "defaultTableColumns": true,
        "defaultTelemetryRetentionInDays": true,
        "detectVoicemailOnCalls": true,
        "disableDashboardRecording": true,
        "disableOnCallNotificationFallback": true,
        "discoveredDeviceRetentionInDays": true,
        "doNotAddGlobalProbesByDefaultOnNewMonitors": true,
        "enableAi": true,
        "enableAutoRechargeAiBalance": true,
        "enableAutoRechargeSmsOrCallBalance": true,
        "enableCallNotifications": true,
        "enableSmsNotifications": true,
        "enableTelegramNotifications": true,
        "enableWhatsAppNotifications": true,
        "incidentAiDailyAutonomousTokenLimit": true,
        "incidentAiDailyFixTaskLimit": true,
        "incidentAiInvestigationTimeLimitInMinutes": true,
        "incidentAiMaxConcurrentInvestigations": true,
        "incidentInvestigationDedupeWindowMinutes": true,
        "incidentInvestigationMinimumSeverityId": true,
        "incidentRetentionInDays": true,
        "keepIncidentsInPostmortemStatusIds": true,
        "keepIncidentsWithCompletedPostmortem": true,
        "limitAlertsToOneEpisode": true,
        "limitIncidentsToOneEpisode": true,
        "limitOnCallSmsAndCalls": true,
        "manageSignInWithSso": true,
        "notifyStatusPageSubscribersOfNewIncidentsByDefault": true,
        "onCallLimitExemptSeverityIds": true,
        "onCallLimitMinutes": true,
        "onCallPhoneCallLimit": true,
        "onCallSmsLimit": true,
        "projectLogsDailyIngestionBudgetInGB": true,
        "projectMetricsDailyIngestionBudgetInGB": true,
        "projectProfilesDailyIngestionBudgetInGB": true,
        "projectSecurityEventsDailyIngestionBudgetInGB": true,
        "projectTracesDailyIngestionBudgetInGB": true,
        "publishTelemetryUsageMetrics": true,
        "requireApprovalForIncidentPublicNotes": true,
        "requireApprovalForScheduledMaintenancePublicNotes": true,
        "requireIncomingRequestSecret": true,
        "requireOnCallPolicyWhenDeclaringIncident": true,
        "requirePhoneMethodForOnCall": true,
        "requireSsoForLogin": true,
        "requireSsoWithSsoProviderId": true,
        "requireTwoApprovalsForRiskierFixes": true,
        "resolveIncidentWhenAllLinkedAlertsResolved": true,
        "resolveLinkedAlertsWhenIncidentResolved": true,
        "startIncidentsDeclaredByHandAcknowledged": true,
        "telemetryRetentionConfig": true,
        "aiCurrentBalanceInUSDCents": true,
        "billingMarketplace": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "dataResidency": true,
        "gitHubAppInstallationId": true,
        "goals": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "letCustomerSupportAccessProject": true,
        "logsDailyIngestionBudgetInGB": true,
        "logsIngestionRateLimitInMBPerSecond": true,
        "maxTelemetryRetentionInDays": true,
        "metricsDailyIngestionBudgetInGB": true,
        "metricsIngestionRateLimitInMBPerSecond": true,
        "paymentProviderCustomerId": true,
        "paymentProviderMeteredSubscriptionId": true,
        "paymentProviderMeteredSubscriptionStatus": true,
        "paymentProviderSubscriptionId": true,
        "paymentProviderSubscriptionSeats": true,
        "paymentProviderSubscriptionStatus": true,
        "planName": true,
        "productSettings": true,
        "profilesDailyIngestionBudgetInGB": true,
        "profilesIngestionRateLimitInMBPerSecond": true,
        "resellerId": true,
        "resellerPlanId": true,
        "securityCaseAiOnItsOwnStamps": true,
        "securityEventsDailyIngestionBudgetInGB": true,
        "securityEventsIngestionRateLimitInMBPerSecond": true,
        "securityPrivateAddressesNoticeDismissedAt": true,
        "slug": true,
        "smsOrCallCurrentBalanceInUSDCents": true,
        "totalDailyIngestionBudgetInGB": true,
        "totalIngestionRateLimitInMBPerSecond": true,
        "tracesDailyIngestionBudgetInGB": true,
        "tracesIngestionRateLimitInMBPerSecond": true,
        "trialEndsAt": true,
        "workflowRunsInLast30Days": true,
        "_id": true,
    }

    readResp, err := r.client.PostWithSelect(ctx, "/project/" + data.Id.ValueString() + "/get-item", selectParam)
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read project after update, got error: %s", err))
        return
    }

    var readResponse map[string]interface{}
    err = r.client.ParseResponse(readResp, &readResponse)
    if err != nil {
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read project after update: %s", err))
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

    if obj, ok := dataMap["alertEpisodeNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["alertEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["alertEpisodeNumberPrefix"].(string); ok {
        data.AlertEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.AlertEpisodeNumberPrefix = types.StringNull()
    }
    data.AlertEpisodeNumbersStartAt = NumberFromAPI(data.AlertEpisodeNumbersStartAt, dataMap["alertEpisodeNumbersStartAt"])
    if obj, ok := dataMap["alertNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["alertNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["alertNumberPrefix"].(string); ok {
        data.AlertNumberPrefix = types.StringValue(val)
    } else {
        data.AlertNumberPrefix = types.StringNull()
    }
    data.AlertNumbersStartAt = NumberFromAPI(data.AlertNumbersStartAt, dataMap["alertNumbersStartAt"])
    data.AuditLogsRetentionInDays = NumberFromAPI(data.AuditLogsRetentionInDays, dataMap["auditLogsRetentionInDays"])
    if val, ok := dataMap["autoArchiveNonActionableExceptions"].(bool); ok {
        data.AutoArchiveNonActionableExceptions = types.BoolValue(val)
    }
    if obj, ok := dataMap["businessDetails"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BusinessDetails = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BusinessDetails = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if arr, ok := dataMap["businessDetails"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if val, ok := dataMap["businessDetails"].(string); ok {
        data.BusinessDetails = types.StringValue(val)
    } else {
        data.BusinessDetails = types.StringNull()
    }
    if obj, ok := dataMap["businessDetailsCountry"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
            } else {
                data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if arr, ok := dataMap["businessDetailsCountry"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if val, ok := dataMap["businessDetailsCountry"].(string); ok {
        data.BusinessDetailsCountry = types.StringValue(val)
    } else {
        data.BusinessDetailsCountry = types.StringNull()
    }
    if val, ok := dataMap["enableAiInsights"].(bool); ok {
        data.EnableAiInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAuditLogs"].(bool); ok {
        data.EnableAuditLogs = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticAlertInvestigation"].(bool); ok {
        data.EnableAutomaticAlertInvestigation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticAlertRemediation"].(bool); ok {
        data.EnableAutomaticAlertRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticDataSecurityAi"].(bool); ok {
        data.EnableAutomaticDataSecurityAi = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticExceptionRemediation"].(bool); ok {
        data.EnableAutomaticExceptionRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticIncidentInvestigation"].(bool); ok {
        data.EnableAutomaticIncidentInvestigation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticIncidentRemediation"].(bool); ok {
        data.EnableAutomaticIncidentRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticLogRemediation"].(bool); ok {
        data.EnableAutomaticLogRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticMetricRemediation"].(bool); ok {
        data.EnableAutomaticMetricRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticPostmortemDraft"].(bool); ok {
        data.EnableAutomaticPostmortemDraft = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticProfileRemediation"].(bool); ok {
        data.EnableAutomaticProfileRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticSecurityCaseResponse"].(bool); ok {
        data.EnableAutomaticSecurityCaseResponse = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticSecurityCaseTriage"].(bool); ok {
        data.EnableAutomaticSecurityCaseTriage = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutomaticTraceRemediation"].(bool); ok {
        data.EnableAutomaticTraceRemediation = types.BoolValue(val)
    }
    if val, ok := dataMap["enableExceptionInsights"].(bool); ok {
        data.EnableExceptionInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableInsightFixTasks"].(bool); ok {
        data.EnableInsightFixTasks = types.BoolValue(val)
    }
    if val, ok := dataMap["enableLogInsights"].(bool); ok {
        data.EnableLogInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableMetricInsights"].(bool); ok {
        data.EnableMetricInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableProfileInsights"].(bool); ok {
        data.EnableProfileInsights = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSecurityCaseAiRespondsFirst"].(bool); ok {
        data.EnableSecurityCaseAiRespondsFirst = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSecurityRiskCases"].(bool); ok {
        data.EnableSecurityRiskCases = types.BoolValue(val)
    }
    if val, ok := dataMap["enableTraceInsights"].(bool); ok {
        data.EnableTraceInsights = types.BoolValue(val)
    }
    if obj, ok := dataMap["financeAccountingEmail"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
            } else {
                data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
            } else {
                data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if arr, ok := dataMap["financeAccountingEmail"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if val, ok := dataMap["financeAccountingEmail"].(string); ok {
        data.FinanceAccountingEmail = types.StringValue(val)
    } else {
        data.FinanceAccountingEmail = types.StringNull()
    }
    if obj, ok := dataMap["incidentEpisodeNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["incidentEpisodeNumberPrefix"].(string); ok {
        data.IncidentEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentEpisodeNumberPrefix = types.StringNull()
    }
    data.IncidentEpisodeNumbersStartAt = NumberFromAPI(data.IncidentEpisodeNumbersStartAt, dataMap["incidentEpisodeNumbersStartAt"])
    if obj, ok := dataMap["incidentNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["incidentNumberPrefix"].(string); ok {
        data.IncidentNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentNumberPrefix = types.StringNull()
    }
    data.IncidentNumbersStartAt = NumberFromAPI(data.IncidentNumbersStartAt, dataMap["incidentNumbersStartAt"])
    if val, ok := dataMap["isFeatureFlagMonitorGroupsEnabled"].(bool); ok {
        data.IsFeatureFlagMonitorGroupsEnabled = types.BoolValue(val)
    }
    if val, ok := dataMap["isSessionReplayAllowed"].(bool); ok {
        data.IsSessionReplayAllowed = types.BoolValue(val)
    }
    if val, ok := dataMap["markSecurityCaseContainedWhenVerified"].(bool); ok {
        data.MarkSecurityCaseContainedWhenVerified = types.BoolValue(val)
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
    if obj, ok := dataMap["paymentProviderPlanId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderPlanId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderPlanId"].(string); ok {
        data.PaymentProviderPlanId = types.StringValue(val)
    } else {
        data.PaymentProviderPlanId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderPromoCode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderPromoCode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderPromoCode"].(string); ok {
        data.PaymentProviderPromoCode = types.StringValue(val)
    } else {
        data.PaymentProviderPromoCode = types.StringNull()
    }
    if val, ok := dataMap["recordAndTranscribeIncidentCalls"].(bool); ok {
        data.RecordAndTranscribeIncidentCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["requireUniqueNames"].(bool); ok {
        data.RequireUniqueNames = types.BoolValue(val)
    }
    if obj, ok := dataMap["scheduledMaintenanceNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["scheduledMaintenanceNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["scheduledMaintenanceNumberPrefix"].(string); ok {
        data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
    } else {
        data.ScheduledMaintenanceNumberPrefix = types.StringNull()
    }
    data.ScheduledMaintenanceNumbersStartAt = NumberFromAPI(data.ScheduledMaintenanceNumbersStartAt, dataMap["scheduledMaintenanceNumbersStartAt"])
    if obj, ok := dataMap["securityAccessLogFormat"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if arr, ok := dataMap["securityAccessLogFormat"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if val, ok := dataMap["securityAccessLogFormat"].(string); ok {
        data.SecurityAccessLogFormat = types.StringValue(val)
    } else {
        data.SecurityAccessLogFormat = types.StringNull()
    }
    data.SecurityAutomaticResponseMaxBlocksPerHour = NumberFromAPI(data.SecurityAutomaticResponseMaxBlocksPerHour, dataMap["securityAutomaticResponseMaxBlocksPerHour"])
    if obj, ok := dataMap["securityCaseAiAccountsMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiAccountsMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiAccountsMode"].(string); ok {
        data.SecurityCaseAiAccountsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiAccountsMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCaseMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCaseMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCaseMode"].(string); ok {
        data.SecurityCaseAiCaseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCaseMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCloseMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCloseMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCloseMode"].(string); ok {
        data.SecurityCaseAiCloseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCloseMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiCodeMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiCodeMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiCodeMode"].(string); ok {
        data.SecurityCaseAiCodeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCodeMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiEdgeMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiEdgeMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiEdgeMode"].(string); ok {
        data.SecurityCaseAiEdgeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiEdgeMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiHoldBelowPriorityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiHoldBelowPriorityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiHoldBelowPriorityId"].(string); ok {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
    } else {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
    }
    data.SecurityCaseAiHoldMinutes = NumberFromAPI(data.SecurityCaseAiHoldMinutes, dataMap["securityCaseAiHoldMinutes"])
    if obj, ok := dataMap["securityCaseAiHostsMode"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseAiHostsMode"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseAiHostsMode"].(string); ok {
        data.SecurityCaseAiHostsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiHostsMode = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseNumberPrefix"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if arr, ok := dataMap["securityCaseNumberPrefix"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if val, ok := dataMap["securityCaseNumberPrefix"].(string); ok {
        data.SecurityCaseNumberPrefix = types.StringValue(val)
    } else {
        data.SecurityCaseNumberPrefix = types.StringNull()
    }
    data.SecurityCaseNumbersStartAt = NumberFromAPI(data.SecurityCaseNumbersStartAt, dataMap["securityCaseNumbersStartAt"])
    if val, ok := dataMap["securityReadAccessLogForwardedFor"].(bool); ok {
        data.SecurityReadAccessLogForwardedFor = types.BoolValue(val)
    }
    data.SecurityRiskCaseThreshold = NumberFromAPI(data.SecurityRiskCaseThreshold, dataMap["securityRiskCaseThreshold"])
    if val, ok := dataMap["securityTrustOwnLoadBalancers"].(bool); ok {
        data.SecurityTrustOwnLoadBalancers = types.BoolValue(val)
    }
    if val, ok := dataMap["securityTrustPrivateAddresses"].(bool); ok {
        data.SecurityTrustPrivateAddresses = types.BoolValue(val)
    }
    if obj, ok := dataMap["securityTrustedProxies"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
            } else {
                data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if arr, ok := dataMap["securityTrustedProxies"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if val, ok := dataMap["securityTrustedProxies"].(string); ok {
        data.SecurityTrustedProxies = types.StringValue(val)
    } else {
        data.SecurityTrustedProxies = types.StringNull()
    }
    if val, ok := dataMap["sendInvoicesByEmail"].(bool); ok {
        data.SendInvoicesByEmail = types.BoolValue(val)
    }
    if val, ok := dataMap["storeSystemEventsInAuditLogs"].(bool); ok {
        data.StoreSystemEventsInAuditLogs = types.BoolValue(val)
    }
    if val, ok := dataMap["useGlobalRunners"].(bool); ok {
        data.UseGlobalRunners = types.BoolValue(val)
    }
    if val, ok := dataMap["acknowledgeLinkedAlertsWhenIncidentAcknowledged"].(bool); ok {
        data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged = types.BoolValue(val)
    }
    if obj, ok := dataMap["aiContext"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AiContext = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AiContext = types.StringValue(string(jsonBytes))
            } else {
                data.AiContext = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AiContext = types.StringValue(string(jsonBytes))
            } else {
                data.AiContext = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if arr, ok := dataMap["aiContext"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if val, ok := dataMap["aiContext"].(string); ok {
        data.AiContext = types.StringValue(val)
    } else {
        data.AiContext = types.StringNull()
    }
    data.AiDailyAutonomousTokenLimit = NumberFromAPI(data.AiDailyAutonomousTokenLimit, dataMap["aiDailyAutonomousTokenLimit"])
    data.AiDailyFixTaskLimit = NumberFromAPI(data.AiDailyFixTaskLimit, dataMap["aiDailyFixTaskLimit"])
    data.AiDailySpendLimitInUsd = NumberFromAPI(data.AiDailySpendLimitInUsd, dataMap["aiDailySpendLimitInUSD"])
    data.AiDailyTokenLimit = NumberFromAPI(data.AiDailyTokenLimit, dataMap["aiDailyTokenLimit"])
    data.AiMaxConcurrentInvestigations = NumberFromAPI(data.AiMaxConcurrentInvestigations, dataMap["aiMaxConcurrentInvestigations"])
    data.AiRunCommandTimeLimitInMinutes = NumberFromAPI(data.AiRunCommandTimeLimitInMinutes, dataMap["aiRunCommandTimeLimitInMinutes"])
    data.AiRunMaxModelCalls = NumberFromAPI(data.AiRunMaxModelCalls, dataMap["aiRunMaxModelCalls"])
    data.AiRunMaxTokens = NumberFromAPI(data.AiRunMaxTokens, dataMap["aiRunMaxTokens"])
    data.AiRunMaxToolCalls = NumberFromAPI(data.AiRunMaxToolCalls, dataMap["aiRunMaxToolCalls"])
    data.AiRunTimeLimitInMinutes = NumberFromAPI(data.AiRunTimeLimitInMinutes, dataMap["aiRunTimeLimitInMinutes"])
    data.AlertAiDailyAutonomousTokenLimit = NumberFromAPI(data.AlertAiDailyAutonomousTokenLimit, dataMap["alertAiDailyAutonomousTokenLimit"])
    data.AlertAiDailyFixTaskLimit = NumberFromAPI(data.AlertAiDailyFixTaskLimit, dataMap["alertAiDailyFixTaskLimit"])
    data.AlertAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.AlertAiInvestigationTimeLimitInMinutes, dataMap["alertAiInvestigationTimeLimitInMinutes"])
    data.AlertAiMaxConcurrentInvestigations = NumberFromAPI(data.AlertAiMaxConcurrentInvestigations, dataMap["alertAiMaxConcurrentInvestigations"])
    data.AlertInvestigationDedupeWindowMinutes = NumberFromAPI(data.AlertInvestigationDedupeWindowMinutes, dataMap["alertInvestigationDedupeWindowMinutes"])
    if obj, ok := dataMap["alertInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := dataMap["alertInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := dataMap["alertInvestigationMinimumSeverityId"].(string); ok {
        data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.AlertInvestigationMinimumSeverityId = types.StringNull()
    }
    data.AlertRetentionInDays = NumberFromAPI(data.AlertRetentionInDays, dataMap["alertRetentionInDays"])
    data.AutoAiRechargeByBalanceInUsd = NumberFromAPI(data.AutoAiRechargeByBalanceInUsd, dataMap["autoAiRechargeByBalanceInUSD"])
    data.AutoRechargeAiWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd, dataMap["autoRechargeAiWhenCurrentBalanceFallsInUSD"])
    data.AutoRechargeSmsOrCallByBalanceInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallByBalanceInUsd, dataMap["autoRechargeSmsOrCallByBalanceInUSD"])
    data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd, dataMap["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"])
    if obj, ok := dataMap["callMessageTemplate"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallMessageTemplate = types.StringValue(string(jsonBytes))
            } else {
                data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallMessageTemplate = types.StringValue(string(jsonBytes))
            } else {
                data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if arr, ok := dataMap["callMessageTemplate"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if val, ok := dataMap["callMessageTemplate"].(string); ok {
        data.CallMessageTemplate = types.StringValue(val)
    } else {
        data.CallMessageTemplate = types.StringNull()
    }
    if obj, ok := dataMap["callVoice"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.CallVoice = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.CallVoice = types.StringValue(string(jsonBytes))
            } else {
                data.CallVoice = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.CallVoice = types.StringValue(string(jsonBytes))
            } else {
                data.CallVoice = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if arr, ok := dataMap["callVoice"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if val, ok := dataMap["callVoice"].(string); ok {
        data.CallVoice = types.StringValue(val)
    } else {
        data.CallVoice = types.StringNull()
    }
    data.DefaultMetricCardinalityBudget = NumberFromAPI(data.DefaultMetricCardinalityBudget, dataMap["defaultMetricCardinalityBudget"])
    if obj, ok := dataMap["defaultMetricDownsamplingRetentionDays"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultMetricDownsamplingRetentionDays"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultMetricDownsamplingRetentionDays"].(string); ok {
        data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetValue(val)
    } else {
        data.DefaultMetricDownsamplingRetentionDays = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultNetworkTopologyLayout"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
            } else {
                data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if arr, ok := dataMap["defaultNetworkTopologyLayout"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if val, ok := dataMap["defaultNetworkTopologyLayout"].(string); ok {
        data.DefaultNetworkTopologyLayout = types.StringValue(val)
    } else {
        data.DefaultNetworkTopologyLayout = types.StringNull()
    }
    if obj, ok := dataMap["defaultPagingLadder"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultPagingLadder = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultPagingLadder = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultPagingLadder = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultPagingLadder"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultPagingLadder = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultPagingLadder"].(string); ok {
        data.DefaultPagingLadder = NewJSONSubsetValue(val)
    } else {
        data.DefaultPagingLadder = NewJSONSubsetNull()
    }
    if obj, ok := dataMap["defaultTableColumns"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultTableColumns = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DefaultTableColumns = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.DefaultTableColumns = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["defaultTableColumns"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DefaultTableColumns = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["defaultTableColumns"].(string); ok {
        data.DefaultTableColumns = NewJSONSubsetValue(val)
    } else {
        data.DefaultTableColumns = NewJSONSubsetNull()
    }
    data.DefaultTelemetryRetentionInDays = NumberFromAPI(data.DefaultTelemetryRetentionInDays, dataMap["defaultTelemetryRetentionInDays"])
    if val, ok := dataMap["detectVoicemailOnCalls"].(bool); ok {
        data.DetectVoicemailOnCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["disableDashboardRecording"].(bool); ok {
        data.DisableDashboardRecording = types.BoolValue(val)
    }
    if val, ok := dataMap["disableOnCallNotificationFallback"].(bool); ok {
        data.DisableOnCallNotificationFallback = types.BoolValue(val)
    }
    data.DiscoveredDeviceRetentionInDays = NumberFromAPI(data.DiscoveredDeviceRetentionInDays, dataMap["discoveredDeviceRetentionInDays"])
    if val, ok := dataMap["doNotAddGlobalProbesByDefaultOnNewMonitors"].(bool); ok {
        data.DoNotAddGlobalProbesByDefaultOnNewMonitors = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAi"].(bool); ok {
        data.EnableAi = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutoRechargeAiBalance"].(bool); ok {
        data.EnableAutoRechargeAiBalance = types.BoolValue(val)
    }
    if val, ok := dataMap["enableAutoRechargeSmsOrCallBalance"].(bool); ok {
        data.EnableAutoRechargeSmsOrCallBalance = types.BoolValue(val)
    }
    if val, ok := dataMap["enableCallNotifications"].(bool); ok {
        data.EnableCallNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableSmsNotifications"].(bool); ok {
        data.EnableSmsNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableTelegramNotifications"].(bool); ok {
        data.EnableTelegramNotifications = types.BoolValue(val)
    }
    if val, ok := dataMap["enableWhatsAppNotifications"].(bool); ok {
        data.EnableWhatsAppNotifications = types.BoolValue(val)
    }
    data.IncidentAiDailyAutonomousTokenLimit = NumberFromAPI(data.IncidentAiDailyAutonomousTokenLimit, dataMap["incidentAiDailyAutonomousTokenLimit"])
    data.IncidentAiDailyFixTaskLimit = NumberFromAPI(data.IncidentAiDailyFixTaskLimit, dataMap["incidentAiDailyFixTaskLimit"])
    data.IncidentAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.IncidentAiInvestigationTimeLimitInMinutes, dataMap["incidentAiInvestigationTimeLimitInMinutes"])
    data.IncidentAiMaxConcurrentInvestigations = NumberFromAPI(data.IncidentAiMaxConcurrentInvestigations, dataMap["incidentAiMaxConcurrentInvestigations"])
    data.IncidentInvestigationDedupeWindowMinutes = NumberFromAPI(data.IncidentInvestigationDedupeWindowMinutes, dataMap["incidentInvestigationDedupeWindowMinutes"])
    if obj, ok := dataMap["incidentInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
            } else {
                data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := dataMap["incidentInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := dataMap["incidentInvestigationMinimumSeverityId"].(string); ok {
        data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.IncidentInvestigationMinimumSeverityId = types.StringNull()
    }
    data.IncidentRetentionInDays = NumberFromAPI(data.IncidentRetentionInDays, dataMap["incidentRetentionInDays"])
    if obj, ok := dataMap["keepIncidentsInPostmortemStatusIds"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["keepIncidentsInPostmortemStatusIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["keepIncidentsInPostmortemStatusIds"].(string); ok {
        data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetValue(val)
    } else {
        data.KeepIncidentsInPostmortemStatusIds = NewJSONSubsetNull()
    }
    if val, ok := dataMap["keepIncidentsWithCompletedPostmortem"].(bool); ok {
        data.KeepIncidentsWithCompletedPostmortem = types.BoolValue(val)
    }
    if val, ok := dataMap["limitAlertsToOneEpisode"].(bool); ok {
        data.LimitAlertsToOneEpisode = types.BoolValue(val)
    }
    if val, ok := dataMap["limitIncidentsToOneEpisode"].(bool); ok {
        data.LimitIncidentsToOneEpisode = types.BoolValue(val)
    }
    if val, ok := dataMap["limitOnCallSmsAndCalls"].(bool); ok {
        data.LimitOnCallSmsAndCalls = types.BoolValue(val)
    }
    if val, ok := dataMap["manageSignInWithSso"].(bool); ok {
        data.ManageSignInWithSso = types.BoolValue(val)
    }
    if val, ok := dataMap["notifyStatusPageSubscribersOfNewIncidentsByDefault"].(bool); ok {
        data.NotifyStatusPageSubscribersOfNewIncidentsByDefault = types.BoolValue(val)
    }
    if obj, ok := dataMap["onCallLimitExemptSeverityIds"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["onCallLimitExemptSeverityIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["onCallLimitExemptSeverityIds"].(string); ok {
        data.OnCallLimitExemptSeverityIds = NewJSONSubsetValue(val)
    } else {
        data.OnCallLimitExemptSeverityIds = NewJSONSubsetNull()
    }
    data.OnCallLimitMinutes = NumberFromAPI(data.OnCallLimitMinutes, dataMap["onCallLimitMinutes"])
    data.OnCallPhoneCallLimit = NumberFromAPI(data.OnCallPhoneCallLimit, dataMap["onCallPhoneCallLimit"])
    data.OnCallSmsLimit = NumberFromAPI(data.OnCallSmsLimit, dataMap["onCallSmsLimit"])
    data.ProjectLogsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectLogsDailyIngestionBudgetInGb, dataMap["projectLogsDailyIngestionBudgetInGB"])
    data.ProjectMetricsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectMetricsDailyIngestionBudgetInGb, dataMap["projectMetricsDailyIngestionBudgetInGB"])
    data.ProjectProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectProfilesDailyIngestionBudgetInGb, dataMap["projectProfilesDailyIngestionBudgetInGB"])
    data.ProjectSecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectSecurityEventsDailyIngestionBudgetInGb, dataMap["projectSecurityEventsDailyIngestionBudgetInGB"])
    data.ProjectTracesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectTracesDailyIngestionBudgetInGb, dataMap["projectTracesDailyIngestionBudgetInGB"])
    if val, ok := dataMap["publishTelemetryUsageMetrics"].(bool); ok {
        data.PublishTelemetryUsageMetrics = types.BoolValue(val)
    }
    if val, ok := dataMap["requireApprovalForIncidentPublicNotes"].(bool); ok {
        data.RequireApprovalForIncidentPublicNotes = types.BoolValue(val)
    }
    if val, ok := dataMap["requireApprovalForScheduledMaintenancePublicNotes"].(bool); ok {
        data.RequireApprovalForScheduledMaintenancePublicNotes = types.BoolValue(val)
    }
    if val, ok := dataMap["requireIncomingRequestSecret"].(bool); ok {
        data.RequireIncomingRequestSecret = types.BoolValue(val)
    }
    if val, ok := dataMap["requireOnCallPolicyWhenDeclaringIncident"].(bool); ok {
        data.RequireOnCallPolicyWhenDeclaringIncident = types.BoolValue(val)
    }
    if val, ok := dataMap["requirePhoneMethodForOnCall"].(bool); ok {
        data.RequirePhoneMethodForOnCall = types.BoolValue(val)
    }
    if val, ok := dataMap["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    }
    if obj, ok := dataMap["requireSsoWithSsoProviderId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
            } else {
                data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
            } else {
                data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if arr, ok := dataMap["requireSsoWithSsoProviderId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if val, ok := dataMap["requireSsoWithSsoProviderId"].(string); ok {
        data.RequireSsoWithSsoProviderId = types.StringValue(val)
    } else {
        data.RequireSsoWithSsoProviderId = types.StringNull()
    }
    if val, ok := dataMap["requireTwoApprovalsForRiskierFixes"].(bool); ok {
        data.RequireTwoApprovalsForRiskierFixes = types.BoolValue(val)
    }
    if val, ok := dataMap["resolveIncidentWhenAllLinkedAlertsResolved"].(bool); ok {
        data.ResolveIncidentWhenAllLinkedAlertsResolved = types.BoolValue(val)
    }
    if val, ok := dataMap["resolveLinkedAlertsWhenIncidentResolved"].(bool); ok {
        data.ResolveLinkedAlertsWhenIncidentResolved = types.BoolValue(val)
    }
    if val, ok := dataMap["startIncidentsDeclaredByHandAcknowledged"].(bool); ok {
        data.StartIncidentsDeclaredByHandAcknowledged = types.BoolValue(val)
    }
    if obj, ok := dataMap["telemetryRetentionConfig"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.TelemetryRetentionConfig = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["telemetryRetentionConfig"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.TelemetryRetentionConfig = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["telemetryRetentionConfig"].(string); ok {
        data.TelemetryRetentionConfig = NewJSONSubsetValue(val)
    } else {
        data.TelemetryRetentionConfig = NewJSONSubsetNull()
    }
    data.AiCurrentBalanceInUsdCents = NumberFromAPI(data.AiCurrentBalanceInUsdCents, dataMap["aiCurrentBalanceInUSDCents"])
    if obj, ok := dataMap["billingMarketplace"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.BillingMarketplace = types.StringValue(string(jsonBytes))
            } else {
                data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.BillingMarketplace = types.StringValue(string(jsonBytes))
            } else {
                data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if arr, ok := dataMap["billingMarketplace"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if val, ok := dataMap["billingMarketplace"].(string); ok {
        data.BillingMarketplace = types.StringValue(val)
    } else {
        data.BillingMarketplace = types.StringNull()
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
    if obj, ok := dataMap["dataResidency"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.DataResidency = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.DataResidency = types.StringValue(string(jsonBytes))
            } else {
                data.DataResidency = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.DataResidency = types.StringValue(string(jsonBytes))
            } else {
                data.DataResidency = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if arr, ok := dataMap["dataResidency"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if val, ok := dataMap["dataResidency"].(string); ok {
        data.DataResidency = types.StringValue(val)
    } else {
        data.DataResidency = types.StringNull()
    }
    if obj, ok := dataMap["gitHubAppInstallationId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
            } else {
                data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
            } else {
                data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if arr, ok := dataMap["gitHubAppInstallationId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if val, ok := dataMap["gitHubAppInstallationId"].(string); ok {
        data.GitHubAppInstallationId = types.StringValue(val)
    } else {
        data.GitHubAppInstallationId = types.StringNull()
    }
    if obj, ok := dataMap["goals"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Goals = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.Goals = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.Goals = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.Goals = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.Goals = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.Goals = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.Goals = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["goals"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.Goals = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.Goals = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["goals"].(string); ok {
        data.Goals = NewJSONSubsetValue(val)
    } else {
        data.Goals = NewJSONSubsetNull()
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
    if val, ok := dataMap["letCustomerSupportAccessProject"].(bool); ok {
        data.LetCustomerSupportAccessProject = types.BoolValue(val)
    }
    data.LogsDailyIngestionBudgetInGb = NumberFromAPI(data.LogsDailyIngestionBudgetInGb, dataMap["logsDailyIngestionBudgetInGB"])
    data.LogsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.LogsIngestionRateLimitInMbPerSecond, dataMap["logsIngestionRateLimitInMBPerSecond"])
    data.MaxTelemetryRetentionInDays = NumberFromAPI(data.MaxTelemetryRetentionInDays, dataMap["maxTelemetryRetentionInDays"])
    data.MetricsDailyIngestionBudgetInGb = NumberFromAPI(data.MetricsDailyIngestionBudgetInGb, dataMap["metricsDailyIngestionBudgetInGB"])
    data.MetricsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.MetricsIngestionRateLimitInMbPerSecond, dataMap["metricsIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["paymentProviderCustomerId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderCustomerId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderCustomerId"].(string); ok {
        data.PaymentProviderCustomerId = types.StringValue(val)
    } else {
        data.PaymentProviderCustomerId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderMeteredSubscriptionId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderMeteredSubscriptionId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderMeteredSubscriptionId"].(string); ok {
        data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionId = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderMeteredSubscriptionStatus"].(string); ok {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
    }
    if obj, ok := dataMap["paymentProviderSubscriptionId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderSubscriptionId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderSubscriptionId"].(string); ok {
        data.PaymentProviderSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionId = types.StringNull()
    }
    data.PaymentProviderSubscriptionSeats = NumberFromAPI(data.PaymentProviderSubscriptionSeats, dataMap["paymentProviderSubscriptionSeats"])
    if obj, ok := dataMap["paymentProviderSubscriptionStatus"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
            } else {
                data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := dataMap["paymentProviderSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := dataMap["paymentProviderSubscriptionStatus"].(string); ok {
        data.PaymentProviderSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionStatus = types.StringNull()
    }
    if obj, ok := dataMap["planName"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.PlanName = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.PlanName = types.StringValue(string(jsonBytes))
            } else {
                data.PlanName = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.PlanName = types.StringValue(string(jsonBytes))
            } else {
                data.PlanName = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if arr, ok := dataMap["planName"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if val, ok := dataMap["planName"].(string); ok {
        data.PlanName = types.StringValue(val)
    } else {
        data.PlanName = types.StringNull()
    }
    if obj, ok := dataMap["productSettings"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductSettings = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ProductSettings = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.ProductSettings = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ProductSettings = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["productSettings"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ProductSettings = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.ProductSettings = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["productSettings"].(string); ok {
        data.ProductSettings = NewJSONSubsetValue(val)
    } else {
        data.ProductSettings = NewJSONSubsetNull()
    }
    data.ProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProfilesDailyIngestionBudgetInGb, dataMap["profilesDailyIngestionBudgetInGB"])
    data.ProfilesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.ProfilesIngestionRateLimitInMbPerSecond, dataMap["profilesIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["resellerId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ResellerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ResellerId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ResellerId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if arr, ok := dataMap["resellerId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if val, ok := dataMap["resellerId"].(string); ok {
        data.ResellerId = types.StringValue(val)
    } else {
        data.ResellerId = types.StringNull()
    }
    if obj, ok := dataMap["resellerPlanId"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, DateTime, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.ResellerPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.ResellerPlanId = types.StringValue(string(jsonBytes))
            } else {
                data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if arr, ok := dataMap["resellerPlanId"].([]interface{}); ok {
        // A JSON array column: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if val, ok := dataMap["resellerPlanId"].(string); ok {
        data.ResellerPlanId = types.StringValue(val)
    } else {
        data.ResellerPlanId = types.StringNull()
    }
    if obj, ok := dataMap["securityCaseAiOnItsOwnStamps"].(map[string]interface{}); ok {
        // Handle ObjectID type responses and wrapper objects (e.g., Version, Name types)
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(string); ok {
            // Unwrap wrapper objects - extract the inner value regardless of whether it's empty
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            // Handle numeric values that might be returned as float64
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", val))
        } else if typeStr, typeOk := obj["_type"].(string); typeOk && r.isValidOneUptimeObjectType(typeStr) && obj["value"] != nil {
            // For typed wrapper objects (only valid OneUptime ObjectTypes), preserve the full structure including _type
            normalizedObj := r.normalizeURLWrappers(obj)
            if jsonBytes, err := json.Marshal(normalizedObj); err == nil {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedObj))
            }
        } else if obj["value"] != nil {
            // Handle complex value types (maps, arrays) by marshaling to JSON
            normalizedValue := r.normalizeURLWrappers(obj["value"])
            if jsonBytes, err := json.Marshal(normalizedValue); err == nil {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
            } else {
                data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(fmt.Sprintf("%v", normalizedValue))
            }
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            // Fallback to JSON marshaling for other complex objects
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
        }
    } else if arr, ok := dataMap["securityCaseAiOnItsOwnStamps"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(r.normalizeURLWrappers(arr)); err == nil {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
        }
    } else if val, ok := dataMap["securityCaseAiOnItsOwnStamps"].(string); ok {
        data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetValue(val)
    } else {
        data.SecurityCaseAiOnItsOwnStamps = NewJSONSubsetNull()
    }
    data.SecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.SecurityEventsDailyIngestionBudgetInGb, dataMap["securityEventsDailyIngestionBudgetInGB"])
    data.SecurityEventsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.SecurityEventsIngestionRateLimitInMbPerSecond, dataMap["securityEventsIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["securityPrivateAddressesNoticeDismissedAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Value(val)
        } else {
            data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["securityPrivateAddressesNoticeDismissedAt"].(string); ok && val != "" {
        data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Value(val)
    } else {
        data.SecurityPrivateAddressesNoticeDismissedAt = NewRFC3339Null()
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
    data.SmsOrCallCurrentBalanceInUsdCents = NumberFromAPI(data.SmsOrCallCurrentBalanceInUsdCents, dataMap["smsOrCallCurrentBalanceInUSDCents"])
    data.TotalDailyIngestionBudgetInGb = NumberFromAPI(data.TotalDailyIngestionBudgetInGb, dataMap["totalDailyIngestionBudgetInGB"])
    data.TotalIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TotalIngestionRateLimitInMbPerSecond, dataMap["totalIngestionRateLimitInMBPerSecond"])
    data.TracesDailyIngestionBudgetInGb = NumberFromAPI(data.TracesDailyIngestionBudgetInGb, dataMap["tracesDailyIngestionBudgetInGB"])
    data.TracesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TracesIngestionRateLimitInMbPerSecond, dataMap["tracesIngestionRateLimitInMBPerSecond"])
    if obj, ok := dataMap["trialEndsAt"].(map[string]interface{}); ok {
        if val, ok := obj["value"].(string); ok && val != "" {
            data.TrialEndsAt = NewRFC3339Value(val)
        } else {
            data.TrialEndsAt = NewRFC3339Null()
        }
    } else if val, ok := dataMap["trialEndsAt"].(string); ok && val != "" {
        data.TrialEndsAt = NewRFC3339Value(val)
    } else {
        data.TrialEndsAt = NewRFC3339Null()
    }
    data.WorkflowRunsInLast30Days = NumberFromAPI(data.WorkflowRunsInLast30Days, dataMap["workflowRunsInLast30Days"])
    if val, ok := dataMap["_id"].(string); ok {
        data.Id = types.StringValue(val)
    } else {
        data.Id = types.StringNull()
    }
    data.Id = state.Id

    // Unconfigured attributes keep their planned value; see keepPlannedValues.
    r.keepPlannedValues(&data, &plan, &config)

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

func (r *ProjectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
    var data ProjectResourceModel

    // Read Terraform prior state data into the model
    resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    // Make API call
    httpResp, err := r.client.Delete(ctx, "/project/" + data.Id.ValueString() + "")
    if err != nil {
        resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete project, got error: %s", err))
        return
    }

    // A failed delete must keep the resource in state — silently dropping it
    // orphans real infrastructure. 404 means it is already gone.
    if httpResp.StatusCode >= 400 && httpResp.StatusCode != http.StatusNotFound {
        err = r.client.ParseResponse(httpResp, nil)
        resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to delete project: %s", err))
        return
    }
    if httpResp.Body != nil {
        httpResp.Body.Close()
    }

    // Nothing is remembered of a record that is gone (see spelling.go).
    ForgetSpellings(data.Id.ValueString())
}


func (r *ProjectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
    resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
    // These hold the record as OneUptime keeps it, keys it fills in itself
    // included, until an update writes them (see importsettle.go).
    resp.Diagnostics.Append(MarkImportedFromServer(ctx, resp.Private, []string{"default_metric_downsampling_retention_days", "default_paging_ladder", "default_table_columns", "keep_incidents_in_postmortem_status_ids", "on_call_limit_exempt_severity_ids", "telemetry_retention_config"})...)
}


// keepPlannedValues puts back, after a create or an update, the planned value
// of each optional attribute the configuration leaves out. The server keeps
// some of these up to date on its own (when it last checked a heartbeat, the
// status a probe last reported...), so the value read back after the write can
// already differ from the plan, and Terraform would fail the apply with
// "Provider produced inconsistent result after apply". The next refresh reads
// the server's value, which is never a diff for an attribute nobody configured.
func (r *ProjectResource) keepPlannedValues(data *ProjectResourceModel, plan *ProjectResourceModel, config *ProjectResourceModel) {
    if config.AlertEpisodeNumberPrefix.IsNull() && !plan.AlertEpisodeNumberPrefix.IsUnknown() {
        data.AlertEpisodeNumberPrefix = plan.AlertEpisodeNumberPrefix
    }
    if config.AlertEpisodeNumbersStartAt.IsNull() && !plan.AlertEpisodeNumbersStartAt.IsUnknown() {
        data.AlertEpisodeNumbersStartAt = plan.AlertEpisodeNumbersStartAt
    }
    if config.AlertNumberPrefix.IsNull() && !plan.AlertNumberPrefix.IsUnknown() {
        data.AlertNumberPrefix = plan.AlertNumberPrefix
    }
    if config.AlertNumbersStartAt.IsNull() && !plan.AlertNumbersStartAt.IsUnknown() {
        data.AlertNumbersStartAt = plan.AlertNumbersStartAt
    }
    if config.AuditLogsRetentionInDays.IsNull() && !plan.AuditLogsRetentionInDays.IsUnknown() {
        data.AuditLogsRetentionInDays = plan.AuditLogsRetentionInDays
    }
    if config.AutoArchiveNonActionableExceptions.IsNull() && !plan.AutoArchiveNonActionableExceptions.IsUnknown() {
        data.AutoArchiveNonActionableExceptions = plan.AutoArchiveNonActionableExceptions
    }
    if config.BusinessDetails.IsNull() && !plan.BusinessDetails.IsUnknown() {
        data.BusinessDetails = plan.BusinessDetails
    }
    if config.BusinessDetailsCountry.IsNull() && !plan.BusinessDetailsCountry.IsUnknown() {
        data.BusinessDetailsCountry = plan.BusinessDetailsCountry
    }
    if config.EnableAiInsights.IsNull() && !plan.EnableAiInsights.IsUnknown() {
        data.EnableAiInsights = plan.EnableAiInsights
    }
    if config.EnableAuditLogs.IsNull() && !plan.EnableAuditLogs.IsUnknown() {
        data.EnableAuditLogs = plan.EnableAuditLogs
    }
    if config.EnableAutomaticAlertInvestigation.IsNull() && !plan.EnableAutomaticAlertInvestigation.IsUnknown() {
        data.EnableAutomaticAlertInvestigation = plan.EnableAutomaticAlertInvestigation
    }
    if config.EnableAutomaticAlertRemediation.IsNull() && !plan.EnableAutomaticAlertRemediation.IsUnknown() {
        data.EnableAutomaticAlertRemediation = plan.EnableAutomaticAlertRemediation
    }
    if config.EnableAutomaticDataSecurityAi.IsNull() && !plan.EnableAutomaticDataSecurityAi.IsUnknown() {
        data.EnableAutomaticDataSecurityAi = plan.EnableAutomaticDataSecurityAi
    }
    if config.EnableAutomaticExceptionRemediation.IsNull() && !plan.EnableAutomaticExceptionRemediation.IsUnknown() {
        data.EnableAutomaticExceptionRemediation = plan.EnableAutomaticExceptionRemediation
    }
    if config.EnableAutomaticIncidentInvestigation.IsNull() && !plan.EnableAutomaticIncidentInvestigation.IsUnknown() {
        data.EnableAutomaticIncidentInvestigation = plan.EnableAutomaticIncidentInvestigation
    }
    if config.EnableAutomaticIncidentRemediation.IsNull() && !plan.EnableAutomaticIncidentRemediation.IsUnknown() {
        data.EnableAutomaticIncidentRemediation = plan.EnableAutomaticIncidentRemediation
    }
    if config.EnableAutomaticLogRemediation.IsNull() && !plan.EnableAutomaticLogRemediation.IsUnknown() {
        data.EnableAutomaticLogRemediation = plan.EnableAutomaticLogRemediation
    }
    if config.EnableAutomaticMetricRemediation.IsNull() && !plan.EnableAutomaticMetricRemediation.IsUnknown() {
        data.EnableAutomaticMetricRemediation = plan.EnableAutomaticMetricRemediation
    }
    if config.EnableAutomaticPostmortemDraft.IsNull() && !plan.EnableAutomaticPostmortemDraft.IsUnknown() {
        data.EnableAutomaticPostmortemDraft = plan.EnableAutomaticPostmortemDraft
    }
    if config.EnableAutomaticProfileRemediation.IsNull() && !plan.EnableAutomaticProfileRemediation.IsUnknown() {
        data.EnableAutomaticProfileRemediation = plan.EnableAutomaticProfileRemediation
    }
    if config.EnableAutomaticSecurityCaseResponse.IsNull() && !plan.EnableAutomaticSecurityCaseResponse.IsUnknown() {
        data.EnableAutomaticSecurityCaseResponse = plan.EnableAutomaticSecurityCaseResponse
    }
    if config.EnableAutomaticSecurityCaseTriage.IsNull() && !plan.EnableAutomaticSecurityCaseTriage.IsUnknown() {
        data.EnableAutomaticSecurityCaseTriage = plan.EnableAutomaticSecurityCaseTriage
    }
    if config.EnableAutomaticTraceRemediation.IsNull() && !plan.EnableAutomaticTraceRemediation.IsUnknown() {
        data.EnableAutomaticTraceRemediation = plan.EnableAutomaticTraceRemediation
    }
    if config.EnableExceptionInsights.IsNull() && !plan.EnableExceptionInsights.IsUnknown() {
        data.EnableExceptionInsights = plan.EnableExceptionInsights
    }
    if config.EnableInsightFixTasks.IsNull() && !plan.EnableInsightFixTasks.IsUnknown() {
        data.EnableInsightFixTasks = plan.EnableInsightFixTasks
    }
    if config.EnableLogInsights.IsNull() && !plan.EnableLogInsights.IsUnknown() {
        data.EnableLogInsights = plan.EnableLogInsights
    }
    if config.EnableMetricInsights.IsNull() && !plan.EnableMetricInsights.IsUnknown() {
        data.EnableMetricInsights = plan.EnableMetricInsights
    }
    if config.EnableProfileInsights.IsNull() && !plan.EnableProfileInsights.IsUnknown() {
        data.EnableProfileInsights = plan.EnableProfileInsights
    }
    if config.EnableSecurityCaseAiRespondsFirst.IsNull() && !plan.EnableSecurityCaseAiRespondsFirst.IsUnknown() {
        data.EnableSecurityCaseAiRespondsFirst = plan.EnableSecurityCaseAiRespondsFirst
    }
    if config.EnableSecurityRiskCases.IsNull() && !plan.EnableSecurityRiskCases.IsUnknown() {
        data.EnableSecurityRiskCases = plan.EnableSecurityRiskCases
    }
    if config.EnableTraceInsights.IsNull() && !plan.EnableTraceInsights.IsUnknown() {
        data.EnableTraceInsights = plan.EnableTraceInsights
    }
    if config.FinanceAccountingEmail.IsNull() && !plan.FinanceAccountingEmail.IsUnknown() {
        data.FinanceAccountingEmail = plan.FinanceAccountingEmail
    }
    if config.IncidentEpisodeNumberPrefix.IsNull() && !plan.IncidentEpisodeNumberPrefix.IsUnknown() {
        data.IncidentEpisodeNumberPrefix = plan.IncidentEpisodeNumberPrefix
    }
    if config.IncidentEpisodeNumbersStartAt.IsNull() && !plan.IncidentEpisodeNumbersStartAt.IsUnknown() {
        data.IncidentEpisodeNumbersStartAt = plan.IncidentEpisodeNumbersStartAt
    }
    if config.IncidentNumberPrefix.IsNull() && !plan.IncidentNumberPrefix.IsUnknown() {
        data.IncidentNumberPrefix = plan.IncidentNumberPrefix
    }
    if config.IncidentNumbersStartAt.IsNull() && !plan.IncidentNumbersStartAt.IsUnknown() {
        data.IncidentNumbersStartAt = plan.IncidentNumbersStartAt
    }
    if config.IsFeatureFlagMonitorGroupsEnabled.IsNull() && !plan.IsFeatureFlagMonitorGroupsEnabled.IsUnknown() {
        data.IsFeatureFlagMonitorGroupsEnabled = plan.IsFeatureFlagMonitorGroupsEnabled
    }
    if config.IsSessionReplayAllowed.IsNull() && !plan.IsSessionReplayAllowed.IsUnknown() {
        data.IsSessionReplayAllowed = plan.IsSessionReplayAllowed
    }
    if config.MarkSecurityCaseContainedWhenVerified.IsNull() && !plan.MarkSecurityCaseContainedWhenVerified.IsUnknown() {
        data.MarkSecurityCaseContainedWhenVerified = plan.MarkSecurityCaseContainedWhenVerified
    }
    if config.PaymentProviderPlanId.IsNull() && !plan.PaymentProviderPlanId.IsUnknown() {
        data.PaymentProviderPlanId = plan.PaymentProviderPlanId
    }
    if config.PaymentProviderPromoCode.IsNull() && !plan.PaymentProviderPromoCode.IsUnknown() {
        data.PaymentProviderPromoCode = plan.PaymentProviderPromoCode
    }
    if config.RecordAndTranscribeIncidentCalls.IsNull() && !plan.RecordAndTranscribeIncidentCalls.IsUnknown() {
        data.RecordAndTranscribeIncidentCalls = plan.RecordAndTranscribeIncidentCalls
    }
    if config.RequireUniqueNames.IsNull() && !plan.RequireUniqueNames.IsUnknown() {
        data.RequireUniqueNames = plan.RequireUniqueNames
    }
    if config.ScheduledMaintenanceNumberPrefix.IsNull() && !plan.ScheduledMaintenanceNumberPrefix.IsUnknown() {
        data.ScheduledMaintenanceNumberPrefix = plan.ScheduledMaintenanceNumberPrefix
    }
    if config.ScheduledMaintenanceNumbersStartAt.IsNull() && !plan.ScheduledMaintenanceNumbersStartAt.IsUnknown() {
        data.ScheduledMaintenanceNumbersStartAt = plan.ScheduledMaintenanceNumbersStartAt
    }
    if config.SecurityAccessLogFormat.IsNull() && !plan.SecurityAccessLogFormat.IsUnknown() {
        data.SecurityAccessLogFormat = plan.SecurityAccessLogFormat
    }
    if config.SecurityAutomaticResponseMaxBlocksPerHour.IsNull() && !plan.SecurityAutomaticResponseMaxBlocksPerHour.IsUnknown() {
        data.SecurityAutomaticResponseMaxBlocksPerHour = plan.SecurityAutomaticResponseMaxBlocksPerHour
    }
    if config.SecurityCaseAiAccountsMode.IsNull() && !plan.SecurityCaseAiAccountsMode.IsUnknown() {
        data.SecurityCaseAiAccountsMode = plan.SecurityCaseAiAccountsMode
    }
    if config.SecurityCaseAiCaseMode.IsNull() && !plan.SecurityCaseAiCaseMode.IsUnknown() {
        data.SecurityCaseAiCaseMode = plan.SecurityCaseAiCaseMode
    }
    if config.SecurityCaseAiCloseMode.IsNull() && !plan.SecurityCaseAiCloseMode.IsUnknown() {
        data.SecurityCaseAiCloseMode = plan.SecurityCaseAiCloseMode
    }
    if config.SecurityCaseAiCodeMode.IsNull() && !plan.SecurityCaseAiCodeMode.IsUnknown() {
        data.SecurityCaseAiCodeMode = plan.SecurityCaseAiCodeMode
    }
    if config.SecurityCaseAiEdgeMode.IsNull() && !plan.SecurityCaseAiEdgeMode.IsUnknown() {
        data.SecurityCaseAiEdgeMode = plan.SecurityCaseAiEdgeMode
    }
    if config.SecurityCaseAiHoldBelowPriorityId.IsNull() && !plan.SecurityCaseAiHoldBelowPriorityId.IsUnknown() {
        data.SecurityCaseAiHoldBelowPriorityId = plan.SecurityCaseAiHoldBelowPriorityId
    }
    if config.SecurityCaseAiHoldMinutes.IsNull() && !plan.SecurityCaseAiHoldMinutes.IsUnknown() {
        data.SecurityCaseAiHoldMinutes = plan.SecurityCaseAiHoldMinutes
    }
    if config.SecurityCaseAiHostsMode.IsNull() && !plan.SecurityCaseAiHostsMode.IsUnknown() {
        data.SecurityCaseAiHostsMode = plan.SecurityCaseAiHostsMode
    }
    if config.SecurityCaseNumberPrefix.IsNull() && !plan.SecurityCaseNumberPrefix.IsUnknown() {
        data.SecurityCaseNumberPrefix = plan.SecurityCaseNumberPrefix
    }
    if config.SecurityCaseNumbersStartAt.IsNull() && !plan.SecurityCaseNumbersStartAt.IsUnknown() {
        data.SecurityCaseNumbersStartAt = plan.SecurityCaseNumbersStartAt
    }
    if config.SecurityReadAccessLogForwardedFor.IsNull() && !plan.SecurityReadAccessLogForwardedFor.IsUnknown() {
        data.SecurityReadAccessLogForwardedFor = plan.SecurityReadAccessLogForwardedFor
    }
    if config.SecurityRiskCaseThreshold.IsNull() && !plan.SecurityRiskCaseThreshold.IsUnknown() {
        data.SecurityRiskCaseThreshold = plan.SecurityRiskCaseThreshold
    }
    if config.SecurityTrustOwnLoadBalancers.IsNull() && !plan.SecurityTrustOwnLoadBalancers.IsUnknown() {
        data.SecurityTrustOwnLoadBalancers = plan.SecurityTrustOwnLoadBalancers
    }
    if config.SecurityTrustPrivateAddresses.IsNull() && !plan.SecurityTrustPrivateAddresses.IsUnknown() {
        data.SecurityTrustPrivateAddresses = plan.SecurityTrustPrivateAddresses
    }
    if config.SecurityTrustedProxies.IsNull() && !plan.SecurityTrustedProxies.IsUnknown() {
        data.SecurityTrustedProxies = plan.SecurityTrustedProxies
    }
    if config.SendInvoicesByEmail.IsNull() && !plan.SendInvoicesByEmail.IsUnknown() {
        data.SendInvoicesByEmail = plan.SendInvoicesByEmail
    }
    if config.StoreSystemEventsInAuditLogs.IsNull() && !plan.StoreSystemEventsInAuditLogs.IsUnknown() {
        data.StoreSystemEventsInAuditLogs = plan.StoreSystemEventsInAuditLogs
    }
    if config.UseGlobalRunners.IsNull() && !plan.UseGlobalRunners.IsUnknown() {
        data.UseGlobalRunners = plan.UseGlobalRunners
    }
    if config.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsNull() && !plan.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsUnknown() {
        data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged = plan.AcknowledgeLinkedAlertsWhenIncidentAcknowledged
    }
    if config.AiContext.IsNull() && !plan.AiContext.IsUnknown() {
        data.AiContext = plan.AiContext
    }
    if config.AiDailyAutonomousTokenLimit.IsNull() && !plan.AiDailyAutonomousTokenLimit.IsUnknown() {
        data.AiDailyAutonomousTokenLimit = plan.AiDailyAutonomousTokenLimit
    }
    if config.AiDailyFixTaskLimit.IsNull() && !plan.AiDailyFixTaskLimit.IsUnknown() {
        data.AiDailyFixTaskLimit = plan.AiDailyFixTaskLimit
    }
    if config.AiDailySpendLimitInUsd.IsNull() && !plan.AiDailySpendLimitInUsd.IsUnknown() {
        data.AiDailySpendLimitInUsd = plan.AiDailySpendLimitInUsd
    }
    if config.AiDailyTokenLimit.IsNull() && !plan.AiDailyTokenLimit.IsUnknown() {
        data.AiDailyTokenLimit = plan.AiDailyTokenLimit
    }
    if config.AiMaxConcurrentInvestigations.IsNull() && !plan.AiMaxConcurrentInvestigations.IsUnknown() {
        data.AiMaxConcurrentInvestigations = plan.AiMaxConcurrentInvestigations
    }
    if config.AiRunCommandTimeLimitInMinutes.IsNull() && !plan.AiRunCommandTimeLimitInMinutes.IsUnknown() {
        data.AiRunCommandTimeLimitInMinutes = plan.AiRunCommandTimeLimitInMinutes
    }
    if config.AiRunMaxModelCalls.IsNull() && !plan.AiRunMaxModelCalls.IsUnknown() {
        data.AiRunMaxModelCalls = plan.AiRunMaxModelCalls
    }
    if config.AiRunMaxTokens.IsNull() && !plan.AiRunMaxTokens.IsUnknown() {
        data.AiRunMaxTokens = plan.AiRunMaxTokens
    }
    if config.AiRunMaxToolCalls.IsNull() && !plan.AiRunMaxToolCalls.IsUnknown() {
        data.AiRunMaxToolCalls = plan.AiRunMaxToolCalls
    }
    if config.AiRunTimeLimitInMinutes.IsNull() && !plan.AiRunTimeLimitInMinutes.IsUnknown() {
        data.AiRunTimeLimitInMinutes = plan.AiRunTimeLimitInMinutes
    }
    if config.AlertAiDailyAutonomousTokenLimit.IsNull() && !plan.AlertAiDailyAutonomousTokenLimit.IsUnknown() {
        data.AlertAiDailyAutonomousTokenLimit = plan.AlertAiDailyAutonomousTokenLimit
    }
    if config.AlertAiDailyFixTaskLimit.IsNull() && !plan.AlertAiDailyFixTaskLimit.IsUnknown() {
        data.AlertAiDailyFixTaskLimit = plan.AlertAiDailyFixTaskLimit
    }
    if config.AlertAiInvestigationTimeLimitInMinutes.IsNull() && !plan.AlertAiInvestigationTimeLimitInMinutes.IsUnknown() {
        data.AlertAiInvestigationTimeLimitInMinutes = plan.AlertAiInvestigationTimeLimitInMinutes
    }
    if config.AlertAiMaxConcurrentInvestigations.IsNull() && !plan.AlertAiMaxConcurrentInvestigations.IsUnknown() {
        data.AlertAiMaxConcurrentInvestigations = plan.AlertAiMaxConcurrentInvestigations
    }
    if config.AlertInvestigationDedupeWindowMinutes.IsNull() && !plan.AlertInvestigationDedupeWindowMinutes.IsUnknown() {
        data.AlertInvestigationDedupeWindowMinutes = plan.AlertInvestigationDedupeWindowMinutes
    }
    if config.AlertInvestigationMinimumSeverityId.IsNull() && !plan.AlertInvestigationMinimumSeverityId.IsUnknown() {
        data.AlertInvestigationMinimumSeverityId = plan.AlertInvestigationMinimumSeverityId
    }
    if config.AlertRetentionInDays.IsNull() && !plan.AlertRetentionInDays.IsUnknown() {
        data.AlertRetentionInDays = plan.AlertRetentionInDays
    }
    if config.AutoAiRechargeByBalanceInUsd.IsNull() && !plan.AutoAiRechargeByBalanceInUsd.IsUnknown() {
        data.AutoAiRechargeByBalanceInUsd = plan.AutoAiRechargeByBalanceInUsd
    }
    if config.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsNull() && !plan.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsUnknown() {
        data.AutoRechargeAiWhenCurrentBalanceFallsInUsd = plan.AutoRechargeAiWhenCurrentBalanceFallsInUsd
    }
    if config.AutoRechargeSmsOrCallByBalanceInUsd.IsNull() && !plan.AutoRechargeSmsOrCallByBalanceInUsd.IsUnknown() {
        data.AutoRechargeSmsOrCallByBalanceInUsd = plan.AutoRechargeSmsOrCallByBalanceInUsd
    }
    if config.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsNull() && !plan.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsUnknown() {
        data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd = plan.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd
    }
    if config.CallMessageTemplate.IsNull() && !plan.CallMessageTemplate.IsUnknown() {
        data.CallMessageTemplate = plan.CallMessageTemplate
    }
    if config.CallVoice.IsNull() && !plan.CallVoice.IsUnknown() {
        data.CallVoice = plan.CallVoice
    }
    if config.DefaultMetricCardinalityBudget.IsNull() && !plan.DefaultMetricCardinalityBudget.IsUnknown() {
        data.DefaultMetricCardinalityBudget = plan.DefaultMetricCardinalityBudget
    }
    if config.DefaultMetricDownsamplingRetentionDays.IsNull() && !plan.DefaultMetricDownsamplingRetentionDays.IsUnknown() {
        data.DefaultMetricDownsamplingRetentionDays = plan.DefaultMetricDownsamplingRetentionDays
    }
    if config.DefaultNetworkTopologyLayout.IsNull() && !plan.DefaultNetworkTopologyLayout.IsUnknown() {
        data.DefaultNetworkTopologyLayout = plan.DefaultNetworkTopologyLayout
    }
    if config.DefaultPagingLadder.IsNull() && !plan.DefaultPagingLadder.IsUnknown() {
        data.DefaultPagingLadder = plan.DefaultPagingLadder
    }
    if config.DefaultTableColumns.IsNull() && !plan.DefaultTableColumns.IsUnknown() {
        data.DefaultTableColumns = plan.DefaultTableColumns
    }
    if config.DefaultTelemetryRetentionInDays.IsNull() && !plan.DefaultTelemetryRetentionInDays.IsUnknown() {
        data.DefaultTelemetryRetentionInDays = plan.DefaultTelemetryRetentionInDays
    }
    if config.DetectVoicemailOnCalls.IsNull() && !plan.DetectVoicemailOnCalls.IsUnknown() {
        data.DetectVoicemailOnCalls = plan.DetectVoicemailOnCalls
    }
    if config.DisableDashboardRecording.IsNull() && !plan.DisableDashboardRecording.IsUnknown() {
        data.DisableDashboardRecording = plan.DisableDashboardRecording
    }
    if config.DisableOnCallNotificationFallback.IsNull() && !plan.DisableOnCallNotificationFallback.IsUnknown() {
        data.DisableOnCallNotificationFallback = plan.DisableOnCallNotificationFallback
    }
    if config.DiscoveredDeviceRetentionInDays.IsNull() && !plan.DiscoveredDeviceRetentionInDays.IsUnknown() {
        data.DiscoveredDeviceRetentionInDays = plan.DiscoveredDeviceRetentionInDays
    }
    if config.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsNull() && !plan.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsUnknown() {
        data.DoNotAddGlobalProbesByDefaultOnNewMonitors = plan.DoNotAddGlobalProbesByDefaultOnNewMonitors
    }
    if config.EnableAi.IsNull() && !plan.EnableAi.IsUnknown() {
        data.EnableAi = plan.EnableAi
    }
    if config.EnableAutoRechargeAiBalance.IsNull() && !plan.EnableAutoRechargeAiBalance.IsUnknown() {
        data.EnableAutoRechargeAiBalance = plan.EnableAutoRechargeAiBalance
    }
    if config.EnableAutoRechargeSmsOrCallBalance.IsNull() && !plan.EnableAutoRechargeSmsOrCallBalance.IsUnknown() {
        data.EnableAutoRechargeSmsOrCallBalance = plan.EnableAutoRechargeSmsOrCallBalance
    }
    if config.EnableCallNotifications.IsNull() && !plan.EnableCallNotifications.IsUnknown() {
        data.EnableCallNotifications = plan.EnableCallNotifications
    }
    if config.EnableSmsNotifications.IsNull() && !plan.EnableSmsNotifications.IsUnknown() {
        data.EnableSmsNotifications = plan.EnableSmsNotifications
    }
    if config.EnableTelegramNotifications.IsNull() && !plan.EnableTelegramNotifications.IsUnknown() {
        data.EnableTelegramNotifications = plan.EnableTelegramNotifications
    }
    if config.EnableWhatsAppNotifications.IsNull() && !plan.EnableWhatsAppNotifications.IsUnknown() {
        data.EnableWhatsAppNotifications = plan.EnableWhatsAppNotifications
    }
    if config.IncidentAiDailyAutonomousTokenLimit.IsNull() && !plan.IncidentAiDailyAutonomousTokenLimit.IsUnknown() {
        data.IncidentAiDailyAutonomousTokenLimit = plan.IncidentAiDailyAutonomousTokenLimit
    }
    if config.IncidentAiDailyFixTaskLimit.IsNull() && !plan.IncidentAiDailyFixTaskLimit.IsUnknown() {
        data.IncidentAiDailyFixTaskLimit = plan.IncidentAiDailyFixTaskLimit
    }
    if config.IncidentAiInvestigationTimeLimitInMinutes.IsNull() && !plan.IncidentAiInvestigationTimeLimitInMinutes.IsUnknown() {
        data.IncidentAiInvestigationTimeLimitInMinutes = plan.IncidentAiInvestigationTimeLimitInMinutes
    }
    if config.IncidentAiMaxConcurrentInvestigations.IsNull() && !plan.IncidentAiMaxConcurrentInvestigations.IsUnknown() {
        data.IncidentAiMaxConcurrentInvestigations = plan.IncidentAiMaxConcurrentInvestigations
    }
    if config.IncidentInvestigationDedupeWindowMinutes.IsNull() && !plan.IncidentInvestigationDedupeWindowMinutes.IsUnknown() {
        data.IncidentInvestigationDedupeWindowMinutes = plan.IncidentInvestigationDedupeWindowMinutes
    }
    if config.IncidentInvestigationMinimumSeverityId.IsNull() && !plan.IncidentInvestigationMinimumSeverityId.IsUnknown() {
        data.IncidentInvestigationMinimumSeverityId = plan.IncidentInvestigationMinimumSeverityId
    }
    if config.IncidentRetentionInDays.IsNull() && !plan.IncidentRetentionInDays.IsUnknown() {
        data.IncidentRetentionInDays = plan.IncidentRetentionInDays
    }
    if config.KeepIncidentsInPostmortemStatusIds.IsNull() && !plan.KeepIncidentsInPostmortemStatusIds.IsUnknown() {
        data.KeepIncidentsInPostmortemStatusIds = plan.KeepIncidentsInPostmortemStatusIds
    }
    if config.KeepIncidentsWithCompletedPostmortem.IsNull() && !plan.KeepIncidentsWithCompletedPostmortem.IsUnknown() {
        data.KeepIncidentsWithCompletedPostmortem = plan.KeepIncidentsWithCompletedPostmortem
    }
    if config.LimitAlertsToOneEpisode.IsNull() && !plan.LimitAlertsToOneEpisode.IsUnknown() {
        data.LimitAlertsToOneEpisode = plan.LimitAlertsToOneEpisode
    }
    if config.LimitIncidentsToOneEpisode.IsNull() && !plan.LimitIncidentsToOneEpisode.IsUnknown() {
        data.LimitIncidentsToOneEpisode = plan.LimitIncidentsToOneEpisode
    }
    if config.LimitOnCallSmsAndCalls.IsNull() && !plan.LimitOnCallSmsAndCalls.IsUnknown() {
        data.LimitOnCallSmsAndCalls = plan.LimitOnCallSmsAndCalls
    }
    if config.ManageSignInWithSso.IsNull() && !plan.ManageSignInWithSso.IsUnknown() {
        data.ManageSignInWithSso = plan.ManageSignInWithSso
    }
    if config.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsNull() && !plan.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsUnknown() {
        data.NotifyStatusPageSubscribersOfNewIncidentsByDefault = plan.NotifyStatusPageSubscribersOfNewIncidentsByDefault
    }
    if config.OnCallLimitExemptSeverityIds.IsNull() && !plan.OnCallLimitExemptSeverityIds.IsUnknown() {
        data.OnCallLimitExemptSeverityIds = plan.OnCallLimitExemptSeverityIds
    }
    if config.OnCallLimitMinutes.IsNull() && !plan.OnCallLimitMinutes.IsUnknown() {
        data.OnCallLimitMinutes = plan.OnCallLimitMinutes
    }
    if config.OnCallPhoneCallLimit.IsNull() && !plan.OnCallPhoneCallLimit.IsUnknown() {
        data.OnCallPhoneCallLimit = plan.OnCallPhoneCallLimit
    }
    if config.OnCallSmsLimit.IsNull() && !plan.OnCallSmsLimit.IsUnknown() {
        data.OnCallSmsLimit = plan.OnCallSmsLimit
    }
    if config.ProjectLogsDailyIngestionBudgetInGb.IsNull() && !plan.ProjectLogsDailyIngestionBudgetInGb.IsUnknown() {
        data.ProjectLogsDailyIngestionBudgetInGb = plan.ProjectLogsDailyIngestionBudgetInGb
    }
    if config.ProjectMetricsDailyIngestionBudgetInGb.IsNull() && !plan.ProjectMetricsDailyIngestionBudgetInGb.IsUnknown() {
        data.ProjectMetricsDailyIngestionBudgetInGb = plan.ProjectMetricsDailyIngestionBudgetInGb
    }
    if config.ProjectProfilesDailyIngestionBudgetInGb.IsNull() && !plan.ProjectProfilesDailyIngestionBudgetInGb.IsUnknown() {
        data.ProjectProfilesDailyIngestionBudgetInGb = plan.ProjectProfilesDailyIngestionBudgetInGb
    }
    if config.ProjectSecurityEventsDailyIngestionBudgetInGb.IsNull() && !plan.ProjectSecurityEventsDailyIngestionBudgetInGb.IsUnknown() {
        data.ProjectSecurityEventsDailyIngestionBudgetInGb = plan.ProjectSecurityEventsDailyIngestionBudgetInGb
    }
    if config.ProjectTracesDailyIngestionBudgetInGb.IsNull() && !plan.ProjectTracesDailyIngestionBudgetInGb.IsUnknown() {
        data.ProjectTracesDailyIngestionBudgetInGb = plan.ProjectTracesDailyIngestionBudgetInGb
    }
    if config.PublishTelemetryUsageMetrics.IsNull() && !plan.PublishTelemetryUsageMetrics.IsUnknown() {
        data.PublishTelemetryUsageMetrics = plan.PublishTelemetryUsageMetrics
    }
    if config.RequireApprovalForIncidentPublicNotes.IsNull() && !plan.RequireApprovalForIncidentPublicNotes.IsUnknown() {
        data.RequireApprovalForIncidentPublicNotes = plan.RequireApprovalForIncidentPublicNotes
    }
    if config.RequireApprovalForScheduledMaintenancePublicNotes.IsNull() && !plan.RequireApprovalForScheduledMaintenancePublicNotes.IsUnknown() {
        data.RequireApprovalForScheduledMaintenancePublicNotes = plan.RequireApprovalForScheduledMaintenancePublicNotes
    }
    if config.RequireIncomingRequestSecret.IsNull() && !plan.RequireIncomingRequestSecret.IsUnknown() {
        data.RequireIncomingRequestSecret = plan.RequireIncomingRequestSecret
    }
    if config.RequireOnCallPolicyWhenDeclaringIncident.IsNull() && !plan.RequireOnCallPolicyWhenDeclaringIncident.IsUnknown() {
        data.RequireOnCallPolicyWhenDeclaringIncident = plan.RequireOnCallPolicyWhenDeclaringIncident
    }
    if config.RequirePhoneMethodForOnCall.IsNull() && !plan.RequirePhoneMethodForOnCall.IsUnknown() {
        data.RequirePhoneMethodForOnCall = plan.RequirePhoneMethodForOnCall
    }
    if config.RequireSsoForLogin.IsNull() && !plan.RequireSsoForLogin.IsUnknown() {
        data.RequireSsoForLogin = plan.RequireSsoForLogin
    }
    if config.RequireSsoWithSsoProviderId.IsNull() && !plan.RequireSsoWithSsoProviderId.IsUnknown() {
        data.RequireSsoWithSsoProviderId = plan.RequireSsoWithSsoProviderId
    }
    if config.RequireTwoApprovalsForRiskierFixes.IsNull() && !plan.RequireTwoApprovalsForRiskierFixes.IsUnknown() {
        data.RequireTwoApprovalsForRiskierFixes = plan.RequireTwoApprovalsForRiskierFixes
    }
    if config.ResolveIncidentWhenAllLinkedAlertsResolved.IsNull() && !plan.ResolveIncidentWhenAllLinkedAlertsResolved.IsUnknown() {
        data.ResolveIncidentWhenAllLinkedAlertsResolved = plan.ResolveIncidentWhenAllLinkedAlertsResolved
    }
    if config.ResolveLinkedAlertsWhenIncidentResolved.IsNull() && !plan.ResolveLinkedAlertsWhenIncidentResolved.IsUnknown() {
        data.ResolveLinkedAlertsWhenIncidentResolved = plan.ResolveLinkedAlertsWhenIncidentResolved
    }
    if config.StartIncidentsDeclaredByHandAcknowledged.IsNull() && !plan.StartIncidentsDeclaredByHandAcknowledged.IsUnknown() {
        data.StartIncidentsDeclaredByHandAcknowledged = plan.StartIncidentsDeclaredByHandAcknowledged
    }
    if config.TelemetryRetentionConfig.IsNull() && !plan.TelemetryRetentionConfig.IsUnknown() {
        data.TelemetryRetentionConfig = plan.TelemetryRetentionConfig
    }
}

// writeWhatNoCreateTakes gives a record that was just created what its
// configuration sets and only an update writes: acknowledge_linked_alerts_when_incident_acknowledged, ai_context, ai_daily_autonomous_token_limit, ai_daily_fix_task_limit, ai_daily_spend_limit_in_usd, ai_daily_token_limit, ai_max_concurrent_investigations, ai_run_command_time_limit_in_minutes, ai_run_max_model_calls, ai_run_max_tokens, ai_run_max_tool_calls, ai_run_time_limit_in_minutes, alert_ai_daily_autonomous_token_limit, alert_ai_daily_fix_task_limit, alert_ai_investigation_time_limit_in_minutes, alert_ai_max_concurrent_investigations, alert_investigation_dedupe_window_minutes, alert_investigation_minimum_severity_id, alert_retention_in_days, auto_ai_recharge_by_balance_in_usd, auto_recharge_ai_when_current_balance_falls_in_usd, auto_recharge_sms_or_call_by_balance_in_usd, auto_recharge_sms_or_call_when_current_balance_falls_in_usd, call_message_template, call_voice, default_metric_cardinality_budget, default_metric_downsampling_retention_days, default_network_topology_layout, default_paging_ladder, default_table_columns, default_telemetry_retention_in_days, detect_voicemail_on_calls, disable_dashboard_recording, disable_on_call_notification_fallback, discovered_device_retention_in_days, do_not_add_global_probes_by_default_on_new_monitors, enable_ai, enable_auto_recharge_ai_balance, enable_auto_recharge_sms_or_call_balance, enable_call_notifications, enable_sms_notifications, enable_telegram_notifications, enable_whats_app_notifications, incident_ai_daily_autonomous_token_limit, incident_ai_daily_fix_task_limit, incident_ai_investigation_time_limit_in_minutes, incident_ai_max_concurrent_investigations, incident_investigation_dedupe_window_minutes, incident_investigation_minimum_severity_id, incident_retention_in_days, keep_incidents_in_postmortem_status_ids, keep_incidents_with_completed_postmortem, limit_alerts_to_one_episode, limit_incidents_to_one_episode, limit_on_call_sms_and_calls, manage_sign_in_with_sso, notify_status_page_subscribers_of_new_incidents_by_default, on_call_limit_exempt_severity_ids, on_call_limit_minutes, on_call_phone_call_limit, on_call_sms_limit, project_logs_daily_ingestion_budget_in_gb, project_metrics_daily_ingestion_budget_in_gb, project_profiles_daily_ingestion_budget_in_gb, project_security_events_daily_ingestion_budget_in_gb, project_traces_daily_ingestion_budget_in_gb, publish_telemetry_usage_metrics, require_approval_for_incident_public_notes, require_approval_for_scheduled_maintenance_public_notes, require_incoming_request_secret, require_on_call_policy_when_declaring_incident, require_phone_method_for_on_call, require_sso_for_login, require_sso_with_sso_provider_id, require_two_approvals_for_riskier_fixes, resolve_incident_when_all_linked_alerts_resolved, resolve_linked_alerts_when_incident_resolved, start_incidents_declared_by_hand_acknowledged, telemetry_retention_config.
// The Crossplane provider sends it with the reconcile after the create.
func (r *ProjectResource) writeWhatNoCreateTakes(ctx context.Context, data *ProjectResourceModel, config *ProjectResourceModel) error {
    requestDataMap := map[string]interface{}{}
    if !config.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsNull() && !data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsNull() && !data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsUnknown() {
        requestDataMap["acknowledgeLinkedAlertsWhenIncidentAcknowledged"] = data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.ValueBool()
    }
    if !config.AiContext.IsNull() && !data.AiContext.IsNull() && !data.AiContext.IsUnknown() {
        requestDataMap["aiContext"] = data.AiContext.ValueString()
    }
    if !config.AiDailyAutonomousTokenLimit.IsNull() && !data.AiDailyAutonomousTokenLimit.IsNull() && !data.AiDailyAutonomousTokenLimit.IsUnknown() {
        requestDataMap["aiDailyAutonomousTokenLimit"] = r.bigFloatToFloat64(data.AiDailyAutonomousTokenLimit.ValueBigFloat())
    }
    if !config.AiDailyFixTaskLimit.IsNull() && !data.AiDailyFixTaskLimit.IsNull() && !data.AiDailyFixTaskLimit.IsUnknown() {
        requestDataMap["aiDailyFixTaskLimit"] = r.bigFloatToFloat64(data.AiDailyFixTaskLimit.ValueBigFloat())
    }
    if !config.AiDailySpendLimitInUsd.IsNull() && !data.AiDailySpendLimitInUsd.IsNull() && !data.AiDailySpendLimitInUsd.IsUnknown() {
        requestDataMap["aiDailySpendLimitInUSD"] = r.bigFloatToFloat64(data.AiDailySpendLimitInUsd.ValueBigFloat())
    }
    if !config.AiDailyTokenLimit.IsNull() && !data.AiDailyTokenLimit.IsNull() && !data.AiDailyTokenLimit.IsUnknown() {
        requestDataMap["aiDailyTokenLimit"] = r.bigFloatToFloat64(data.AiDailyTokenLimit.ValueBigFloat())
    }
    if !config.AiMaxConcurrentInvestigations.IsNull() && !data.AiMaxConcurrentInvestigations.IsNull() && !data.AiMaxConcurrentInvestigations.IsUnknown() {
        requestDataMap["aiMaxConcurrentInvestigations"] = r.bigFloatToFloat64(data.AiMaxConcurrentInvestigations.ValueBigFloat())
    }
    if !config.AiRunCommandTimeLimitInMinutes.IsNull() && !data.AiRunCommandTimeLimitInMinutes.IsNull() && !data.AiRunCommandTimeLimitInMinutes.IsUnknown() {
        requestDataMap["aiRunCommandTimeLimitInMinutes"] = r.bigFloatToFloat64(data.AiRunCommandTimeLimitInMinutes.ValueBigFloat())
    }
    if !config.AiRunMaxModelCalls.IsNull() && !data.AiRunMaxModelCalls.IsNull() && !data.AiRunMaxModelCalls.IsUnknown() {
        requestDataMap["aiRunMaxModelCalls"] = r.bigFloatToFloat64(data.AiRunMaxModelCalls.ValueBigFloat())
    }
    if !config.AiRunMaxTokens.IsNull() && !data.AiRunMaxTokens.IsNull() && !data.AiRunMaxTokens.IsUnknown() {
        requestDataMap["aiRunMaxTokens"] = r.bigFloatToFloat64(data.AiRunMaxTokens.ValueBigFloat())
    }
    if !config.AiRunMaxToolCalls.IsNull() && !data.AiRunMaxToolCalls.IsNull() && !data.AiRunMaxToolCalls.IsUnknown() {
        requestDataMap["aiRunMaxToolCalls"] = r.bigFloatToFloat64(data.AiRunMaxToolCalls.ValueBigFloat())
    }
    if !config.AiRunTimeLimitInMinutes.IsNull() && !data.AiRunTimeLimitInMinutes.IsNull() && !data.AiRunTimeLimitInMinutes.IsUnknown() {
        requestDataMap["aiRunTimeLimitInMinutes"] = r.bigFloatToFloat64(data.AiRunTimeLimitInMinutes.ValueBigFloat())
    }
    if !config.AlertAiDailyAutonomousTokenLimit.IsNull() && !data.AlertAiDailyAutonomousTokenLimit.IsNull() && !data.AlertAiDailyAutonomousTokenLimit.IsUnknown() {
        requestDataMap["alertAiDailyAutonomousTokenLimit"] = r.bigFloatToFloat64(data.AlertAiDailyAutonomousTokenLimit.ValueBigFloat())
    }
    if !config.AlertAiDailyFixTaskLimit.IsNull() && !data.AlertAiDailyFixTaskLimit.IsNull() && !data.AlertAiDailyFixTaskLimit.IsUnknown() {
        requestDataMap["alertAiDailyFixTaskLimit"] = r.bigFloatToFloat64(data.AlertAiDailyFixTaskLimit.ValueBigFloat())
    }
    if !config.AlertAiInvestigationTimeLimitInMinutes.IsNull() && !data.AlertAiInvestigationTimeLimitInMinutes.IsNull() && !data.AlertAiInvestigationTimeLimitInMinutes.IsUnknown() {
        requestDataMap["alertAiInvestigationTimeLimitInMinutes"] = r.bigFloatToFloat64(data.AlertAiInvestigationTimeLimitInMinutes.ValueBigFloat())
    }
    if !config.AlertAiMaxConcurrentInvestigations.IsNull() && !data.AlertAiMaxConcurrentInvestigations.IsNull() && !data.AlertAiMaxConcurrentInvestigations.IsUnknown() {
        requestDataMap["alertAiMaxConcurrentInvestigations"] = r.bigFloatToFloat64(data.AlertAiMaxConcurrentInvestigations.ValueBigFloat())
    }
    if !config.AlertInvestigationDedupeWindowMinutes.IsNull() && !data.AlertInvestigationDedupeWindowMinutes.IsNull() && !data.AlertInvestigationDedupeWindowMinutes.IsUnknown() {
        requestDataMap["alertInvestigationDedupeWindowMinutes"] = r.bigFloatToFloat64(data.AlertInvestigationDedupeWindowMinutes.ValueBigFloat())
    }
    if !config.AlertInvestigationMinimumSeverityId.IsNull() && !data.AlertInvestigationMinimumSeverityId.IsNull() && !data.AlertInvestigationMinimumSeverityId.IsUnknown() {
        requestDataMap["alertInvestigationMinimumSeverityId"] = data.AlertInvestigationMinimumSeverityId.ValueString()
    }
    if !config.AlertRetentionInDays.IsNull() && !data.AlertRetentionInDays.IsNull() && !data.AlertRetentionInDays.IsUnknown() {
        requestDataMap["alertRetentionInDays"] = r.bigFloatToFloat64(data.AlertRetentionInDays.ValueBigFloat())
    }
    if !config.AutoAiRechargeByBalanceInUsd.IsNull() && !data.AutoAiRechargeByBalanceInUsd.IsNull() && !data.AutoAiRechargeByBalanceInUsd.IsUnknown() {
        requestDataMap["autoAiRechargeByBalanceInUSD"] = r.bigFloatToFloat64(data.AutoAiRechargeByBalanceInUsd.ValueBigFloat())
    }
    if !config.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsNull() && !data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsNull() && !data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsUnknown() {
        requestDataMap["autoRechargeAiWhenCurrentBalanceFallsInUSD"] = r.bigFloatToFloat64(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.ValueBigFloat())
    }
    if !config.AutoRechargeSmsOrCallByBalanceInUsd.IsNull() && !data.AutoRechargeSmsOrCallByBalanceInUsd.IsNull() && !data.AutoRechargeSmsOrCallByBalanceInUsd.IsUnknown() {
        requestDataMap["autoRechargeSmsOrCallByBalanceInUSD"] = r.bigFloatToFloat64(data.AutoRechargeSmsOrCallByBalanceInUsd.ValueBigFloat())
    }
    if !config.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsNull() && !data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsNull() && !data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsUnknown() {
        requestDataMap["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"] = r.bigFloatToFloat64(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.ValueBigFloat())
    }
    if !config.CallMessageTemplate.IsNull() && !data.CallMessageTemplate.IsNull() && !data.CallMessageTemplate.IsUnknown() {
        requestDataMap["callMessageTemplate"] = data.CallMessageTemplate.ValueString()
    }
    if !config.CallVoice.IsNull() && !data.CallVoice.IsNull() && !data.CallVoice.IsUnknown() {
        requestDataMap["callVoice"] = data.CallVoice.ValueString()
    }
    if !config.DefaultMetricCardinalityBudget.IsNull() && !data.DefaultMetricCardinalityBudget.IsNull() && !data.DefaultMetricCardinalityBudget.IsUnknown() {
        requestDataMap["defaultMetricCardinalityBudget"] = r.bigFloatToFloat64(data.DefaultMetricCardinalityBudget.ValueBigFloat())
    }
    if !config.DefaultMetricDownsamplingRetentionDays.IsNull() && !data.DefaultMetricDownsamplingRetentionDays.IsNull() && !data.DefaultMetricDownsamplingRetentionDays.IsUnknown() {
        var defaultmetricdownsamplingretentiondaysData interface{}
        if err := json.Unmarshal([]byte(data.DefaultMetricDownsamplingRetentionDays.ValueString()), &defaultmetricdownsamplingretentiondaysData); err == nil {
            requestDataMap["defaultMetricDownsamplingRetentionDays"] = defaultmetricdownsamplingretentiondaysData
        } else {
            requestDataMap["defaultMetricDownsamplingRetentionDays"] = data.DefaultMetricDownsamplingRetentionDays.ValueString()
        }
    }
    if !config.DefaultNetworkTopologyLayout.IsNull() && !data.DefaultNetworkTopologyLayout.IsNull() && !data.DefaultNetworkTopologyLayout.IsUnknown() {
        requestDataMap["defaultNetworkTopologyLayout"] = data.DefaultNetworkTopologyLayout.ValueString()
    }
    if !config.DefaultPagingLadder.IsNull() && !data.DefaultPagingLadder.IsNull() && !data.DefaultPagingLadder.IsUnknown() {
        var defaultpagingladderData interface{}
        if err := json.Unmarshal([]byte(data.DefaultPagingLadder.ValueString()), &defaultpagingladderData); err == nil {
            requestDataMap["defaultPagingLadder"] = defaultpagingladderData
        } else {
            requestDataMap["defaultPagingLadder"] = data.DefaultPagingLadder.ValueString()
        }
    }
    if !config.DefaultTableColumns.IsNull() && !data.DefaultTableColumns.IsNull() && !data.DefaultTableColumns.IsUnknown() {
        var defaulttablecolumnsData interface{}
        if err := json.Unmarshal([]byte(data.DefaultTableColumns.ValueString()), &defaulttablecolumnsData); err == nil {
            requestDataMap["defaultTableColumns"] = defaulttablecolumnsData
        } else {
            requestDataMap["defaultTableColumns"] = data.DefaultTableColumns.ValueString()
        }
    }
    if !config.DefaultTelemetryRetentionInDays.IsNull() && !data.DefaultTelemetryRetentionInDays.IsNull() && !data.DefaultTelemetryRetentionInDays.IsUnknown() {
        requestDataMap["defaultTelemetryRetentionInDays"] = r.bigFloatToFloat64(data.DefaultTelemetryRetentionInDays.ValueBigFloat())
    }
    if !config.DetectVoicemailOnCalls.IsNull() && !data.DetectVoicemailOnCalls.IsNull() && !data.DetectVoicemailOnCalls.IsUnknown() {
        requestDataMap["detectVoicemailOnCalls"] = data.DetectVoicemailOnCalls.ValueBool()
    }
    if !config.DisableDashboardRecording.IsNull() && !data.DisableDashboardRecording.IsNull() && !data.DisableDashboardRecording.IsUnknown() {
        requestDataMap["disableDashboardRecording"] = data.DisableDashboardRecording.ValueBool()
    }
    if !config.DisableOnCallNotificationFallback.IsNull() && !data.DisableOnCallNotificationFallback.IsNull() && !data.DisableOnCallNotificationFallback.IsUnknown() {
        requestDataMap["disableOnCallNotificationFallback"] = data.DisableOnCallNotificationFallback.ValueBool()
    }
    if !config.DiscoveredDeviceRetentionInDays.IsNull() && !data.DiscoveredDeviceRetentionInDays.IsNull() && !data.DiscoveredDeviceRetentionInDays.IsUnknown() {
        requestDataMap["discoveredDeviceRetentionInDays"] = r.bigFloatToFloat64(data.DiscoveredDeviceRetentionInDays.ValueBigFloat())
    }
    if !config.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsNull() && !data.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsNull() && !data.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsUnknown() {
        requestDataMap["doNotAddGlobalProbesByDefaultOnNewMonitors"] = data.DoNotAddGlobalProbesByDefaultOnNewMonitors.ValueBool()
    }
    if !config.EnableAi.IsNull() && !data.EnableAi.IsNull() && !data.EnableAi.IsUnknown() {
        requestDataMap["enableAi"] = data.EnableAi.ValueBool()
    }
    if !config.EnableAutoRechargeAiBalance.IsNull() && !data.EnableAutoRechargeAiBalance.IsNull() && !data.EnableAutoRechargeAiBalance.IsUnknown() {
        requestDataMap["enableAutoRechargeAiBalance"] = data.EnableAutoRechargeAiBalance.ValueBool()
    }
    if !config.EnableAutoRechargeSmsOrCallBalance.IsNull() && !data.EnableAutoRechargeSmsOrCallBalance.IsNull() && !data.EnableAutoRechargeSmsOrCallBalance.IsUnknown() {
        requestDataMap["enableAutoRechargeSmsOrCallBalance"] = data.EnableAutoRechargeSmsOrCallBalance.ValueBool()
    }
    if !config.EnableCallNotifications.IsNull() && !data.EnableCallNotifications.IsNull() && !data.EnableCallNotifications.IsUnknown() {
        requestDataMap["enableCallNotifications"] = data.EnableCallNotifications.ValueBool()
    }
    if !config.EnableSmsNotifications.IsNull() && !data.EnableSmsNotifications.IsNull() && !data.EnableSmsNotifications.IsUnknown() {
        requestDataMap["enableSmsNotifications"] = data.EnableSmsNotifications.ValueBool()
    }
    if !config.EnableTelegramNotifications.IsNull() && !data.EnableTelegramNotifications.IsNull() && !data.EnableTelegramNotifications.IsUnknown() {
        requestDataMap["enableTelegramNotifications"] = data.EnableTelegramNotifications.ValueBool()
    }
    if !config.EnableWhatsAppNotifications.IsNull() && !data.EnableWhatsAppNotifications.IsNull() && !data.EnableWhatsAppNotifications.IsUnknown() {
        requestDataMap["enableWhatsAppNotifications"] = data.EnableWhatsAppNotifications.ValueBool()
    }
    if !config.IncidentAiDailyAutonomousTokenLimit.IsNull() && !data.IncidentAiDailyAutonomousTokenLimit.IsNull() && !data.IncidentAiDailyAutonomousTokenLimit.IsUnknown() {
        requestDataMap["incidentAiDailyAutonomousTokenLimit"] = r.bigFloatToFloat64(data.IncidentAiDailyAutonomousTokenLimit.ValueBigFloat())
    }
    if !config.IncidentAiDailyFixTaskLimit.IsNull() && !data.IncidentAiDailyFixTaskLimit.IsNull() && !data.IncidentAiDailyFixTaskLimit.IsUnknown() {
        requestDataMap["incidentAiDailyFixTaskLimit"] = r.bigFloatToFloat64(data.IncidentAiDailyFixTaskLimit.ValueBigFloat())
    }
    if !config.IncidentAiInvestigationTimeLimitInMinutes.IsNull() && !data.IncidentAiInvestigationTimeLimitInMinutes.IsNull() && !data.IncidentAiInvestigationTimeLimitInMinutes.IsUnknown() {
        requestDataMap["incidentAiInvestigationTimeLimitInMinutes"] = r.bigFloatToFloat64(data.IncidentAiInvestigationTimeLimitInMinutes.ValueBigFloat())
    }
    if !config.IncidentAiMaxConcurrentInvestigations.IsNull() && !data.IncidentAiMaxConcurrentInvestigations.IsNull() && !data.IncidentAiMaxConcurrentInvestigations.IsUnknown() {
        requestDataMap["incidentAiMaxConcurrentInvestigations"] = r.bigFloatToFloat64(data.IncidentAiMaxConcurrentInvestigations.ValueBigFloat())
    }
    if !config.IncidentInvestigationDedupeWindowMinutes.IsNull() && !data.IncidentInvestigationDedupeWindowMinutes.IsNull() && !data.IncidentInvestigationDedupeWindowMinutes.IsUnknown() {
        requestDataMap["incidentInvestigationDedupeWindowMinutes"] = r.bigFloatToFloat64(data.IncidentInvestigationDedupeWindowMinutes.ValueBigFloat())
    }
    if !config.IncidentInvestigationMinimumSeverityId.IsNull() && !data.IncidentInvestigationMinimumSeverityId.IsNull() && !data.IncidentInvestigationMinimumSeverityId.IsUnknown() {
        requestDataMap["incidentInvestigationMinimumSeverityId"] = data.IncidentInvestigationMinimumSeverityId.ValueString()
    }
    if !config.IncidentRetentionInDays.IsNull() && !data.IncidentRetentionInDays.IsNull() && !data.IncidentRetentionInDays.IsUnknown() {
        requestDataMap["incidentRetentionInDays"] = r.bigFloatToFloat64(data.IncidentRetentionInDays.ValueBigFloat())
    }
    if !config.KeepIncidentsInPostmortemStatusIds.IsNull() && !data.KeepIncidentsInPostmortemStatusIds.IsNull() && !data.KeepIncidentsInPostmortemStatusIds.IsUnknown() {
        var keepincidentsinpostmortemstatusidsData interface{}
        if err := json.Unmarshal([]byte(data.KeepIncidentsInPostmortemStatusIds.ValueString()), &keepincidentsinpostmortemstatusidsData); err == nil {
            requestDataMap["keepIncidentsInPostmortemStatusIds"] = keepincidentsinpostmortemstatusidsData
        } else {
            requestDataMap["keepIncidentsInPostmortemStatusIds"] = data.KeepIncidentsInPostmortemStatusIds.ValueString()
        }
    }
    if !config.KeepIncidentsWithCompletedPostmortem.IsNull() && !data.KeepIncidentsWithCompletedPostmortem.IsNull() && !data.KeepIncidentsWithCompletedPostmortem.IsUnknown() {
        requestDataMap["keepIncidentsWithCompletedPostmortem"] = data.KeepIncidentsWithCompletedPostmortem.ValueBool()
    }
    if !config.LimitAlertsToOneEpisode.IsNull() && !data.LimitAlertsToOneEpisode.IsNull() && !data.LimitAlertsToOneEpisode.IsUnknown() {
        requestDataMap["limitAlertsToOneEpisode"] = data.LimitAlertsToOneEpisode.ValueBool()
    }
    if !config.LimitIncidentsToOneEpisode.IsNull() && !data.LimitIncidentsToOneEpisode.IsNull() && !data.LimitIncidentsToOneEpisode.IsUnknown() {
        requestDataMap["limitIncidentsToOneEpisode"] = data.LimitIncidentsToOneEpisode.ValueBool()
    }
    if !config.LimitOnCallSmsAndCalls.IsNull() && !data.LimitOnCallSmsAndCalls.IsNull() && !data.LimitOnCallSmsAndCalls.IsUnknown() {
        requestDataMap["limitOnCallSmsAndCalls"] = data.LimitOnCallSmsAndCalls.ValueBool()
    }
    if !config.ManageSignInWithSso.IsNull() && !data.ManageSignInWithSso.IsNull() && !data.ManageSignInWithSso.IsUnknown() {
        requestDataMap["manageSignInWithSso"] = data.ManageSignInWithSso.ValueBool()
    }
    if !config.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsNull() && !data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsNull() && !data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsUnknown() {
        requestDataMap["notifyStatusPageSubscribersOfNewIncidentsByDefault"] = data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.ValueBool()
    }
    if !config.OnCallLimitExemptSeverityIds.IsNull() && !data.OnCallLimitExemptSeverityIds.IsNull() && !data.OnCallLimitExemptSeverityIds.IsUnknown() {
        var oncalllimitexemptseverityidsData interface{}
        if err := json.Unmarshal([]byte(data.OnCallLimitExemptSeverityIds.ValueString()), &oncalllimitexemptseverityidsData); err == nil {
            requestDataMap["onCallLimitExemptSeverityIds"] = oncalllimitexemptseverityidsData
        } else {
            requestDataMap["onCallLimitExemptSeverityIds"] = data.OnCallLimitExemptSeverityIds.ValueString()
        }
    }
    if !config.OnCallLimitMinutes.IsNull() && !data.OnCallLimitMinutes.IsNull() && !data.OnCallLimitMinutes.IsUnknown() {
        requestDataMap["onCallLimitMinutes"] = r.bigFloatToFloat64(data.OnCallLimitMinutes.ValueBigFloat())
    }
    if !config.OnCallPhoneCallLimit.IsNull() && !data.OnCallPhoneCallLimit.IsNull() && !data.OnCallPhoneCallLimit.IsUnknown() {
        requestDataMap["onCallPhoneCallLimit"] = r.bigFloatToFloat64(data.OnCallPhoneCallLimit.ValueBigFloat())
    }
    if !config.OnCallSmsLimit.IsNull() && !data.OnCallSmsLimit.IsNull() && !data.OnCallSmsLimit.IsUnknown() {
        requestDataMap["onCallSmsLimit"] = r.bigFloatToFloat64(data.OnCallSmsLimit.ValueBigFloat())
    }
    if !config.ProjectLogsDailyIngestionBudgetInGb.IsNull() && !data.ProjectLogsDailyIngestionBudgetInGb.IsNull() && !data.ProjectLogsDailyIngestionBudgetInGb.IsUnknown() {
        requestDataMap["projectLogsDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectLogsDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !config.ProjectMetricsDailyIngestionBudgetInGb.IsNull() && !data.ProjectMetricsDailyIngestionBudgetInGb.IsNull() && !data.ProjectMetricsDailyIngestionBudgetInGb.IsUnknown() {
        requestDataMap["projectMetricsDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectMetricsDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !config.ProjectProfilesDailyIngestionBudgetInGb.IsNull() && !data.ProjectProfilesDailyIngestionBudgetInGb.IsNull() && !data.ProjectProfilesDailyIngestionBudgetInGb.IsUnknown() {
        requestDataMap["projectProfilesDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectProfilesDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !config.ProjectSecurityEventsDailyIngestionBudgetInGb.IsNull() && !data.ProjectSecurityEventsDailyIngestionBudgetInGb.IsNull() && !data.ProjectSecurityEventsDailyIngestionBudgetInGb.IsUnknown() {
        requestDataMap["projectSecurityEventsDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectSecurityEventsDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !config.ProjectTracesDailyIngestionBudgetInGb.IsNull() && !data.ProjectTracesDailyIngestionBudgetInGb.IsNull() && !data.ProjectTracesDailyIngestionBudgetInGb.IsUnknown() {
        requestDataMap["projectTracesDailyIngestionBudgetInGB"] = r.bigFloatToFloat64(data.ProjectTracesDailyIngestionBudgetInGb.ValueBigFloat())
    }
    if !config.PublishTelemetryUsageMetrics.IsNull() && !data.PublishTelemetryUsageMetrics.IsNull() && !data.PublishTelemetryUsageMetrics.IsUnknown() {
        requestDataMap["publishTelemetryUsageMetrics"] = data.PublishTelemetryUsageMetrics.ValueBool()
    }
    if !config.RequireApprovalForIncidentPublicNotes.IsNull() && !data.RequireApprovalForIncidentPublicNotes.IsNull() && !data.RequireApprovalForIncidentPublicNotes.IsUnknown() {
        requestDataMap["requireApprovalForIncidentPublicNotes"] = data.RequireApprovalForIncidentPublicNotes.ValueBool()
    }
    if !config.RequireApprovalForScheduledMaintenancePublicNotes.IsNull() && !data.RequireApprovalForScheduledMaintenancePublicNotes.IsNull() && !data.RequireApprovalForScheduledMaintenancePublicNotes.IsUnknown() {
        requestDataMap["requireApprovalForScheduledMaintenancePublicNotes"] = data.RequireApprovalForScheduledMaintenancePublicNotes.ValueBool()
    }
    if !config.RequireIncomingRequestSecret.IsNull() && !data.RequireIncomingRequestSecret.IsNull() && !data.RequireIncomingRequestSecret.IsUnknown() {
        requestDataMap["requireIncomingRequestSecret"] = data.RequireIncomingRequestSecret.ValueBool()
    }
    if !config.RequireOnCallPolicyWhenDeclaringIncident.IsNull() && !data.RequireOnCallPolicyWhenDeclaringIncident.IsNull() && !data.RequireOnCallPolicyWhenDeclaringIncident.IsUnknown() {
        requestDataMap["requireOnCallPolicyWhenDeclaringIncident"] = data.RequireOnCallPolicyWhenDeclaringIncident.ValueBool()
    }
    if !config.RequirePhoneMethodForOnCall.IsNull() && !data.RequirePhoneMethodForOnCall.IsNull() && !data.RequirePhoneMethodForOnCall.IsUnknown() {
        requestDataMap["requirePhoneMethodForOnCall"] = data.RequirePhoneMethodForOnCall.ValueBool()
    }
    if !config.RequireSsoForLogin.IsNull() && !data.RequireSsoForLogin.IsNull() && !data.RequireSsoForLogin.IsUnknown() {
        requestDataMap["requireSsoForLogin"] = data.RequireSsoForLogin.ValueBool()
    }
    if !config.RequireSsoWithSsoProviderId.IsNull() && !data.RequireSsoWithSsoProviderId.IsNull() && !data.RequireSsoWithSsoProviderId.IsUnknown() {
        requestDataMap["requireSsoWithSsoProviderId"] = data.RequireSsoWithSsoProviderId.ValueString()
    }
    if !config.RequireTwoApprovalsForRiskierFixes.IsNull() && !data.RequireTwoApprovalsForRiskierFixes.IsNull() && !data.RequireTwoApprovalsForRiskierFixes.IsUnknown() {
        requestDataMap["requireTwoApprovalsForRiskierFixes"] = data.RequireTwoApprovalsForRiskierFixes.ValueBool()
    }
    if !config.ResolveIncidentWhenAllLinkedAlertsResolved.IsNull() && !data.ResolveIncidentWhenAllLinkedAlertsResolved.IsNull() && !data.ResolveIncidentWhenAllLinkedAlertsResolved.IsUnknown() {
        requestDataMap["resolveIncidentWhenAllLinkedAlertsResolved"] = data.ResolveIncidentWhenAllLinkedAlertsResolved.ValueBool()
    }
    if !config.ResolveLinkedAlertsWhenIncidentResolved.IsNull() && !data.ResolveLinkedAlertsWhenIncidentResolved.IsNull() && !data.ResolveLinkedAlertsWhenIncidentResolved.IsUnknown() {
        requestDataMap["resolveLinkedAlertsWhenIncidentResolved"] = data.ResolveLinkedAlertsWhenIncidentResolved.ValueBool()
    }
    if !config.StartIncidentsDeclaredByHandAcknowledged.IsNull() && !data.StartIncidentsDeclaredByHandAcknowledged.IsNull() && !data.StartIncidentsDeclaredByHandAcknowledged.IsUnknown() {
        requestDataMap["startIncidentsDeclaredByHandAcknowledged"] = data.StartIncidentsDeclaredByHandAcknowledged.ValueBool()
    }
    if !config.TelemetryRetentionConfig.IsNull() && !data.TelemetryRetentionConfig.IsNull() && !data.TelemetryRetentionConfig.IsUnknown() {
        var telemetryretentionconfigData interface{}
        if err := json.Unmarshal([]byte(data.TelemetryRetentionConfig.ValueString()), &telemetryretentionconfigData); err == nil {
            requestDataMap["telemetryRetentionConfig"] = telemetryretentionconfigData
        } else {
            requestDataMap["telemetryRetentionConfig"] = data.TelemetryRetentionConfig.ValueString()
        }
    }
    if len(requestDataMap) == 0 || IsUnderCrossplane() {
        return nil
    }

    httpResp, err := r.client.Put(ctx, "/project/" + data.Id.ValueString() + "", map[string]interface{}{"data": requestDataMap})
    if err != nil {
        return err
    }
    var answer map[string]interface{}
    return r.client.ParseResponse(httpResp, &answer)
}

// Helper method to convert Terraform map to Go interface{}
func (r *ProjectResource) convertTerraformMapToInterface(terraformMap types.Map) interface{} {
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
func (r *ProjectResource) convertTerraformListToInterface(terraformList types.List) interface{} {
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
func (r *ProjectResource) convertTerraformSetToInterface(terraformSet types.Set) interface{} {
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
func (r *ProjectResource) parseJSONField(terraformString basetypes.StringValuable) interface{} {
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
func (r *ProjectResource) normalizeURLWrappers(value interface{}) interface{} {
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

func (r *ProjectResource) normalizeURLString(value string) string {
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
func (r *ProjectResource) bigFloatToFloat64(bf *big.Float) interface{} {
    if bf == nil {
        return nil
    }
    f, _ := bf.Float64()
    return f
}

// Helper method to check if a type string is a valid OneUptime ObjectType.
// The registry itself lives in objecttypes.go, shared across the package.
func (r *ProjectResource) isValidOneUptimeObjectType(typeStr string) bool {
    return ValidOneUptimeObjectTypes[typeStr]
}
