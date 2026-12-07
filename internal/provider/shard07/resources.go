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
        {Order: 305, New: NewHolidayCalendarResource},
        {Order: 324, New: NewServiceResource},
        {Order: 326, New: NewServiceUserOwnerResource},
        {Order: 354, New: NewDashboardPlaylistResource},
        {Order: 373, New: NewHostFeedResource},
        {Order: 477, New: NewRumApplicationTeamOwnerResource},
        {Order: 479, New: NewRumApplicationLabelRuleResource},
    }, nil)
}
