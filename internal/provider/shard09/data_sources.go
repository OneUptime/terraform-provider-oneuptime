package shard09

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard09", []OrderedDataSource{
        {Order: 44, New: NewApiKeyCustomRoleDataSource},
        {Order: 62, New: NewCloudBudgetDataSource},
        {Order: 175, New: NewHolidayCalendarDataSource},
        {Order: 194, New: NewIncidentEpisodeOnCallRuleOwningTeamDataSource},
        {Order: 222, New: NewIncidentPublicNoteDataSource},
        {Order: 245, New: NewInventoryItemCustomFieldDataSource},
        {Order: 264, New: NewAiConnectionDataSource},
        {Order: 319, New: NewNetworkSiteAssignmentRuleDataSource},
        {Order: 335, New: NewOnCallDutyPolicyFeedDataSource},
        {Order: 403, New: NewScheduledMaintenanceNoteTemplateDataSource},
        {Order: 447, New: NewWatchlistDataSource},
        {Order: 461, New: NewSloErrorBudgetPolicyTierDataSource},
        {Order: 512, New: NewTeamTeamOwnerDataSource},
    }, nil)
}
