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
        {Order: 238, New: NewDashboardOwnerRuleResource},
        {Order: 277, New: NewTeamTeamOwnerResource},
        {Order: 315, New: NewIncomingCallPolicyOwnerRuleResource},
        {Order: 317, New: NewCallAndSmsConfigResource},
        {Order: 365, New: NewOpenstackCloudFeedResource},
        {Order: 378, New: NewNetworkDeviceTeamOwnerResource},
        {Order: 381, New: NewNetworkDeviceLabelRuleResource},
        {Order: 417, New: NewIotFleetResource},
        {Order: 419, New: NewIotFleetUserOwnerResource},
        {Order: 443, New: NewCloudBudgetResource},
        {Order: 459, New: NewDatabaseEndpointResource},
        {Order: 491, New: NewOpenstackCloudFeedLegacyResource},
        {Order: 496, New: NewIotFleetLegacyResource},
        {Order: 498, New: NewIotFleetUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 365, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedResource, NewLegacy: NewOpenstackCloudFeedLegacyResource},
        {Order: 417, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetResource, NewLegacy: NewIotFleetLegacyResource},
        {Order: 419, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerResource, NewLegacy: NewIotFleetUserOwnerLegacyResource},
    })
}
