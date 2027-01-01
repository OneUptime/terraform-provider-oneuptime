package shard27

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
var _ datasource.DataSource = &ProjectDataSource{}

func NewProjectDataSource() datasource.DataSource {
    return &ProjectDataSource{}
}

// ProjectDataSource defines the data source implementation.
type ProjectDataSource struct {
    client *Client
}

// ProjectDataSourceModel describes the data source data model.
type ProjectDataSourceModel struct {
    Id types.String `tfsdk:"id"`
    AcknowledgeLinkedAlertsWhenIncidentAcknowledged types.Bool `tfsdk:"acknowledge_linked_alerts_when_incident_acknowledged"`
    AiContext types.String `tfsdk:"ai_context"`
    AiCurrentBalanceInUsdCents types.Number `tfsdk:"ai_current_balance_in_usd_cents"`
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
    AlertEpisodeNumberPrefix types.String `tfsdk:"alert_episode_number_prefix"`
    AlertEpisodeNumbersStartAt types.Number `tfsdk:"alert_episode_numbers_start_at"`
    AlertInvestigationDedupeWindowMinutes types.Number `tfsdk:"alert_investigation_dedupe_window_minutes"`
    AlertInvestigationMinimumSeverityId types.String `tfsdk:"alert_investigation_minimum_severity_id"`
    AlertNumberPrefix types.String `tfsdk:"alert_number_prefix"`
    AlertNumbersStartAt types.Number `tfsdk:"alert_numbers_start_at"`
    AlertRetentionInDays types.Number `tfsdk:"alert_retention_in_days"`
    AuditLogsRetentionInDays types.Number `tfsdk:"audit_logs_retention_in_days"`
    AutoAiRechargeByBalanceInUsd types.Number `tfsdk:"auto_ai_recharge_by_balance_in_usd"`
    AutoArchiveNonActionableExceptions types.Bool `tfsdk:"auto_archive_non_actionable_exceptions"`
    AutoRechargeAiWhenCurrentBalanceFallsInUsd types.Number `tfsdk:"auto_recharge_ai_when_current_balance_falls_in_usd"`
    AutoRechargeSmsOrCallByBalanceInUsd types.Number `tfsdk:"auto_recharge_sms_or_call_by_balance_in_usd"`
    AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd types.Number `tfsdk:"auto_recharge_sms_or_call_when_current_balance_falls_in_usd"`
    BillingMarketplace types.String `tfsdk:"billing_marketplace"`
    BusinessDetails types.String `tfsdk:"business_details"`
    BusinessDetailsCountry types.String `tfsdk:"business_details_country"`
    CallMessageTemplate types.String `tfsdk:"call_message_template"`
    CallVoice types.String `tfsdk:"call_voice"`
    CreatedAt types.String `tfsdk:"created_at"`
    CreatedByActorId types.String `tfsdk:"created_by_actor_id"`
    CreatedByActorType types.String `tfsdk:"created_by_actor_type"`
    CreatedByUserId types.String `tfsdk:"created_by_user_id"`
    DataResidency types.String `tfsdk:"data_residency"`
    DefaultMetricCardinalityBudget types.Number `tfsdk:"default_metric_cardinality_budget"`
    DefaultMetricDownsamplingRetentionDays types.String `tfsdk:"default_metric_downsampling_retention_days"`
    DefaultNetworkTopologyLayout types.String `tfsdk:"default_network_topology_layout"`
    DefaultPagingLadder types.String `tfsdk:"default_paging_ladder"`
    DefaultTableColumns types.String `tfsdk:"default_table_columns"`
    DefaultTelemetryRetentionInDays types.Number `tfsdk:"default_telemetry_retention_in_days"`
    DetectVoicemailOnCalls types.Bool `tfsdk:"detect_voicemail_on_calls"`
    DisableDashboardRecording types.Bool `tfsdk:"disable_dashboard_recording"`
    DisableOnCallNotificationFallback types.Bool `tfsdk:"disable_on_call_notification_fallback"`
    DiscoveredDeviceRetentionInDays types.Number `tfsdk:"discovered_device_retention_in_days"`
    DoNotAddGlobalProbesByDefaultOnNewMonitors types.Bool `tfsdk:"do_not_add_global_probes_by_default_on_new_monitors"`
    EnableAi types.Bool `tfsdk:"enable_ai"`
    EnableAiInsights types.Bool `tfsdk:"enable_ai_insights"`
    EnableAuditLogs types.Bool `tfsdk:"enable_audit_logs"`
    EnableAutoRechargeAiBalance types.Bool `tfsdk:"enable_auto_recharge_ai_balance"`
    EnableAutoRechargeSmsOrCallBalance types.Bool `tfsdk:"enable_auto_recharge_sms_or_call_balance"`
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
    EnableCallNotifications types.Bool `tfsdk:"enable_call_notifications"`
    EnableExceptionInsights types.Bool `tfsdk:"enable_exception_insights"`
    EnableInsightFixTasks types.Bool `tfsdk:"enable_insight_fix_tasks"`
    EnableLogInsights types.Bool `tfsdk:"enable_log_insights"`
    EnableMetricInsights types.Bool `tfsdk:"enable_metric_insights"`
    EnableProfileInsights types.Bool `tfsdk:"enable_profile_insights"`
    EnableSecurityCaseAiRespondsFirst types.Bool `tfsdk:"enable_security_case_ai_responds_first"`
    EnableSecurityRiskCases types.Bool `tfsdk:"enable_security_risk_cases"`
    EnableSmsNotifications types.Bool `tfsdk:"enable_sms_notifications"`
    EnableTelegramNotifications types.Bool `tfsdk:"enable_telegram_notifications"`
    EnableTraceInsights types.Bool `tfsdk:"enable_trace_insights"`
    EnableWhatsAppNotifications types.Bool `tfsdk:"enable_whats_app_notifications"`
    FinanceAccountingEmail types.String `tfsdk:"finance_accounting_email"`
    GitHubAppInstallationId types.String `tfsdk:"git_hub_app_installation_id"`
    Goals types.String `tfsdk:"goals"`
    IncidentAiDailyAutonomousTokenLimit types.Number `tfsdk:"incident_ai_daily_autonomous_token_limit"`
    IncidentAiDailyFixTaskLimit types.Number `tfsdk:"incident_ai_daily_fix_task_limit"`
    IncidentAiInvestigationTimeLimitInMinutes types.Number `tfsdk:"incident_ai_investigation_time_limit_in_minutes"`
    IncidentAiMaxConcurrentInvestigations types.Number `tfsdk:"incident_ai_max_concurrent_investigations"`
    IncidentEpisodeNumberPrefix types.String `tfsdk:"incident_episode_number_prefix"`
    IncidentEpisodeNumbersStartAt types.Number `tfsdk:"incident_episode_numbers_start_at"`
    IncidentInvestigationDedupeWindowMinutes types.Number `tfsdk:"incident_investigation_dedupe_window_minutes"`
    IncidentInvestigationMinimumSeverityId types.String `tfsdk:"incident_investigation_minimum_severity_id"`
    IncidentNumberPrefix types.String `tfsdk:"incident_number_prefix"`
    IncidentNumbersStartAt types.Number `tfsdk:"incident_numbers_start_at"`
    IncidentRetentionInDays types.Number `tfsdk:"incident_retention_in_days"`
    IsFeatureFlagMonitorGroupsEnabled types.Bool `tfsdk:"is_feature_flag_monitor_groups_enabled"`
    IsSessionReplayAllowed types.Bool `tfsdk:"is_session_replay_allowed"`
    KeepIncidentsInPostmortemStatusIds types.String `tfsdk:"keep_incidents_in_postmortem_status_ids"`
    KeepIncidentsWithCompletedPostmortem types.Bool `tfsdk:"keep_incidents_with_completed_postmortem"`
    LastModifiedAt types.String `tfsdk:"last_modified_at"`
    LastModifiedByActorId types.String `tfsdk:"last_modified_by_actor_id"`
    LastModifiedByActorType types.String `tfsdk:"last_modified_by_actor_type"`
    LastModifiedByUserId types.String `tfsdk:"last_modified_by_user_id"`
    LetCustomerSupportAccessProject types.Bool `tfsdk:"let_customer_support_access_project"`
    LimitAlertsToOneEpisode types.Bool `tfsdk:"limit_alerts_to_one_episode"`
    LimitIncidentsToOneEpisode types.Bool `tfsdk:"limit_incidents_to_one_episode"`
    LimitOnCallSmsAndCalls types.Bool `tfsdk:"limit_on_call_sms_and_calls"`
    LogsDailyIngestionBudgetInGb types.Number `tfsdk:"logs_daily_ingestion_budget_in_gb"`
    LogsIngestionRateLimitInMbPerSecond types.Number `tfsdk:"logs_ingestion_rate_limit_in_mb_per_second"`
    ManageSignInWithSso types.Bool `tfsdk:"manage_sign_in_with_sso"`
    MarkSecurityCaseContainedWhenVerified types.Bool `tfsdk:"mark_security_case_contained_when_verified"`
    MaxTelemetryRetentionInDays types.Number `tfsdk:"max_telemetry_retention_in_days"`
    MetricsDailyIngestionBudgetInGb types.Number `tfsdk:"metrics_daily_ingestion_budget_in_gb"`
    MetricsIngestionRateLimitInMbPerSecond types.Number `tfsdk:"metrics_ingestion_rate_limit_in_mb_per_second"`
    Name types.String `tfsdk:"name"`
    NotifyStatusPageSubscribersOfNewIncidentsByDefault types.Bool `tfsdk:"notify_status_page_subscribers_of_new_incidents_by_default"`
    OnCallLimitExemptSeverityIds types.String `tfsdk:"on_call_limit_exempt_severity_ids"`
    OnCallLimitMinutes types.Number `tfsdk:"on_call_limit_minutes"`
    OnCallPhoneCallLimit types.Number `tfsdk:"on_call_phone_call_limit"`
    OnCallSmsLimit types.Number `tfsdk:"on_call_sms_limit"`
    PaymentProviderCustomerId types.String `tfsdk:"payment_provider_customer_id"`
    PaymentProviderMeteredSubscriptionId types.String `tfsdk:"payment_provider_metered_subscription_id"`
    PaymentProviderMeteredSubscriptionStatus types.String `tfsdk:"payment_provider_metered_subscription_status"`
    PaymentProviderPlanId types.String `tfsdk:"payment_provider_plan_id"`
    PaymentProviderPromoCode types.String `tfsdk:"payment_provider_promo_code"`
    PaymentProviderSubscriptionId types.String `tfsdk:"payment_provider_subscription_id"`
    PaymentProviderSubscriptionSeats types.Number `tfsdk:"payment_provider_subscription_seats"`
    PaymentProviderSubscriptionStatus types.String `tfsdk:"payment_provider_subscription_status"`
    PlanName types.String `tfsdk:"plan_name"`
    ProductSettings types.String `tfsdk:"product_settings"`
    ProfilesDailyIngestionBudgetInGb types.Number `tfsdk:"profiles_daily_ingestion_budget_in_gb"`
    ProfilesIngestionRateLimitInMbPerSecond types.Number `tfsdk:"profiles_ingestion_rate_limit_in_mb_per_second"`
    ProjectLogsDailyIngestionBudgetInGb types.Number `tfsdk:"project_logs_daily_ingestion_budget_in_gb"`
    ProjectMetricsDailyIngestionBudgetInGb types.Number `tfsdk:"project_metrics_daily_ingestion_budget_in_gb"`
    ProjectProfilesDailyIngestionBudgetInGb types.Number `tfsdk:"project_profiles_daily_ingestion_budget_in_gb"`
    ProjectSecurityEventsDailyIngestionBudgetInGb types.Number `tfsdk:"project_security_events_daily_ingestion_budget_in_gb"`
    ProjectTracesDailyIngestionBudgetInGb types.Number `tfsdk:"project_traces_daily_ingestion_budget_in_gb"`
    PublishTelemetryUsageMetrics types.Bool `tfsdk:"publish_telemetry_usage_metrics"`
    RecordAndTranscribeIncidentCalls types.Bool `tfsdk:"record_and_transcribe_incident_calls"`
    RequireApprovalForIncidentPublicNotes types.Bool `tfsdk:"require_approval_for_incident_public_notes"`
    RequireApprovalForScheduledMaintenancePublicNotes types.Bool `tfsdk:"require_approval_for_scheduled_maintenance_public_notes"`
    RequireIncomingRequestSecret types.Bool `tfsdk:"require_incoming_request_secret"`
    RequireOnCallPolicyWhenDeclaringIncident types.Bool `tfsdk:"require_on_call_policy_when_declaring_incident"`
    RequirePhoneMethodForOnCall types.Bool `tfsdk:"require_phone_method_for_on_call"`
    RequireSsoForLogin types.Bool `tfsdk:"require_sso_for_login"`
    RequireSsoWithSsoProviderId types.String `tfsdk:"require_sso_with_sso_provider_id"`
    RequireTwoApprovalsForRiskierFixes types.Bool `tfsdk:"require_two_approvals_for_riskier_fixes"`
    RequireUniqueNames types.Bool `tfsdk:"require_unique_names"`
    ResellerId types.String `tfsdk:"reseller_id"`
    ResellerPlanId types.String `tfsdk:"reseller_plan_id"`
    ResolveIncidentWhenAllLinkedAlertsResolved types.Bool `tfsdk:"resolve_incident_when_all_linked_alerts_resolved"`
    ResolveLinkedAlertsWhenIncidentResolved types.Bool `tfsdk:"resolve_linked_alerts_when_incident_resolved"`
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
    SecurityCaseAiOnItsOwnStamps types.String `tfsdk:"security_case_ai_on_its_own_stamps"`
    SecurityCaseNumberPrefix types.String `tfsdk:"security_case_number_prefix"`
    SecurityCaseNumbersStartAt types.Number `tfsdk:"security_case_numbers_start_at"`
    SecurityEventsDailyIngestionBudgetInGb types.Number `tfsdk:"security_events_daily_ingestion_budget_in_gb"`
    SecurityEventsIngestionRateLimitInMbPerSecond types.Number `tfsdk:"security_events_ingestion_rate_limit_in_mb_per_second"`
    SecurityPrivateAddressesNoticeDismissedAt types.String `tfsdk:"security_private_addresses_notice_dismissed_at"`
    SecurityReadAccessLogForwardedFor types.Bool `tfsdk:"security_read_access_log_forwarded_for"`
    SecurityRiskCaseThreshold types.Number `tfsdk:"security_risk_case_threshold"`
    SecurityTrustOwnLoadBalancers types.Bool `tfsdk:"security_trust_own_load_balancers"`
    SecurityTrustPrivateAddresses types.Bool `tfsdk:"security_trust_private_addresses"`
    SecurityTrustedProxies types.String `tfsdk:"security_trusted_proxies"`
    SendInvoicesByEmail types.Bool `tfsdk:"send_invoices_by_email"`
    Slug types.String `tfsdk:"slug"`
    SmsOrCallCurrentBalanceInUsdCents types.Number `tfsdk:"sms_or_call_current_balance_in_usd_cents"`
    StartIncidentsDeclaredByHandAcknowledged types.Bool `tfsdk:"start_incidents_declared_by_hand_acknowledged"`
    StoreSystemEventsInAuditLogs types.Bool `tfsdk:"store_system_events_in_audit_logs"`
    TelemetryRetentionConfig types.String `tfsdk:"telemetry_retention_config"`
    TotalDailyIngestionBudgetInGb types.Number `tfsdk:"total_daily_ingestion_budget_in_gb"`
    TotalIngestionRateLimitInMbPerSecond types.Number `tfsdk:"total_ingestion_rate_limit_in_mb_per_second"`
    TracesDailyIngestionBudgetInGb types.Number `tfsdk:"traces_daily_ingestion_budget_in_gb"`
    TracesIngestionRateLimitInMbPerSecond types.Number `tfsdk:"traces_ingestion_rate_limit_in_mb_per_second"`
    TrialEndsAt types.String `tfsdk:"trial_ends_at"`
    UpdatedAt types.String `tfsdk:"updated_at"`
    UseGlobalRunners types.Bool `tfsdk:"use_global_runners"`
    WorkflowRunsInLast30Days types.Number `tfsdk:"workflow_runs_in_last30_days"`
}

func (d *ProjectDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
    resp.TypeName = req.ProviderTypeName + "_project"
}

