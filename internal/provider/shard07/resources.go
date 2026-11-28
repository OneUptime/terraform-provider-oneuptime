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
        {Order: 319, New: NewServiceResource},
        {Order: 321, New: NewServiceUserOwnerResource},
        {Order: 348, New: NewDashboardPlaylistResource},
        {Order: 367, New: NewHostFeedResource},
        {Order: 471, New: NewRumApplicationTeamOwnerResource},
        {Order: 473, New: NewRumApplicationLabelRuleResource},
    }, nil)
}
