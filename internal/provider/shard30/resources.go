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
        {Order: 271, New: NewRunbookTeamOwnerResource},
        {Order: 284, New: NewStatusPageOidcResource},
        {Order: 306, New: NewOnCallScheduleUserOwnerResource},
        {Order: 310, New: NewOnCallDutyPolicyUserOwnerResource},
        {Order: 319, New: NewEscalationRuleScheduleResource},
        {Order: 329, New: NewAiAgentTeamOwnerResource},
        {Order: 331, New: NewAiAgentTaskPullRequestResource},
        {Order: 349, New: NewDashboardOidcResource},
        {Order: 353, New: NewWorkspaceNotificationRuleResource},
        {Order: 384, New: NewNetworkDeviceOwnerRuleResource},
        {Order: 395, New: NewNetworkSiteTeamOwnerResource},
        {Order: 481, New: NewEscalationRuleTeamLegacyResource},
        {Order: 492, New: NewEscalationRuleScheduleLegacyResource},
        {Order: 494, New: NewAiAgentTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 94, Name: "escalation_rule_team", LegacyName: "team_on_call_duty_escalation_rule", New: NewEscalationRuleTeamResource, NewLegacy: NewEscalationRuleTeamLegacyResource},
        {Order: 319, Name: "escalation_rule_schedule", LegacyName: "schedules_on_call_duty_escalation_rule", New: NewEscalationRuleScheduleResource, NewLegacy: NewEscalationRuleScheduleLegacyResource},
        {Order: 329, Name: "ai_agent_team_owner", LegacyName: "ai_agent_owner_team", New: NewAiAgentTeamOwnerResource, NewLegacy: NewAiAgentTeamOwnerLegacyResource},
    })
}
