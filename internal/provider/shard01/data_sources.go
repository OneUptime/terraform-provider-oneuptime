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
        {Order: 270, New: NewVmwareHealthRuleOverrideDataSource},
        {Order: 275, New: NewDashboardOwnerRuleDataSource},
        {Order: 309, New: NewRunbookRuleDataSource},
        {Order: 368, New: NewCallAndSmsConfigDataSource},
        {Order: 383, New: NewAiRunEventDataSource},
        {Order: 413, New: NewIncidentVideoCallDataSource},
        {Order: 423, New: NewXcpNgPoolFeedDataSource},
        {Order: 444, New: NewNetworkDeviceLabelRuleDataSource},
        {Order: 510, New: NewCloudCommitmentDataSource},
        {Order: 538, New: NewQueueUserOwnerDataSource},
        {Order: 544, New: NewRumApplicationLabelRuleDataSource},
        {Order: 555, New: NewCloudCostDataSource},
        {Order: 571, New: NewVmwareHealthRuleOverrideLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 270, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideDataSource, NewLegacy: NewVmwareHealthRuleOverrideLegacyDataSource},
    })
}
