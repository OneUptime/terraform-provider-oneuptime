package shard00

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard00", []OrderedDataSource{
        {Order: 36, New: NewAlertUserOwnerDataSource},
        {Order: 39, New: NewAlertSeverityDataSource},
        {Order: 87, New: NewDashboardDataSource},
        {Order: 113, New: NewPipelineUserOwnerDataSource},
        {Order: 116, New: NewDataProductDataSource},
        {Order: 139, New: NewDataStoreUserOwnerDataSource},
        {Order: 174, New: NewHolidayDataSource},
        {Order: 201, New: NewIncidentEpisodeStateTimelineDataSource},
        {Order: 345, New: NewUserOverrideDataSource},
        {Order: 418, New: NewBlockEnforcementDataSource},
        {Order: 456, New: NewServiceCustomFieldDataSource},
        {Order: 475, New: NewStatusPageDataSource},
        {Order: 485, New: NewStatusPageMonitorGroupRuleDataSource},
        {Order: 494, New: NewStatusPageScimLogDataSource},
        {Order: 505, New: NewTableViewDataSource},
        {Order: 510, New: NewTeamMemberDataSource},
        {Order: 537, New: NewVmwareHealthSettingDataSource},
        {Order: 539, New: NewVcenterFeedDataSource},
        {Order: 554, New: NewWorkspaceNotificationLogDataSource},
        {Order: 585, New: NewVmwareHealthSettingLegacyDataSource},
        {Order: 587, New: NewVcenterFeedLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 537, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingDataSource, NewLegacy: NewVmwareHealthSettingLegacyDataSource},
        {Order: 539, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedDataSource, NewLegacy: NewVcenterFeedLegacyDataSource},
    })
}
