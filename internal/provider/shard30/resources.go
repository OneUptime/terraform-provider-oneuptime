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
        {Order: 140, New: NewAlertUserOwnerResource},
        {Order: 143, New: NewAlertEpisodeResource},
        {Order: 185, New: NewIncidentEpisodeLabelRuleResource},
        {Order: 194, New: NewServiceLevelObjectiveUserOwnerResource},
        {Order: 200, New: NewIncidentReminderRuleResource},
        {Order: 272, New: NewRunbookTeamOwnerResource},
        {Order: 285, New: NewStatusPageOidcResource},
        {Order: 309, New: NewOnCallScheduleUserOwnerResource},
        {Order: 313, New: NewOnCallDutyPolicyUserOwnerResource},
        {Order: 322, New: NewEscalationRuleScheduleResource},
        {Order: 332, New: NewAiAgentTeamOwnerResource},
        {Order: 334, New: NewAiAgentTaskPullRequestResource},
        {Order: 352, New: NewDashboardOidcResource},
        {Order: 356, New: NewWorkspaceNotificationRuleResource},
        {Order: 387, New: NewNetworkDeviceOwnerRuleResource},
        {Order: 398, New: NewNetworkSiteTeamOwnerResource},
        {Order: 485, New: NewEscalationRuleTeamLegacyResource},
        {Order: 496, New: NewEscalationRuleScheduleLegacyResource},
        {Order: 498, New: NewAiAgentTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 94, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamResource, NewLegacy: NewEscalationRuleTeamLegacyResource},
        {Order: 322, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleResource, NewLegacy: NewEscalationRuleScheduleLegacyResource},
        {Order: 332, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerResource, NewLegacy: NewAiAgentTeamOwnerLegacyResource},
    })
}
