package shard13

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard13", []OrderedDataSource{
        {Order: 16, New: NewAlertEpisodeMemberDataSource},
        {Order: 24, New: NewAlertFeedDataSource},
        {Order: 27, New: NewAlertInternalNoteDataSource},
        {Order: 67, New: NewCloudCostRecommendationDataSource},
        {Order: 127, New: NewDataSecurityIssueDataSource},
        {Order: 134, New: NewDataStoreFeedDataSource},
        {Order: 146, New: NewDatabaseTeamOwnerDataSource},
        {Order: 187, New: NewIncidentCustomFieldDataSource},
        {Order: 369, New: NewProjectUserProfileDataSource},
        {Order: 376, New: NewPublicNoteApprovalStepDataSource},
        {Order: 377, New: NewPushNotificationLogDataSource},
        {Order: 388, New: NewRunbookOwnerRuleDataSource},
        {Order: 406, New: NewScheduledMaintenanceUserOwnerDataSource},
        {Order: 441, New: NewHuntRunDataSource},
        {Order: 518, New: NewExceptionActivityDataSource},
        {Order: 534, New: NewWebAuthnCredentialDataSource},
    }, nil)
}
