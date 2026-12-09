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
        {Order: 277, New: NewDashboardLabelRuleDataSource},
        {Order: 302, New: NewWorkflowLogDataSource},
        {Order: 323, New: NewStatusPageOidcDataSource},
        {Order: 327, New: NewMonitorUserOwnerDataSource},
        {Order: 330, New: NewStatusPageTeamOwnerDataSource},
        {Order: 370, New: NewEscalationRuleScheduleDataSource},
        {Order: 385, New: NewAiRunDataSource},
        {Order: 391, New: NewTotpAuthDataSource},
        {Order: 409, New: NewDashboardOidcDataSource},
        {Order: 410, New: NewDashboardTeamOwnerDataSource},
        {Order: 419, New: NewOnCallUserGroupDataSource},
        {Order: 481, New: NewProxmoxClusterUserOwnerDataSource},
        {Order: 519, New: NewNewResourceWithoutRequiredTagsDataSource},
        {Order: 552, New: NewMetricDataSource},
        {Order: 560, New: NewProfileSampleDataSource},
        {Order: 577, New: NewEscalationRuleScheduleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 370, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleDataSource, NewLegacy: NewEscalationRuleScheduleLegacyDataSource},
    })
}
