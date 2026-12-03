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
        {Order: 318, New: NewIncomingCallPolicyOwnerRuleResource},
        {Order: 320, New: NewCallAndSmsConfigResource},
        {Order: 369, New: NewOpenstackCloudFeedResource},
        {Order: 382, New: NewNetworkDeviceTeamOwnerResource},
        {Order: 385, New: NewNetworkDeviceLabelRuleResource},
        {Order: 421, New: NewIotFleetResource},
        {Order: 423, New: NewIotFleetUserOwnerResource},
        {Order: 447, New: NewCloudBudgetResource},
        {Order: 463, New: NewDatabaseEndpointResource},
        {Order: 496, New: NewOpenstackCloudFeedLegacyResource},
        {Order: 501, New: NewIotFleetLegacyResource},
        {Order: 503, New: NewIotFleetUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 369, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedResource, NewLegacy: NewOpenstackCloudFeedLegacyResource},
        {Order: 421, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetResource, NewLegacy: NewIotFleetLegacyResource},
        {Order: 423, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerResource, NewLegacy: NewIotFleetUserOwnerLegacyResource},
    })
}
