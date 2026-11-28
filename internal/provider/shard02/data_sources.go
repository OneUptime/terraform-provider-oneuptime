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
        {Order: 275, New: NewFileDataSource},
        {Order: 327, New: NewStatusPageUserOwnerDataSource},
        {Order: 344, New: NewMonitorGroupTeamOwnerDataSource},
        {Order: 358, New: NewOnCallScheduleLabelRuleDataSource},
        {Order: 371, New: NewProbeTeamOwnerDataSource},
        {Order: 404, New: NewDashboardUserOwnerDataSource},
        {Order: 488, New: NewXcpNgPoolTeamOwnerDataSource},
        {Order: 515, New: NewCloudCostReportDataSource},
        {Order: 519, New: NewCloudConnectionDataSource},
        {Order: 562, New: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 564, New: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 570, New: NewProbeTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 257, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleDataSource, NewLegacy: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 265, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleDataSource, NewLegacy: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 371, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerDataSource, NewLegacy: NewProbeTeamOwnerLegacyDataSource},
    })
}
