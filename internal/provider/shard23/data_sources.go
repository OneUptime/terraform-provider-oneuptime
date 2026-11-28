package shard23

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard23", []OrderedDataSource{
        {Order: 18, New: NewLogPipelineDataSource},
        {Order: 36, New: NewSecurityCaseAiActionDataSource},
        {Order: 85, New: NewDataObservabilitySettingDataSource},
        {Order: 113, New: NewLogRecordingRuleDataSource},
        {Order: 128, New: NewIncomingCallPolicyPhoneNumberDataSource},
        {Order: 155, New: NewPostmortemActionItemDataSource},
        {Order: 177, New: NewAlertEpisodeInternalNoteDataSource},
        {Order: 178, New: NewAlertEpisodeFeedDataSource},
        {Order: 234, New: NewScheduledMaintenanceReminderRuleDataSource},
        {Order: 280, New: NewStatusPageResourceDataSource},
        {Order: 290, New: NewScheduledMaintenanceStateDataSource},
        {Order: 436, New: NewNetworkDeviceDataSource},
        {Order: 438, New: NewNetworkDeviceUserOwnerDataSource},
        {Order: 458, New: NewNetworkDeviceLinkRuleDataSource},
        {Order: 461, New: NewNetworkDeviceNamingRuleDataSource},
        {Order: 524, New: NewCloudResourceOwnerRuleDataSource},
        {Order: 537, New: NewRumApplicationDataSource},
        {Order: 539, New: NewRumApplicationUserOwnerDataSource},
    }, nil)
}
