package shard06

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard06", []OrderedResource{
        {Order: 7, New: NewCustomRoleResource},
        {Order: 21, New: NewRuleExceptionResource},
        {Order: 35, New: NewSecurityCaseCustomFieldResource},
        {Order: 36, New: NewSecurityPlaybookResource},
        {Order: 51, New: NewDataAssetFeedResource},
        {Order: 84, New: NewTraceScrubRuleResource},
        {Order: 130, New: NewFormPrivateUserResource},
        {Order: 141, New: NewAlertSeverityResource},
        {Order: 165, New: NewIncidentEpisodeRoleMemberResource},
        {Order: 199, New: NewSloLabelRuleResource},
        {Order: 263, New: NewScheduledMaintenanceCustomFieldResource},
        {Order: 300, New: NewMonitorGroupUserOwnerResource},
        {Order: 334, New: NewDataSourceResource},
        {Order: 391, New: NewNetworkDeviceDiscoveryScanResource},
        {Order: 399, New: NewNetworkSiteStatusEventResource},
        {Order: 409, New: NewPodmanHostResource},
        {Order: 454, New: NewCloudCostSettingResource},
    }, nil)
}
