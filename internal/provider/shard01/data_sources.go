package shard01

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard01", []OrderedDataSource{
        {Order: 16, New: NewTraceSavedViewDataSource},
        {Order: 77, New: NewDataIssueReportDataSource},
        {Order: 80, New: NewTableOwnerRuleDataSource},
        {Order: 97, New: NewEntityCriticalityDataSource},
        {Order: 107, New: NewMetricRecordingRuleDataSource},
        {Order: 123, New: NewOnCallDutyExecutionLogDataSource},
        {Order: 145, New: NewIncidentTemplateTeamOwnerDataSource},
        {Order: 187, New: NewAlertEpisodeOnCallRuleOwningTeamDataSource},
        {Order: 219, New: NewAlertMeasurementValueDataSource},
        {Order: 238, New: NewStatusPageOwnerRuleDataSource},
        {Order: 272, New: NewDashboardOwnerRuleDataSource},
        {Order: 306, New: NewRunbookRuleDataSource},
        {Order: 365, New: NewCallAndSmsConfigDataSource},
        {Order: 380, New: NewAiRunEventDataSource},
        {Order: 409, New: NewIncidentVideoCallDataSource},
        {Order: 419, New: NewXcpNgPoolFeedDataSource},
        {Order: 440, New: NewNetworkDeviceLabelRuleDataSource},
        {Order: 506, New: NewCloudCommitmentDataSource},
        {Order: 534, New: NewQueueUserOwnerDataSource},
        {Order: 540, New: NewRumApplicationLabelRuleDataSource},
        {Order: 551, New: NewCloudCostDataSource},
    }, nil)
}
