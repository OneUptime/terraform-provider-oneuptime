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
        {Order: 269, New: NewRunbookTeamOwnerResource},
        {Order: 282, New: NewStatusPageOidcResource},
        {Order: 304, New: NewOnCallScheduleUserOwnerResource},
        {Order: 308, New: NewOnCallDutyPolicyUserOwnerResource},
        {Order: 317, New: NewEscalationRuleScheduleResource},
        {Order: 327, New: NewAiAgentTeamOwnerResource},
        {Order: 329, New: NewAiAgentTaskPullRequestResource},
        {Order: 347, New: NewDashboardOidcResource},
        {Order: 351, New: NewWorkspaceNotificationRuleResource},
        {Order: 382, New: NewNetworkDeviceOwnerRuleResource},
        {Order: 393, New: NewNetworkSiteTeamOwnerResource},
        {Order: 479, New: NewEscalationRuleTeamLegacyResource},
        {Order: 490, New: NewEscalationRuleScheduleLegacyResource},
        {Order: 492, New: NewAiAgentTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 94, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamResource, NewLegacy: NewEscalationRuleTeamLegacyResource},
        {Order: 317, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleResource, NewLegacy: NewEscalationRuleScheduleLegacyResource},
        {Order: 327, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerResource, NewLegacy: NewAiAgentTeamOwnerLegacyResource},
    })
}
