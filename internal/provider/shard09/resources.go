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
        {Order: 149, New: NewAlertEpisodeFeedResource},
        {Order: 172, New: NewIncidentGroupingRuleResource},
        {Order: 202, New: NewScheduledMaintenanceReminderRuleResource},
        {Order: 204, New: NewMonitorOwnerRuleResource},
        {Order: 232, New: NewXcpNgPoolOwnerRuleResource},
        {Order: 271, New: NewRunbookExecutionResource},
        {Order: 275, New: NewAiRuleResource},
        {Order: 326, New: NewServiceTeamOwnerResource},
        {Order: 336, New: NewLlmProviderResource},
        {Order: 470, New: NewDatabaseUserOwnerResource},
        {Order: 495, New: NewAiRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 275, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleResource, NewLegacy: NewAiRuleLegacyResource},
    })
}
