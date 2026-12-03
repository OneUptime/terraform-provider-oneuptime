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
        {Order: 271, New: NewRunbookOwnerRuleDataSource},
        {Order: 328, New: NewScheduledMaintenanceUserOwnerDataSource},
        {Order: 335, New: NewPushNotificationLogDataSource},
        {Order: 369, New: NewProjectUserProfileDataSource},
        {Order: 390, New: NewWebAuthnCredentialDataSource},
        {Order: 394, New: NewExceptionActivityDataSource},
        {Order: 518, New: NewCloudCostRecommendationDataSource},
        {Order: 532, New: NewDatabaseTeamOwnerDataSource},
    }, nil)
}
