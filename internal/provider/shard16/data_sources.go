package shard16

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard16", []OrderedDataSource{
        {Order: 4, New: NewAiConversationDataSource},
        {Order: 12, New: NewAlertEpisodeDataSource},
        {Order: 40, New: NewAlertStateDataSource},
        {Order: 149, New: NewRuleExceptionDataSource},
        {Order: 179, New: NewHostCredentialProfileDataSource},
        {Order: 191, New: NewIncidentEpisodeLabelRuleDataSource},
        {Order: 196, New: NewIncidentEpisodeTeamOwnerDataSource},
        {Order: 223, New: NewIncidentReminderRuleDataSource},
        {Order: 305, New: NewNetworkDeviceDiscoveryScanDataSource},
        {Order: 337, New: NewOnCallPolicyOwnerRuleDataSource},
        {Order: 384, New: NewSavedProductAnalyticsViewDataSource},
        {Order: 396, New: NewScheduledMaintenanceEventDataSource},
        {Order: 426, New: NewSecurityCaseNoteDataSource},
        {Order: 437, New: NewSecurityEventConnectionRunDataSource},
        {Order: 443, New: NewSecurityPlaybookDataSource},
        {Order: 445, New: NewProtectedEntityDataSource},
        {Order: 525, New: NewTracePipelineDataSource},
        {Order: 549, New: NewWorkflowOwnerRuleDataSource},
    }, nil)
}
