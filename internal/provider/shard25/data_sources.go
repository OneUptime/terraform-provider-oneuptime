package shard25

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard25", []OrderedDataSource{
        {Order: 42, New: NewAlertVideoCallDataSource},
        {Order: 55, New: NewCephClusterLabelRuleDataSource},
        {Order: 75, New: NewCloudResourceFeedDataSource},
        {Order: 105, New: NewDataAssetUsageDataSource},
        {Order: 120, New: NewCheckSettingDataSource},
        {Order: 195, New: NewIncidentEpisodeOwnerRuleDataSource},
        {Order: 207, New: NewIncidentMeasurementValueDataSource},
        {Order: 255, New: NewKubernetesClusterLabelRuleDataSource},
        {Order: 291, New: NewMonitorLogDataSource},
        {Order: 312, New: NewNetworkDeviceTeamOwnerDataSource},
        {Order: 339, New: NewOnCallPolicyScheduleDataSource},
        {Order: 382, New: NewRumApplicationTeamOwnerDataSource},
        {Order: 449, New: NewServerlessFunctionDataSource},
        {Order: 499, New: NewStorageArrayDataSource},
        {Order: 545, New: NewWhatsappLogDataSource},
        {Order: 556, New: NewWorkspaceNotificationRuleOwningTeamDataSource},
        {Order: 592, New: NewWhatsappLogLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 545, Name: "whatsapp_log", LegacyName: "whats_app_log", New: NewWhatsappLogDataSource, NewLegacy: NewWhatsappLogLegacyDataSource},
    })
}
