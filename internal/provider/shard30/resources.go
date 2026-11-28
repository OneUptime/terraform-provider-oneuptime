package shard30

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard30", []OrderedResource{
        {Order: 28, New: NewSecurityCaseNoteResource},
        {Order: 40, New: NewDataStoreUserOwnerResource},
        {Order: 63, New: NewTableLabelRuleResource},
        {Order: 65, New: NewProtectedEntityResource},
        {Order: 94, New: NewEscalationRuleTeamResource},
        {Order: 138, New: NewAlertUserOwnerResource},
        {Order: 141, New: NewAlertEpisodeResource},
        {Order: 183, New: NewIncidentEpisodeLabelRuleResource},
        {Order: 192, New: NewServiceLevelObjectiveUserOwnerResource},
        {Order: 198, New: NewIncidentReminderRuleResource},
        {Order: 268, New: NewRunbookTeamOwnerResource},
        {Order: 281, New: NewStatusPageOidcResource},
        {Order: 303, New: NewOnCallScheduleUserOwnerResource},
        {Order: 307, New: NewOnCallDutyPolicyUserOwnerResource},
        {Order: 316, New: NewEscalationRuleScheduleResource},
        {Order: 326, New: NewAiAgentTeamOwnerResource},
        {Order: 328, New: NewAiAgentTaskPullRequestResource},
        {Order: 345, New: NewDashboardOidcResource},
        {Order: 349, New: NewWorkspaceNotificationRuleResource},
        {Order: 380, New: NewNetworkDeviceOwnerRuleResource},
        {Order: 391, New: NewNetworkSiteTeamOwnerResource},
        {Order: 477, New: NewEscalationRuleTeamLegacyResource},
        {Order: 487, New: NewEscalationRuleScheduleLegacyResource},
        {Order: 489, New: NewAiAgentTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 94, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamResource, NewLegacy: NewEscalationRuleTeamLegacyResource},
        {Order: 316, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleResource, NewLegacy: NewEscalationRuleScheduleLegacyResource},
        {Order: 326, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerResource, NewLegacy: NewAiAgentTeamOwnerLegacyResource},
    })
}
