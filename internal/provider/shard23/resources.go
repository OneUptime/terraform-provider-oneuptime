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
        {Order: 206, New: NewStatusPageOwnerRuleResource},
        {Order: 241, New: NewDashboardOwnerRuleResource},
        {Order: 280, New: NewTeamTeamOwnerResource},
        {Order: 320, New: NewIncomingCallPolicyOwnerRuleResource},
        {Order: 322, New: NewCallAndSmsConfigResource},
        {Order: 371, New: NewOpenstackCloudFeedResource},
        {Order: 384, New: NewNetworkDeviceTeamOwnerResource},
        {Order: 387, New: NewNetworkDeviceLabelRuleResource},
        {Order: 423, New: NewIotFleetResource},
        {Order: 425, New: NewIotFleetUserOwnerResource},
        {Order: 449, New: NewCloudBudgetResource},
        {Order: 465, New: NewDatabaseEndpointResource},
        {Order: 498, New: NewOpenstackCloudFeedLegacyResource},
        {Order: 503, New: NewIotFleetLegacyResource},
        {Order: 505, New: NewIotFleetUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 371, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedResource, NewLegacy: NewOpenstackCloudFeedLegacyResource},
        {Order: 423, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetResource, NewLegacy: NewIotFleetLegacyResource},
        {Order: 425, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerResource, NewLegacy: NewIotFleetUserOwnerLegacyResource},
    })
}
