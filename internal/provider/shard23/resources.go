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
        {Order: 242, New: NewDashboardOwnerRuleResource},
        {Order: 281, New: NewTeamTeamOwnerResource},
        {Order: 321, New: NewIncomingCallPolicyOwnerRuleResource},
        {Order: 323, New: NewCallAndSmsConfigResource},
        {Order: 372, New: NewOpenstackCloudFeedResource},
        {Order: 385, New: NewNetworkDeviceTeamOwnerResource},
        {Order: 388, New: NewNetworkDeviceLabelRuleResource},
        {Order: 424, New: NewIotFleetResource},
        {Order: 426, New: NewIotFleetUserOwnerResource},
        {Order: 451, New: NewCloudBudgetResource},
        {Order: 467, New: NewDatabaseEndpointResource},
        {Order: 500, New: NewOpenstackCloudFeedLegacyResource},
        {Order: 505, New: NewIotFleetLegacyResource},
        {Order: 507, New: NewIotFleetUserOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 372, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedResource, NewLegacy: NewOpenstackCloudFeedLegacyResource},
        {Order: 424, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetResource, NewLegacy: NewIotFleetLegacyResource},
        {Order: 426, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerResource, NewLegacy: NewIotFleetUserOwnerLegacyResource},
    })
}
