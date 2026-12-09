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
        {Order: 189, New: NewAlertEpisodeOnCallRuleOwningTeamDataSource},
        {Order: 221, New: NewAlertMeasurementValueDataSource},
        {Order: 240, New: NewStatusPageOwnerRuleDataSource},
        {Order: 271, New: NewVmwareHealthRuleOverrideDataSource},
        {Order: 276, New: NewDashboardOwnerRuleDataSource},
        {Order: 310, New: NewRunbookRuleDataSource},
        {Order: 371, New: NewCallAndSmsConfigDataSource},
        {Order: 386, New: NewAiRunEventDataSource},
        {Order: 416, New: NewIncidentVideoCallDataSource},
        {Order: 426, New: NewXcpNgPoolFeedDataSource},
        {Order: 447, New: NewNetworkDeviceLabelRuleDataSource},
        {Order: 513, New: NewCloudCommitmentDataSource},
        {Order: 541, New: NewQueueUserOwnerDataSource},
        {Order: 547, New: NewRumApplicationLabelRuleDataSource},
        {Order: 558, New: NewCloudCostDataSource},
        {Order: 574, New: NewVmwareHealthRuleOverrideLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 271, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideDataSource, NewLegacy: NewVmwareHealthRuleOverrideLegacyDataSource},
    })
}
