package shard02

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard02", []OrderedDataSource{
        {Order: 19, New: NewLogPipelineProcessorDataSource},
        {Order: 78, New: NewTableUserOwnerDataSource},
        {Order: 98, New: NewSecurityEventDestinationDataSource},
        {Order: 163, New: NewFormOidcDataSource},
        {Order: 226, New: NewSloBurnRateRuleDataSource},
        {Order: 260, New: NewIotFleetOwnerRuleDataSource},
        {Order: 268, New: NewVcenterOwnerRuleDataSource},
        {Order: 279, New: NewFileDataSource},
        {Order: 331, New: NewStatusPageUserOwnerDataSource},
        {Order: 348, New: NewMonitorGroupTeamOwnerDataSource},
        {Order: 364, New: NewOnCallScheduleLabelRuleDataSource},
        {Order: 377, New: NewProbeTeamOwnerDataSource},
        {Order: 411, New: NewDashboardUserOwnerDataSource},
        {Order: 495, New: NewXcpNgPoolTeamOwnerDataSource},
        {Order: 522, New: NewCloudCostReportDataSource},
        {Order: 526, New: NewCloudConnectionDataSource},
        {Order: 569, New: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 571, New: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 578, New: NewProbeTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 260, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleDataSource, NewLegacy: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 268, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleDataSource, NewLegacy: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 377, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerDataSource, NewLegacy: NewProbeTeamOwnerLegacyDataSource},
    })
}
