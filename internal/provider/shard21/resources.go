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
        {Order: 197, New: NewSloFeedResource},
        {Order: 220, New: NewProxmoxClusterOwnerRuleResource},
        {Order: 231, New: NewStorageArrayLabelRuleResource},
        {Order: 257, New: NewStatusPageHeaderLinkResource},
        {Order: 262, New: NewScheduledMaintenanceStateTimelineResource},
        {Order: 282, New: NewTeamUserOwnerResource},
        {Order: 283, New: NewRunbookVariableResource},
        {Order: 380, New: NewKubernetesClusterResource},
        {Order: 386, New: NewNetworkDeviceUserOwnerResource},
        {Order: 403, New: NewNetworkSiteLinkResource},
        {Order: 438, New: NewVcenterTeamOwnerResource},
        {Order: 509, New: NewVcenterTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 438, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerResource, NewLegacy: NewVcenterTeamOwnerLegacyResource},
    })
}
