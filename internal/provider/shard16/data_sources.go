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
        {Order: 271, New: NewWorkflowOwnerRuleDataSource},
        {Order: 292, New: NewScheduledMaintenanceEventDataSource},
        {Order: 358, New: NewOnCallPolicyOwnerRuleDataSource},
        {Order: 378, New: NewAiConversationDataSource},
        {Order: 448, New: NewNetworkDeviceDiscoveryScanDataSource},
        {Order: 544, New: NewSavedProductAnalyticsViewDataSource},
    }, nil)
}
