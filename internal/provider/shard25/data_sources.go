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
        {Order: 212, New: NewIncidentEpisodeOwnerRuleDataSource},
        {Order: 217, New: NewIncidentMeasurementValueDataSource},
        {Order: 250, New: NewKubernetesClusterLabelRuleDataSource},
        {Order: 260, New: NewCephClusterLabelRuleDataSource},
        {Order: 330, New: NewWhatsappLogDataSource},
        {Order: 348, New: NewOnCallPolicyScheduleDataSource},
        {Order: 409, New: NewWorkspaceNotificationRuleOwningTeamDataSource},
        {Order: 412, New: NewAlertVideoCallDataSource},
        {Order: 427, New: NewCloudResourceFeedDataSource},
        {Order: 439, New: NewNetworkDeviceTeamOwnerDataSource},
        {Order: 486, New: NewStorageArrayDataSource},
        {Order: 500, New: NewServerlessFunctionDataSource},
        {Order: 540, New: NewRumApplicationTeamOwnerDataSource},
        {Order: 550, New: NewMonitorLogDataSource},
        {Order: 571, New: NewWhatsappLogLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 330, Name: "whatsapp_log", LegacyName: "whats_app_log", New: NewWhatsappLogDataSource, NewLegacy: NewWhatsappLogLegacyDataSource},
    })
}
