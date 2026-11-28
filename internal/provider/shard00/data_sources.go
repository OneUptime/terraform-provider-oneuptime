package shard00

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard00", []OrderedDataSource{
        {Order: 5, New: NewTeamMemberDataSource},
        {Order: 50, New: NewDataStoreUserOwnerDataSource},
        {Order: 72, New: NewDataProductDataSource},
        {Order: 81, New: NewPipelineUserOwnerDataSource},
        {Order: 90, New: NewBlockEnforcementDataSource},
        {Order: 117, New: NewStatusPageDataSource},
        {Order: 125, New: NewUserOverrideDataSource},
        {Order: 169, New: NewAlertUserOwnerDataSource},
        {Order: 170, New: NewAlertSeverityDataSource},
        {Order: 195, New: NewIncidentEpisodeStateTimelineDataSource},
        {Order: 267, New: NewVmwareHealthSettingDataSource},
        {Order: 333, New: NewWorkspaceNotificationLogDataSource},
        {Order: 397, New: NewTableViewDataSource},
        {Order: 398, New: NewDashboardDataSource},
        {Order: 423, New: NewVcenterFeedDataSource},
        {Order: 431, New: NewStatusPageScimLogDataSource},
        {Order: 566, New: NewVmwareHealthSettingLegacyDataSource},
        {Order: 574, New: NewVcenterFeedLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 267, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingDataSource, NewLegacy: NewVmwareHealthSettingLegacyDataSource},
        {Order: 423, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedDataSource, NewLegacy: NewVcenterFeedLegacyDataSource},
    })
}
