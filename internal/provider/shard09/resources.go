package shard09

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard09", []OrderedResource{
        {Order: 9, New: NewAlertEpisodeFeedResource},
        {Order: 42, New: NewAiRuleResource},
        {Order: 114, New: NewDatabaseUserOwnerResource},
        {Order: 166, New: NewIncidentGroupingRuleResource},
        {Order: 223, New: NewLlmProviderResource},
        {Order: 229, New: NewLogScrubRuleResource},
        {Order: 247, New: NewMonitorOwnerRuleResource},
        {Order: 334, New: NewRunbookExecutionResource},
        {Order: 355, New: NewScheduledMaintenanceReminderRuleResource},
        {Order: 373, New: NewSecurityCaseTaskResource},
        {Order: 377, New: NewHuntResource},
        {Order: 378, New: NewSecurityLogSourceResource},
        {Order: 405, New: NewServiceTeamOwnerResource},
        {Order: 446, New: NewTeamPermissionResource},
        {Order: 481, New: NewXcpNgPoolOwnerRuleResource},
        {Order: 486, New: NewAiRuleLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 42, Name: "ai_rule", LegacyName: "auto_remediation_rule", New: NewAiRuleResource, NewLegacy: NewAiRuleLegacyResource},
    })
}
