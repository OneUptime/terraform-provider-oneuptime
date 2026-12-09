package shard13

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard13", []OrderedDataSource{
        {Order: 26, New: NewHuntRunDataSource},
        {Order: 49, New: NewDataStoreFeedDataSource},
        {Order: 55, New: NewDataSecurityIssueDataSource},
        {Order: 140, New: NewIncidentCustomFieldDataSource},
        {Order: 166, New: NewAlertFeedDataSource},
        {Order: 169, New: NewAlertInternalNoteDataSource},
        {Order: 175, New: NewAlertEpisodeMemberDataSource},
        {Order: 237, New: NewPublicNoteApprovalStepDataSource},
        {Order: 272, New: NewRunbookOwnerRuleDataSource},
        {Order: 329, New: NewScheduledMaintenanceUserOwnerDataSource},
        {Order: 336, New: NewPushNotificationLogDataSource},
        {Order: 372, New: NewProjectUserProfileDataSource},
        {Order: 393, New: NewWebAuthnCredentialDataSource},
        {Order: 397, New: NewExceptionActivityDataSource},
        {Order: 521, New: NewCloudCostRecommendationDataSource},
        {Order: 535, New: NewDatabaseTeamOwnerDataSource},
    }, nil)
}
