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
        {Order: 128, New: NewFormPrivateUserResource},
        {Order: 139, New: NewAlertSeverityResource},
        {Order: 163, New: NewIncidentEpisodeRoleMemberResource},
        {Order: 197, New: NewSloLabelRuleResource},
        {Order: 261, New: NewScheduledMaintenanceCustomFieldResource},
        {Order: 298, New: NewMonitorGroupUserOwnerResource},
        {Order: 332, New: NewDataSourceResource},
        {Order: 389, New: NewNetworkDeviceDiscoveryScanResource},
        {Order: 397, New: NewNetworkSiteStatusEventResource},
        {Order: 407, New: NewPodmanHostResource},
        {Order: 452, New: NewCloudCostSettingResource},
    }, nil)
}
