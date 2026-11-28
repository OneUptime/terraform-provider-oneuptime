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
        {Order: 253, New: NewStatusPageHeaderLinkResource},
        {Order: 258, New: NewScheduledMaintenanceStateTimelineResource},
        {Order: 278, New: NewTeamUserOwnerResource},
        {Order: 279, New: NewRunbookVariableResource},
        {Order: 373, New: NewKubernetesClusterResource},
        {Order: 379, New: NewNetworkDeviceUserOwnerResource},
        {Order: 396, New: NewNetworkSiteLinkResource},
        {Order: 431, New: NewVcenterTeamOwnerResource},
        {Order: 501, New: NewVcenterTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 431, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerResource, NewLegacy: NewVcenterTeamOwnerLegacyResource},
    })
}
