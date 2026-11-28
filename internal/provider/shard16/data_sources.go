package shard16

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard16", []OrderedDataSource{
        {Order: 22, New: NewRuleExceptionDataSource},
        {Order: 28, New: NewSecurityEventConnectionRunDataSource},
        {Order: 32, New: NewSecurityCaseNoteDataSource},
        {Order: 43, New: NewSecurityPlaybookDataSource},
        {Order: 88, New: NewProtectedEntityDataSource},
        {Order: 108, New: NewTracePipelineDataSource},
        {Order: 162, New: NewAlertStateDataSource},
        {Order: 172, New: NewAlertEpisodeDataSource},
        {Order: 197, New: NewIncidentEpisodeTeamOwnerDataSource},
        {Order: 214, New: NewIncidentEpisodeLabelRuleDataSource},
        {Order: 232, New: NewIncidentReminderRuleDataSource},
        {Order: 270, New: NewWorkflowOwnerRuleDataSource},
        {Order: 291, New: NewScheduledMaintenanceEventDataSource},
        {Order: 357, New: NewOnCallPolicyOwnerRuleDataSource},
        {Order: 377, New: NewAiConversationDataSource},
        {Order: 446, New: NewNetworkDeviceDiscoveryScanDataSource},
        {Order: 542, New: NewSavedProductAnalyticsViewDataSource},
    }, nil)
}
