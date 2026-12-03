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
        {Order: 179, New: NewAlertEpisodeInternalNoteDataSource},
        {Order: 180, New: NewAlertEpisodeFeedDataSource},
        {Order: 236, New: NewScheduledMaintenanceReminderRuleDataSource},
        {Order: 283, New: NewStatusPageResourceDataSource},
        {Order: 293, New: NewScheduledMaintenanceStateDataSource},
        {Order: 440, New: NewNetworkDeviceDataSource},
        {Order: 442, New: NewNetworkDeviceUserOwnerDataSource},
        {Order: 462, New: NewNetworkDeviceLinkRuleDataSource},
        {Order: 465, New: NewNetworkDeviceNamingRuleDataSource},
        {Order: 528, New: NewCloudResourceOwnerRuleDataSource},
        {Order: 541, New: NewRumApplicationDataSource},
        {Order: 543, New: NewRumApplicationUserOwnerDataSource},
    }, nil)
}
