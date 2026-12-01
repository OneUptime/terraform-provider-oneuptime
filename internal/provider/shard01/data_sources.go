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
        {Order: 268, New: NewVmwareHealthRuleOverrideDataSource},
        {Order: 273, New: NewDashboardOwnerRuleDataSource},
        {Order: 307, New: NewRunbookRuleDataSource},
        {Order: 366, New: NewCallAndSmsConfigDataSource},
        {Order: 381, New: NewAiRunEventDataSource},
        {Order: 411, New: NewIncidentVideoCallDataSource},
        {Order: 421, New: NewXcpNgPoolFeedDataSource},
        {Order: 442, New: NewNetworkDeviceLabelRuleDataSource},
        {Order: 508, New: NewCloudCommitmentDataSource},
        {Order: 536, New: NewQueueUserOwnerDataSource},
        {Order: 542, New: NewRumApplicationLabelRuleDataSource},
        {Order: 553, New: NewCloudCostDataSource},
        {Order: 569, New: NewVmwareHealthRuleOverrideLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 268, Name: "vmware_health_rule_override", LegacyName: "v_mware_health_rule_override", New: NewVmwareHealthRuleOverrideDataSource, NewLegacy: NewVmwareHealthRuleOverrideLegacyDataSource},
    })
}
