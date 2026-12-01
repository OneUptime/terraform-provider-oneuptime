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
        {Order: 161, New: NewFormOidcDataSource},
        {Order: 224, New: NewSloBurnRateRuleDataSource},
        {Order: 257, New: NewIotFleetOwnerRuleDataSource},
        {Order: 265, New: NewVcenterOwnerRuleDataSource},
        {Order: 276, New: NewFileDataSource},
        {Order: 328, New: NewStatusPageUserOwnerDataSource},
        {Order: 345, New: NewMonitorGroupTeamOwnerDataSource},
        {Order: 359, New: NewOnCallScheduleLabelRuleDataSource},
        {Order: 372, New: NewProbeTeamOwnerDataSource},
        {Order: 406, New: NewDashboardUserOwnerDataSource},
        {Order: 490, New: NewXcpNgPoolTeamOwnerDataSource},
        {Order: 517, New: NewCloudCostReportDataSource},
        {Order: 521, New: NewCloudConnectionDataSource},
        {Order: 564, New: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 566, New: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 573, New: NewProbeTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 257, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleDataSource, NewLegacy: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 265, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleDataSource, NewLegacy: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 372, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerDataSource, NewLegacy: NewProbeTeamOwnerLegacyDataSource},
    })
}
