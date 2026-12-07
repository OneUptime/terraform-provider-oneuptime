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
        {Order: 164, New: NewAlertStateDataSource},
        {Order: 174, New: NewAlertEpisodeDataSource},
        {Order: 199, New: NewIncidentEpisodeTeamOwnerDataSource},
        {Order: 216, New: NewIncidentEpisodeLabelRuleDataSource},
        {Order: 234, New: NewIncidentReminderRuleDataSource},
        {Order: 273, New: NewWorkflowOwnerRuleDataSource},
        {Order: 294, New: NewScheduledMaintenanceEventDataSource},
        {Order: 362, New: NewOnCallPolicyOwnerRuleDataSource},
        {Order: 382, New: NewAiConversationDataSource},
        {Order: 452, New: NewNetworkDeviceDiscoveryScanDataSource},
        {Order: 548, New: NewSavedProductAnalyticsViewDataSource},
    }, nil)
}
