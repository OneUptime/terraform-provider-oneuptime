package shard07

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard07", []OrderedResource{
        {Order: 52, New: NewDataCheckResource},
        {Order: 99, New: NewIncomingCallPolicyEscalationRuleResource},
        {Order: 105, New: NewMonitorCustomFieldResource},
        {Order: 159, New: NewAlertEpisodeOwnerRuleResource},
        {Order: 163, New: NewIncidentEpisodeMemberResource},
        {Order: 182, New: NewIncidentEpisodeOnCallRuleOwningTeamResource},
        {Order: 322, New: NewServiceResource},
        {Order: 324, New: NewServiceUserOwnerResource},
        {Order: 352, New: NewDashboardPlaylistResource},
        {Order: 371, New: NewHostFeedResource},
        {Order: 475, New: NewRumApplicationTeamOwnerResource},
        {Order: 477, New: NewRumApplicationLabelRuleResource},
    }, nil)
}
