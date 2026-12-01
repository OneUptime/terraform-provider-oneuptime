package shard21

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard21", []OrderedResource{
        {Order: 23, New: NewWatchlistValueResource},
        {Order: 44, New: NewDataSecurityIssuePullRequestResource},
        {Order: 64, New: NewDataObservabilitySettingResource},
        {Order: 66, New: NewBlockResource},
        {Order: 125, New: NewPostmortemActionItemResource},
        {Order: 195, New: NewSloFeedResource},
        {Order: 217, New: NewProxmoxClusterOwnerRuleResource},
        {Order: 228, New: NewStorageArrayLabelRuleResource},
        {Order: 254, New: NewStatusPageHeaderLinkResource},
        {Order: 259, New: NewScheduledMaintenanceStateTimelineResource},
        {Order: 279, New: NewTeamUserOwnerResource},
        {Order: 280, New: NewRunbookVariableResource},
        {Order: 375, New: NewKubernetesClusterResource},
        {Order: 381, New: NewNetworkDeviceUserOwnerResource},
        {Order: 398, New: NewNetworkSiteLinkResource},
        {Order: 433, New: NewVcenterTeamOwnerResource},
        {Order: 504, New: NewVcenterTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 433, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerResource, NewLegacy: NewVcenterTeamOwnerLegacyResource},
    })
}
