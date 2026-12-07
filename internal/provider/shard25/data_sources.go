package shard25

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard25", []OrderedDataSource{
        {Order: 62, New: NewCheckSettingDataSource},
        {Order: 68, New: NewDataAssetUsageDataSource},
        {Order: 214, New: NewIncidentEpisodeOwnerRuleDataSource},
        {Order: 219, New: NewIncidentMeasurementValueDataSource},
        {Order: 252, New: NewKubernetesClusterLabelRuleDataSource},
        {Order: 262, New: NewCephClusterLabelRuleDataSource},
        {Order: 332, New: NewWhatsappLogDataSource},
        {Order: 350, New: NewOnCallPolicyScheduleDataSource},
        {Order: 413, New: NewWorkspaceNotificationRuleOwningTeamDataSource},
        {Order: 416, New: NewAlertVideoCallDataSource},
        {Order: 431, New: NewCloudResourceFeedDataSource},
        {Order: 443, New: NewNetworkDeviceTeamOwnerDataSource},
        {Order: 490, New: NewStorageArrayDataSource},
        {Order: 504, New: NewServerlessFunctionDataSource},
        {Order: 544, New: NewRumApplicationTeamOwnerDataSource},
        {Order: 554, New: NewMonitorLogDataSource},
        {Order: 575, New: NewWhatsappLogLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 332, Name: "whatsapp_log", LegacyName: "whats_app_log", New: NewWhatsappLogDataSource, NewLegacy: NewWhatsappLogLegacyDataSource},
    })
}
