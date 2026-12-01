package shard09

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard09", []OrderedDataSource{
        {Order: 23, New: NewWatchlistDataSource},
        {Order: 106, New: NewAiConnectionDataSource},
        {Order: 115, New: NewApiKeyCustomRoleDataSource},
        {Order: 143, New: NewIncidentPublicNoteDataSource},
        {Order: 211, New: NewIncidentEpisodeOnCallRuleOwningTeamDataSource},
        {Order: 225, New: NewSloErrorBudgetPolicyTierDataSource},
        {Order: 316, New: NewTeamTeamOwnerDataSource},
        {Order: 342, New: NewScheduledMaintenanceNoteTemplateDataSource},
        {Order: 354, New: NewOnCallDutyPolicyFeedDataSource},
        {Order: 396, New: NewInventoryItemCustomFieldDataSource},
        {Order: 462, New: NewNetworkSiteAssignmentRuleDataSource},
        {Order: 507, New: NewCloudBudgetDataSource},
    }, nil)
}
