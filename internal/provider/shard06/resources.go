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
        {Order: 209, New: NewStatusPageMonitorGroupRuleResource},
        {Order: 264, New: NewScheduledMaintenanceCustomFieldResource},
        {Order: 301, New: NewMonitorGroupUserOwnerResource},
        {Order: 337, New: NewDataSourceResource},
        {Order: 394, New: NewNetworkDeviceDiscoveryScanResource},
        {Order: 402, New: NewNetworkSiteStatusEventResource},
        {Order: 412, New: NewPodmanHostResource},
        {Order: 458, New: NewCloudCostSettingResource},
    }, nil)
}
