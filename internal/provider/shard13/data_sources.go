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
        {Order: 164, New: NewAlertFeedDataSource},
        {Order: 167, New: NewAlertInternalNoteDataSource},
        {Order: 173, New: NewAlertEpisodeMemberDataSource},
        {Order: 235, New: NewPublicNoteApprovalStepDataSource},
        {Order: 269, New: NewRunbookOwnerRuleDataSource},
        {Order: 326, New: NewScheduledMaintenanceUserOwnerDataSource},
        {Order: 333, New: NewPushNotificationLogDataSource},
        {Order: 367, New: NewProjectUserProfileDataSource},
        {Order: 388, New: NewWebAuthnCredentialDataSource},
        {Order: 392, New: NewExceptionActivityDataSource},
        {Order: 516, New: NewCloudCostRecommendationDataSource},
        {Order: 530, New: NewDatabaseTeamOwnerDataSource},
    }, nil)
}
