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
        {Order: 157, New: NewAlertEpisodeOwnerRuleResource},
        {Order: 161, New: NewIncidentEpisodeMemberResource},
        {Order: 180, New: NewIncidentEpisodeOnCallRuleOwningTeamResource},
        {Order: 320, New: NewServiceResource},
        {Order: 322, New: NewServiceUserOwnerResource},
        {Order: 350, New: NewDashboardPlaylistResource},
        {Order: 369, New: NewHostFeedResource},
        {Order: 473, New: NewRumApplicationTeamOwnerResource},
        {Order: 475, New: NewRumApplicationLabelRuleResource},
    }, nil)
}
