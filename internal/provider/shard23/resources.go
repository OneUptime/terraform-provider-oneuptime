package shard23

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard23", []OrderedResource{
        {Order: 43, New: NewCallAndSmsConfigResource},
        {Order: 51, New: NewCloudBudgetResource},
        {Order: 74, New: NewDashboardOwnerRuleResource},
        {Order: 80, New: NewDataAssetResource},
        {Order: 109, New: NewDatabaseEndpointResource},
        {Order: 165, New: NewIncidentFeedResource},
        {Order: 167, New: NewIncidentInternalNoteResource},
        {Order: 184, New: NewIncidentPublicNoteResource},
        {Order: 200, New: NewIncomingCallPolicyOwnerRuleResource},
        {Order: 208, New: NewIotFleetResource},
        {Order: 212, New: NewIotFleetUserOwnerResource},
        {Order: 222, New: NewAiConnectionResource},
        {Order: 261, New: NewNetworkDeviceLabelRuleResource},
        {Order: 267, New: NewNetworkDeviceTeamOwnerResource},
        {Order: 302, New: NewOpenstackCloudFeedResource},
        {Order: 374, New: NewEntityCriticalityResource},
        {Order: 421, New: NewStatusPageOwnerRuleResource},
        {Order: 444, New: NewTeamTeamOwnerResource},
        {Order: 488, New: NewIotFleetLegacyResource},
        {Order: 492, New: NewIotFleetUserOwnerLegacyResource},
        {Order: 497, New: NewOpenstackCloudFeedLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 208, Name: "iot_fleet", LegacyName: "io_t_fleet", New: NewIotFleetResource, NewLegacy: NewIotFleetLegacyResource},
        {Order: 212, Name: "iot_fleet_user_owner", LegacyName: "io_t_fleet_user_owner", New: NewIotFleetUserOwnerResource, NewLegacy: NewIotFleetUserOwnerLegacyResource},
        {Order: 302, Name: "openstack_cloud_feed", LegacyName: "open_stack_cloud_feed", New: NewOpenstackCloudFeedResource, NewLegacy: NewOpenstackCloudFeedLegacyResource},
    })
}
