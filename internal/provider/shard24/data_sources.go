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
        {Order: 274, New: NewDashboardLabelRuleDataSource},
        {Order: 299, New: NewWorkflowLogDataSource},
        {Order: 320, New: NewStatusPageOidcDataSource},
        {Order: 324, New: NewMonitorUserOwnerDataSource},
        {Order: 327, New: NewStatusPageTeamOwnerDataSource},
        {Order: 365, New: NewEscalationRuleScheduleDataSource},
        {Order: 380, New: NewAiRunDataSource},
        {Order: 386, New: NewTotpAuthDataSource},
        {Order: 404, New: NewDashboardOidcDataSource},
        {Order: 405, New: NewDashboardTeamOwnerDataSource},
        {Order: 414, New: NewOnCallUserGroupDataSource},
        {Order: 476, New: NewProxmoxClusterUserOwnerDataSource},
        {Order: 514, New: NewNewResourceWithoutRequiredTagsDataSource},
        {Order: 547, New: NewMetricDataSource},
        {Order: 555, New: NewProfileSampleDataSource},
        {Order: 572, New: NewEscalationRuleScheduleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 365, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleDataSource, NewLegacy: NewEscalationRuleScheduleLegacyDataSource},
    })
}