func (d *ProjectDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
    resp.Schema = schema.Schema{
        MarkdownDescription: "OneUptime Project, and everything happens inside it Look up an existing project by `id`, or by any of its other arguments (`name`, `acknowledge_linked_alerts_when_incident_acknowledged`, `ai_context`, ...): each one set must match, and exactly one project may match them all.",

        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                MarkdownDescription: "Look up by unique identifier. Leave unset to look up by the other arguments instead.",
                Optional: true,
                Computed: true,
            },
            "acknowledge_linked_alerts_when_incident_acknowledged": schema.BoolAttribute{
                MarkdownDescription: "When enabled, acknowledging an incident also acknowledges every alert linked to it. This stops those alerts' on-call escalations, and their reminders only when the alert reminder rule is set to stop on Acknowledged. Alerts linked to an incident that is already acknowledged are acknowledged as they are linked. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
            },
            "ai_context": schema.StringAttribute{
                MarkdownDescription: "Notes for OneUptime AI about your systems: what depends on what, who owns which symptom, where the logs are. Markdown, at most 20,000 characters.",
                Optional: true,
                Computed: true,
            },
            "ai_current_balance_in_usd_cents": schema.NumberAttribute{
                MarkdownDescription: "Balance in USD for AI services.",
                Optional: true,
                Computed: true,
            },
            "ai_daily_autonomous_token_limit": schema.NumberAttribute{
                MarkdownDescription: "Legacy setting, no longer enforced: autonomous AI work that is not associated with an incident or alert has no daily token limit. Use the Daily Incident AI Token Limit and Daily Alert AI Token Limit instead.",
                Optional: true,
                Computed: true,
            },
            "ai_daily_fix_task_limit": schema.NumberAttribute{
                MarkdownDescription: "Legacy setting, no longer enforced: AI fix tasks that are not associated with an incident or alert have no daily limit. Use the Daily Incident AI Fix Task Limit and Daily Alert AI Fix Task Limit instead.",
                Optional: true,
                Computed: true,
            },
            "ai_daily_spend_limit_in_usd": schema.NumberAttribute{
                MarkdownDescription: "OneUptime Cloud: the most AI credits, in whole US dollars, OneUptime AI may spend in this project each UTC day. Only calls billed to the project's AI credits count, so it never stops AI that runs on the project's own LLM provider. Once it is reached, billed AI work is refused until midnight UTC. Ignored where AI is not billed (self-hosted). Unset means no limit; a limit is at least 1 (to turn AI off, use Enable AI).",
                Optional: true,
                Computed: true,
            },
            "ai_daily_token_limit": schema.NumberAttribute{
                MarkdownDescription: "The most tokens OneUptime AI may use in this project each UTC day, across every AI feature: Ask AI, investigations, postmortem drafts, fix pull requests, insight triage, workflows, runbooks and Slack or Microsoft Teams questions. Once it is reached, new AI work is refused until midnight UTC. The incident and alert daily limits still apply under it. Unset means no limit; a limit is a whole number of at least 1 (to turn AI off, use Enable AI).",
                Optional: true,
                Computed: true,
            },
            "ai_max_concurrent_investigations": schema.NumberAttribute{
                MarkdownDescription: "Legacy setting, no longer enforced: AI investigations that are not associated with an incident or alert have no concurrency limit. Use the Max Concurrent Incident Investigations and Max Concurrent Alert Investigations instead.",
                Optional: true,
                Computed: true,
            },
            "ai_run_command_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How long one command a code task runs on a Runner of the project's own may take, such as a slow install, build or test suite: at most 120 minutes, and never past the run's time limit. Unset means the default, 10 minutes.",
                Optional: true,
                Computed: true,
            },
            "ai_run_max_model_calls": schema.NumberAttribute{
                MarkdownDescription: "The most model (LLM) calls one OneUptime AI run may make: an investigation, an Ask AI answer, a Slack or Microsoft Teams answer, a triage, a remediation or a code task. The run answers with what it found when it gets there. Unset means no limit.",
                Optional: true,
                Computed: true,
            },
            "ai_run_max_tokens": schema.NumberAttribute{
                MarkdownDescription: "The most tokens one OneUptime AI run may use, counted as the AI Logs count them. The run stops when it gets there and says so. Unset means no limit.",
                Optional: true,
                Computed: true,
            },
            "ai_run_max_tool_calls": schema.NumberAttribute{
                MarkdownDescription: "The most tool calls (queries, commands, file reads and edits) one OneUptime AI run may make. The run answers with what it found when it gets there. Unset means no limit.",
                Optional: true,
                Computed: true,
            },
            "ai_run_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "How long one OneUptime AI run may take before it answers with what it found. An incident or alert investigation uses its own lane's time limit when that is set. Unset means the default, 120 minutes.",
                Optional: true,
                Computed: true,
            },
            "alert_ai_daily_autonomous_token_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum tokens per UTC day that autonomous alert-linked AI work may consume for this project, including investigations, remediation, and follow-up fix tasks. When the limit is reached, new alert-linked AI work is skipped until the next day — interactive AI chat is never blocked. Unset means no limit.",
                Optional: true,
                Computed: true,
            },
            "alert_ai_daily_fix_task_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum AI fix tasks derived from alerts that may be created per UTC day for this project. Unset means no limit; 0 pauses alert AI fix tasks entirely.",
                Optional: true,
                Computed: true,
            },
            "alert_ai_investigation_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "Stop an alert AI investigation after this many minutes and report what it found. Unset (the default) means the project's AI Run Time Limit, which is 120 minutes unless it is set.",
                Optional: true,
                Computed: true,
            },
            "alert_ai_max_concurrent_investigations": schema.NumberAttribute{
                MarkdownDescription: "How many alert AI investigations may run at the same time for this project. Unset means no limit — every alert investigation starts right away. Minimum 1 — pause alert investigations with the Enable Automatic Alert Investigation toggle or a daily token limit of 0 instead.",
                Optional: true,
                Computed: true,
            },
            "alert_episode_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for alert episode numbers (e.g., 'AE-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber alert episodes that already exist.",
                Optional: true,
                Computed: true,
            },
            "alert_episode_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where alert episode numbers start: the next alert episode gets this number if no alert episode has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every alert episode number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing alert episodes keep their numbers.",
                Optional: true,
                Computed: true,
            },
            "alert_investigation_dedupe_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Repeat alerts from the same monitor within this many minutes are not re-investigated by AI — the first analysis stands. Unset or 0 means no cooldown, so every alert is investigated; at most 1440 minutes (a day).",
                Optional: true,
                Computed: true,
            },
            "alert_investigation_minimum_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the minimum AlertSeverity that triggers automatic investigation. The ID of a `oneuptime_alert_severity`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_alert_severity"),
            },
            "alert_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for alert numbers (e.g., 'ALT-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber alerts that already exist.",
                Optional: true,
                Computed: true,
            },
            "alert_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where alert numbers start: the next alert gets this number if no alert has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every alert number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing alerts keep their numbers.",
                Optional: true,
                Computed: true,
            },
            "alert_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Days a resolved alert is kept once resolved: 30, 60, 90, 180, 365, 730 or 1095, or 0 to keep every alert (the default). Alerts that are not resolved are never deleted.",
                Optional: true,
                Computed: true,
            },
            "audit_logs_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Number of days to retain audit log entries. Minimum 7, maximum 180.",
                Optional: true,
                Computed: true,
            },
            "auto_ai_recharge_by_balance_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge amount in USD for AI services.",
                Optional: true,
                Computed: true,
            },
            "auto_archive_non_actionable_exceptions": schema.BoolAttribute{
                MarkdownDescription: "When enabled, exception groups the AI triage classifies as expected denials (auth failures, plan/paywall rejections, scanner probes tripping intentional validation) are automatically archived so they stop surfacing in the unresolved list and never queue AI fix tasks. Groups classified as user errors or infrastructure conditions are NOT auto-archived — only clear expected denials are. Archiving is reversible from the Archived tab. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
            },
            "auto_recharge_ai_when_current_balance_falls_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge is triggered when current balance falls to this amount in USD for AI services.",
                Optional: true,
                Computed: true,
            },
            "auto_recharge_sms_or_call_by_balance_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge amount in USD for SMS, Call, and WhatsApp.",
                Optional: true,
                Computed: true,
            },
            "auto_recharge_sms_or_call_when_current_balance_falls_in_usd": schema.NumberAttribute{
                MarkdownDescription: "Auto recharge is triggered when current balance falls to this amount in USD for SMS, Call, and WhatsApp.",
                Optional: true,
                Computed: true,
            },
            "billing_marketplace": schema.StringAttribute{
                MarkdownDescription: "The cloud marketplace that bills this project (AWS, Azure or GoogleCloud). Empty when the project is billed by a card on file.",
                Optional: true,
                Computed: true,
            },
            "business_details": schema.StringAttribute{
                MarkdownDescription: "Business legal name, address and any tax information to appear on invoices.",
                Optional: true,
                Computed: true,
            },
            "business_details_country": schema.StringAttribute{
                MarkdownDescription: "Two-letter ISO country code for billing address (e.g., US, GB, DE).",
                Optional: true,
                Computed: true,
            },
            "call_message_template": schema.StringAttribute{
                MarkdownDescription: "What on-call calls say about the incident or alert after the keys, in place of its title, with its title, severity, resources affected, state, number and description filled in. Leave it empty to say the title.",
                Optional: true,
                Computed: true,
            },
            "call_voice": schema.StringAttribute{
                MarkdownDescription: "The voice the project's calls speak with through this server's Twilio account, when the server lets projects choose: a neural Amazon Polly or Google voice. Leave it empty for the server's voice.",
                Optional: true,
                Computed: true,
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
            "data_residency": schema.StringAttribute{
                MarkdownDescription: "Where this project's data is hosted. Set by OneUptime staff on OneUptime Cloud.",
                Optional: true,
                Computed: true,
            },
            "default_metric_cardinality_budget": schema.NumberAttribute{
                MarkdownDescription: "Not enforced: OneUptime does not limit how many series a service sends of one metric. Use metric pipeline rules to remove an attribute that has too many values, or to drop a metric.",
                Optional: true,
                Computed: true,
            },
            "default_metric_downsampling_retention_days": schema.StringAttribute{
                MarkdownDescription: "Not enforced: every resolution of a metric (raw, 1m, 5m, 1h, 1d) is kept equally long. Use Telemetry Data Retention Overrides or Default Telemetry Data Retention (Days) to set how long. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "default_network_topology_layout": schema.StringAttribute{
                MarkdownDescription: "The layout network topology maps open on: force, tiered, radial, star or parentChild. Empty: Automatic for all devices, By network layer for a site.",
                Optional: true,
                Computed: true,
            },
            "default_paging_ladder": schema.StringAttribute{
                MarkdownDescription: "How a member is paged once they verify a way to be reached: steps of a channel and a wait in minutes. A channel it leaves out gets no on-call rules. It changes nobody's existing rules. Empty: every verified method pages at once. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "default_table_columns": schema.StringAttribute{
                MarkdownDescription: "The columns each list shows, and their order, for everyone in the project who has not chosen their own: a list's key to its column ids in order and the ones hidden. Empty: every list shows its own columns. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "default_telemetry_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Project-wide default number of days to retain telemetry data (logs, traces, metrics). Services without a per-service override use this value.",
                Optional: true,
                Computed: true,
            },
            "detect_voicemail_on_calls": schema.BoolAttribute{
                MarkdownDescription: "When on, Twilio checks whether a person or voicemail answered each on-call call. A call voicemail answered counts as not answered, and leaves a short message. Twilio charges for each answered call it checks.",
                Optional: true,
                Computed: true,
            },
            "disable_dashboard_recording": schema.BoolAttribute{
                MarkdownDescription: "When true, OneUptime never records how members use the dashboard while working in this project. Recording happens only on OneUptime Cloud, only for members who accepted analytics, and only on the setup pages, with what they type or store masked.",
                Optional: true,
                Computed: true,
            },
            "disable_on_call_notification_fallback": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a page routed to a responder with no matching notification rule fails instead of falling back to their verified notification methods.",
                Optional: true,
                Computed: true,
            },
            "discovered_device_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Days a discovered device stays once no longer seen: 7, 14, 30, 60, 90, 180 or 365, or 0 to keep all. Monitored and classified devices always stay.",
                Optional: true,
                Computed: true,
            },
            "do_not_add_global_probes_by_default_on_new_monitors": schema.BoolAttribute{
                MarkdownDescription: "If enabled, global probes will NOT be automatically added to new monitors. Enable this only if you are using ONLY custom probes to monitor your resources.",
                Optional: true,
                Computed: true,
            },
            "enable_ai": schema.BoolAttribute{
                MarkdownDescription: "Master switch for AI in this project. When disabled, every AI feature stops: Ask AI, investigations, postmortem drafts, auto-remediation and AI commands on Runners.",
                Optional: true,
                Computed: true,
            },
            "enable_ai_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI continuously watches this project's telemetry with deterministic statistical sensors (error-log spikes, exception novelty and spikes, trace-latency regressions, week-over-week metric drift) and files quiet Insights — never pages, never opens incidents. Each new insight also gets a budgeted, read-only AI triage analysis when an LLM provider is configured. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
            },
            "enable_audit_logs": schema.BoolAttribute{
                MarkdownDescription: "When enabled, changes to resources in this project are recorded as audit log entries.",
                Optional: true,
                Computed: true,
            },
            "enable_auto_recharge_ai_balance": schema.BoolAttribute{
                MarkdownDescription: "Enable auto recharge for AI balance for this project.",
                Optional: true,
                Computed: true,
            },
            "enable_auto_recharge_sms_or_call_balance": schema.BoolAttribute{
                MarkdownDescription: "Enable auto recharge for SMS, Call, and WhatsApp balance for this project.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_alert_investigation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime's AI SRE automatically investigates every new alert and posts a cited root cause analysis to the alert timeline. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_alert_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime fixes new alerts automatically: OneUptime AI fixes each one on the Kubernetes clusters and infrastructure it is linked to, the way each one's AI agent page allows, and AI rules - when there are any - choose which alerts are fixed, which runbooks run and whether a person approves first. Off by default, for new projects too. Any AI investigation of the alert settles first. Requires AI to be enabled. Fix and telemetry pull requests open only while this is on, as each AI Rule says (openCodeFixPullRequests, openTelemetryPullRequests - on by default, and on with no rule).",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_data_security_ai": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI works on every new and reopened Data Security issue the way the project's Data Security AI rules say: with no rule, it analyzes Critical and High issues and proposes the rest for one-click approval. Everything it does is on the issue's timeline and can be undone. Off, nothing runs on its own, and Explain with AI, Fix with AI and Scrub It still work. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_exception_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Exception Insights, OneUptime AI opens pull requests in a repository connected in Code: one that fixes the code when the investigation finds the code at fault, one that improves how the code handles an expected error such as invalid input, or one that makes the service record stack traces. An exception's pull request opens only for an exception raised in your own code. Pull requests are never merged automatically, and honor the repository's open pull request cap. Exception AI rules, when there are any, choose which services' exceptions are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_incident_investigation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime's AI SRE automatically investigates every new incident and posts a cited root cause analysis to the incident timeline; any auto-remediation for the incident waits until that investigation settles. On for new projects created in OneUptime; projects that existed before keep their setting. Drafting a postmortem when an incident resolves is a separate setting (Enable Automatic Postmortem Draft). Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_incident_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime fixes new incidents automatically: OneUptime AI fixes each one on the Kubernetes clusters and infrastructure it is linked to, the way each one's AI agent page allows, and AI rules - when there are any - choose which incidents are fixed, which runbooks run and whether a person approves first. Off by default, for new projects too. Any AI investigation of the incident settles first. Requires AI to be enabled. Fix and telemetry pull requests open only while this is on, as each AI Rule says (openCodeFixPullRequests, openTelemetryPullRequests - on by default, and on with no rule).",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_log_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Log Insights, OneUptime AI opens pull requests that fix the code behind repeated error logs, add missing logging, or turn down noisy log lines, in a repository connected in Code. An error log's pull request opens on its own only once the investigation finds the code at fault. Pull requests never copy log lines, are never merged automatically, and honor the repository's open pull request cap. Log AI rules, when there are any, choose which services' problems are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_metric_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Metric Insights, OneUptime AI opens pull requests that improve metrics or add missing ones, in a repository connected in Code. Pull requests are never merged automatically, and honor the repository's open pull request cap. Metric AI rules, when there are any, choose which services' problems are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_postmortem_draft": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime's AI SRE drafts a postmortem from the incident's timeline and telemetry when an incident is resolved, for a human to review and edit. It never overwrites a postmortem that already exists. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_profile_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Profile Insights, OneUptime AI opens pull requests to make slow functions found in your profiles faster, in a repository connected in Code. Pull requests are never merged automatically, and honor the repository's open pull request cap. Profile AI rules, when there are any, choose which services' slow code is worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_security_case_response": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI works each case its triage reads as Likely Malicious, and any case a person asks it to: it takes the case, contains it, checks that each step holds, asks for the fix and closes the case with a report, within what the project's Security Case AI settings allow. Everything it does is on the case's timeline as OneUptime AI's, and can be undone. On for new projects created in OneUptime; projects that existed before keep it off until someone turns it on. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_security_case_triage": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime AI triages every new security case a detection opens: it posts what happened, how likely it is to be real, the priority it deserves and the playbook that fits to the case's timeline. It changes nothing: a person decides the verdict and priority and runs the playbook. On for new projects created in OneUptime; projects that existed before keep their setting. Requires AI to be enabled and an LLM provider to be configured.",
                Optional: true,
                Computed: true,
            },
            "enable_automatic_trace_remediation": schema.BoolAttribute{
                MarkdownDescription: "When enabled alongside Enable Trace Insights, OneUptime AI opens pull requests that fix slow or failing operations or add missing tracing, in a repository connected in Code. A failing operation's pull request opens on its own only once the investigation finds the code at fault. Pull requests are never merged automatically, and honor the repository's open pull request cap. Trace AI rules, when there are any, choose which services' problems are worked on, whether a person approves the pull request first, and which repositories and LLM provider are used. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on. Requires AI to be enabled.",
                Optional: true,
                Computed: true,
            },
            "enable_call_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable call notifications for this project.",
                Optional: true,
                Computed: true,
            },
            "enable_exception_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime looks every 15 minutes for new exceptions, exceptions that suddenly happen far more often than usual, and services whose exceptions carry no stack trace, and files each as an insight in Exceptions → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Exception AI rules say. While this is off, new and spiking exceptions are left to AI Insights' own settings. On by default.",
                Optional: true,
                Computed: true,
            },
            "enable_insight_fix_tasks": schema.BoolAttribute{
                MarkdownDescription: "When enabled, insights whose deterministic evidence points at code (new or spiking exceptions with a resolvable repository, trace-latency regressions with span-tree findings) automatically queue an AI agent task that opens a pull request with a proposed fix, ready for review. Honors any open-PR cap set on the repository. Pull requests are always human-reviewed — nothing merges automatically. Off by default for new projects so opening pull requests stays opt-in; projects that already turned it on keep it on.",
                Optional: true,
                Computed: true,
            },
            "enable_log_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each service's logs once an hour for repeated errors (without an exception), requests that fail without writing a log line, logs that carry no trace context, and noisy lines that flood them, and files each as an insight in Logs → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Log AI rules say. On by default.",
                Optional: true,
                Computed: true,
            },
            "enable_metric_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each hour's metrics for attributes that take too many values (and metric names with IDs in them), for histograms whose buckets do not fit their values, and for busy services that send traces but no metrics for their requests, and files each as an insight in Metrics → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Metric AI rules say. On by default.",
                Optional: true,
                Computed: true,
            },
            "enable_profile_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each service's profiles once an hour for functions of its own code that take a large or growing share of its time and files each as an insight in Profiles → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Profile AI rules say. On by default.",
                Optional: true,
                Computed: true,
            },
            "enable_security_case_ai_responds_first": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a security case a detection opens below the priority in securityCaseAiHoldBelowPriorityId waits, for at most securityCaseAiHoldMinutes, before anyone is alerted, while OneUptime AI works it. If it contains the case, nobody is alerted and the case's Slack and Microsoft Teams rules get one summary; if it needs a person, everyone is alerted at once with why. Takes effect only while OneUptime AI triages new cases and works them end to end.",
                Optional: true,
                Computed: true,
            },
            "enable_security_risk_cases": schema.BoolAttribute{
                MarkdownDescription: "When on, a security case opens about a user, host or IP address whose risk reaches the threshold. On for new projects.",
                Optional: true,
                Computed: true,
            },
            "enable_sms_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable SMS notifications for this project.",
                Optional: true,
                Computed: true,
            },
            "enable_telegram_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable Telegram notifications for this project.",
                Optional: true,
                Computed: true,
            },
            "enable_trace_insights": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime reads each service's traces once an hour for operations that are slow, operations that fail, and operations or services whose traces cannot say why, and files each as an insight in Traces → AI → Insights. Read-only — never changes code or opens pull requests. When AI is enabled, OneUptime AI also looks into each finding as your Trace AI rules say. On by default.",
                Optional: true,
                Computed: true,
            },
            "enable_whats_app_notifications": schema.BoolAttribute{
                MarkdownDescription: "Enable WhatsApp notifications for this project.",
                Optional: true,
                Computed: true,
            },
            "finance_accounting_email": schema.StringAttribute{
                MarkdownDescription: "Invoices, receipts and billing related notifications will be sent to these emails in addition to Project Owner. Separate multiple emails with a comma.",
                Optional: true,
                Computed: true,
            },
            "git_hub_app_installation_id": schema.StringAttribute{
                MarkdownDescription: "The GitHub App installation ID for this project. This is set when the GitHub App is installed on the organization.",
                Optional: true,
                Computed: true,
            },
            "goals": schema.StringAttribute{
                MarkdownDescription: "What the project came to do, as its owner answered on Home: uptime, on_call, status_page, telemetry, infrastructure, import or explore. Empty: the question was skipped. Not set: never answered. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "incident_ai_daily_autonomous_token_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum tokens per UTC day that autonomous incident-linked AI work may consume for this project, including investigations, remediation, and follow-up fix tasks. When the limit is reached, new incident-linked AI work is skipped until the next day — interactive AI chat is never blocked. Unset means no limit.",
                Optional: true,
                Computed: true,
            },
            "incident_ai_daily_fix_task_limit": schema.NumberAttribute{
                MarkdownDescription: "Maximum AI fix tasks derived from incidents that may be created per UTC day for this project. Unset means no limit; 0 pauses incident AI fix tasks entirely.",
                Optional: true,
                Computed: true,
            },
            "incident_ai_investigation_time_limit_in_minutes": schema.NumberAttribute{
                MarkdownDescription: "Stop an incident AI investigation after this many minutes and report what it found. Unset (the default) means the project's AI Run Time Limit, which is 120 minutes unless it is set.",
                Optional: true,
                Computed: true,
            },
            "incident_ai_max_concurrent_investigations": schema.NumberAttribute{
                MarkdownDescription: "How many incident AI investigations may run at the same time for this project. Unset means no limit — every incident investigation starts right away. Minimum 1 — pause incident investigations with the Enable Automatic Incident Investigation toggle or a daily token limit of 0 instead.",
                Optional: true,
                Computed: true,
            },
            "incident_episode_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for incident episode numbers (e.g., 'IE-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber incident episodes that already exist.",
                Optional: true,
                Computed: true,
            },
            "incident_episode_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where incident episode numbers start: the next incident episode gets this number if no incident episode has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every incident episode number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing incident episodes keep their numbers.",
                Optional: true,
                Computed: true,
            },
            "incident_investigation_dedupe_window_minutes": schema.NumberAttribute{
                MarkdownDescription: "Incidents affecting a monitor that AI investigated within this many minutes are not re-investigated — the first analysis stands. Unset or 0 means no cooldown, so every incident is investigated; at most 1440 minutes (a day).",
                Optional: true,
                Computed: true,
            },
            "incident_investigation_minimum_severity_id": schema.StringAttribute{
                MarkdownDescription: "ID of the minimum incident severity that is investigated automatically by AI. The ID of a `oneuptime_incident_severity`.",
                Optional: true,
                Computed: true,
                Validators: RecordIDValidators("oneuptime_incident_severity"),
            },
            "incident_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for incident numbers (e.g., 'INC-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber incidents that already exist.",
                Optional: true,
                Computed: true,
            },
            "incident_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where incident numbers start: the next incident gets this number if no incident has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every incident number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing incidents keep their numbers.",
                Optional: true,
                Computed: true,
            },
            "incident_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Days a resolved incident is kept once resolved: 30, 60, 90, 180, 365, 730 or 1095, or 0 to keep every incident (the default). Incidents that are not resolved are never deleted.",
                Optional: true,
                Computed: true,
            },
            "is_feature_flag_monitor_groups_enabled": schema.BoolAttribute{
                MarkdownDescription: "Is Feature Flag Monitor Groups Enabled.",
                Optional: true,
                Computed: true,
            },
            "is_session_replay_allowed": schema.BoolAttribute{
                MarkdownDescription: "When enabled, RUM applications in this project may record session replays if they are individually enabled too. On by default; switch it off here to stop session replay across the entire project in one place.",
                Optional: true,
                Computed: true,
            },
            "keep_incidents_in_postmortem_status_ids": schema.StringAttribute{
                MarkdownDescription: "The ids of the postmortem statuses whose incidents the incident retention never deletes while Keep Incidents With a Completed Postmortem is on. Empty (the default) is the project's Completed status. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "keep_incidents_with_completed_postmortem": schema.BoolAttribute{
                MarkdownDescription: "When on (the default), an incident whose postmortem is completed is never deleted by the incident retention, however long ago it was resolved.",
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
            "let_customer_support_access_project": schema.BoolAttribute{
                MarkdownDescription: "OneUptime customer support can access this project. This is used for debugging purposes.",
                Optional: true,
                Computed: true,
            },
            "limit_alerts_to_one_episode": schema.BoolAttribute{
                MarkdownDescription: "When enabled, an alert can be in only one alert episode: adding an alert that is already in an episode to another one is refused, by hand, through the API, workflows and grouping rules alike. Remove it from its episode first to move it. Alerts that are already in several episodes stay in them. Off by default.",
                Optional: true,
                Computed: true,
            },
            "limit_incidents_to_one_episode": schema.BoolAttribute{
                MarkdownDescription: "When enabled, an incident can be in only one incident episode: adding an incident that is already in an episode to another one is refused, by hand, through the API, workflows and grouping rules alike. Remove it from its episode first to move it. Incidents that are already in several episodes stay in them. Off by default.",
                Optional: true,
                Computed: true,
            },
            "limit_on_call_sms_and_calls": schema.BoolAttribute{
                MarkdownDescription: "Whether an alert storm may send one person only so many on-call SMS messages and calls. When on, a person gets at most On-Call SMS Limit SMS messages, and On-Call Phone Call Limit calls, within On-Call Limit Window. Further ones are held, and one summary goes out in their place once the window is over. Escalation, acknowledgement, push notifications, email and chat messages are not affected. Off by default.",
                Optional: true,
                Computed: true,
            },
            "logs_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most logs this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "logs_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send logs, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "manage_sign_in_with_sso": schema.BoolAttribute{
                MarkdownDescription: "When on, while the project requires SSO, people whose every project requires SSO and has this on set no password, passkeys or two-factor authentication in OneUptime.",
                Optional: true,
                Computed: true,
            },
            "mark_security_case_contained_when_verified": schema.BoolAttribute{
                MarkdownDescription: "When on, a security case moves to Contained once OneUptime has verified every step that contains it, and its time to contain is recorded. On unless changed.",
                Optional: true,
                Computed: true,
            },
            "max_telemetry_retention_in_days": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The longest this project may keep telemetry (logs, traces, metrics, profiles and security events), in days. Empty: the server-wide maximum. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "metrics_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most metrics this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "metrics_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send metrics, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "name": schema.StringAttribute{
                MarkdownDescription: "Any friendly name of this object.",
                Optional: true,
                Computed: true,
            },
            "notify_status_page_subscribers_of_new_incidents_by_default": schema.BoolAttribute{
                MarkdownDescription: "Whether the Notify Status Page Subscribers box starts ticked when someone declares an incident in the dashboard, Slack or Microsoft Teams. When enabled, status page subscribers are notified of a new incident unless the person declaring it unticks the box. When disabled, the box starts unticked and subscribers are notified only if it is ticked. Incidents declared by OneUptime AI, where nothing asks, follow it too: while it is disabled they are declared without notifying. Incidents created by monitors, the API and workflows are not affected: each keeps its own Notify Status Page Subscribers value. On by default.",
                Optional: true,
                Computed: true,
            },
            "on_call_limit_exempt_severity_ids": schema.StringAttribute{
                MarkdownDescription: "The ids of the incident severities and alert severities whose pages Limit On-Call SMS and Calls never holds. Not set (the default) is the project's most severe incident severity and alert severity. An empty list lets none through. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "on_call_limit_minutes": schema.NumberAttribute{
                MarkdownDescription: "Within how many minutes the SMS messages and calls of one person are counted while Limit On-Call SMS and Calls is on, and how long one that is held waits for its summary at most: a whole number from 1 to 30, 5 unless changed.",
                Optional: true,
                Computed: true,
            },
            "on_call_phone_call_limit": schema.NumberAttribute{
                MarkdownDescription: "The most on-call calls one person gets within On-Call Limit Window while Limit On-Call SMS and Calls is on: a whole number from 1 to 100, 5 unless changed.",
                Optional: true,
                Computed: true,
            },
            "on_call_sms_limit": schema.NumberAttribute{
                MarkdownDescription: "The most on-call SMS messages one person gets within On-Call Limit Window while Limit On-Call SMS and Calls is on: a whole number from 1 to 100, 10 unless changed.",
                Optional: true,
                Computed: true,
            },
            "payment_provider_customer_id": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
            "payment_provider_metered_subscription_id": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
            "payment_provider_metered_subscription_status": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
            "payment_provider_plan_id": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
            "payment_provider_promo_code": schema.StringAttribute{
                MarkdownDescription: "The promotion code the project's subscription was started with.",
                Optional: true,
                Computed: true,
            },
            "payment_provider_subscription_id": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
            "payment_provider_subscription_seats": schema.NumberAttribute{
                Optional: true,
                Computed: true,
            },
            "payment_provider_subscription_status": schema.StringAttribute{
                Optional: true,
                Computed: true,
            },
            "plan_name": schema.StringAttribute{
                MarkdownDescription: "Name of the plan this project is subscribed to.",
                Optional: true,
                Computed: true,
            },
            "product_settings": schema.StringAttribute{
                MarkdownDescription: "The products a member hid from this project's menu, Home and Search's list on Project Settings > Products. A hidden product still works and is found by Search. Not set: every product is shown. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "profiles_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most profiles this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "profiles_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send profiles, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "project_logs_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most logs this project may send in a budget day, in GB, within the project's total and admin-set logs budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
            },
            "project_metrics_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most metrics this project may send in a budget day, in GB, within the project's total and admin-set metrics budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
            },
            "project_profiles_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most profiles this project may send in a budget day, in GB, within the project's total and admin-set profiles budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
            },
            "project_security_events_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most security events this project may send in a budget day, in GB, within the project's total and admin-set security events budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
            },
            "project_traces_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by Project Owners or Project Admins. The most traces this project may send in a budget day, in GB, within the project's total and admin-set traces budgets. Leave empty for no limit of its own.",
                Optional: true,
                Computed: true,
            },
            "publish_telemetry_usage_metrics": schema.BoolAttribute{
                MarkdownDescription: "Publish the project's telemetry usage as the metric oneuptime.telemetry.usage.bytes every 5 minutes, per signal and per service or resource, so usage can be charted and alerted on. These metrics are not counted as usage or billed.",
                Optional: true,
                Computed: true,
            },
            "record_and_transcribe_incident_calls": schema.BoolAttribute{
                MarkdownDescription: "When enabled, OneUptime asks Zoom, Google Meet and Microsoft Teams to record and transcribe every incident call it starts, and adds each call's transcript to its incident once the call is over. Slack huddles and meeting links are not recorded; their transcripts can be added by hand. Off by default.",
                Optional: true,
                Computed: true,
            },
            "require_approval_for_incident_public_notes": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a public note on an incident or an incident episode is published - shown on status pages, sent to subscribers and posted to chat channels - only once the project's incident approvers approve it (PublicNoteApprovalStep). Edits of published notes wait for approval too. Off by default. Turning it on needs at least one approval step.",
                Optional: true,
                Computed: true,
            },
            "require_approval_for_scheduled_maintenance_public_notes": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a public note on a maintenance event is published - shown on status pages, sent to subscribers and posted to chat channels - only once the project's scheduled maintenance approvers approve it (PublicNoteApprovalStep). Edits of published notes wait for approval too. Off by default. Turning it on needs at least one approval step.",
                Optional: true,
                Computed: true,
            },
            "require_incoming_request_secret": schema.BoolAttribute{
                MarkdownDescription: "When on, requests to this project's Incoming Request monitors are refused with 401 unless they send one of the project's incoming request secrets, in the X-OneUptime-Secret header or as a Bearer token. Needs at least one incoming request secret to turn on.",
                Optional: true,
                Computed: true,
            },
            "require_on_call_policy_when_declaring_incident": schema.BoolAttribute{
                MarkdownDescription: "Whether anyone declaring an open incident in the dashboard, Slack or Microsoft Teams must select at least one on-call policy. When enabled, open incidents declared by hand are refused unless at least one on-call policy is picked (or set by the template). Incidents that start acknowledged or resolved, and incidents created by monitors, rules, the API and workflows, are not affected. Off by default. Turning it on needs at least one active on-call policy.",
                Optional: true,
                Computed: true,
            },
            "require_phone_method_for_on_call": schema.BoolAttribute{
                MarkdownDescription: "When on, On-Call Readiness and Setup health name everyone on an on-call policy who has no verified SMS, phone call or WhatsApp number, and a setup reminder asks them to add one. Nobody is locked out.",
                Optional: true,
                Computed: true,
            },
            "require_sso_for_login": schema.BoolAttribute{
                MarkdownDescription: "When on, the project's members sign in to it with the project's SSO only.",
                Optional: true,
                Computed: true,
            },
            "require_sso_with_sso_provider_id": schema.StringAttribute{
                MarkdownDescription: "If set, SSO-enforced login for this project is only satisfied by an SSO token issued by this specific provider id (a Project SSO/OIDC or a Global SSO/OIDC). When null, any trusted SSO provider satisfies enforcement.",
                Optional: true,
                Computed: true,
            },
            "require_two_approvals_for_riskier_fixes": schema.BoolAttribute{
                MarkdownDescription: "When enabled, a fix OneUptime AI proposes that holds a riskier change runs only once two different people approve it. Off by default.",
                Optional: true,
                Computed: true,
            },
            "require_unique_names": schema.BoolAttribute{
                MarkdownDescription: "When on, two monitors, templates or other records of one kind cannot share a name in this project, case and spacing aside. On for new projects.",
                Optional: true,
                Computed: true,
            },
            "reseller_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Reseller in which this object belongs.",
                Optional: true,
                Computed: true,
            },
            "reseller_plan_id": schema.StringAttribute{
                MarkdownDescription: "ID of your OneUptime Reseller Plan in which this object belongs.",
                Optional: true,
                Computed: true,
            },
            "resolve_incident_when_all_linked_alerts_resolved": schema.BoolAttribute{
                MarkdownDescription: "When enabled, an open incident with linked alerts is resolved automatically once every alert linked to it is resolved. Off by default, because resolving an incident can also update status pages and notify subscribers.",
                Optional: true,
                Computed: true,
            },
            "resolve_linked_alerts_when_incident_resolved": schema.BoolAttribute{
                MarkdownDescription: "When enabled, resolving an incident also resolves every alert linked to it, except alerts that are still linked to another incident that is not resolved yet. Alerts linked to an incident that is already resolved are resolved as they are linked. On for new projects created in OneUptime; projects that existed before keep their setting.",
                Optional: true,
                Computed: true,
            },
            "scheduled_maintenance_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for scheduled maintenance numbers (e.g., 'SM-'). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber maintenance events that already exist.",
                Optional: true,
                Computed: true,
            },
            "scheduled_maintenance_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where maintenance event numbers start: the next maintenance event gets this number if no maintenance event has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every maintenance event number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing maintenance events keep their numbers.",
                Optional: true,
                Computed: true,
            },
            "security_access_log_format": schema.StringAttribute{
                MarkdownDescription: "The nginx log_format your web servers write their access logs in, so Security Events reads X-Forwarded-For wherever the format puts it. Empty unless given.",
                Optional: true,
                Computed: true,
            },
            "security_automatic_response_max_blocks_per_hour": schema.NumberAttribute{
                MarkdownDescription: "The most automatic blocks the project's automatic response policies make in an hour: a whole number from 1 to 500, 50 unless changed. Past it, they stop blocking and page the project's security owners.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_accounts_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may suspend a case's user or end their sessions, through the project's identity provider connection: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_case_mode": schema.StringAttribute{
                MarkdownDescription: "What OneUptime AI may do to the case itself - take it, set its priority, mark steps done with their evidence, and move it to Contained once every containment step is verified: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_close_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may close a case with a verdict and a closing report once every step is done and its detection has been quiet for 24 hours: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_code_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may ask Fix With AI for a pull request that fixes the route a case's attack reached: Off, Ask or OnItsOwn. A person always merges the pull request.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_edge_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may block a case's address at the edge, for at most 24 hours: Off, Ask or OnItsOwn. OnItsOwn takes effect only once a Project Owner or Project Admin confirms it; until then OneUptime AI asks.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_hold_below_priority_id": schema.StringAttribute{
                MarkdownDescription: "The security case priority OneUptime AI responds first below: cases at it or above alert people at once. Empty for the project's built-in High priority.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_hold_minutes": schema.NumberAttribute{
                MarkdownDescription: "How many minutes a security case OneUptime AI responds first to waits at most before people are alerted: a whole number from 1 to 30, 10 unless changed.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_hosts_mode": schema.StringAttribute{
                MarkdownDescription: "Whether OneUptime AI may contain or isolate a case's host, through the project's EDR connection: Off, Ask or OnItsOwn.",
                Optional: true,
                Computed: true,
            },
            "security_case_ai_on_its_own_stamps": schema.StringAttribute{
                MarkdownDescription: "Who set each kind of containment OneUptime AI does on security cases (Edge, Accounts, Hosts) to On its own, and when. Written by OneUptime. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "security_case_number_prefix": schema.StringAttribute{
                MarkdownDescription: "Custom prefix for security case numbers (e.g., 'CASE-', the default). If empty, '#' is used. Up to 20 letters, numbers or - _ . / : #, not ending in a digit. Changing it does not renumber security cases that already exist.",
                Optional: true,
                Computed: true,
            },
            "security_case_numbers_start_at": schema.NumberAttribute{
                MarkdownDescription: "Where security case numbers start: the next security case gets this number if no security case has reached it yet, and later ones count up from it. Use it to carry on from another tool's numbers. A new value must be higher than every security case number used so far, so a number is never used twice. Empty: numbers carry on from the highest one used. Existing security cases keep their numbers.",
                Optional: true,
                Computed: true,
            },
            "security_events_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most security events this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "security_events_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send security events, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "security_private_addresses_notice_dismissed_at": schema.StringAttribute{
                MarkdownDescription: "When someone dismissed the notice that Security Events trusts every private address as a proxy. Unset while nobody has.",
                Computed: true,
            },
            "security_read_access_log_forwarded_for": schema.BoolAttribute{
                MarkdownDescription: "Whether your access logs end with X-Forwarded-For, as nginx's main format does, so the client a trusted proxy forwarded is read. Off unless turned on.",
                Optional: true,
                Computed: true,
            },
            "security_risk_case_threshold": schema.NumberAttribute{
                MarkdownDescription: "The risk score at which a case opens about a user, host or IP address: a whole number from 10 to 10000, 100 unless changed.",
                Optional: true,
                Computed: true,
            },
            "security_trust_own_load_balancers": schema.BoolAttribute{
                MarkdownDescription: "Whether Security Events trusts the client address your own application load balancers forward. On unless turned off.",
                Optional: true,
                Computed: true,
            },
            "security_trust_private_addresses": schema.BoolAttribute{
                MarkdownDescription: "Whether Security Events trusts private, loopback and link-local addresses as proxies without your listing them. Off for a new project.",
                Optional: true,
                Computed: true,
            },
            "security_trusted_proxies": schema.StringAttribute{
                MarkdownDescription: "The proxies your apps sit behind, such as a CDN or a load balancer: Security Events trusts the client address they forward in X-Forwarded-For. One IP address or range a line. Private addresses are trusted without being listed.",
                Optional: true,
                Computed: true,
            },
            "send_invoices_by_email": schema.BoolAttribute{
                MarkdownDescription: "When enabled, invoices will be automatically sent to the finance/accounting email when they are generated.",
                Optional: true,
                Computed: true,
            },
            "slug": schema.StringAttribute{
                MarkdownDescription: "Friendly globally unique name for your object.",
                Optional: true,
                Computed: true,
            },
            "sms_or_call_current_balance_in_usd_cents": schema.NumberAttribute{
                MarkdownDescription: "Balance in USD for SMS, Call, and WhatsApp.",
                Optional: true,
                Computed: true,
            },
            "start_incidents_declared_by_hand_acknowledged": schema.BoolAttribute{
                MarkdownDescription: "Whether an incident someone declares in the dashboard, Slack or Microsoft Teams starts acknowledged, since whoever declares it is already on it. When enabled, such an incident starts in the project's acknowledged state, so no one is paged, unless a state is picked for it (by the person or its template) or it pages an on-call policy: then it starts as it always did. On-call rules do not page an incident that starts acknowledged. Incidents created by monitors, rules, the API and workflows are not affected. Off by default.",
                Optional: true,
                Computed: true,
            },
            "store_system_events_in_audit_logs": schema.BoolAttribute{
                MarkdownDescription: "When enabled, audit logs will also include events triggered by the system. By default, only events triggered by users are recorded.",
                Optional: true,
                Computed: true,
            },
            "telemetry_retention_config": schema.StringAttribute{
                MarkdownDescription: "Project-wide per-pillar retention overrides for telemetry data (logs by severity, traces by status, metrics, profiles). Falls back to defaultTelemetryRetentionInDays when a pillar or bucket is not set. A JSON value: read it with `jsondecode()`.",
                Computed: true,
            },
            "total_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most telemetry across all signals combined this project may send in a budget day, in GB, counted at the size it is stored in; once used up telemetry is refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "total_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send telemetry across all signals combined, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "traces_daily_ingestion_budget_in_gb": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The most traces this project may send in a budget day, in GB, counted at the size they are stored in; once used up they are refused until the budget resets. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "traces_ingestion_rate_limit_in_mb_per_second": schema.NumberAttribute{
                MarkdownDescription: "Set by the instance admin. The fastest this project may send traces, in MB per second; faster requests are answered 429 with Retry-After. Empty: the instance default. 0: no limit for this project.",
                Optional: true,
                Computed: true,
            },
            "trial_ends_at": schema.StringAttribute{
                Computed: true,
            },
            "updated_at": schema.StringAttribute{
                MarkdownDescription: "Date and Time when the object was updated.",
                Computed: true,
            },
            "use_global_runners": schema.BoolAttribute{
                MarkdownDescription: "When enabled, runbook steps that do not pick a Runner of their own run on OneUptime's global Runners, in a sandbox that can reach the internet but not your network. Turn it off to keep every step on the Runners you install. On by default.",
                Optional: true,
                Computed: true,
            },
            "workflow_runs_in_last30_days": schema.NumberAttribute{
                Optional: true,
                Computed: true,
            },
        },
    }
}

func (d *ProjectDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ProjectDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
    var data ProjectDataSourceModel

    // Read Terraform configuration data into the model
    resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

    if resp.Diagnostics.HasError() {
        return
    }

    hasId := !data.Id.IsNull() && !data.Id.IsUnknown() && data.Id.ValueString() != ""

    // Every other argument set in configuration narrows the lookup.
    filters := map[string]interface{}{}
    filterNames := []string{}
    if !data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsNull() && !data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.IsUnknown() {
        filters["acknowledgeLinkedAlertsWhenIncidentAcknowledged"] = data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.ValueBool()
        filterNames = append(filterNames, "acknowledge_linked_alerts_when_incident_acknowledged = "+fmt.Sprintf("%t", data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged.ValueBool()))
    }
    if !data.AiContext.IsNull() && !data.AiContext.IsUnknown() {
        filters["aiContext"] = data.AiContext.ValueString()
        filterNames = append(filterNames, "ai_context = "+fmt.Sprintf("%q", data.AiContext.ValueString()))
    }
    if !data.AiCurrentBalanceInUsdCents.IsNull() && !data.AiCurrentBalanceInUsdCents.IsUnknown() {
        filters["aiCurrentBalanceInUSDCents"] = LookupNumber(data.AiCurrentBalanceInUsdCents)
        filterNames = append(filterNames, "ai_current_balance_in_usd_cents = "+data.AiCurrentBalanceInUsdCents.ValueBigFloat().String())
    }
    if !data.AiDailyAutonomousTokenLimit.IsNull() && !data.AiDailyAutonomousTokenLimit.IsUnknown() {
        filters["aiDailyAutonomousTokenLimit"] = LookupNumber(data.AiDailyAutonomousTokenLimit)
        filterNames = append(filterNames, "ai_daily_autonomous_token_limit = "+data.AiDailyAutonomousTokenLimit.ValueBigFloat().String())
    }
    if !data.AiDailyFixTaskLimit.IsNull() && !data.AiDailyFixTaskLimit.IsUnknown() {
        filters["aiDailyFixTaskLimit"] = LookupNumber(data.AiDailyFixTaskLimit)
        filterNames = append(filterNames, "ai_daily_fix_task_limit = "+data.AiDailyFixTaskLimit.ValueBigFloat().String())
    }
    if !data.AiDailySpendLimitInUsd.IsNull() && !data.AiDailySpendLimitInUsd.IsUnknown() {
        filters["aiDailySpendLimitInUSD"] = LookupNumber(data.AiDailySpendLimitInUsd)
        filterNames = append(filterNames, "ai_daily_spend_limit_in_usd = "+data.AiDailySpendLimitInUsd.ValueBigFloat().String())
    }
    if !data.AiDailyTokenLimit.IsNull() && !data.AiDailyTokenLimit.IsUnknown() {
        filters["aiDailyTokenLimit"] = LookupNumber(data.AiDailyTokenLimit)
        filterNames = append(filterNames, "ai_daily_token_limit = "+data.AiDailyTokenLimit.ValueBigFloat().String())
    }
    if !data.AiMaxConcurrentInvestigations.IsNull() && !data.AiMaxConcurrentInvestigations.IsUnknown() {
        filters["aiMaxConcurrentInvestigations"] = LookupNumber(data.AiMaxConcurrentInvestigations)
        filterNames = append(filterNames, "ai_max_concurrent_investigations = "+data.AiMaxConcurrentInvestigations.ValueBigFloat().String())
    }
    if !data.AiRunCommandTimeLimitInMinutes.IsNull() && !data.AiRunCommandTimeLimitInMinutes.IsUnknown() {
        filters["aiRunCommandTimeLimitInMinutes"] = LookupNumber(data.AiRunCommandTimeLimitInMinutes)
        filterNames = append(filterNames, "ai_run_command_time_limit_in_minutes = "+data.AiRunCommandTimeLimitInMinutes.ValueBigFloat().String())
    }
    if !data.AiRunMaxModelCalls.IsNull() && !data.AiRunMaxModelCalls.IsUnknown() {
        filters["aiRunMaxModelCalls"] = LookupNumber(data.AiRunMaxModelCalls)
        filterNames = append(filterNames, "ai_run_max_model_calls = "+data.AiRunMaxModelCalls.ValueBigFloat().String())
    }
    if !data.AiRunMaxTokens.IsNull() && !data.AiRunMaxTokens.IsUnknown() {
        filters["aiRunMaxTokens"] = LookupNumber(data.AiRunMaxTokens)
        filterNames = append(filterNames, "ai_run_max_tokens = "+data.AiRunMaxTokens.ValueBigFloat().String())
    }
    if !data.AiRunMaxToolCalls.IsNull() && !data.AiRunMaxToolCalls.IsUnknown() {
        filters["aiRunMaxToolCalls"] = LookupNumber(data.AiRunMaxToolCalls)
        filterNames = append(filterNames, "ai_run_max_tool_calls = "+data.AiRunMaxToolCalls.ValueBigFloat().String())
    }
    if !data.AiRunTimeLimitInMinutes.IsNull() && !data.AiRunTimeLimitInMinutes.IsUnknown() {
        filters["aiRunTimeLimitInMinutes"] = LookupNumber(data.AiRunTimeLimitInMinutes)
        filterNames = append(filterNames, "ai_run_time_limit_in_minutes = "+data.AiRunTimeLimitInMinutes.ValueBigFloat().String())
    }
    if !data.AlertAiDailyAutonomousTokenLimit.IsNull() && !data.AlertAiDailyAutonomousTokenLimit.IsUnknown() {
        filters["alertAiDailyAutonomousTokenLimit"] = LookupNumber(data.AlertAiDailyAutonomousTokenLimit)
        filterNames = append(filterNames, "alert_ai_daily_autonomous_token_limit = "+data.AlertAiDailyAutonomousTokenLimit.ValueBigFloat().String())
    }
    if !data.AlertAiDailyFixTaskLimit.IsNull() && !data.AlertAiDailyFixTaskLimit.IsUnknown() {
        filters["alertAiDailyFixTaskLimit"] = LookupNumber(data.AlertAiDailyFixTaskLimit)
        filterNames = append(filterNames, "alert_ai_daily_fix_task_limit = "+data.AlertAiDailyFixTaskLimit.ValueBigFloat().String())
    }
    if !data.AlertAiInvestigationTimeLimitInMinutes.IsNull() && !data.AlertAiInvestigationTimeLimitInMinutes.IsUnknown() {
        filters["alertAiInvestigationTimeLimitInMinutes"] = LookupNumber(data.AlertAiInvestigationTimeLimitInMinutes)
        filterNames = append(filterNames, "alert_ai_investigation_time_limit_in_minutes = "+data.AlertAiInvestigationTimeLimitInMinutes.ValueBigFloat().String())
    }
    if !data.AlertAiMaxConcurrentInvestigations.IsNull() && !data.AlertAiMaxConcurrentInvestigations.IsUnknown() {
        filters["alertAiMaxConcurrentInvestigations"] = LookupNumber(data.AlertAiMaxConcurrentInvestigations)
        filterNames = append(filterNames, "alert_ai_max_concurrent_investigations = "+data.AlertAiMaxConcurrentInvestigations.ValueBigFloat().String())
    }
    if !data.AlertEpisodeNumberPrefix.IsNull() && !data.AlertEpisodeNumberPrefix.IsUnknown() {
        filters["alertEpisodeNumberPrefix"] = data.AlertEpisodeNumberPrefix.ValueString()
        filterNames = append(filterNames, "alert_episode_number_prefix = "+fmt.Sprintf("%q", data.AlertEpisodeNumberPrefix.ValueString()))
    }
    if !data.AlertEpisodeNumbersStartAt.IsNull() && !data.AlertEpisodeNumbersStartAt.IsUnknown() {
        filters["alertEpisodeNumbersStartAt"] = LookupNumber(data.AlertEpisodeNumbersStartAt)
        filterNames = append(filterNames, "alert_episode_numbers_start_at = "+data.AlertEpisodeNumbersStartAt.ValueBigFloat().String())
    }
    if !data.AlertInvestigationDedupeWindowMinutes.IsNull() && !data.AlertInvestigationDedupeWindowMinutes.IsUnknown() {
        filters["alertInvestigationDedupeWindowMinutes"] = LookupNumber(data.AlertInvestigationDedupeWindowMinutes)
        filterNames = append(filterNames, "alert_investigation_dedupe_window_minutes = "+data.AlertInvestigationDedupeWindowMinutes.ValueBigFloat().String())
    }
    if !data.AlertInvestigationMinimumSeverityId.IsNull() && !data.AlertInvestigationMinimumSeverityId.IsUnknown() {
        filters["alertInvestigationMinimumSeverityId"] = data.AlertInvestigationMinimumSeverityId.ValueString()
        filterNames = append(filterNames, "alert_investigation_minimum_severity_id = "+fmt.Sprintf("%q", data.AlertInvestigationMinimumSeverityId.ValueString()))
    }
    if !data.AlertNumberPrefix.IsNull() && !data.AlertNumberPrefix.IsUnknown() {
        filters["alertNumberPrefix"] = data.AlertNumberPrefix.ValueString()
        filterNames = append(filterNames, "alert_number_prefix = "+fmt.Sprintf("%q", data.AlertNumberPrefix.ValueString()))
    }
    if !data.AlertNumbersStartAt.IsNull() && !data.AlertNumbersStartAt.IsUnknown() {
        filters["alertNumbersStartAt"] = LookupNumber(data.AlertNumbersStartAt)
        filterNames = append(filterNames, "alert_numbers_start_at = "+data.AlertNumbersStartAt.ValueBigFloat().String())
    }
    if !data.AlertRetentionInDays.IsNull() && !data.AlertRetentionInDays.IsUnknown() {
        filters["alertRetentionInDays"] = LookupNumber(data.AlertRetentionInDays)
        filterNames = append(filterNames, "alert_retention_in_days = "+data.AlertRetentionInDays.ValueBigFloat().String())
    }
    if !data.AuditLogsRetentionInDays.IsNull() && !data.AuditLogsRetentionInDays.IsUnknown() {
        filters["auditLogsRetentionInDays"] = LookupNumber(data.AuditLogsRetentionInDays)
        filterNames = append(filterNames, "audit_logs_retention_in_days = "+data.AuditLogsRetentionInDays.ValueBigFloat().String())
    }
    if !data.AutoAiRechargeByBalanceInUsd.IsNull() && !data.AutoAiRechargeByBalanceInUsd.IsUnknown() {
        filters["autoAiRechargeByBalanceInUSD"] = LookupNumber(data.AutoAiRechargeByBalanceInUsd)
        filterNames = append(filterNames, "auto_ai_recharge_by_balance_in_usd = "+data.AutoAiRechargeByBalanceInUsd.ValueBigFloat().String())
    }
    if !data.AutoArchiveNonActionableExceptions.IsNull() && !data.AutoArchiveNonActionableExceptions.IsUnknown() {
        filters["autoArchiveNonActionableExceptions"] = data.AutoArchiveNonActionableExceptions.ValueBool()
        filterNames = append(filterNames, "auto_archive_non_actionable_exceptions = "+fmt.Sprintf("%t", data.AutoArchiveNonActionableExceptions.ValueBool()))
    }
    if !data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsNull() && !data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.IsUnknown() {
        filters["autoRechargeAiWhenCurrentBalanceFallsInUSD"] = LookupNumber(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd)
        filterNames = append(filterNames, "auto_recharge_ai_when_current_balance_falls_in_usd = "+data.AutoRechargeAiWhenCurrentBalanceFallsInUsd.ValueBigFloat().String())
    }
    if !data.AutoRechargeSmsOrCallByBalanceInUsd.IsNull() && !data.AutoRechargeSmsOrCallByBalanceInUsd.IsUnknown() {
        filters["autoRechargeSmsOrCallByBalanceInUSD"] = LookupNumber(data.AutoRechargeSmsOrCallByBalanceInUsd)
        filterNames = append(filterNames, "auto_recharge_sms_or_call_by_balance_in_usd = "+data.AutoRechargeSmsOrCallByBalanceInUsd.ValueBigFloat().String())
    }
    if !data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsNull() && !data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.IsUnknown() {
        filters["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"] = LookupNumber(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd)
        filterNames = append(filterNames, "auto_recharge_sms_or_call_when_current_balance_falls_in_usd = "+data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd.ValueBigFloat().String())
    }
    if !data.BillingMarketplace.IsNull() && !data.BillingMarketplace.IsUnknown() {
        filters["billingMarketplace"] = data.BillingMarketplace.ValueString()
        filterNames = append(filterNames, "billing_marketplace = "+fmt.Sprintf("%q", data.BillingMarketplace.ValueString()))
    }
    if !data.BusinessDetails.IsNull() && !data.BusinessDetails.IsUnknown() {
        filters["businessDetails"] = data.BusinessDetails.ValueString()
        filterNames = append(filterNames, "business_details = "+fmt.Sprintf("%q", data.BusinessDetails.ValueString()))
    }
    if !data.BusinessDetailsCountry.IsNull() && !data.BusinessDetailsCountry.IsUnknown() {
        filters["businessDetailsCountry"] = data.BusinessDetailsCountry.ValueString()
        filterNames = append(filterNames, "business_details_country = "+fmt.Sprintf("%q", data.BusinessDetailsCountry.ValueString()))
    }
    if !data.CallMessageTemplate.IsNull() && !data.CallMessageTemplate.IsUnknown() {
        filters["callMessageTemplate"] = data.CallMessageTemplate.ValueString()
        filterNames = append(filterNames, "call_message_template = "+fmt.Sprintf("%q", data.CallMessageTemplate.ValueString()))
    }
    if !data.CallVoice.IsNull() && !data.CallVoice.IsUnknown() {
        filters["callVoice"] = data.CallVoice.ValueString()
        filterNames = append(filterNames, "call_voice = "+fmt.Sprintf("%q", data.CallVoice.ValueString()))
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
    if !data.DataResidency.IsNull() && !data.DataResidency.IsUnknown() {
        filters["dataResidency"] = data.DataResidency.ValueString()
        filterNames = append(filterNames, "data_residency = "+fmt.Sprintf("%q", data.DataResidency.ValueString()))
    }
    if !data.DefaultMetricCardinalityBudget.IsNull() && !data.DefaultMetricCardinalityBudget.IsUnknown() {
        filters["defaultMetricCardinalityBudget"] = LookupNumber(data.DefaultMetricCardinalityBudget)
        filterNames = append(filterNames, "default_metric_cardinality_budget = "+data.DefaultMetricCardinalityBudget.ValueBigFloat().String())
    }
    if !data.DefaultNetworkTopologyLayout.IsNull() && !data.DefaultNetworkTopologyLayout.IsUnknown() {
        filters["defaultNetworkTopologyLayout"] = data.DefaultNetworkTopologyLayout.ValueString()
        filterNames = append(filterNames, "default_network_topology_layout = "+fmt.Sprintf("%q", data.DefaultNetworkTopologyLayout.ValueString()))
    }
    if !data.DefaultTelemetryRetentionInDays.IsNull() && !data.DefaultTelemetryRetentionInDays.IsUnknown() {
        filters["defaultTelemetryRetentionInDays"] = LookupNumber(data.DefaultTelemetryRetentionInDays)
        filterNames = append(filterNames, "default_telemetry_retention_in_days = "+data.DefaultTelemetryRetentionInDays.ValueBigFloat().String())
    }
    if !data.DetectVoicemailOnCalls.IsNull() && !data.DetectVoicemailOnCalls.IsUnknown() {
        filters["detectVoicemailOnCalls"] = data.DetectVoicemailOnCalls.ValueBool()
        filterNames = append(filterNames, "detect_voicemail_on_calls = "+fmt.Sprintf("%t", data.DetectVoicemailOnCalls.ValueBool()))
    }
    if !data.DisableDashboardRecording.IsNull() && !data.DisableDashboardRecording.IsUnknown() {
        filters["disableDashboardRecording"] = data.DisableDashboardRecording.ValueBool()
        filterNames = append(filterNames, "disable_dashboard_recording = "+fmt.Sprintf("%t", data.DisableDashboardRecording.ValueBool()))
    }
    if !data.DisableOnCallNotificationFallback.IsNull() && !data.DisableOnCallNotificationFallback.IsUnknown() {
        filters["disableOnCallNotificationFallback"] = data.DisableOnCallNotificationFallback.ValueBool()
        filterNames = append(filterNames, "disable_on_call_notification_fallback = "+fmt.Sprintf("%t", data.DisableOnCallNotificationFallback.ValueBool()))
    }
    if !data.DiscoveredDeviceRetentionInDays.IsNull() && !data.DiscoveredDeviceRetentionInDays.IsUnknown() {
        filters["discoveredDeviceRetentionInDays"] = LookupNumber(data.DiscoveredDeviceRetentionInDays)
        filterNames = append(filterNames, "discovered_device_retention_in_days = "+data.DiscoveredDeviceRetentionInDays.ValueBigFloat().String())
    }
    if !data.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsNull() && !data.DoNotAddGlobalProbesByDefaultOnNewMonitors.IsUnknown() {
        filters["doNotAddGlobalProbesByDefaultOnNewMonitors"] = data.DoNotAddGlobalProbesByDefaultOnNewMonitors.ValueBool()
        filterNames = append(filterNames, "do_not_add_global_probes_by_default_on_new_monitors = "+fmt.Sprintf("%t", data.DoNotAddGlobalProbesByDefaultOnNewMonitors.ValueBool()))
    }
    if !data.EnableAi.IsNull() && !data.EnableAi.IsUnknown() {
        filters["enableAi"] = data.EnableAi.ValueBool()
        filterNames = append(filterNames, "enable_ai = "+fmt.Sprintf("%t", data.EnableAi.ValueBool()))
    }
    if !data.EnableAiInsights.IsNull() && !data.EnableAiInsights.IsUnknown() {
        filters["enableAiInsights"] = data.EnableAiInsights.ValueBool()
        filterNames = append(filterNames, "enable_ai_insights = "+fmt.Sprintf("%t", data.EnableAiInsights.ValueBool()))
    }
    if !data.EnableAuditLogs.IsNull() && !data.EnableAuditLogs.IsUnknown() {
        filters["enableAuditLogs"] = data.EnableAuditLogs.ValueBool()
        filterNames = append(filterNames, "enable_audit_logs = "+fmt.Sprintf("%t", data.EnableAuditLogs.ValueBool()))
    }
    if !data.EnableAutoRechargeAiBalance.IsNull() && !data.EnableAutoRechargeAiBalance.IsUnknown() {
        filters["enableAutoRechargeAiBalance"] = data.EnableAutoRechargeAiBalance.ValueBool()
        filterNames = append(filterNames, "enable_auto_recharge_ai_balance = "+fmt.Sprintf("%t", data.EnableAutoRechargeAiBalance.ValueBool()))
    }
    if !data.EnableAutoRechargeSmsOrCallBalance.IsNull() && !data.EnableAutoRechargeSmsOrCallBalance.IsUnknown() {
        filters["enableAutoRechargeSmsOrCallBalance"] = data.EnableAutoRechargeSmsOrCallBalance.ValueBool()
        filterNames = append(filterNames, "enable_auto_recharge_sms_or_call_balance = "+fmt.Sprintf("%t", data.EnableAutoRechargeSmsOrCallBalance.ValueBool()))
    }
    if !data.EnableAutomaticAlertInvestigation.IsNull() && !data.EnableAutomaticAlertInvestigation.IsUnknown() {
        filters["enableAutomaticAlertInvestigation"] = data.EnableAutomaticAlertInvestigation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_alert_investigation = "+fmt.Sprintf("%t", data.EnableAutomaticAlertInvestigation.ValueBool()))
    }
    if !data.EnableAutomaticAlertRemediation.IsNull() && !data.EnableAutomaticAlertRemediation.IsUnknown() {
        filters["enableAutomaticAlertRemediation"] = data.EnableAutomaticAlertRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_alert_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticAlertRemediation.ValueBool()))
    }
    if !data.EnableAutomaticDataSecurityAi.IsNull() && !data.EnableAutomaticDataSecurityAi.IsUnknown() {
        filters["enableAutomaticDataSecurityAi"] = data.EnableAutomaticDataSecurityAi.ValueBool()
        filterNames = append(filterNames, "enable_automatic_data_security_ai = "+fmt.Sprintf("%t", data.EnableAutomaticDataSecurityAi.ValueBool()))
    }
    if !data.EnableAutomaticExceptionRemediation.IsNull() && !data.EnableAutomaticExceptionRemediation.IsUnknown() {
        filters["enableAutomaticExceptionRemediation"] = data.EnableAutomaticExceptionRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_exception_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticExceptionRemediation.ValueBool()))
    }
    if !data.EnableAutomaticIncidentInvestigation.IsNull() && !data.EnableAutomaticIncidentInvestigation.IsUnknown() {
        filters["enableAutomaticIncidentInvestigation"] = data.EnableAutomaticIncidentInvestigation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_incident_investigation = "+fmt.Sprintf("%t", data.EnableAutomaticIncidentInvestigation.ValueBool()))
    }
    if !data.EnableAutomaticIncidentRemediation.IsNull() && !data.EnableAutomaticIncidentRemediation.IsUnknown() {
        filters["enableAutomaticIncidentRemediation"] = data.EnableAutomaticIncidentRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_incident_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticIncidentRemediation.ValueBool()))
    }
    if !data.EnableAutomaticLogRemediation.IsNull() && !data.EnableAutomaticLogRemediation.IsUnknown() {
        filters["enableAutomaticLogRemediation"] = data.EnableAutomaticLogRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_log_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticLogRemediation.ValueBool()))
    }
    if !data.EnableAutomaticMetricRemediation.IsNull() && !data.EnableAutomaticMetricRemediation.IsUnknown() {
        filters["enableAutomaticMetricRemediation"] = data.EnableAutomaticMetricRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_metric_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticMetricRemediation.ValueBool()))
    }
    if !data.EnableAutomaticPostmortemDraft.IsNull() && !data.EnableAutomaticPostmortemDraft.IsUnknown() {
        filters["enableAutomaticPostmortemDraft"] = data.EnableAutomaticPostmortemDraft.ValueBool()
        filterNames = append(filterNames, "enable_automatic_postmortem_draft = "+fmt.Sprintf("%t", data.EnableAutomaticPostmortemDraft.ValueBool()))
    }
    if !data.EnableAutomaticProfileRemediation.IsNull() && !data.EnableAutomaticProfileRemediation.IsUnknown() {
        filters["enableAutomaticProfileRemediation"] = data.EnableAutomaticProfileRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_profile_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticProfileRemediation.ValueBool()))
    }
    if !data.EnableAutomaticSecurityCaseResponse.IsNull() && !data.EnableAutomaticSecurityCaseResponse.IsUnknown() {
        filters["enableAutomaticSecurityCaseResponse"] = data.EnableAutomaticSecurityCaseResponse.ValueBool()
        filterNames = append(filterNames, "enable_automatic_security_case_response = "+fmt.Sprintf("%t", data.EnableAutomaticSecurityCaseResponse.ValueBool()))
    }
    if !data.EnableAutomaticSecurityCaseTriage.IsNull() && !data.EnableAutomaticSecurityCaseTriage.IsUnknown() {
        filters["enableAutomaticSecurityCaseTriage"] = data.EnableAutomaticSecurityCaseTriage.ValueBool()
        filterNames = append(filterNames, "enable_automatic_security_case_triage = "+fmt.Sprintf("%t", data.EnableAutomaticSecurityCaseTriage.ValueBool()))
    }
    if !data.EnableAutomaticTraceRemediation.IsNull() && !data.EnableAutomaticTraceRemediation.IsUnknown() {
        filters["enableAutomaticTraceRemediation"] = data.EnableAutomaticTraceRemediation.ValueBool()
        filterNames = append(filterNames, "enable_automatic_trace_remediation = "+fmt.Sprintf("%t", data.EnableAutomaticTraceRemediation.ValueBool()))
    }
    if !data.EnableCallNotifications.IsNull() && !data.EnableCallNotifications.IsUnknown() {
        filters["enableCallNotifications"] = data.EnableCallNotifications.ValueBool()
        filterNames = append(filterNames, "enable_call_notifications = "+fmt.Sprintf("%t", data.EnableCallNotifications.ValueBool()))
    }
    if !data.EnableExceptionInsights.IsNull() && !data.EnableExceptionInsights.IsUnknown() {
        filters["enableExceptionInsights"] = data.EnableExceptionInsights.ValueBool()
        filterNames = append(filterNames, "enable_exception_insights = "+fmt.Sprintf("%t", data.EnableExceptionInsights.ValueBool()))
    }
    if !data.EnableInsightFixTasks.IsNull() && !data.EnableInsightFixTasks.IsUnknown() {
        filters["enableInsightFixTasks"] = data.EnableInsightFixTasks.ValueBool()
        filterNames = append(filterNames, "enable_insight_fix_tasks = "+fmt.Sprintf("%t", data.EnableInsightFixTasks.ValueBool()))
    }
    if !data.EnableLogInsights.IsNull() && !data.EnableLogInsights.IsUnknown() {
        filters["enableLogInsights"] = data.EnableLogInsights.ValueBool()
        filterNames = append(filterNames, "enable_log_insights = "+fmt.Sprintf("%t", data.EnableLogInsights.ValueBool()))
    }
    if !data.EnableMetricInsights.IsNull() && !data.EnableMetricInsights.IsUnknown() {
        filters["enableMetricInsights"] = data.EnableMetricInsights.ValueBool()
        filterNames = append(filterNames, "enable_metric_insights = "+fmt.Sprintf("%t", data.EnableMetricInsights.ValueBool()))
    }
    if !data.EnableProfileInsights.IsNull() && !data.EnableProfileInsights.IsUnknown() {
        filters["enableProfileInsights"] = data.EnableProfileInsights.ValueBool()
        filterNames = append(filterNames, "enable_profile_insights = "+fmt.Sprintf("%t", data.EnableProfileInsights.ValueBool()))
    }
    if !data.EnableSecurityCaseAiRespondsFirst.IsNull() && !data.EnableSecurityCaseAiRespondsFirst.IsUnknown() {
        filters["enableSecurityCaseAiRespondsFirst"] = data.EnableSecurityCaseAiRespondsFirst.ValueBool()
        filterNames = append(filterNames, "enable_security_case_ai_responds_first = "+fmt.Sprintf("%t", data.EnableSecurityCaseAiRespondsFirst.ValueBool()))
    }
    if !data.EnableSecurityRiskCases.IsNull() && !data.EnableSecurityRiskCases.IsUnknown() {
        filters["enableSecurityRiskCases"] = data.EnableSecurityRiskCases.ValueBool()
        filterNames = append(filterNames, "enable_security_risk_cases = "+fmt.Sprintf("%t", data.EnableSecurityRiskCases.ValueBool()))
    }
    if !data.EnableSmsNotifications.IsNull() && !data.EnableSmsNotifications.IsUnknown() {
        filters["enableSmsNotifications"] = data.EnableSmsNotifications.ValueBool()
        filterNames = append(filterNames, "enable_sms_notifications = "+fmt.Sprintf("%t", data.EnableSmsNotifications.ValueBool()))
    }
    if !data.EnableTelegramNotifications.IsNull() && !data.EnableTelegramNotifications.IsUnknown() {
        filters["enableTelegramNotifications"] = data.EnableTelegramNotifications.ValueBool()
        filterNames = append(filterNames, "enable_telegram_notifications = "+fmt.Sprintf("%t", data.EnableTelegramNotifications.ValueBool()))
    }
    if !data.EnableTraceInsights.IsNull() && !data.EnableTraceInsights.IsUnknown() {
        filters["enableTraceInsights"] = data.EnableTraceInsights.ValueBool()
        filterNames = append(filterNames, "enable_trace_insights = "+fmt.Sprintf("%t", data.EnableTraceInsights.ValueBool()))
    }
    if !data.EnableWhatsAppNotifications.IsNull() && !data.EnableWhatsAppNotifications.IsUnknown() {
        filters["enableWhatsAppNotifications"] = data.EnableWhatsAppNotifications.ValueBool()
        filterNames = append(filterNames, "enable_whats_app_notifications = "+fmt.Sprintf("%t", data.EnableWhatsAppNotifications.ValueBool()))
    }
    if !data.FinanceAccountingEmail.IsNull() && !data.FinanceAccountingEmail.IsUnknown() {
        filters["financeAccountingEmail"] = data.FinanceAccountingEmail.ValueString()
        filterNames = append(filterNames, "finance_accounting_email = "+fmt.Sprintf("%q", data.FinanceAccountingEmail.ValueString()))
    }
    if !data.GitHubAppInstallationId.IsNull() && !data.GitHubAppInstallationId.IsUnknown() {
        filters["gitHubAppInstallationId"] = data.GitHubAppInstallationId.ValueString()
        filterNames = append(filterNames, "git_hub_app_installation_id = "+fmt.Sprintf("%q", data.GitHubAppInstallationId.ValueString()))
    }
    if !data.IncidentAiDailyAutonomousTokenLimit.IsNull() && !data.IncidentAiDailyAutonomousTokenLimit.IsUnknown() {
        filters["incidentAiDailyAutonomousTokenLimit"] = LookupNumber(data.IncidentAiDailyAutonomousTokenLimit)
        filterNames = append(filterNames, "incident_ai_daily_autonomous_token_limit = "+data.IncidentAiDailyAutonomousTokenLimit.ValueBigFloat().String())
    }
    if !data.IncidentAiDailyFixTaskLimit.IsNull() && !data.IncidentAiDailyFixTaskLimit.IsUnknown() {
        filters["incidentAiDailyFixTaskLimit"] = LookupNumber(data.IncidentAiDailyFixTaskLimit)
        filterNames = append(filterNames, "incident_ai_daily_fix_task_limit = "+data.IncidentAiDailyFixTaskLimit.ValueBigFloat().String())
    }
    if !data.IncidentAiInvestigationTimeLimitInMinutes.IsNull() && !data.IncidentAiInvestigationTimeLimitInMinutes.IsUnknown() {
        filters["incidentAiInvestigationTimeLimitInMinutes"] = LookupNumber(data.IncidentAiInvestigationTimeLimitInMinutes)
        filterNames = append(filterNames, "incident_ai_investigation_time_limit_in_minutes = "+data.IncidentAiInvestigationTimeLimitInMinutes.ValueBigFloat().String())
    }
    if !data.IncidentAiMaxConcurrentInvestigations.IsNull() && !data.IncidentAiMaxConcurrentInvestigations.IsUnknown() {
        filters["incidentAiMaxConcurrentInvestigations"] = LookupNumber(data.IncidentAiMaxConcurrentInvestigations)
        filterNames = append(filterNames, "incident_ai_max_concurrent_investigations = "+data.IncidentAiMaxConcurrentInvestigations.ValueBigFloat().String())
    }
    if !data.IncidentEpisodeNumberPrefix.IsNull() && !data.IncidentEpisodeNumberPrefix.IsUnknown() {
        filters["incidentEpisodeNumberPrefix"] = data.IncidentEpisodeNumberPrefix.ValueString()
        filterNames = append(filterNames, "incident_episode_number_prefix = "+fmt.Sprintf("%q", data.IncidentEpisodeNumberPrefix.ValueString()))
    }
    if !data.IncidentEpisodeNumbersStartAt.IsNull() && !data.IncidentEpisodeNumbersStartAt.IsUnknown() {
        filters["incidentEpisodeNumbersStartAt"] = LookupNumber(data.IncidentEpisodeNumbersStartAt)
        filterNames = append(filterNames, "incident_episode_numbers_start_at = "+data.IncidentEpisodeNumbersStartAt.ValueBigFloat().String())
    }
    if !data.IncidentInvestigationDedupeWindowMinutes.IsNull() && !data.IncidentInvestigationDedupeWindowMinutes.IsUnknown() {
        filters["incidentInvestigationDedupeWindowMinutes"] = LookupNumber(data.IncidentInvestigationDedupeWindowMinutes)
        filterNames = append(filterNames, "incident_investigation_dedupe_window_minutes = "+data.IncidentInvestigationDedupeWindowMinutes.ValueBigFloat().String())
    }
    if !data.IncidentInvestigationMinimumSeverityId.IsNull() && !data.IncidentInvestigationMinimumSeverityId.IsUnknown() {
        filters["incidentInvestigationMinimumSeverityId"] = data.IncidentInvestigationMinimumSeverityId.ValueString()
        filterNames = append(filterNames, "incident_investigation_minimum_severity_id = "+fmt.Sprintf("%q", data.IncidentInvestigationMinimumSeverityId.ValueString()))
    }
    if !data.IncidentNumberPrefix.IsNull() && !data.IncidentNumberPrefix.IsUnknown() {
        filters["incidentNumberPrefix"] = data.IncidentNumberPrefix.ValueString()
        filterNames = append(filterNames, "incident_number_prefix = "+fmt.Sprintf("%q", data.IncidentNumberPrefix.ValueString()))
    }
    if !data.IncidentNumbersStartAt.IsNull() && !data.IncidentNumbersStartAt.IsUnknown() {
        filters["incidentNumbersStartAt"] = LookupNumber(data.IncidentNumbersStartAt)
        filterNames = append(filterNames, "incident_numbers_start_at = "+data.IncidentNumbersStartAt.ValueBigFloat().String())
    }
    if !data.IncidentRetentionInDays.IsNull() && !data.IncidentRetentionInDays.IsUnknown() {
        filters["incidentRetentionInDays"] = LookupNumber(data.IncidentRetentionInDays)
        filterNames = append(filterNames, "incident_retention_in_days = "+data.IncidentRetentionInDays.ValueBigFloat().String())
    }
    if !data.IsFeatureFlagMonitorGroupsEnabled.IsNull() && !data.IsFeatureFlagMonitorGroupsEnabled.IsUnknown() {
        filters["isFeatureFlagMonitorGroupsEnabled"] = data.IsFeatureFlagMonitorGroupsEnabled.ValueBool()
        filterNames = append(filterNames, "is_feature_flag_monitor_groups_enabled = "+fmt.Sprintf("%t", data.IsFeatureFlagMonitorGroupsEnabled.ValueBool()))
    }
    if !data.IsSessionReplayAllowed.IsNull() && !data.IsSessionReplayAllowed.IsUnknown() {
        filters["isSessionReplayAllowed"] = data.IsSessionReplayAllowed.ValueBool()
        filterNames = append(filterNames, "is_session_replay_allowed = "+fmt.Sprintf("%t", data.IsSessionReplayAllowed.ValueBool()))
    }
    if !data.KeepIncidentsWithCompletedPostmortem.IsNull() && !data.KeepIncidentsWithCompletedPostmortem.IsUnknown() {
        filters["keepIncidentsWithCompletedPostmortem"] = data.KeepIncidentsWithCompletedPostmortem.ValueBool()
        filterNames = append(filterNames, "keep_incidents_with_completed_postmortem = "+fmt.Sprintf("%t", data.KeepIncidentsWithCompletedPostmortem.ValueBool()))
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
    if !data.LetCustomerSupportAccessProject.IsNull() && !data.LetCustomerSupportAccessProject.IsUnknown() {
        filters["letCustomerSupportAccessProject"] = data.LetCustomerSupportAccessProject.ValueBool()
        filterNames = append(filterNames, "let_customer_support_access_project = "+fmt.Sprintf("%t", data.LetCustomerSupportAccessProject.ValueBool()))
    }
    if !data.LimitAlertsToOneEpisode.IsNull() && !data.LimitAlertsToOneEpisode.IsUnknown() {
        filters["limitAlertsToOneEpisode"] = data.LimitAlertsToOneEpisode.ValueBool()
        filterNames = append(filterNames, "limit_alerts_to_one_episode = "+fmt.Sprintf("%t", data.LimitAlertsToOneEpisode.ValueBool()))
    }
    if !data.LimitIncidentsToOneEpisode.IsNull() && !data.LimitIncidentsToOneEpisode.IsUnknown() {
        filters["limitIncidentsToOneEpisode"] = data.LimitIncidentsToOneEpisode.ValueBool()
        filterNames = append(filterNames, "limit_incidents_to_one_episode = "+fmt.Sprintf("%t", data.LimitIncidentsToOneEpisode.ValueBool()))
    }
    if !data.LimitOnCallSmsAndCalls.IsNull() && !data.LimitOnCallSmsAndCalls.IsUnknown() {
        filters["limitOnCallSmsAndCalls"] = data.LimitOnCallSmsAndCalls.ValueBool()
        filterNames = append(filterNames, "limit_on_call_sms_and_calls = "+fmt.Sprintf("%t", data.LimitOnCallSmsAndCalls.ValueBool()))
    }
    if !data.LogsDailyIngestionBudgetInGb.IsNull() && !data.LogsDailyIngestionBudgetInGb.IsUnknown() {
        filters["logsDailyIngestionBudgetInGB"] = LookupNumber(data.LogsDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "logs_daily_ingestion_budget_in_gb = "+data.LogsDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.LogsIngestionRateLimitInMbPerSecond.IsNull() && !data.LogsIngestionRateLimitInMbPerSecond.IsUnknown() {
        filters["logsIngestionRateLimitInMBPerSecond"] = LookupNumber(data.LogsIngestionRateLimitInMbPerSecond)
        filterNames = append(filterNames, "logs_ingestion_rate_limit_in_mb_per_second = "+data.LogsIngestionRateLimitInMbPerSecond.ValueBigFloat().String())
    }
    if !data.ManageSignInWithSso.IsNull() && !data.ManageSignInWithSso.IsUnknown() {
        filters["manageSignInWithSso"] = data.ManageSignInWithSso.ValueBool()
        filterNames = append(filterNames, "manage_sign_in_with_sso = "+fmt.Sprintf("%t", data.ManageSignInWithSso.ValueBool()))
    }
    if !data.MarkSecurityCaseContainedWhenVerified.IsNull() && !data.MarkSecurityCaseContainedWhenVerified.IsUnknown() {
        filters["markSecurityCaseContainedWhenVerified"] = data.MarkSecurityCaseContainedWhenVerified.ValueBool()
        filterNames = append(filterNames, "mark_security_case_contained_when_verified = "+fmt.Sprintf("%t", data.MarkSecurityCaseContainedWhenVerified.ValueBool()))
    }
    if !data.MaxTelemetryRetentionInDays.IsNull() && !data.MaxTelemetryRetentionInDays.IsUnknown() {
        filters["maxTelemetryRetentionInDays"] = LookupNumber(data.MaxTelemetryRetentionInDays)
        filterNames = append(filterNames, "max_telemetry_retention_in_days = "+data.MaxTelemetryRetentionInDays.ValueBigFloat().String())
    }
    if !data.MetricsDailyIngestionBudgetInGb.IsNull() && !data.MetricsDailyIngestionBudgetInGb.IsUnknown() {
        filters["metricsDailyIngestionBudgetInGB"] = LookupNumber(data.MetricsDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "metrics_daily_ingestion_budget_in_gb = "+data.MetricsDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.MetricsIngestionRateLimitInMbPerSecond.IsNull() && !data.MetricsIngestionRateLimitInMbPerSecond.IsUnknown() {
        filters["metricsIngestionRateLimitInMBPerSecond"] = LookupNumber(data.MetricsIngestionRateLimitInMbPerSecond)
        filterNames = append(filterNames, "metrics_ingestion_rate_limit_in_mb_per_second = "+data.MetricsIngestionRateLimitInMbPerSecond.ValueBigFloat().String())
    }
    if !data.Name.IsNull() && !data.Name.IsUnknown() {
        filters["name"] = data.Name.ValueString()
        filterNames = append(filterNames, "name = "+fmt.Sprintf("%q", data.Name.ValueString()))
    }
    if !data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsNull() && !data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.IsUnknown() {
        filters["notifyStatusPageSubscribersOfNewIncidentsByDefault"] = data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.ValueBool()
        filterNames = append(filterNames, "notify_status_page_subscribers_of_new_incidents_by_default = "+fmt.Sprintf("%t", data.NotifyStatusPageSubscribersOfNewIncidentsByDefault.ValueBool()))
    }
    if !data.OnCallLimitMinutes.IsNull() && !data.OnCallLimitMinutes.IsUnknown() {
        filters["onCallLimitMinutes"] = LookupNumber(data.OnCallLimitMinutes)
        filterNames = append(filterNames, "on_call_limit_minutes = "+data.OnCallLimitMinutes.ValueBigFloat().String())
    }
    if !data.OnCallPhoneCallLimit.IsNull() && !data.OnCallPhoneCallLimit.IsUnknown() {
        filters["onCallPhoneCallLimit"] = LookupNumber(data.OnCallPhoneCallLimit)
        filterNames = append(filterNames, "on_call_phone_call_limit = "+data.OnCallPhoneCallLimit.ValueBigFloat().String())
    }
    if !data.OnCallSmsLimit.IsNull() && !data.OnCallSmsLimit.IsUnknown() {
        filters["onCallSmsLimit"] = LookupNumber(data.OnCallSmsLimit)
        filterNames = append(filterNames, "on_call_sms_limit = "+data.OnCallSmsLimit.ValueBigFloat().String())
    }
    if !data.PaymentProviderCustomerId.IsNull() && !data.PaymentProviderCustomerId.IsUnknown() {
        filters["paymentProviderCustomerId"] = data.PaymentProviderCustomerId.ValueString()
        filterNames = append(filterNames, "payment_provider_customer_id = "+fmt.Sprintf("%q", data.PaymentProviderCustomerId.ValueString()))
    }
    if !data.PaymentProviderMeteredSubscriptionId.IsNull() && !data.PaymentProviderMeteredSubscriptionId.IsUnknown() {
        filters["paymentProviderMeteredSubscriptionId"] = data.PaymentProviderMeteredSubscriptionId.ValueString()
        filterNames = append(filterNames, "payment_provider_metered_subscription_id = "+fmt.Sprintf("%q", data.PaymentProviderMeteredSubscriptionId.ValueString()))
    }
    if !data.PaymentProviderMeteredSubscriptionStatus.IsNull() && !data.PaymentProviderMeteredSubscriptionStatus.IsUnknown() {
        filters["paymentProviderMeteredSubscriptionStatus"] = data.PaymentProviderMeteredSubscriptionStatus.ValueString()
        filterNames = append(filterNames, "payment_provider_metered_subscription_status = "+fmt.Sprintf("%q", data.PaymentProviderMeteredSubscriptionStatus.ValueString()))
    }
    if !data.PaymentProviderPlanId.IsNull() && !data.PaymentProviderPlanId.IsUnknown() {
        filters["paymentProviderPlanId"] = data.PaymentProviderPlanId.ValueString()
        filterNames = append(filterNames, "payment_provider_plan_id = "+fmt.Sprintf("%q", data.PaymentProviderPlanId.ValueString()))
    }
    if !data.PaymentProviderPromoCode.IsNull() && !data.PaymentProviderPromoCode.IsUnknown() {
        filters["paymentProviderPromoCode"] = data.PaymentProviderPromoCode.ValueString()
        filterNames = append(filterNames, "payment_provider_promo_code = "+fmt.Sprintf("%q", data.PaymentProviderPromoCode.ValueString()))
    }
    if !data.PaymentProviderSubscriptionId.IsNull() && !data.PaymentProviderSubscriptionId.IsUnknown() {
        filters["paymentProviderSubscriptionId"] = data.PaymentProviderSubscriptionId.ValueString()
        filterNames = append(filterNames, "payment_provider_subscription_id = "+fmt.Sprintf("%q", data.PaymentProviderSubscriptionId.ValueString()))
    }
    if !data.PaymentProviderSubscriptionSeats.IsNull() && !data.PaymentProviderSubscriptionSeats.IsUnknown() {
        filters["paymentProviderSubscriptionSeats"] = LookupNumber(data.PaymentProviderSubscriptionSeats)
        filterNames = append(filterNames, "payment_provider_subscription_seats = "+data.PaymentProviderSubscriptionSeats.ValueBigFloat().String())
    }
    if !data.PaymentProviderSubscriptionStatus.IsNull() && !data.PaymentProviderSubscriptionStatus.IsUnknown() {
        filters["paymentProviderSubscriptionStatus"] = data.PaymentProviderSubscriptionStatus.ValueString()
        filterNames = append(filterNames, "payment_provider_subscription_status = "+fmt.Sprintf("%q", data.PaymentProviderSubscriptionStatus.ValueString()))
    }
    if !data.PlanName.IsNull() && !data.PlanName.IsUnknown() {
        filters["planName"] = data.PlanName.ValueString()
        filterNames = append(filterNames, "plan_name = "+fmt.Sprintf("%q", data.PlanName.ValueString()))
    }
    if !data.ProfilesDailyIngestionBudgetInGb.IsNull() && !data.ProfilesDailyIngestionBudgetInGb.IsUnknown() {
        filters["profilesDailyIngestionBudgetInGB"] = LookupNumber(data.ProfilesDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "profiles_daily_ingestion_budget_in_gb = "+data.ProfilesDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.ProfilesIngestionRateLimitInMbPerSecond.IsNull() && !data.ProfilesIngestionRateLimitInMbPerSecond.IsUnknown() {
        filters["profilesIngestionRateLimitInMBPerSecond"] = LookupNumber(data.ProfilesIngestionRateLimitInMbPerSecond)
        filterNames = append(filterNames, "profiles_ingestion_rate_limit_in_mb_per_second = "+data.ProfilesIngestionRateLimitInMbPerSecond.ValueBigFloat().String())
    }
    if !data.ProjectLogsDailyIngestionBudgetInGb.IsNull() && !data.ProjectLogsDailyIngestionBudgetInGb.IsUnknown() {
        filters["projectLogsDailyIngestionBudgetInGB"] = LookupNumber(data.ProjectLogsDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "project_logs_daily_ingestion_budget_in_gb = "+data.ProjectLogsDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.ProjectMetricsDailyIngestionBudgetInGb.IsNull() && !data.ProjectMetricsDailyIngestionBudgetInGb.IsUnknown() {
        filters["projectMetricsDailyIngestionBudgetInGB"] = LookupNumber(data.ProjectMetricsDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "project_metrics_daily_ingestion_budget_in_gb = "+data.ProjectMetricsDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.ProjectProfilesDailyIngestionBudgetInGb.IsNull() && !data.ProjectProfilesDailyIngestionBudgetInGb.IsUnknown() {
        filters["projectProfilesDailyIngestionBudgetInGB"] = LookupNumber(data.ProjectProfilesDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "project_profiles_daily_ingestion_budget_in_gb = "+data.ProjectProfilesDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.ProjectSecurityEventsDailyIngestionBudgetInGb.IsNull() && !data.ProjectSecurityEventsDailyIngestionBudgetInGb.IsUnknown() {
        filters["projectSecurityEventsDailyIngestionBudgetInGB"] = LookupNumber(data.ProjectSecurityEventsDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "project_security_events_daily_ingestion_budget_in_gb = "+data.ProjectSecurityEventsDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.ProjectTracesDailyIngestionBudgetInGb.IsNull() && !data.ProjectTracesDailyIngestionBudgetInGb.IsUnknown() {
        filters["projectTracesDailyIngestionBudgetInGB"] = LookupNumber(data.ProjectTracesDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "project_traces_daily_ingestion_budget_in_gb = "+data.ProjectTracesDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.PublishTelemetryUsageMetrics.IsNull() && !data.PublishTelemetryUsageMetrics.IsUnknown() {
        filters["publishTelemetryUsageMetrics"] = data.PublishTelemetryUsageMetrics.ValueBool()
        filterNames = append(filterNames, "publish_telemetry_usage_metrics = "+fmt.Sprintf("%t", data.PublishTelemetryUsageMetrics.ValueBool()))
    }
    if !data.RecordAndTranscribeIncidentCalls.IsNull() && !data.RecordAndTranscribeIncidentCalls.IsUnknown() {
        filters["recordAndTranscribeIncidentCalls"] = data.RecordAndTranscribeIncidentCalls.ValueBool()
        filterNames = append(filterNames, "record_and_transcribe_incident_calls = "+fmt.Sprintf("%t", data.RecordAndTranscribeIncidentCalls.ValueBool()))
    }
    if !data.RequireApprovalForIncidentPublicNotes.IsNull() && !data.RequireApprovalForIncidentPublicNotes.IsUnknown() {
        filters["requireApprovalForIncidentPublicNotes"] = data.RequireApprovalForIncidentPublicNotes.ValueBool()
        filterNames = append(filterNames, "require_approval_for_incident_public_notes = "+fmt.Sprintf("%t", data.RequireApprovalForIncidentPublicNotes.ValueBool()))
    }
    if !data.RequireApprovalForScheduledMaintenancePublicNotes.IsNull() && !data.RequireApprovalForScheduledMaintenancePublicNotes.IsUnknown() {
        filters["requireApprovalForScheduledMaintenancePublicNotes"] = data.RequireApprovalForScheduledMaintenancePublicNotes.ValueBool()
        filterNames = append(filterNames, "require_approval_for_scheduled_maintenance_public_notes = "+fmt.Sprintf("%t", data.RequireApprovalForScheduledMaintenancePublicNotes.ValueBool()))
    }
    if !data.RequireIncomingRequestSecret.IsNull() && !data.RequireIncomingRequestSecret.IsUnknown() {
        filters["requireIncomingRequestSecret"] = data.RequireIncomingRequestSecret.ValueBool()
        filterNames = append(filterNames, "require_incoming_request_secret = "+fmt.Sprintf("%t", data.RequireIncomingRequestSecret.ValueBool()))
    }
    if !data.RequireOnCallPolicyWhenDeclaringIncident.IsNull() && !data.RequireOnCallPolicyWhenDeclaringIncident.IsUnknown() {
        filters["requireOnCallPolicyWhenDeclaringIncident"] = data.RequireOnCallPolicyWhenDeclaringIncident.ValueBool()
        filterNames = append(filterNames, "require_on_call_policy_when_declaring_incident = "+fmt.Sprintf("%t", data.RequireOnCallPolicyWhenDeclaringIncident.ValueBool()))
    }
    if !data.RequirePhoneMethodForOnCall.IsNull() && !data.RequirePhoneMethodForOnCall.IsUnknown() {
        filters["requirePhoneMethodForOnCall"] = data.RequirePhoneMethodForOnCall.ValueBool()
        filterNames = append(filterNames, "require_phone_method_for_on_call = "+fmt.Sprintf("%t", data.RequirePhoneMethodForOnCall.ValueBool()))
    }
    if !data.RequireSsoForLogin.IsNull() && !data.RequireSsoForLogin.IsUnknown() {
        filters["requireSsoForLogin"] = data.RequireSsoForLogin.ValueBool()
        filterNames = append(filterNames, "require_sso_for_login = "+fmt.Sprintf("%t", data.RequireSsoForLogin.ValueBool()))
    }
    if !data.RequireSsoWithSsoProviderId.IsNull() && !data.RequireSsoWithSsoProviderId.IsUnknown() {
        filters["requireSsoWithSsoProviderId"] = data.RequireSsoWithSsoProviderId.ValueString()
        filterNames = append(filterNames, "require_sso_with_sso_provider_id = "+fmt.Sprintf("%q", data.RequireSsoWithSsoProviderId.ValueString()))
    }
    if !data.RequireTwoApprovalsForRiskierFixes.IsNull() && !data.RequireTwoApprovalsForRiskierFixes.IsUnknown() {
        filters["requireTwoApprovalsForRiskierFixes"] = data.RequireTwoApprovalsForRiskierFixes.ValueBool()
        filterNames = append(filterNames, "require_two_approvals_for_riskier_fixes = "+fmt.Sprintf("%t", data.RequireTwoApprovalsForRiskierFixes.ValueBool()))
    }
    if !data.RequireUniqueNames.IsNull() && !data.RequireUniqueNames.IsUnknown() {
        filters["requireUniqueNames"] = data.RequireUniqueNames.ValueBool()
        filterNames = append(filterNames, "require_unique_names = "+fmt.Sprintf("%t", data.RequireUniqueNames.ValueBool()))
    }
    if !data.ResellerId.IsNull() && !data.ResellerId.IsUnknown() {
        filters["resellerId"] = data.ResellerId.ValueString()
        filterNames = append(filterNames, "reseller_id = "+fmt.Sprintf("%q", data.ResellerId.ValueString()))
    }
    if !data.ResellerPlanId.IsNull() && !data.ResellerPlanId.IsUnknown() {
        filters["resellerPlanId"] = data.ResellerPlanId.ValueString()
        filterNames = append(filterNames, "reseller_plan_id = "+fmt.Sprintf("%q", data.ResellerPlanId.ValueString()))
    }
    if !data.ResolveIncidentWhenAllLinkedAlertsResolved.IsNull() && !data.ResolveIncidentWhenAllLinkedAlertsResolved.IsUnknown() {
        filters["resolveIncidentWhenAllLinkedAlertsResolved"] = data.ResolveIncidentWhenAllLinkedAlertsResolved.ValueBool()
        filterNames = append(filterNames, "resolve_incident_when_all_linked_alerts_resolved = "+fmt.Sprintf("%t", data.ResolveIncidentWhenAllLinkedAlertsResolved.ValueBool()))
    }
    if !data.ResolveLinkedAlertsWhenIncidentResolved.IsNull() && !data.ResolveLinkedAlertsWhenIncidentResolved.IsUnknown() {
        filters["resolveLinkedAlertsWhenIncidentResolved"] = data.ResolveLinkedAlertsWhenIncidentResolved.ValueBool()
        filterNames = append(filterNames, "resolve_linked_alerts_when_incident_resolved = "+fmt.Sprintf("%t", data.ResolveLinkedAlertsWhenIncidentResolved.ValueBool()))
    }
    if !data.ScheduledMaintenanceNumberPrefix.IsNull() && !data.ScheduledMaintenanceNumberPrefix.IsUnknown() {
        filters["scheduledMaintenanceNumberPrefix"] = data.ScheduledMaintenanceNumberPrefix.ValueString()
        filterNames = append(filterNames, "scheduled_maintenance_number_prefix = "+fmt.Sprintf("%q", data.ScheduledMaintenanceNumberPrefix.ValueString()))
    }
    if !data.ScheduledMaintenanceNumbersStartAt.IsNull() && !data.ScheduledMaintenanceNumbersStartAt.IsUnknown() {
        filters["scheduledMaintenanceNumbersStartAt"] = LookupNumber(data.ScheduledMaintenanceNumbersStartAt)
        filterNames = append(filterNames, "scheduled_maintenance_numbers_start_at = "+data.ScheduledMaintenanceNumbersStartAt.ValueBigFloat().String())
    }
    if !data.SecurityAccessLogFormat.IsNull() && !data.SecurityAccessLogFormat.IsUnknown() {
        filters["securityAccessLogFormat"] = data.SecurityAccessLogFormat.ValueString()
        filterNames = append(filterNames, "security_access_log_format = "+fmt.Sprintf("%q", data.SecurityAccessLogFormat.ValueString()))
    }
    if !data.SecurityAutomaticResponseMaxBlocksPerHour.IsNull() && !data.SecurityAutomaticResponseMaxBlocksPerHour.IsUnknown() {
        filters["securityAutomaticResponseMaxBlocksPerHour"] = LookupNumber(data.SecurityAutomaticResponseMaxBlocksPerHour)
        filterNames = append(filterNames, "security_automatic_response_max_blocks_per_hour = "+data.SecurityAutomaticResponseMaxBlocksPerHour.ValueBigFloat().String())
    }
    if !data.SecurityCaseAiAccountsMode.IsNull() && !data.SecurityCaseAiAccountsMode.IsUnknown() {
        filters["securityCaseAiAccountsMode"] = data.SecurityCaseAiAccountsMode.ValueString()
        filterNames = append(filterNames, "security_case_ai_accounts_mode = "+fmt.Sprintf("%q", data.SecurityCaseAiAccountsMode.ValueString()))
    }
    if !data.SecurityCaseAiCaseMode.IsNull() && !data.SecurityCaseAiCaseMode.IsUnknown() {
        filters["securityCaseAiCaseMode"] = data.SecurityCaseAiCaseMode.ValueString()
        filterNames = append(filterNames, "security_case_ai_case_mode = "+fmt.Sprintf("%q", data.SecurityCaseAiCaseMode.ValueString()))
    }
    if !data.SecurityCaseAiCloseMode.IsNull() && !data.SecurityCaseAiCloseMode.IsUnknown() {
        filters["securityCaseAiCloseMode"] = data.SecurityCaseAiCloseMode.ValueString()
        filterNames = append(filterNames, "security_case_ai_close_mode = "+fmt.Sprintf("%q", data.SecurityCaseAiCloseMode.ValueString()))
    }
    if !data.SecurityCaseAiCodeMode.IsNull() && !data.SecurityCaseAiCodeMode.IsUnknown() {
        filters["securityCaseAiCodeMode"] = data.SecurityCaseAiCodeMode.ValueString()
        filterNames = append(filterNames, "security_case_ai_code_mode = "+fmt.Sprintf("%q", data.SecurityCaseAiCodeMode.ValueString()))
    }
    if !data.SecurityCaseAiEdgeMode.IsNull() && !data.SecurityCaseAiEdgeMode.IsUnknown() {
        filters["securityCaseAiEdgeMode"] = data.SecurityCaseAiEdgeMode.ValueString()
        filterNames = append(filterNames, "security_case_ai_edge_mode = "+fmt.Sprintf("%q", data.SecurityCaseAiEdgeMode.ValueString()))
    }
    if !data.SecurityCaseAiHoldBelowPriorityId.IsNull() && !data.SecurityCaseAiHoldBelowPriorityId.IsUnknown() {
        filters["securityCaseAiHoldBelowPriorityId"] = data.SecurityCaseAiHoldBelowPriorityId.ValueString()
        filterNames = append(filterNames, "security_case_ai_hold_below_priority_id = "+fmt.Sprintf("%q", data.SecurityCaseAiHoldBelowPriorityId.ValueString()))
    }
    if !data.SecurityCaseAiHoldMinutes.IsNull() && !data.SecurityCaseAiHoldMinutes.IsUnknown() {
        filters["securityCaseAiHoldMinutes"] = LookupNumber(data.SecurityCaseAiHoldMinutes)
        filterNames = append(filterNames, "security_case_ai_hold_minutes = "+data.SecurityCaseAiHoldMinutes.ValueBigFloat().String())
    }
    if !data.SecurityCaseAiHostsMode.IsNull() && !data.SecurityCaseAiHostsMode.IsUnknown() {
        filters["securityCaseAiHostsMode"] = data.SecurityCaseAiHostsMode.ValueString()
        filterNames = append(filterNames, "security_case_ai_hosts_mode = "+fmt.Sprintf("%q", data.SecurityCaseAiHostsMode.ValueString()))
    }
    if !data.SecurityCaseNumberPrefix.IsNull() && !data.SecurityCaseNumberPrefix.IsUnknown() {
        filters["securityCaseNumberPrefix"] = data.SecurityCaseNumberPrefix.ValueString()
        filterNames = append(filterNames, "security_case_number_prefix = "+fmt.Sprintf("%q", data.SecurityCaseNumberPrefix.ValueString()))
    }
    if !data.SecurityCaseNumbersStartAt.IsNull() && !data.SecurityCaseNumbersStartAt.IsUnknown() {
        filters["securityCaseNumbersStartAt"] = LookupNumber(data.SecurityCaseNumbersStartAt)
        filterNames = append(filterNames, "security_case_numbers_start_at = "+data.SecurityCaseNumbersStartAt.ValueBigFloat().String())
    }
    if !data.SecurityEventsDailyIngestionBudgetInGb.IsNull() && !data.SecurityEventsDailyIngestionBudgetInGb.IsUnknown() {
        filters["securityEventsDailyIngestionBudgetInGB"] = LookupNumber(data.SecurityEventsDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "security_events_daily_ingestion_budget_in_gb = "+data.SecurityEventsDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.SecurityEventsIngestionRateLimitInMbPerSecond.IsNull() && !data.SecurityEventsIngestionRateLimitInMbPerSecond.IsUnknown() {
        filters["securityEventsIngestionRateLimitInMBPerSecond"] = LookupNumber(data.SecurityEventsIngestionRateLimitInMbPerSecond)
        filterNames = append(filterNames, "security_events_ingestion_rate_limit_in_mb_per_second = "+data.SecurityEventsIngestionRateLimitInMbPerSecond.ValueBigFloat().String())
    }
    if !data.SecurityReadAccessLogForwardedFor.IsNull() && !data.SecurityReadAccessLogForwardedFor.IsUnknown() {
        filters["securityReadAccessLogForwardedFor"] = data.SecurityReadAccessLogForwardedFor.ValueBool()
        filterNames = append(filterNames, "security_read_access_log_forwarded_for = "+fmt.Sprintf("%t", data.SecurityReadAccessLogForwardedFor.ValueBool()))
    }
    if !data.SecurityRiskCaseThreshold.IsNull() && !data.SecurityRiskCaseThreshold.IsUnknown() {
        filters["securityRiskCaseThreshold"] = LookupNumber(data.SecurityRiskCaseThreshold)
        filterNames = append(filterNames, "security_risk_case_threshold = "+data.SecurityRiskCaseThreshold.ValueBigFloat().String())
    }
    if !data.SecurityTrustOwnLoadBalancers.IsNull() && !data.SecurityTrustOwnLoadBalancers.IsUnknown() {
        filters["securityTrustOwnLoadBalancers"] = data.SecurityTrustOwnLoadBalancers.ValueBool()
        filterNames = append(filterNames, "security_trust_own_load_balancers = "+fmt.Sprintf("%t", data.SecurityTrustOwnLoadBalancers.ValueBool()))
    }
    if !data.SecurityTrustPrivateAddresses.IsNull() && !data.SecurityTrustPrivateAddresses.IsUnknown() {
        filters["securityTrustPrivateAddresses"] = data.SecurityTrustPrivateAddresses.ValueBool()
        filterNames = append(filterNames, "security_trust_private_addresses = "+fmt.Sprintf("%t", data.SecurityTrustPrivateAddresses.ValueBool()))
    }
    if !data.SecurityTrustedProxies.IsNull() && !data.SecurityTrustedProxies.IsUnknown() {
        filters["securityTrustedProxies"] = data.SecurityTrustedProxies.ValueString()
        filterNames = append(filterNames, "security_trusted_proxies = "+fmt.Sprintf("%q", data.SecurityTrustedProxies.ValueString()))
    }
    if !data.SendInvoicesByEmail.IsNull() && !data.SendInvoicesByEmail.IsUnknown() {
        filters["sendInvoicesByEmail"] = data.SendInvoicesByEmail.ValueBool()
        filterNames = append(filterNames, "send_invoices_by_email = "+fmt.Sprintf("%t", data.SendInvoicesByEmail.ValueBool()))
    }
    if !data.Slug.IsNull() && !data.Slug.IsUnknown() {
        filters["slug"] = data.Slug.ValueString()
        filterNames = append(filterNames, "slug = "+fmt.Sprintf("%q", data.Slug.ValueString()))
    }
    if !data.SmsOrCallCurrentBalanceInUsdCents.IsNull() && !data.SmsOrCallCurrentBalanceInUsdCents.IsUnknown() {
        filters["smsOrCallCurrentBalanceInUSDCents"] = LookupNumber(data.SmsOrCallCurrentBalanceInUsdCents)
        filterNames = append(filterNames, "sms_or_call_current_balance_in_usd_cents = "+data.SmsOrCallCurrentBalanceInUsdCents.ValueBigFloat().String())
    }
    if !data.StartIncidentsDeclaredByHandAcknowledged.IsNull() && !data.StartIncidentsDeclaredByHandAcknowledged.IsUnknown() {
        filters["startIncidentsDeclaredByHandAcknowledged"] = data.StartIncidentsDeclaredByHandAcknowledged.ValueBool()
        filterNames = append(filterNames, "start_incidents_declared_by_hand_acknowledged = "+fmt.Sprintf("%t", data.StartIncidentsDeclaredByHandAcknowledged.ValueBool()))
    }
    if !data.StoreSystemEventsInAuditLogs.IsNull() && !data.StoreSystemEventsInAuditLogs.IsUnknown() {
        filters["storeSystemEventsInAuditLogs"] = data.StoreSystemEventsInAuditLogs.ValueBool()
        filterNames = append(filterNames, "store_system_events_in_audit_logs = "+fmt.Sprintf("%t", data.StoreSystemEventsInAuditLogs.ValueBool()))
    }
    if !data.TotalDailyIngestionBudgetInGb.IsNull() && !data.TotalDailyIngestionBudgetInGb.IsUnknown() {
        filters["totalDailyIngestionBudgetInGB"] = LookupNumber(data.TotalDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "total_daily_ingestion_budget_in_gb = "+data.TotalDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.TotalIngestionRateLimitInMbPerSecond.IsNull() && !data.TotalIngestionRateLimitInMbPerSecond.IsUnknown() {
        filters["totalIngestionRateLimitInMBPerSecond"] = LookupNumber(data.TotalIngestionRateLimitInMbPerSecond)
        filterNames = append(filterNames, "total_ingestion_rate_limit_in_mb_per_second = "+data.TotalIngestionRateLimitInMbPerSecond.ValueBigFloat().String())
    }
    if !data.TracesDailyIngestionBudgetInGb.IsNull() && !data.TracesDailyIngestionBudgetInGb.IsUnknown() {
        filters["tracesDailyIngestionBudgetInGB"] = LookupNumber(data.TracesDailyIngestionBudgetInGb)
        filterNames = append(filterNames, "traces_daily_ingestion_budget_in_gb = "+data.TracesDailyIngestionBudgetInGb.ValueBigFloat().String())
    }
    if !data.TracesIngestionRateLimitInMbPerSecond.IsNull() && !data.TracesIngestionRateLimitInMbPerSecond.IsUnknown() {
        filters["tracesIngestionRateLimitInMBPerSecond"] = LookupNumber(data.TracesIngestionRateLimitInMbPerSecond)
        filterNames = append(filterNames, "traces_ingestion_rate_limit_in_mb_per_second = "+data.TracesIngestionRateLimitInMbPerSecond.ValueBigFloat().String())
    }
    if !data.UseGlobalRunners.IsNull() && !data.UseGlobalRunners.IsUnknown() {
        filters["useGlobalRunners"] = data.UseGlobalRunners.ValueBool()
        filterNames = append(filterNames, "use_global_runners = "+fmt.Sprintf("%t", data.UseGlobalRunners.ValueBool()))
    }
    if !data.WorkflowRunsInLast30Days.IsNull() && !data.WorkflowRunsInLast30Days.IsUnknown() {
        filters["workflowRunsInLast30Days"] = LookupNumber(data.WorkflowRunsInLast30Days)
        filterNames = append(filterNames, "workflow_runs_in_last30_days = "+data.WorkflowRunsInLast30Days.ValueBigFloat().String())
    }

    if hasId && len(filters) > 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Look the project up either by `id` or by its other arguments, not both.",
        )
        return
    }
    if !hasId && len(filters) == 0 {
        resp.Diagnostics.AddError(
            "Invalid Lookup",
            "Set `id`, or at least one other argument to look the project up by.",
        )
        return
    }

    selectParam := map[string]interface{}{
        "acknowledgeLinkedAlertsWhenIncidentAcknowledged": true,
        "aiContext": true,
        "aiCurrentBalanceInUSDCents": true,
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
        "alertEpisodeNumberPrefix": true,
        "alertEpisodeNumbersStartAt": true,
        "alertInvestigationDedupeWindowMinutes": true,
        "alertInvestigationMinimumSeverityId": true,
        "alertNumberPrefix": true,
        "alertNumbersStartAt": true,
        "alertRetentionInDays": true,
        "auditLogsRetentionInDays": true,
        "autoAiRechargeByBalanceInUSD": true,
        "autoArchiveNonActionableExceptions": true,
        "autoRechargeAiWhenCurrentBalanceFallsInUSD": true,
        "autoRechargeSmsOrCallByBalanceInUSD": true,
        "autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD": true,
        "billingMarketplace": true,
        "businessDetails": true,
        "businessDetailsCountry": true,
        "callMessageTemplate": true,
        "callVoice": true,
        "createdAt": true,
        "createdByActorId": true,
        "createdByActorType": true,
        "createdByUserId": true,
        "dataResidency": true,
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
        "enableAiInsights": true,
        "enableAuditLogs": true,
        "enableAutoRechargeAiBalance": true,
        "enableAutoRechargeSmsOrCallBalance": true,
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
        "enableCallNotifications": true,
        "enableExceptionInsights": true,
        "enableInsightFixTasks": true,
        "enableLogInsights": true,
        "enableMetricInsights": true,
        "enableProfileInsights": true,
        "enableSecurityCaseAiRespondsFirst": true,
        "enableSecurityRiskCases": true,
        "enableSmsNotifications": true,
        "enableTelegramNotifications": true,
        "enableTraceInsights": true,
        "enableWhatsAppNotifications": true,
        "financeAccountingEmail": true,
        "gitHubAppInstallationId": true,
        "goals": true,
        "incidentAiDailyAutonomousTokenLimit": true,
        "incidentAiDailyFixTaskLimit": true,
        "incidentAiInvestigationTimeLimitInMinutes": true,
        "incidentAiMaxConcurrentInvestigations": true,
        "incidentEpisodeNumberPrefix": true,
        "incidentEpisodeNumbersStartAt": true,
        "incidentInvestigationDedupeWindowMinutes": true,
        "incidentInvestigationMinimumSeverityId": true,
        "incidentNumberPrefix": true,
        "incidentNumbersStartAt": true,
        "incidentRetentionInDays": true,
        "isFeatureFlagMonitorGroupsEnabled": true,
        "isSessionReplayAllowed": true,
        "keepIncidentsInPostmortemStatusIds": true,
        "keepIncidentsWithCompletedPostmortem": true,
        "lastModifiedAt": true,
        "lastModifiedByActorId": true,
        "lastModifiedByActorType": true,
        "lastModifiedByUserId": true,
        "letCustomerSupportAccessProject": true,
        "limitAlertsToOneEpisode": true,
        "limitIncidentsToOneEpisode": true,
        "limitOnCallSmsAndCalls": true,
        "logsDailyIngestionBudgetInGB": true,
        "logsIngestionRateLimitInMBPerSecond": true,
        "manageSignInWithSso": true,
        "markSecurityCaseContainedWhenVerified": true,
        "maxTelemetryRetentionInDays": true,
        "metricsDailyIngestionBudgetInGB": true,
        "metricsIngestionRateLimitInMBPerSecond": true,
        "name": true,
        "notifyStatusPageSubscribersOfNewIncidentsByDefault": true,
        "onCallLimitExemptSeverityIds": true,
        "onCallLimitMinutes": true,
        "onCallPhoneCallLimit": true,
        "onCallSmsLimit": true,
        "paymentProviderCustomerId": true,
        "paymentProviderMeteredSubscriptionId": true,
        "paymentProviderMeteredSubscriptionStatus": true,
        "paymentProviderPlanId": true,
        "paymentProviderPromoCode": true,
        "paymentProviderSubscriptionId": true,
        "paymentProviderSubscriptionSeats": true,
        "paymentProviderSubscriptionStatus": true,
        "planName": true,
        "productSettings": true,
        "profilesDailyIngestionBudgetInGB": true,
        "profilesIngestionRateLimitInMBPerSecond": true,
        "projectLogsDailyIngestionBudgetInGB": true,
        "projectMetricsDailyIngestionBudgetInGB": true,
        "projectProfilesDailyIngestionBudgetInGB": true,
        "projectSecurityEventsDailyIngestionBudgetInGB": true,
        "projectTracesDailyIngestionBudgetInGB": true,
        "publishTelemetryUsageMetrics": true,
        "recordAndTranscribeIncidentCalls": true,
        "requireApprovalForIncidentPublicNotes": true,
        "requireApprovalForScheduledMaintenancePublicNotes": true,
        "requireIncomingRequestSecret": true,
        "requireOnCallPolicyWhenDeclaringIncident": true,
        "requirePhoneMethodForOnCall": true,
        "requireSsoForLogin": true,
        "requireSsoWithSsoProviderId": true,
        "requireTwoApprovalsForRiskierFixes": true,
        "requireUniqueNames": true,
        "resellerId": true,
        "resellerPlanId": true,
        "resolveIncidentWhenAllLinkedAlertsResolved": true,
        "resolveLinkedAlertsWhenIncidentResolved": true,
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
        "securityCaseAiOnItsOwnStamps": true,
        "securityCaseNumberPrefix": true,
        "securityCaseNumbersStartAt": true,
        "securityEventsDailyIngestionBudgetInGB": true,
        "securityEventsIngestionRateLimitInMBPerSecond": true,
        "securityPrivateAddressesNoticeDismissedAt": true,
        "securityReadAccessLogForwardedFor": true,
        "securityRiskCaseThreshold": true,
        "securityTrustOwnLoadBalancers": true,
        "securityTrustPrivateAddresses": true,
        "securityTrustedProxies": true,
        "sendInvoicesByEmail": true,
        "slug": true,
        "smsOrCallCurrentBalanceInUSDCents": true,
        "startIncidentsDeclaredByHandAcknowledged": true,
        "storeSystemEventsInAuditLogs": true,
        "telemetryRetentionConfig": true,
        "totalDailyIngestionBudgetInGB": true,
        "totalIngestionRateLimitInMBPerSecond": true,
        "tracesDailyIngestionBudgetInGB": true,
        "tracesIngestionRateLimitInMBPerSecond": true,
        "trialEndsAt": true,
        "updatedAt": true,
        "useGlobalRunners": true,
        "workflowRunsInLast30Days": true,
        "_id": true,
    }

    var item map[string]interface{}
    if hasId {
        readPath := "/project/" + data.Id.ValueString() + "/get-item"
        httpResp, err := d.client.PostWithSelect(ctx, readPath, selectParam)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read project, got error: %s", err))
            return
        }
        if httpResp.StatusCode == http.StatusNotFound {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No project found with id %q.", data.Id.ValueString()))
            return
        }
        var itemResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &itemResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to read project: %s", err))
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
        httpResp, err := d.client.PostBodyWithSelect(ctx, "/project/get-list", listBody)
        if err != nil {
            resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list project, got error: %s", err))
            return
        }
        var listResponse map[string]interface{}
        if err := d.client.ParseResponse(httpResp, &listResponse); err != nil {
            resp.Diagnostics.AddError("OneUptime API Error", fmt.Sprintf("Unable to list project: %s", err))
            return
        }
        items, _ := listResponse["data"].([]interface{})
        if len(items) == 0 {
            resp.Diagnostics.AddError("Not Found", fmt.Sprintf("No project matches %s.", DescribeLookup(filterNames)))
            return
        }
        if len(items) > 1 {
            resp.Diagnostics.AddError("Ambiguous Match", fmt.Sprintf("More than one project matches %s. Set more arguments to narrow the lookup down to one, or look it up by id.", DescribeLookup(filterNames)))
            return
        }
        first, ok := items[0].(map[string]interface{})
        if !ok {
            resp.Diagnostics.AddError("OneUptime API Error", "Unexpected list response shape for project.")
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
    if val, ok := item["acknowledgeLinkedAlertsWhenIncidentAcknowledged"].(bool); ok {
        data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged = types.BoolValue(val)
    } else {
        data.AcknowledgeLinkedAlertsWhenIncidentAcknowledged = types.BoolNull()
    }
    if obj, ok := item["aiContext"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AiContext = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AiContext = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if arr, ok := item["aiContext"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AiContext = types.StringValue(string(jsonBytes))
        } else {
            data.AiContext = types.StringNull()
        }
    } else if val, ok := item["aiContext"].(string); ok {
        data.AiContext = types.StringValue(val)
    } else {
        data.AiContext = types.StringNull()
    }
    data.AiCurrentBalanceInUsdCents = NumberFromAPI(data.AiCurrentBalanceInUsdCents, item["aiCurrentBalanceInUSDCents"])
    data.AiDailyAutonomousTokenLimit = NumberFromAPI(data.AiDailyAutonomousTokenLimit, item["aiDailyAutonomousTokenLimit"])
    data.AiDailyFixTaskLimit = NumberFromAPI(data.AiDailyFixTaskLimit, item["aiDailyFixTaskLimit"])
    data.AiDailySpendLimitInUsd = NumberFromAPI(data.AiDailySpendLimitInUsd, item["aiDailySpendLimitInUSD"])
    data.AiDailyTokenLimit = NumberFromAPI(data.AiDailyTokenLimit, item["aiDailyTokenLimit"])
    data.AiMaxConcurrentInvestigations = NumberFromAPI(data.AiMaxConcurrentInvestigations, item["aiMaxConcurrentInvestigations"])
    data.AiRunCommandTimeLimitInMinutes = NumberFromAPI(data.AiRunCommandTimeLimitInMinutes, item["aiRunCommandTimeLimitInMinutes"])
    data.AiRunMaxModelCalls = NumberFromAPI(data.AiRunMaxModelCalls, item["aiRunMaxModelCalls"])
    data.AiRunMaxTokens = NumberFromAPI(data.AiRunMaxTokens, item["aiRunMaxTokens"])
    data.AiRunMaxToolCalls = NumberFromAPI(data.AiRunMaxToolCalls, item["aiRunMaxToolCalls"])
    data.AiRunTimeLimitInMinutes = NumberFromAPI(data.AiRunTimeLimitInMinutes, item["aiRunTimeLimitInMinutes"])
    data.AlertAiDailyAutonomousTokenLimit = NumberFromAPI(data.AlertAiDailyAutonomousTokenLimit, item["alertAiDailyAutonomousTokenLimit"])
    data.AlertAiDailyFixTaskLimit = NumberFromAPI(data.AlertAiDailyFixTaskLimit, item["alertAiDailyFixTaskLimit"])
    data.AlertAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.AlertAiInvestigationTimeLimitInMinutes, item["alertAiInvestigationTimeLimitInMinutes"])
    data.AlertAiMaxConcurrentInvestigations = NumberFromAPI(data.AlertAiMaxConcurrentInvestigations, item["alertAiMaxConcurrentInvestigations"])
    if obj, ok := item["alertEpisodeNumberPrefix"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := item["alertEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := item["alertEpisodeNumberPrefix"].(string); ok {
        data.AlertEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.AlertEpisodeNumberPrefix = types.StringNull()
    }
    data.AlertEpisodeNumbersStartAt = NumberFromAPI(data.AlertEpisodeNumbersStartAt, item["alertEpisodeNumbersStartAt"])
    data.AlertInvestigationDedupeWindowMinutes = NumberFromAPI(data.AlertInvestigationDedupeWindowMinutes, item["alertInvestigationDedupeWindowMinutes"])
    if obj, ok := item["alertInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := item["alertInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.AlertInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := item["alertInvestigationMinimumSeverityId"].(string); ok {
        data.AlertInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.AlertInvestigationMinimumSeverityId = types.StringNull()
    }
    if obj, ok := item["alertNumberPrefix"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.AlertNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.AlertNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if arr, ok := item["alertNumberPrefix"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.AlertNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.AlertNumberPrefix = types.StringNull()
        }
    } else if val, ok := item["alertNumberPrefix"].(string); ok {
        data.AlertNumberPrefix = types.StringValue(val)
    } else {
        data.AlertNumberPrefix = types.StringNull()
    }
    data.AlertNumbersStartAt = NumberFromAPI(data.AlertNumbersStartAt, item["alertNumbersStartAt"])
    data.AlertRetentionInDays = NumberFromAPI(data.AlertRetentionInDays, item["alertRetentionInDays"])
    data.AuditLogsRetentionInDays = NumberFromAPI(data.AuditLogsRetentionInDays, item["auditLogsRetentionInDays"])
    data.AutoAiRechargeByBalanceInUsd = NumberFromAPI(data.AutoAiRechargeByBalanceInUsd, item["autoAiRechargeByBalanceInUSD"])
    if val, ok := item["autoArchiveNonActionableExceptions"].(bool); ok {
        data.AutoArchiveNonActionableExceptions = types.BoolValue(val)
    } else {
        data.AutoArchiveNonActionableExceptions = types.BoolNull()
    }
    data.AutoRechargeAiWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeAiWhenCurrentBalanceFallsInUsd, item["autoRechargeAiWhenCurrentBalanceFallsInUSD"])
    data.AutoRechargeSmsOrCallByBalanceInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallByBalanceInUsd, item["autoRechargeSmsOrCallByBalanceInUSD"])
    data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd = NumberFromAPI(data.AutoRechargeSmsOrCallWhenCurrentBalanceFallsInUsd, item["autoRechargeSmsOrCallWhenCurrentBalanceFallsInUSD"])
    if obj, ok := item["billingMarketplace"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BillingMarketplace = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BillingMarketplace = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if arr, ok := item["billingMarketplace"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BillingMarketplace = types.StringValue(string(jsonBytes))
        } else {
            data.BillingMarketplace = types.StringNull()
        }
    } else if val, ok := item["billingMarketplace"].(string); ok {
        data.BillingMarketplace = types.StringValue(val)
    } else {
        data.BillingMarketplace = types.StringNull()
    }
    if obj, ok := item["businessDetails"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BusinessDetails = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BusinessDetails = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if arr, ok := item["businessDetails"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BusinessDetails = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetails = types.StringNull()
        }
    } else if val, ok := item["businessDetails"].(string); ok {
        data.BusinessDetails = types.StringValue(val)
    } else {
        data.BusinessDetails = types.StringNull()
    }
    if obj, ok := item["businessDetailsCountry"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.BusinessDetailsCountry = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.BusinessDetailsCountry = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if arr, ok := item["businessDetailsCountry"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.BusinessDetailsCountry = types.StringValue(string(jsonBytes))
        } else {
            data.BusinessDetailsCountry = types.StringNull()
        }
    } else if val, ok := item["businessDetailsCountry"].(string); ok {
        data.BusinessDetailsCountry = types.StringValue(val)
    } else {
        data.BusinessDetailsCountry = types.StringNull()
    }
    if obj, ok := item["callMessageTemplate"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CallMessageTemplate = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CallMessageTemplate = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if arr, ok := item["callMessageTemplate"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CallMessageTemplate = types.StringValue(string(jsonBytes))
        } else {
            data.CallMessageTemplate = types.StringNull()
        }
    } else if val, ok := item["callMessageTemplate"].(string); ok {
        data.CallMessageTemplate = types.StringValue(val)
    } else {
        data.CallMessageTemplate = types.StringNull()
    }
    if obj, ok := item["callVoice"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.CallVoice = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.CallVoice = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if arr, ok := item["callVoice"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.CallVoice = types.StringValue(string(jsonBytes))
        } else {
            data.CallVoice = types.StringNull()
        }
    } else if val, ok := item["callVoice"].(string); ok {
        data.CallVoice = types.StringValue(val)
    } else {
        data.CallVoice = types.StringNull()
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
    if obj, ok := item["dataResidency"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DataResidency = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DataResidency = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if arr, ok := item["dataResidency"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DataResidency = types.StringValue(string(jsonBytes))
        } else {
            data.DataResidency = types.StringNull()
        }
    } else if val, ok := item["dataResidency"].(string); ok {
        data.DataResidency = types.StringValue(val)
    } else {
        data.DataResidency = types.StringNull()
    }
    data.DefaultMetricCardinalityBudget = NumberFromAPI(data.DefaultMetricCardinalityBudget, item["defaultMetricCardinalityBudget"])
    if obj, ok := item["defaultMetricDownsamplingRetentionDays"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultMetricDownsamplingRetentionDays = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DefaultMetricDownsamplingRetentionDays = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DefaultMetricDownsamplingRetentionDays = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DefaultMetricDownsamplingRetentionDays = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = types.StringNull()
        }
    } else if arr, ok := item["defaultMetricDownsamplingRetentionDays"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DefaultMetricDownsamplingRetentionDays = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultMetricDownsamplingRetentionDays = types.StringNull()
        }
    } else if val, ok := item["defaultMetricDownsamplingRetentionDays"].(string); ok {
        data.DefaultMetricDownsamplingRetentionDays = types.StringValue(val)
    } else {
        data.DefaultMetricDownsamplingRetentionDays = types.StringNull()
    }
    if obj, ok := item["defaultNetworkTopologyLayout"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DefaultNetworkTopologyLayout = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DefaultNetworkTopologyLayout = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if arr, ok := item["defaultNetworkTopologyLayout"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DefaultNetworkTopologyLayout = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultNetworkTopologyLayout = types.StringNull()
        }
    } else if val, ok := item["defaultNetworkTopologyLayout"].(string); ok {
        data.DefaultNetworkTopologyLayout = types.StringValue(val)
    } else {
        data.DefaultNetworkTopologyLayout = types.StringNull()
    }
    if obj, ok := item["defaultPagingLadder"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultPagingLadder = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DefaultPagingLadder = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DefaultPagingLadder = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DefaultPagingLadder = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = types.StringNull()
        }
    } else if arr, ok := item["defaultPagingLadder"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DefaultPagingLadder = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultPagingLadder = types.StringNull()
        }
    } else if val, ok := item["defaultPagingLadder"].(string); ok {
        data.DefaultPagingLadder = types.StringValue(val)
    } else {
        data.DefaultPagingLadder = types.StringNull()
    }
    if obj, ok := item["defaultTableColumns"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.DefaultTableColumns = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.DefaultTableColumns = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.DefaultTableColumns = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.DefaultTableColumns = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = types.StringNull()
        }
    } else if arr, ok := item["defaultTableColumns"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.DefaultTableColumns = types.StringValue(string(jsonBytes))
        } else {
            data.DefaultTableColumns = types.StringNull()
        }
    } else if val, ok := item["defaultTableColumns"].(string); ok {
        data.DefaultTableColumns = types.StringValue(val)
    } else {
        data.DefaultTableColumns = types.StringNull()
    }
    data.DefaultTelemetryRetentionInDays = NumberFromAPI(data.DefaultTelemetryRetentionInDays, item["defaultTelemetryRetentionInDays"])
    if val, ok := item["detectVoicemailOnCalls"].(bool); ok {
        data.DetectVoicemailOnCalls = types.BoolValue(val)
    } else {
        data.DetectVoicemailOnCalls = types.BoolNull()
    }
    if val, ok := item["disableDashboardRecording"].(bool); ok {
        data.DisableDashboardRecording = types.BoolValue(val)
    } else {
        data.DisableDashboardRecording = types.BoolNull()
    }
    if val, ok := item["disableOnCallNotificationFallback"].(bool); ok {
        data.DisableOnCallNotificationFallback = types.BoolValue(val)
    } else {
        data.DisableOnCallNotificationFallback = types.BoolNull()
    }
    data.DiscoveredDeviceRetentionInDays = NumberFromAPI(data.DiscoveredDeviceRetentionInDays, item["discoveredDeviceRetentionInDays"])
    if val, ok := item["doNotAddGlobalProbesByDefaultOnNewMonitors"].(bool); ok {
        data.DoNotAddGlobalProbesByDefaultOnNewMonitors = types.BoolValue(val)
    } else {
        data.DoNotAddGlobalProbesByDefaultOnNewMonitors = types.BoolNull()
    }
    if val, ok := item["enableAi"].(bool); ok {
        data.EnableAi = types.BoolValue(val)
    } else {
        data.EnableAi = types.BoolNull()
    }
    if val, ok := item["enableAiInsights"].(bool); ok {
        data.EnableAiInsights = types.BoolValue(val)
    } else {
        data.EnableAiInsights = types.BoolNull()
    }
    if val, ok := item["enableAuditLogs"].(bool); ok {
        data.EnableAuditLogs = types.BoolValue(val)
    } else {
        data.EnableAuditLogs = types.BoolNull()
    }
    if val, ok := item["enableAutoRechargeAiBalance"].(bool); ok {
        data.EnableAutoRechargeAiBalance = types.BoolValue(val)
    } else {
        data.EnableAutoRechargeAiBalance = types.BoolNull()
    }
    if val, ok := item["enableAutoRechargeSmsOrCallBalance"].(bool); ok {
        data.EnableAutoRechargeSmsOrCallBalance = types.BoolValue(val)
    } else {
        data.EnableAutoRechargeSmsOrCallBalance = types.BoolNull()
    }
    if val, ok := item["enableAutomaticAlertInvestigation"].(bool); ok {
        data.EnableAutomaticAlertInvestigation = types.BoolValue(val)
    } else {
        data.EnableAutomaticAlertInvestigation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticAlertRemediation"].(bool); ok {
        data.EnableAutomaticAlertRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticAlertRemediation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticDataSecurityAi"].(bool); ok {
        data.EnableAutomaticDataSecurityAi = types.BoolValue(val)
    } else {
        data.EnableAutomaticDataSecurityAi = types.BoolNull()
    }
    if val, ok := item["enableAutomaticExceptionRemediation"].(bool); ok {
        data.EnableAutomaticExceptionRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticExceptionRemediation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticIncidentInvestigation"].(bool); ok {
        data.EnableAutomaticIncidentInvestigation = types.BoolValue(val)
    } else {
        data.EnableAutomaticIncidentInvestigation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticIncidentRemediation"].(bool); ok {
        data.EnableAutomaticIncidentRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticIncidentRemediation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticLogRemediation"].(bool); ok {
        data.EnableAutomaticLogRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticLogRemediation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticMetricRemediation"].(bool); ok {
        data.EnableAutomaticMetricRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticMetricRemediation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticPostmortemDraft"].(bool); ok {
        data.EnableAutomaticPostmortemDraft = types.BoolValue(val)
    } else {
        data.EnableAutomaticPostmortemDraft = types.BoolNull()
    }
    if val, ok := item["enableAutomaticProfileRemediation"].(bool); ok {
        data.EnableAutomaticProfileRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticProfileRemediation = types.BoolNull()
    }
    if val, ok := item["enableAutomaticSecurityCaseResponse"].(bool); ok {
        data.EnableAutomaticSecurityCaseResponse = types.BoolValue(val)
    } else {
        data.EnableAutomaticSecurityCaseResponse = types.BoolNull()
    }
    if val, ok := item["enableAutomaticSecurityCaseTriage"].(bool); ok {
        data.EnableAutomaticSecurityCaseTriage = types.BoolValue(val)
    } else {
        data.EnableAutomaticSecurityCaseTriage = types.BoolNull()
    }
    if val, ok := item["enableAutomaticTraceRemediation"].(bool); ok {
        data.EnableAutomaticTraceRemediation = types.BoolValue(val)
    } else {
        data.EnableAutomaticTraceRemediation = types.BoolNull()
    }
    if val, ok := item["enableCallNotifications"].(bool); ok {
        data.EnableCallNotifications = types.BoolValue(val)
    } else {
        data.EnableCallNotifications = types.BoolNull()
    }
    if val, ok := item["enableExceptionInsights"].(bool); ok {
        data.EnableExceptionInsights = types.BoolValue(val)
    } else {
        data.EnableExceptionInsights = types.BoolNull()
    }
    if val, ok := item["enableInsightFixTasks"].(bool); ok {
        data.EnableInsightFixTasks = types.BoolValue(val)
    } else {
        data.EnableInsightFixTasks = types.BoolNull()
    }
    if val, ok := item["enableLogInsights"].(bool); ok {
        data.EnableLogInsights = types.BoolValue(val)
    } else {
        data.EnableLogInsights = types.BoolNull()
    }
    if val, ok := item["enableMetricInsights"].(bool); ok {
        data.EnableMetricInsights = types.BoolValue(val)
    } else {
        data.EnableMetricInsights = types.BoolNull()
    }
    if val, ok := item["enableProfileInsights"].(bool); ok {
        data.EnableProfileInsights = types.BoolValue(val)
    } else {
        data.EnableProfileInsights = types.BoolNull()
    }
    if val, ok := item["enableSecurityCaseAiRespondsFirst"].(bool); ok {
        data.EnableSecurityCaseAiRespondsFirst = types.BoolValue(val)
    } else {
        data.EnableSecurityCaseAiRespondsFirst = types.BoolNull()
    }
    if val, ok := item["enableSecurityRiskCases"].(bool); ok {
        data.EnableSecurityRiskCases = types.BoolValue(val)
    } else {
        data.EnableSecurityRiskCases = types.BoolNull()
    }
    if val, ok := item["enableSmsNotifications"].(bool); ok {
        data.EnableSmsNotifications = types.BoolValue(val)
    } else {
        data.EnableSmsNotifications = types.BoolNull()
    }
    if val, ok := item["enableTelegramNotifications"].(bool); ok {
        data.EnableTelegramNotifications = types.BoolValue(val)
    } else {
        data.EnableTelegramNotifications = types.BoolNull()
    }
    if val, ok := item["enableTraceInsights"].(bool); ok {
        data.EnableTraceInsights = types.BoolValue(val)
    } else {
        data.EnableTraceInsights = types.BoolNull()
    }
    if val, ok := item["enableWhatsAppNotifications"].(bool); ok {
        data.EnableWhatsAppNotifications = types.BoolValue(val)
    } else {
        data.EnableWhatsAppNotifications = types.BoolNull()
    }
    if obj, ok := item["financeAccountingEmail"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.FinanceAccountingEmail = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.FinanceAccountingEmail = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if arr, ok := item["financeAccountingEmail"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.FinanceAccountingEmail = types.StringValue(string(jsonBytes))
        } else {
            data.FinanceAccountingEmail = types.StringNull()
        }
    } else if val, ok := item["financeAccountingEmail"].(string); ok {
        data.FinanceAccountingEmail = types.StringValue(val)
    } else {
        data.FinanceAccountingEmail = types.StringNull()
    }
    if obj, ok := item["gitHubAppInstallationId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.GitHubAppInstallationId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.GitHubAppInstallationId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if arr, ok := item["gitHubAppInstallationId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.GitHubAppInstallationId = types.StringValue(string(jsonBytes))
        } else {
            data.GitHubAppInstallationId = types.StringNull()
        }
    } else if val, ok := item["gitHubAppInstallationId"].(string); ok {
        data.GitHubAppInstallationId = types.StringValue(val)
    } else {
        data.GitHubAppInstallationId = types.StringNull()
    }
    if obj, ok := item["goals"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.Goals = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.Goals = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.Goals = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.Goals = types.StringValue(string(jsonBytes))
        } else {
            data.Goals = types.StringNull()
        }
    } else if arr, ok := item["goals"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.Goals = types.StringValue(string(jsonBytes))
        } else {
            data.Goals = types.StringNull()
        }
    } else if val, ok := item["goals"].(string); ok {
        data.Goals = types.StringValue(val)
    } else {
        data.Goals = types.StringNull()
    }
    data.IncidentAiDailyAutonomousTokenLimit = NumberFromAPI(data.IncidentAiDailyAutonomousTokenLimit, item["incidentAiDailyAutonomousTokenLimit"])
    data.IncidentAiDailyFixTaskLimit = NumberFromAPI(data.IncidentAiDailyFixTaskLimit, item["incidentAiDailyFixTaskLimit"])
    data.IncidentAiInvestigationTimeLimitInMinutes = NumberFromAPI(data.IncidentAiInvestigationTimeLimitInMinutes, item["incidentAiInvestigationTimeLimitInMinutes"])
    data.IncidentAiMaxConcurrentInvestigations = NumberFromAPI(data.IncidentAiMaxConcurrentInvestigations, item["incidentAiMaxConcurrentInvestigations"])
    if obj, ok := item["incidentEpisodeNumberPrefix"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncidentEpisodeNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncidentEpisodeNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if arr, ok := item["incidentEpisodeNumberPrefix"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncidentEpisodeNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentEpisodeNumberPrefix = types.StringNull()
        }
    } else if val, ok := item["incidentEpisodeNumberPrefix"].(string); ok {
        data.IncidentEpisodeNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentEpisodeNumberPrefix = types.StringNull()
    }
    data.IncidentEpisodeNumbersStartAt = NumberFromAPI(data.IncidentEpisodeNumbersStartAt, item["incidentEpisodeNumbersStartAt"])
    data.IncidentInvestigationDedupeWindowMinutes = NumberFromAPI(data.IncidentInvestigationDedupeWindowMinutes, item["incidentInvestigationDedupeWindowMinutes"])
    if obj, ok := item["incidentInvestigationMinimumSeverityId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if arr, ok := item["incidentInvestigationMinimumSeverityId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncidentInvestigationMinimumSeverityId = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentInvestigationMinimumSeverityId = types.StringNull()
        }
    } else if val, ok := item["incidentInvestigationMinimumSeverityId"].(string); ok {
        data.IncidentInvestigationMinimumSeverityId = types.StringValue(val)
    } else {
        data.IncidentInvestigationMinimumSeverityId = types.StringNull()
    }
    if obj, ok := item["incidentNumberPrefix"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.IncidentNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.IncidentNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if arr, ok := item["incidentNumberPrefix"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.IncidentNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.IncidentNumberPrefix = types.StringNull()
        }
    } else if val, ok := item["incidentNumberPrefix"].(string); ok {
        data.IncidentNumberPrefix = types.StringValue(val)
    } else {
        data.IncidentNumberPrefix = types.StringNull()
    }
    data.IncidentNumbersStartAt = NumberFromAPI(data.IncidentNumbersStartAt, item["incidentNumbersStartAt"])
    data.IncidentRetentionInDays = NumberFromAPI(data.IncidentRetentionInDays, item["incidentRetentionInDays"])
    if val, ok := item["isFeatureFlagMonitorGroupsEnabled"].(bool); ok {
        data.IsFeatureFlagMonitorGroupsEnabled = types.BoolValue(val)
    } else {
        data.IsFeatureFlagMonitorGroupsEnabled = types.BoolNull()
    }
    if val, ok := item["isSessionReplayAllowed"].(bool); ok {
        data.IsSessionReplayAllowed = types.BoolValue(val)
    } else {
        data.IsSessionReplayAllowed = types.BoolNull()
    }
    if obj, ok := item["keepIncidentsInPostmortemStatusIds"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.KeepIncidentsInPostmortemStatusIds = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.KeepIncidentsInPostmortemStatusIds = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.KeepIncidentsInPostmortemStatusIds = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.KeepIncidentsInPostmortemStatusIds = types.StringValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = types.StringNull()
        }
    } else if arr, ok := item["keepIncidentsInPostmortemStatusIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.KeepIncidentsInPostmortemStatusIds = types.StringValue(string(jsonBytes))
        } else {
            data.KeepIncidentsInPostmortemStatusIds = types.StringNull()
        }
    } else if val, ok := item["keepIncidentsInPostmortemStatusIds"].(string); ok {
        data.KeepIncidentsInPostmortemStatusIds = types.StringValue(val)
    } else {
        data.KeepIncidentsInPostmortemStatusIds = types.StringNull()
    }
    if val, ok := item["keepIncidentsWithCompletedPostmortem"].(bool); ok {
        data.KeepIncidentsWithCompletedPostmortem = types.BoolValue(val)
    } else {
        data.KeepIncidentsWithCompletedPostmortem = types.BoolNull()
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
    if val, ok := item["letCustomerSupportAccessProject"].(bool); ok {
        data.LetCustomerSupportAccessProject = types.BoolValue(val)
    } else {
        data.LetCustomerSupportAccessProject = types.BoolNull()
    }
    if val, ok := item["limitAlertsToOneEpisode"].(bool); ok {
        data.LimitAlertsToOneEpisode = types.BoolValue(val)
    } else {
        data.LimitAlertsToOneEpisode = types.BoolNull()
    }
    if val, ok := item["limitIncidentsToOneEpisode"].(bool); ok {
        data.LimitIncidentsToOneEpisode = types.BoolValue(val)
    } else {
        data.LimitIncidentsToOneEpisode = types.BoolNull()
    }
    if val, ok := item["limitOnCallSmsAndCalls"].(bool); ok {
        data.LimitOnCallSmsAndCalls = types.BoolValue(val)
    } else {
        data.LimitOnCallSmsAndCalls = types.BoolNull()
    }
    data.LogsDailyIngestionBudgetInGb = NumberFromAPI(data.LogsDailyIngestionBudgetInGb, item["logsDailyIngestionBudgetInGB"])
    data.LogsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.LogsIngestionRateLimitInMbPerSecond, item["logsIngestionRateLimitInMBPerSecond"])
    if val, ok := item["manageSignInWithSso"].(bool); ok {
        data.ManageSignInWithSso = types.BoolValue(val)
    } else {
        data.ManageSignInWithSso = types.BoolNull()
    }
    if val, ok := item["markSecurityCaseContainedWhenVerified"].(bool); ok {
        data.MarkSecurityCaseContainedWhenVerified = types.BoolValue(val)
    } else {
        data.MarkSecurityCaseContainedWhenVerified = types.BoolNull()
    }
    data.MaxTelemetryRetentionInDays = NumberFromAPI(data.MaxTelemetryRetentionInDays, item["maxTelemetryRetentionInDays"])
    data.MetricsDailyIngestionBudgetInGb = NumberFromAPI(data.MetricsDailyIngestionBudgetInGb, item["metricsDailyIngestionBudgetInGB"])
    data.MetricsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.MetricsIngestionRateLimitInMbPerSecond, item["metricsIngestionRateLimitInMBPerSecond"])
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
    if val, ok := item["notifyStatusPageSubscribersOfNewIncidentsByDefault"].(bool); ok {
        data.NotifyStatusPageSubscribersOfNewIncidentsByDefault = types.BoolValue(val)
    } else {
        data.NotifyStatusPageSubscribersOfNewIncidentsByDefault = types.BoolNull()
    }
    if obj, ok := item["onCallLimitExemptSeverityIds"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.OnCallLimitExemptSeverityIds = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.OnCallLimitExemptSeverityIds = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.OnCallLimitExemptSeverityIds = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.OnCallLimitExemptSeverityIds = types.StringValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = types.StringNull()
        }
    } else if arr, ok := item["onCallLimitExemptSeverityIds"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.OnCallLimitExemptSeverityIds = types.StringValue(string(jsonBytes))
        } else {
            data.OnCallLimitExemptSeverityIds = types.StringNull()
        }
    } else if val, ok := item["onCallLimitExemptSeverityIds"].(string); ok {
        data.OnCallLimitExemptSeverityIds = types.StringValue(val)
    } else {
        data.OnCallLimitExemptSeverityIds = types.StringNull()
    }
    data.OnCallLimitMinutes = NumberFromAPI(data.OnCallLimitMinutes, item["onCallLimitMinutes"])
    data.OnCallPhoneCallLimit = NumberFromAPI(data.OnCallPhoneCallLimit, item["onCallPhoneCallLimit"])
    data.OnCallSmsLimit = NumberFromAPI(data.OnCallSmsLimit, item["onCallSmsLimit"])
    if obj, ok := item["paymentProviderCustomerId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderCustomerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderCustomerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderCustomerId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderCustomerId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderCustomerId = types.StringNull()
        }
    } else if val, ok := item["paymentProviderCustomerId"].(string); ok {
        data.PaymentProviderCustomerId = types.StringValue(val)
    } else {
        data.PaymentProviderCustomerId = types.StringNull()
    }
    if obj, ok := item["paymentProviderMeteredSubscriptionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderMeteredSubscriptionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderMeteredSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionId = types.StringNull()
        }
    } else if val, ok := item["paymentProviderMeteredSubscriptionId"].(string); ok {
        data.PaymentProviderMeteredSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionId = types.StringNull()
    }
    if obj, ok := item["paymentProviderMeteredSubscriptionStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderMeteredSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := item["paymentProviderMeteredSubscriptionStatus"].(string); ok {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderMeteredSubscriptionStatus = types.StringNull()
    }
    if obj, ok := item["paymentProviderPlanId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderPlanId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPlanId = types.StringNull()
        }
    } else if val, ok := item["paymentProviderPlanId"].(string); ok {
        data.PaymentProviderPlanId = types.StringValue(val)
    } else {
        data.PaymentProviderPlanId = types.StringNull()
    }
    if obj, ok := item["paymentProviderPromoCode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderPromoCode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderPromoCode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderPromoCode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderPromoCode = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderPromoCode = types.StringNull()
        }
    } else if val, ok := item["paymentProviderPromoCode"].(string); ok {
        data.PaymentProviderPromoCode = types.StringValue(val)
    } else {
        data.PaymentProviderPromoCode = types.StringNull()
    }
    if obj, ok := item["paymentProviderSubscriptionId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderSubscriptionId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderSubscriptionId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderSubscriptionId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderSubscriptionId = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionId = types.StringNull()
        }
    } else if val, ok := item["paymentProviderSubscriptionId"].(string); ok {
        data.PaymentProviderSubscriptionId = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionId = types.StringNull()
    }
    data.PaymentProviderSubscriptionSeats = NumberFromAPI(data.PaymentProviderSubscriptionSeats, item["paymentProviderSubscriptionSeats"])
    if obj, ok := item["paymentProviderSubscriptionStatus"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PaymentProviderSubscriptionStatus = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PaymentProviderSubscriptionStatus = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if arr, ok := item["paymentProviderSubscriptionStatus"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PaymentProviderSubscriptionStatus = types.StringValue(string(jsonBytes))
        } else {
            data.PaymentProviderSubscriptionStatus = types.StringNull()
        }
    } else if val, ok := item["paymentProviderSubscriptionStatus"].(string); ok {
        data.PaymentProviderSubscriptionStatus = types.StringValue(val)
    } else {
        data.PaymentProviderSubscriptionStatus = types.StringNull()
    }
    if obj, ok := item["planName"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.PlanName = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.PlanName = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if arr, ok := item["planName"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.PlanName = types.StringValue(string(jsonBytes))
        } else {
            data.PlanName = types.StringNull()
        }
    } else if val, ok := item["planName"].(string); ok {
        data.PlanName = types.StringValue(val)
    } else {
        data.PlanName = types.StringNull()
    }
    if obj, ok := item["productSettings"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ProductSettings = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ProductSettings = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ProductSettings = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ProductSettings = types.StringValue(string(jsonBytes))
        } else {
            data.ProductSettings = types.StringNull()
        }
    } else if arr, ok := item["productSettings"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ProductSettings = types.StringValue(string(jsonBytes))
        } else {
            data.ProductSettings = types.StringNull()
        }
    } else if val, ok := item["productSettings"].(string); ok {
        data.ProductSettings = types.StringValue(val)
    } else {
        data.ProductSettings = types.StringNull()
    }
    data.ProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProfilesDailyIngestionBudgetInGb, item["profilesDailyIngestionBudgetInGB"])
    data.ProfilesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.ProfilesIngestionRateLimitInMbPerSecond, item["profilesIngestionRateLimitInMBPerSecond"])
    data.ProjectLogsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectLogsDailyIngestionBudgetInGb, item["projectLogsDailyIngestionBudgetInGB"])
    data.ProjectMetricsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectMetricsDailyIngestionBudgetInGb, item["projectMetricsDailyIngestionBudgetInGB"])
    data.ProjectProfilesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectProfilesDailyIngestionBudgetInGb, item["projectProfilesDailyIngestionBudgetInGB"])
    data.ProjectSecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectSecurityEventsDailyIngestionBudgetInGb, item["projectSecurityEventsDailyIngestionBudgetInGB"])
    data.ProjectTracesDailyIngestionBudgetInGb = NumberFromAPI(data.ProjectTracesDailyIngestionBudgetInGb, item["projectTracesDailyIngestionBudgetInGB"])
    if val, ok := item["publishTelemetryUsageMetrics"].(bool); ok {
        data.PublishTelemetryUsageMetrics = types.BoolValue(val)
    } else {
        data.PublishTelemetryUsageMetrics = types.BoolNull()
    }
    if val, ok := item["recordAndTranscribeIncidentCalls"].(bool); ok {
        data.RecordAndTranscribeIncidentCalls = types.BoolValue(val)
    } else {
        data.RecordAndTranscribeIncidentCalls = types.BoolNull()
    }
    if val, ok := item["requireApprovalForIncidentPublicNotes"].(bool); ok {
        data.RequireApprovalForIncidentPublicNotes = types.BoolValue(val)
    } else {
        data.RequireApprovalForIncidentPublicNotes = types.BoolNull()
    }
    if val, ok := item["requireApprovalForScheduledMaintenancePublicNotes"].(bool); ok {
        data.RequireApprovalForScheduledMaintenancePublicNotes = types.BoolValue(val)
    } else {
        data.RequireApprovalForScheduledMaintenancePublicNotes = types.BoolNull()
    }
    if val, ok := item["requireIncomingRequestSecret"].(bool); ok {
        data.RequireIncomingRequestSecret = types.BoolValue(val)
    } else {
        data.RequireIncomingRequestSecret = types.BoolNull()
    }
    if val, ok := item["requireOnCallPolicyWhenDeclaringIncident"].(bool); ok {
        data.RequireOnCallPolicyWhenDeclaringIncident = types.BoolValue(val)
    } else {
        data.RequireOnCallPolicyWhenDeclaringIncident = types.BoolNull()
    }
    if val, ok := item["requirePhoneMethodForOnCall"].(bool); ok {
        data.RequirePhoneMethodForOnCall = types.BoolValue(val)
    } else {
        data.RequirePhoneMethodForOnCall = types.BoolNull()
    }
    if val, ok := item["requireSsoForLogin"].(bool); ok {
        data.RequireSsoForLogin = types.BoolValue(val)
    } else {
        data.RequireSsoForLogin = types.BoolNull()
    }
    if obj, ok := item["requireSsoWithSsoProviderId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.RequireSsoWithSsoProviderId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.RequireSsoWithSsoProviderId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if arr, ok := item["requireSsoWithSsoProviderId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.RequireSsoWithSsoProviderId = types.StringValue(string(jsonBytes))
        } else {
            data.RequireSsoWithSsoProviderId = types.StringNull()
        }
    } else if val, ok := item["requireSsoWithSsoProviderId"].(string); ok {
        data.RequireSsoWithSsoProviderId = types.StringValue(val)
    } else {
        data.RequireSsoWithSsoProviderId = types.StringNull()
    }
    if val, ok := item["requireTwoApprovalsForRiskierFixes"].(bool); ok {
        data.RequireTwoApprovalsForRiskierFixes = types.BoolValue(val)
    } else {
        data.RequireTwoApprovalsForRiskierFixes = types.BoolNull()
    }
    if val, ok := item["requireUniqueNames"].(bool); ok {
        data.RequireUniqueNames = types.BoolValue(val)
    } else {
        data.RequireUniqueNames = types.BoolNull()
    }
    if obj, ok := item["resellerId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ResellerId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ResellerId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if arr, ok := item["resellerId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ResellerId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerId = types.StringNull()
        }
    } else if val, ok := item["resellerId"].(string); ok {
        data.ResellerId = types.StringValue(val)
    } else {
        data.ResellerId = types.StringNull()
    }
    if obj, ok := item["resellerPlanId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ResellerPlanId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ResellerPlanId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if arr, ok := item["resellerPlanId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ResellerPlanId = types.StringValue(string(jsonBytes))
        } else {
            data.ResellerPlanId = types.StringNull()
        }
    } else if val, ok := item["resellerPlanId"].(string); ok {
        data.ResellerPlanId = types.StringValue(val)
    } else {
        data.ResellerPlanId = types.StringNull()
    }
    if val, ok := item["resolveIncidentWhenAllLinkedAlertsResolved"].(bool); ok {
        data.ResolveIncidentWhenAllLinkedAlertsResolved = types.BoolValue(val)
    } else {
        data.ResolveIncidentWhenAllLinkedAlertsResolved = types.BoolNull()
    }
    if val, ok := item["resolveLinkedAlertsWhenIncidentResolved"].(bool); ok {
        data.ResolveLinkedAlertsWhenIncidentResolved = types.BoolValue(val)
    } else {
        data.ResolveLinkedAlertsWhenIncidentResolved = types.BoolNull()
    }
    if obj, ok := item["scheduledMaintenanceNumberPrefix"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if arr, ok := item["scheduledMaintenanceNumberPrefix"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.ScheduledMaintenanceNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.ScheduledMaintenanceNumberPrefix = types.StringNull()
        }
    } else if val, ok := item["scheduledMaintenanceNumberPrefix"].(string); ok {
        data.ScheduledMaintenanceNumberPrefix = types.StringValue(val)
    } else {
        data.ScheduledMaintenanceNumberPrefix = types.StringNull()
    }
    data.ScheduledMaintenanceNumbersStartAt = NumberFromAPI(data.ScheduledMaintenanceNumbersStartAt, item["scheduledMaintenanceNumbersStartAt"])
    if obj, ok := item["securityAccessLogFormat"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityAccessLogFormat = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityAccessLogFormat = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if arr, ok := item["securityAccessLogFormat"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityAccessLogFormat = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityAccessLogFormat = types.StringNull()
        }
    } else if val, ok := item["securityAccessLogFormat"].(string); ok {
        data.SecurityAccessLogFormat = types.StringValue(val)
    } else {
        data.SecurityAccessLogFormat = types.StringNull()
    }
    data.SecurityAutomaticResponseMaxBlocksPerHour = NumberFromAPI(data.SecurityAutomaticResponseMaxBlocksPerHour, item["securityAutomaticResponseMaxBlocksPerHour"])
    if obj, ok := item["securityCaseAiAccountsMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiAccountsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiAccountsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiAccountsMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiAccountsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiAccountsMode = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiAccountsMode"].(string); ok {
        data.SecurityCaseAiAccountsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiAccountsMode = types.StringNull()
    }
    if obj, ok := item["securityCaseAiCaseMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiCaseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiCaseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiCaseMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiCaseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCaseMode = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiCaseMode"].(string); ok {
        data.SecurityCaseAiCaseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCaseMode = types.StringNull()
    }
    if obj, ok := item["securityCaseAiCloseMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiCloseMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiCloseMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiCloseMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiCloseMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCloseMode = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiCloseMode"].(string); ok {
        data.SecurityCaseAiCloseMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCloseMode = types.StringNull()
    }
    if obj, ok := item["securityCaseAiCodeMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiCodeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiCodeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiCodeMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiCodeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiCodeMode = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiCodeMode"].(string); ok {
        data.SecurityCaseAiCodeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiCodeMode = types.StringNull()
    }
    if obj, ok := item["securityCaseAiEdgeMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiEdgeMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiEdgeMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiEdgeMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiEdgeMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiEdgeMode = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiEdgeMode"].(string); ok {
        data.SecurityCaseAiEdgeMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiEdgeMode = types.StringNull()
    }
    if obj, ok := item["securityCaseAiHoldBelowPriorityId"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiHoldBelowPriorityId"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiHoldBelowPriorityId"].(string); ok {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringValue(val)
    } else {
        data.SecurityCaseAiHoldBelowPriorityId = types.StringNull()
    }
    data.SecurityCaseAiHoldMinutes = NumberFromAPI(data.SecurityCaseAiHoldMinutes, item["securityCaseAiHoldMinutes"])
    if obj, ok := item["securityCaseAiHostsMode"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiHostsMode = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiHostsMode = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiHostsMode"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiHostsMode = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiHostsMode = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiHostsMode"].(string); ok {
        data.SecurityCaseAiHostsMode = types.StringValue(val)
    } else {
        data.SecurityCaseAiHostsMode = types.StringNull()
    }
    if obj, ok := item["securityCaseAiOnItsOwnStamps"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseAiOnItsOwnStamps = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseAiOnItsOwnStamps = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseAiOnItsOwnStamps = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseAiOnItsOwnStamps = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = types.StringNull()
        }
    } else if arr, ok := item["securityCaseAiOnItsOwnStamps"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseAiOnItsOwnStamps = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseAiOnItsOwnStamps = types.StringNull()
        }
    } else if val, ok := item["securityCaseAiOnItsOwnStamps"].(string); ok {
        data.SecurityCaseAiOnItsOwnStamps = types.StringValue(val)
    } else {
        data.SecurityCaseAiOnItsOwnStamps = types.StringNull()
    }
    if obj, ok := item["securityCaseNumberPrefix"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityCaseNumberPrefix = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityCaseNumberPrefix = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if arr, ok := item["securityCaseNumberPrefix"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityCaseNumberPrefix = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityCaseNumberPrefix = types.StringNull()
        }
    } else if val, ok := item["securityCaseNumberPrefix"].(string); ok {
        data.SecurityCaseNumberPrefix = types.StringValue(val)
    } else {
        data.SecurityCaseNumberPrefix = types.StringNull()
    }
    data.SecurityCaseNumbersStartAt = NumberFromAPI(data.SecurityCaseNumbersStartAt, item["securityCaseNumbersStartAt"])
    data.SecurityEventsDailyIngestionBudgetInGb = NumberFromAPI(data.SecurityEventsDailyIngestionBudgetInGb, item["securityEventsDailyIngestionBudgetInGB"])
    data.SecurityEventsIngestionRateLimitInMbPerSecond = NumberFromAPI(data.SecurityEventsIngestionRateLimitInMbPerSecond, item["securityEventsIngestionRateLimitInMBPerSecond"])
    if obj, ok := item["securityPrivateAddressesNoticeDismissedAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringNull()
        }
    } else if arr, ok := item["securityPrivateAddressesNoticeDismissedAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityPrivateAddressesNoticeDismissedAt = types.StringNull()
        }
    } else if val, ok := item["securityPrivateAddressesNoticeDismissedAt"].(string); ok {
        data.SecurityPrivateAddressesNoticeDismissedAt = types.StringValue(val)
    } else {
        data.SecurityPrivateAddressesNoticeDismissedAt = types.StringNull()
    }
    if val, ok := item["securityReadAccessLogForwardedFor"].(bool); ok {
        data.SecurityReadAccessLogForwardedFor = types.BoolValue(val)
    } else {
        data.SecurityReadAccessLogForwardedFor = types.BoolNull()
    }
    data.SecurityRiskCaseThreshold = NumberFromAPI(data.SecurityRiskCaseThreshold, item["securityRiskCaseThreshold"])
    if val, ok := item["securityTrustOwnLoadBalancers"].(bool); ok {
        data.SecurityTrustOwnLoadBalancers = types.BoolValue(val)
    } else {
        data.SecurityTrustOwnLoadBalancers = types.BoolNull()
    }
    if val, ok := item["securityTrustPrivateAddresses"].(bool); ok {
        data.SecurityTrustPrivateAddresses = types.BoolValue(val)
    } else {
        data.SecurityTrustPrivateAddresses = types.BoolNull()
    }
    if obj, ok := item["securityTrustedProxies"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.SecurityTrustedProxies = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.SecurityTrustedProxies = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if arr, ok := item["securityTrustedProxies"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.SecurityTrustedProxies = types.StringValue(string(jsonBytes))
        } else {
            data.SecurityTrustedProxies = types.StringNull()
        }
    } else if val, ok := item["securityTrustedProxies"].(string); ok {
        data.SecurityTrustedProxies = types.StringValue(val)
    } else {
        data.SecurityTrustedProxies = types.StringNull()
    }
    if val, ok := item["sendInvoicesByEmail"].(bool); ok {
        data.SendInvoicesByEmail = types.BoolValue(val)
    } else {
        data.SendInvoicesByEmail = types.BoolNull()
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
    data.SmsOrCallCurrentBalanceInUsdCents = NumberFromAPI(data.SmsOrCallCurrentBalanceInUsdCents, item["smsOrCallCurrentBalanceInUSDCents"])
    if val, ok := item["startIncidentsDeclaredByHandAcknowledged"].(bool); ok {
        data.StartIncidentsDeclaredByHandAcknowledged = types.BoolValue(val)
    } else {
        data.StartIncidentsDeclaredByHandAcknowledged = types.BoolNull()
    }
    if val, ok := item["storeSystemEventsInAuditLogs"].(bool); ok {
        data.StoreSystemEventsInAuditLogs = types.BoolValue(val)
    } else {
        data.StoreSystemEventsInAuditLogs = types.BoolNull()
    }
    if obj, ok := item["telemetryRetentionConfig"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TelemetryRetentionConfig = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TelemetryRetentionConfig = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TelemetryRetentionConfig = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TelemetryRetentionConfig = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = types.StringNull()
        }
    } else if arr, ok := item["telemetryRetentionConfig"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TelemetryRetentionConfig = types.StringValue(string(jsonBytes))
        } else {
            data.TelemetryRetentionConfig = types.StringNull()
        }
    } else if val, ok := item["telemetryRetentionConfig"].(string); ok {
        data.TelemetryRetentionConfig = types.StringValue(val)
    } else {
        data.TelemetryRetentionConfig = types.StringNull()
    }
    data.TotalDailyIngestionBudgetInGb = NumberFromAPI(data.TotalDailyIngestionBudgetInGb, item["totalDailyIngestionBudgetInGB"])
    data.TotalIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TotalIngestionRateLimitInMbPerSecond, item["totalIngestionRateLimitInMBPerSecond"])
    data.TracesDailyIngestionBudgetInGb = NumberFromAPI(data.TracesDailyIngestionBudgetInGb, item["tracesDailyIngestionBudgetInGB"])
    data.TracesIngestionRateLimitInMbPerSecond = NumberFromAPI(data.TracesIngestionRateLimitInMbPerSecond, item["tracesIngestionRateLimitInMBPerSecond"])
    if obj, ok := item["trialEndsAt"].(map[string]interface{}); ok {
        if val, ok := obj["_id"].(string); ok && val != "" {
            data.TrialEndsAt = types.StringValue(val)
        } else if val, ok := obj["value"].(string); ok {
            data.TrialEndsAt = types.StringValue(val)
        } else if val, ok := obj["value"].(float64); ok {
            data.TrialEndsAt = types.StringValue(fmt.Sprintf("%v", val))
        } else if jsonBytes, err := json.Marshal(obj); err == nil {
            data.TrialEndsAt = types.StringValue(string(jsonBytes))
        } else {
            data.TrialEndsAt = types.StringNull()
        }
    } else if arr, ok := item["trialEndsAt"].([]interface{}); ok {
        // A JSON array column, such as a runbook's steps: the array, as JSON
        if jsonBytes, err := json.Marshal(arr); err == nil {
            data.TrialEndsAt = types.StringValue(string(jsonBytes))
        } else {
            data.TrialEndsAt = types.StringNull()
        }
    } else if val, ok := item["trialEndsAt"].(string); ok {
        data.TrialEndsAt = types.StringValue(val)
    } else {
        data.TrialEndsAt = types.StringNull()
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
    if val, ok := item["useGlobalRunners"].(bool); ok {
        data.UseGlobalRunners = types.BoolValue(val)
    } else {
        data.UseGlobalRunners = types.BoolNull()
    }
    data.WorkflowRunsInLast30Days = NumberFromAPI(data.WorkflowRunsInLast30Days, item["workflowRunsInLast30Days"])

    // Write logs using the tflog package
    tflog.Trace(ctx, "read a data source")

    // Save data into Terraform state
    resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
