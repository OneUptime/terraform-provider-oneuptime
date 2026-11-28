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
        {Order: 329, New: NewWhatsappLogDataSource},
        {Order: 347, New: NewOnCallPolicyScheduleDataSource},
        {Order: 407, New: NewWorkspaceNotificationRuleOwningTeamDataSource},
        {Order: 410, New: NewAlertVideoCallDataSource},
        {Order: 425, New: NewCloudResourceFeedDataSource},
        {Order: 437, New: NewNetworkDeviceTeamOwnerDataSource},
        {Order: 484, New: NewStorageArrayDataSource},
        {Order: 498, New: NewServerlessFunctionDataSource},
        {Order: 538, New: NewRumApplicationTeamOwnerDataSource},
        {Order: 548, New: NewMonitorLogDataSource},
        {Order: 568, New: NewWhatsappLogLegacyDataSource},
    }, []LegacyDataSourceAlias{
        {Order: 329, Name: "whatsapp_log", LegacyName: "whats_app_log", New: NewWhatsappLogDataSource, NewLegacy: NewWhatsappLogLegacyDataSource},
    })
}
