package shard24

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard24", []OrderedDataSource{
        {Order: 79, New: NewTableTeamOwnerDataSource},
        {Order: 84, New: NewTableLabelRuleDataSource},
        {Order: 111, New: NewTraceScrubRuleDataSource},
        {Order: 137, New: NewIncidentStateDataSource},
        {Order: 151, New: NewIncidentSeverityDataSource},
        {Order: 176, New: NewAlertEpisodeStateTimelineDataSource},
        {Order: 184, New: NewAlertIncidentRuleDataSource},
        {Order: 193, New: NewIncidentEpisodeDataSource},
        {Order: 235, New: NewAlertReminderRuleDataSource},
        {Order: 241, New: NewStatusPageLabelRuleDataSource},
        {Order: 276, New: NewDashboardLabelRuleDataSource},
        {Order: 301, New: NewWorkflowLogDataSource},
        {Order: 322, New: NewStatusPageOidcDataSource},
        {Order: 326, New: NewMonitorUserOwnerDataSource},
        {Order: 329, New: NewStatusPageTeamOwnerDataSource},
        {Order: 367, New: NewEscalationRuleScheduleDataSource},
        {Order: 382, New: NewAiRunDataSource},
        {Order: 388, New: NewTotpAuthDataSource},
        {Order: 406, New: NewDashboardOidcDataSource},
        {Order: 407, New: NewDashboardTeamOwnerDataSource},
        {Order: 416, New: NewOnCallUserGroupDataSource},
        {Order: 478, New: NewProxmoxClusterUserOwnerDataSource},
        {Order: 516, New: NewNewResourceWithoutRequiredTagsDataSource},
        {Order: 549, New: NewMetricDataSource},
        {Order: 557, New: NewProfileSampleDataSource},
        {Order: 574, New: NewEscalationRuleScheduleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 367, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleDataSource, NewLegacy: NewEscalationRuleScheduleLegacyDataSource},
    })
}
