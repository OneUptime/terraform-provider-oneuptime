package shard02

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard02", []OrderedDataSource{
        {Order: 64, New: NewCloudConnectionDataSource},
        {Order: 68, New: NewCloudCostReportDataSource},
        {Order: 93, New: NewDashboardUserOwnerDataSource},
        {Order: 104, New: NewTableUserOwnerDataSource},
        {Order: 167, New: NewFileDataSource},
        {Order: 170, New: NewFormOidcDataSource},
        {Order: 250, New: NewIotFleetOwnerRuleDataSource},
        {Order: 268, New: NewLogPipelineProcessorDataSource},
        {Order: 287, New: NewMonitorGroupTeamOwnerDataSource},
        {Order: 340, New: NewOnCallScheduleLabelRuleDataSource},
        {Order: 363, New: NewProbeTeamOwnerDataSource},
        {Order: 438, New: NewSecurityEventDestinationDataSource},
        {Order: 460, New: NewSloBurnRateRuleDataSource},
        {Order: 490, New: NewStatusPageUserOwnerDataSource},
        {Order: 541, New: NewVcenterOwnerRuleDataSource},
        {Order: 563, New: NewXcpNgPoolTeamOwnerDataSource},
        {Order: 570, New: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 582, New: NewProbeTeamOwnerLegacyDataSource},
        {Order: 589, New: NewVcenterOwnerRuleLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 250, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleDataSource, NewLegacy: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 363, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerDataSource, NewLegacy: NewProbeTeamOwnerLegacyDataSource},
        {Order: 541, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleDataSource, NewLegacy: NewVcenterOwnerRuleLegacyDataSource},
    })
}
