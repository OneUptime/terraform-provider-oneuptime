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
        {Order: 171, New: NewAlertUserOwnerDataSource},
        {Order: 172, New: NewAlertSeverityDataSource},
        {Order: 197, New: NewIncidentEpisodeStateTimelineDataSource},
        {Order: 269, New: NewVmwareHealthSettingDataSource},
        {Order: 336, New: NewWorkspaceNotificationLogDataSource},
        {Order: 400, New: NewServiceCustomFieldDataSource},
        {Order: 401, New: NewTableViewDataSource},
        {Order: 402, New: NewDashboardDataSource},
        {Order: 427, New: NewVcenterFeedDataSource},
        {Order: 435, New: NewStatusPageScimLogDataSource},
        {Order: 570, New: NewVmwareHealthSettingLegacyDataSource},
        {Order: 579, New: NewVcenterFeedLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 269, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingDataSource, NewLegacy: NewVmwareHealthSettingLegacyDataSource},
        {Order: 427, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedDataSource, NewLegacy: NewVcenterFeedLegacyDataSource},
    })
}
