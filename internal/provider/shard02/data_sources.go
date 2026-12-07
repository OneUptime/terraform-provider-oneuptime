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
        {Order: 259, New: NewIotFleetOwnerRuleDataSource},
        {Order: 267, New: NewVcenterOwnerRuleDataSource},
        {Order: 278, New: NewFileDataSource},
        {Order: 330, New: NewStatusPageUserOwnerDataSource},
        {Order: 347, New: NewMonitorGroupTeamOwnerDataSource},
        {Order: 363, New: NewOnCallScheduleLabelRuleDataSource},
        {Order: 376, New: NewProbeTeamOwnerDataSource},
        {Order: 410, New: NewDashboardUserOwnerDataSource},
        {Order: 494, New: NewXcpNgPoolTeamOwnerDataSource},
        {Order: 521, New: NewCloudCostReportDataSource},
        {Order: 525, New: NewCloudConnectionDataSource},
        {Order: 568, New: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 570, New: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 577, New: NewProbeTeamOwnerLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 259, Name: "iot_fleet_owner_rule", LegacyName: "io_t_fleet_owner_rule", New: NewIotFleetOwnerRuleDataSource, NewLegacy: NewIotFleetOwnerRuleLegacyDataSource},
        {Order: 267, Name: "vcenter_owner_rule", LegacyName: "v_center_owner_rule", New: NewVcenterOwnerRuleDataSource, NewLegacy: NewVcenterOwnerRuleLegacyDataSource},
        {Order: 376, Name: "probe_team_owner", LegacyName: "probe_owner_team", New: NewProbeTeamOwnerDataSource, NewLegacy: NewProbeTeamOwnerLegacyDataSource},
    })
}
