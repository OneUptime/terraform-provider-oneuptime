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
        {Order: 219, New: NewProxmoxClusterOwnerRuleResource},
        {Order: 230, New: NewStorageArrayLabelRuleResource},
        {Order: 256, New: NewStatusPageHeaderLinkResource},
        {Order: 261, New: NewScheduledMaintenanceStateTimelineResource},
        {Order: 281, New: NewTeamUserOwnerResource},
        {Order: 282, New: NewRunbookVariableResource},
        {Order: 377, New: NewKubernetesClusterResource},
        {Order: 383, New: NewNetworkDeviceUserOwnerResource},
        {Order: 400, New: NewNetworkSiteLinkResource},
        {Order: 435, New: NewVcenterTeamOwnerResource},
        {Order: 506, New: NewVcenterTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 435, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerResource, NewLegacy: NewVcenterTeamOwnerLegacyResource},
    })
}
