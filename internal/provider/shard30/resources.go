package shard30

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard30", []OrderedResource{
        {Order: 1, New: NewAiAgentTeamOwnerResource},
        {Order: 3, New: NewAiAgentTaskPullRequestResource},
        {Order: 8, New: NewAlertEpisodeResource},
        {Order: 31, New: NewAlertUserOwnerResource},
        {Order: 73, New: NewDashboardOidcResource},
        {Order: 82, New: NewTableLabelRuleResource},
        {Order: 107, New: NewDataStoreUserOwnerResource},
        {Order: 154, New: NewIncidentEpisodeLabelRuleResource},
        {Order: 185, New: NewIncidentReminderRuleResource},
        {Order: 266, New: NewNetworkDeviceOwnerRuleResource},
        {Order: 274, New: NewNetworkSiteTeamOwnerResource},
        {Order: 283, New: NewEscalationRuleScheduleResource},
        {Order: 284, New: NewEscalationRuleTeamResource},
        {Order: 295, New: NewOnCallScheduleUserOwnerResource},
        {Order: 300, New: NewOnCallDutyPolicyUserOwnerResource},
        {Order: 337, New: NewRunbookTeamOwnerResource},
        {Order: 368, New: NewSecurityCaseNoteResource},
        {Order: 381, New: NewProtectedEntityResource},
        {Order: 403, New: NewServiceLevelObjectiveUserOwnerResource},
        {Order: 420, New: NewStatusPageOidcResource},
        {Order: 474, New: NewWorkspaceNotificationRuleResource},
        {Order: 485, New: NewAiAgentTeamOwnerLegacyResource},
        {Order: 493, New: NewEscalationRuleScheduleLegacyResource},
        {Order: 494, New: NewEscalationRuleTeamLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 1, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerResource, NewLegacy: NewAiAgentTeamOwnerLegacyResource},
        {Order: 283, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleResource, NewLegacy: NewEscalationRuleScheduleLegacyResource},
        {Order: 284, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamResource, NewLegacy: NewEscalationRuleTeamLegacyResource},
    })
}
