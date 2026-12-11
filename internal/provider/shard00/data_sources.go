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
        {Order: 243, New: NewStatusPageMonitorGroupRuleDataSource},
        {Order: 270, New: NewVmwareHealthSettingDataSource},
        {Order: 337, New: NewWorkspaceNotificationLogDataSource},
        {Order: 355, New: NewHolidayDataSource},
        {Order: 403, New: NewServiceCustomFieldDataSource},
        {Order: 404, New: NewTableViewDataSource},
        {Order: 405, New: NewDashboardDataSource},
        {Order: 430, New: NewVcenterFeedDataSource},
        {Order: 438, New: NewStatusPageScimLogDataSource},
        {Order: 574, New: NewVmwareHealthSettingLegacyDataSource},
        {Order: 583, New: NewVcenterFeedLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 270, Name: "vmware_health_setting", LegacyName: "v_mware_health_setting", New: NewVmwareHealthSettingDataSource, NewLegacy: NewVmwareHealthSettingLegacyDataSource},
        {Order: 430, Name: "vcenter_feed", LegacyName: "v_center_feed", New: NewVcenterFeedDataSource, NewLegacy: NewVcenterFeedLegacyDataSource},
    })
}
