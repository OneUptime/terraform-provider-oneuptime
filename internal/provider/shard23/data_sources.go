package shard23

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The data sources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterDataSources("shard23", []OrderedDataSource{
        {Order: 13, New: NewAlertEpisodeFeedDataSource},
        {Order: 14, New: NewAlertEpisodeInternalNoteDataSource},
        {Order: 77, New: NewCloudResourceOwnerRuleDataSource},
        {Order: 110, New: NewDataObservabilitySettingDataSource},
        {Order: 216, New: NewPostmortemActionItemDataSource},
        {Order: 242, New: NewIncomingCallPolicyPhoneNumberDataSource},
        {Order: 267, New: NewLogPipelineDataSource},
        {Order: 269, New: NewLogRecordingRuleDataSource},
        {Order: 302, New: NewNetworkDeviceDataSource},
        {Order: 308, New: NewNetworkDeviceLinkRuleDataSource},
        {Order: 309, New: NewNetworkDeviceNamingRuleDataSource},
        {Order: 313, New: NewNetworkDeviceUserOwnerDataSource},
        {Order: 379, New: NewRumApplicationDataSource},
        {Order: 383, New: NewRumApplicationUserOwnerDataSource},
        {Order: 408, New: NewScheduledMaintenanceReminderRuleDataSource},
        {Order: 409, New: NewScheduledMaintenanceStateDataSource},
        {Order: 422, New: NewSecurityCaseAiActionDataSource},
        {Order: 492, New: NewStatusPageResourceDataSource},
    }, nil)
}
