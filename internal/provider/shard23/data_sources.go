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
        {Order: 281, New: NewStatusPageResourceDataSource},
        {Order: 291, New: NewScheduledMaintenanceStateDataSource},
        {Order: 438, New: NewNetworkDeviceDataSource},
        {Order: 440, New: NewNetworkDeviceUserOwnerDataSource},
        {Order: 460, New: NewNetworkDeviceLinkRuleDataSource},
        {Order: 463, New: NewNetworkDeviceNamingRuleDataSource},
        {Order: 526, New: NewCloudResourceOwnerRuleDataSource},
        {Order: 539, New: NewRumApplicationDataSource},
        {Order: 541, New: NewRumApplicationUserOwnerDataSource},
    }, nil)
}
