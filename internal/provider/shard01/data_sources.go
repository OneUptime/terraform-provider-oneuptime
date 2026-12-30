package shard01

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard01", []OrderedDataSource{
        {Order: 8, New: NewAiRunEventDataSource},
        {Order: 18, New: NewAlertEpisodeOnCallRuleOwningTeamDataSource},
        {Order: 30, New: NewAlertMeasurementValueDataSource},
        {Order: 52, New: NewCallAndSmsConfigDataSource},
        {Order: 63, New: NewCloudCommitmentDataSource},
        {Order: 71, New: NewCloudCostDataSource},
        {Order: 91, New: NewDashboardOwnerRuleDataSource},
        {Order: 102, New: NewTableOwnerRuleDataSource},
        {Order: 109, New: NewDataIssueReportDataSource},
        {Order: 230, New: NewIncidentTemplateTeamOwnerDataSource},
        {Order: 233, New: NewIncidentVideoCallDataSource},
        {Order: 277, New: NewQueueUserOwnerDataSource},
        {Order: 279, New: NewMetricRecordingRuleDataSource},
        {Order: 306, New: NewNetworkDeviceLabelRuleDataSource},
        {Order: 333, New: NewOnCallDutyExecutionLogDataSource},
        {Order: 380, New: NewRumApplicationLabelRuleDataSource},
        {Order: 391, New: NewRunbookRuleDataSource},
        {Order: 434, New: NewEntityCriticalityDataSource},
        {Order: 488, New: NewStatusPageOwnerRuleDataSource},
        {Order: 528, New: NewTraceSavedViewDataSource},
        {Order: 537, New: NewVmwareHealthRuleOverrideDataSource},
        {Order: 561, New: NewXcpNgPoolFeedDataSource},
        {Order: 585, New: NewVmwareHealthRuleOverrideLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 537, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideDataSource, NewLegacy: NewVmwareHealthRuleOverrideLegacyDataSource},
    })
}
