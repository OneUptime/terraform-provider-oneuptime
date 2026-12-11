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
        {Order: 253, New: NewKubernetesClusterLabelRuleDataSource},
        {Order: 263, New: NewCephClusterLabelRuleDataSource},
        {Order: 333, New: NewWhatsappLogDataSource},
        {Order: 351, New: NewOnCallPolicyScheduleDataSource},
        {Order: 414, New: NewWorkspaceNotificationRuleOwningTeamDataSource},
        {Order: 417, New: NewAlertVideoCallDataSource},
        {Order: 432, New: NewCloudResourceFeedDataSource},
        {Order: 444, New: NewNetworkDeviceTeamOwnerDataSource},
        {Order: 491, New: NewStorageArrayDataSource},
        {Order: 506, New: NewServerlessFunctionDataSource},
        {Order: 546, New: NewRumApplicationTeamOwnerDataSource},
        {Order: 556, New: NewMonitorLogDataSource},
        {Order: 577, New: NewWhatsappLogLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 333, Name: "whatsapp_log", LegacyName: "whats_app_log", New: NewWhatsappLogDataSource, NewLegacy: NewWhatsappLogLegacyDataSource},
    })
}
