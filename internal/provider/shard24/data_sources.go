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
        {Order: 174, New: NewAlertEpisodeStateTimelineDataSource},
        {Order: 182, New: NewAlertIncidentRuleDataSource},
        {Order: 191, New: NewIncidentEpisodeDataSource},
        {Order: 233, New: NewAlertReminderRuleDataSource},
        {Order: 239, New: NewStatusPageLabelRuleDataSource},
        {Order: 273, New: NewDashboardLabelRuleDataSource},
        {Order: 298, New: NewWorkflowLogDataSource},
        {Order: 319, New: NewStatusPageOidcDataSource},
        {Order: 323, New: NewMonitorUserOwnerDataSource},
        {Order: 326, New: NewStatusPageTeamOwnerDataSource},
        {Order: 364, New: NewEscalationRuleScheduleDataSource},
        {Order: 379, New: NewAiRunDataSource},
        {Order: 385, New: NewTotpAuthDataSource},
        {Order: 402, New: NewDashboardOidcDataSource},
        {Order: 403, New: NewDashboardTeamOwnerDataSource},
        {Order: 412, New: NewOnCallUserGroupDataSource},
        {Order: 474, New: NewProxmoxClusterUserOwnerDataSource},
        {Order: 512, New: NewNewResourceWithoutRequiredTagsDataSource},
        {Order: 545, New: NewMetricDataSource},
        {Order: 553, New: NewProfileSampleDataSource},
        {Order: 569, New: NewEscalationRuleScheduleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 364, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleDataSource, NewLegacy: NewEscalationRuleScheduleLegacyDataSource},
    })
}
