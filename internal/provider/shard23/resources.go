package shard23

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard23", []OrderedResource{
        {Order: 50, New: NewDataAssetResource},
        {Order: 70, New: NewEntityCriticalityResource},
        {Order: 79, New: NewAiConnectionResource},
        {Order: 109, New: NewIncidentFeedResource},
        {Order: 112, New: NewIncidentInternalNoteResource},
        {Order: 113, New: NewIncidentPublicNoteResource},
        {Order: 204, New: NewStatusPageOwnerRuleResource},
        {Order: 239, New: NewDashboardOwnerRuleResource},
        {Order: 278, New: NewTeamTeamOwnerResource},
        {Order: 316, New: NewIncomingCallPolicyOwnerRuleResource},
        {Order: 318, New: NewCallAndSmsConfigResource},
        {Order: 367, New: NewOpenstackCloudFeedResource},
        {Order: 380, New: NewNetworkDeviceTeamOwnerResource},
        {Order: 383, New: NewNetworkDeviceLabelRuleResource},
        {Order: 419, New: NewIotFleetResource},
        {Order: 421, New: NewIotFleetUserOwnerResource},
        {Order: 445, New: NewCloudBudgetResource},
        {Order: 461, New: NewDatabaseEndpointResource},
        {Order: 494, New: NewOpenstackCloudFeedLegacyResource},
        {Order: 499, New: NewIotFleetLegacyResource},
        {Order: 501, New: NewIotFleetUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 367, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedResource, NewLegacy: NewOpenstackCloudFeedLegacyResource},
        {Order: 419, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetResource, NewLegacy: NewIotFleetLegacyResource},
        {Order: 421, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerResource, NewLegacy: NewIotFleetUserOwnerLegacyResource},
    })
}
