package shard21

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard21", []OrderedResource{
        {Order: 89, New: NewDataObservabilitySettingResource},
        {Order: 98, New: NewDataSecurityIssuePullRequestResource},
        {Order: 178, New: NewPostmortemActionItemResource},
        {Order: 213, New: NewKubernetesClusterResource},
        {Order: 268, New: NewNetworkDeviceUserOwnerResource},
        {Order: 273, New: NewNetworkSiteLinkResource},
        {Order: 322, New: NewProxmoxClusterOwnerRuleResource},
        {Order: 340, New: NewRunbookVariableResource},
        {Order: 357, New: NewScheduledMaintenanceStateTimelineResource},
        {Order: 362, New: NewBlockResource},
        {Order: 384, New: NewWatchlistValueResource},
        {Order: 398, New: NewSloFeedResource},
        {Order: 415, New: NewStatusPageHeaderLinkResource},
        {Order: 433, New: NewStorageArrayLabelRuleResource},
        {Order: 445, New: NewTeamUserOwnerResource},
        {Order: 466, New: NewVcenterTeamOwnerResource},
        {Order: 510, New: NewVcenterTeamOwnerLegacyResource},
    }, []LegacyResourceAlias{
        {Order: 466, Name: "vcenter_team_owner", LegacyName: "v_center_team_owner", New: NewVcenterTeamOwnerResource, NewLegacy: NewVcenterTeamOwnerLegacyResource},
    })
}
