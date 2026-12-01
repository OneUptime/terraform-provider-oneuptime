package shard09

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard09", []OrderedResource{
        {Order: 6, New: NewTeamPermissionResource},
        {Order: 24, New: NewHuntResource},
        {Order: 29, New: NewSecurityCaseTaskResource},
        {Order: 73, New: NewSecurityLogSourceResource},
        {Order: 75, New: NewLogScrubRuleResource},
        {Order: 147, New: NewAlertEpisodeFeedResource},
        {Order: 170, New: NewIncidentGroupingRuleResource},
        {Order: 200, New: NewScheduledMaintenanceReminderRuleResource},
        {Order: 202, New: NewMonitorOwnerRuleResource},
        {Order: 229, New: NewXcpNgPoolOwnerRuleResource},
        {Order: 268, New: NewRunbookExecutionResource},
        {Order: 272, New: NewAiRuleResource},
        {Order: 321, New: NewServiceTeamOwnerResource},
        {Order: 331, New: NewLlmProviderResource},
        {Order: 464, New: NewDatabaseUserOwnerResource},
        {Order: 489, New: NewAiRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 272, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleResource, NewLegacy: NewAiRuleLegacyResource},
    })
}
