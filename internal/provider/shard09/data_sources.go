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
        {Order: 213, New: NewIncidentEpisodeOnCallRuleOwningTeamDataSource},
        {Order: 227, New: NewSloErrorBudgetPolicyTierDataSource},
        {Order: 319, New: NewTeamTeamOwnerDataSource},
        {Order: 345, New: NewScheduledMaintenanceNoteTemplateDataSource},
        {Order: 354, New: NewHolidayCalendarDataSource},
        {Order: 359, New: NewOnCallDutyPolicyFeedDataSource},
        {Order: 401, New: NewInventoryItemCustomFieldDataSource},
        {Order: 467, New: NewNetworkSiteAssignmentRuleDataSource},
        {Order: 513, New: NewCloudBudgetDataSource},
    }, nil)
}
