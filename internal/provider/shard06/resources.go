package shard06

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard06", []OrderedResource{
        {Order: 34, New: NewAlertSeverityResource},
        {Order: 56, New: NewCloudCostSettingResource},
        {Order: 68, New: NewCustomRoleResource},
        {Order: 81, New: NewDataAssetFeedResource},
        {Order: 101, New: NewDataSourceResource},
        {Order: 116, New: NewRuleExceptionResource},
        {Order: 136, New: NewFormPrivateUserResource},
        {Order: 163, New: NewIncidentEpisodeRoleMemberResource},
        {Order: 244, New: NewMonitorGroupUserOwnerResource},
        {Order: 260, New: NewNetworkDeviceDiscoveryScanResource},
        {Order: 276, New: NewNetworkSiteStatusEventResource},
        {Order: 308, New: NewPodmanHostResource},
        {Order: 345, New: NewScheduledMaintenanceCustomFieldResource},
        {Order: 366, New: NewSecurityCaseCustomFieldResource},
        {Order: 379, New: NewSecurityPlaybookResource},
        {Order: 399, New: NewSloLabelRuleResource},
        {Order: 418, New: NewStatusPageMonitorGroupRuleResource},
        {Order: 458, New: NewTraceScrubRuleResource},
    }, nil)
}
