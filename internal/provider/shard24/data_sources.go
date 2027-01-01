package shard24

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard24", []OrderedDataSource{
        {Order: 9, New: NewAiRunDataSource},
        {Order: 23, New: NewAlertEpisodeStateTimelineDataSource},
        {Order: 26, New: NewAlertIncidentRuleDataSource},
        {Order: 38, New: NewAlertReminderRuleDataSource},
        {Order: 82, New: NewNewResourceWithoutRequiredTagsDataSource},
        {Order: 89, New: NewDashboardLabelRuleDataSource},
        {Order: 90, New: NewDashboardOidcDataSource},
        {Order: 92, New: NewDashboardTeamOwnerDataSource},
        {Order: 100, New: NewTableLabelRuleDataSource},
        {Order: 103, New: NewTableTeamOwnerDataSource},
        {Order: 188, New: NewIncidentEpisodeDataSource},
        {Order: 225, New: NewIncidentSeverityDataSource},
        {Order: 228, New: NewIncidentStateDataSource},
        {Order: 282, New: NewMetricDataSource},
        {Order: 294, New: NewMonitorUserOwnerDataSource},
        {Order: 330, New: NewEscalationRuleScheduleDataSource},
        {Order: 366, New: NewProfileSampleDataSource},
        {Order: 375, New: NewProxmoxClusterUserOwnerDataSource},
        {Order: 484, New: NewStatusPageLabelRuleDataSource},
        {Order: 487, New: NewStatusPageOidcDataSource},
        {Order: 489, New: NewStatusPageTeamOwnerDataSource},
        {Order: 529, New: NewTraceScrubRuleDataSource},
        {Order: 532, New: NewTotpAuthDataSource},
        {Order: 548, New: NewWorkflowLogDataSource},
        {Order: 558, New: NewOnCallUserGroupDataSource},
        {Order: 573, New: NewEscalationRuleScheduleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 330, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleDataSource, NewLegacy: NewEscalationRuleScheduleLegacyDataSource},
    })
}
