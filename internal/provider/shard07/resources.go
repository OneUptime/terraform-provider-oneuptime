package shard07

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard07", []OrderedResource{
        {Order: 15, New: NewAlertEpisodeOwnerRuleResource},
        {Order: 77, New: NewDashboardPlaylistResource},
        {Order: 87, New: NewDataCheckResource},
        {Order: 139, New: NewHolidayCalendarResource},
        {Order: 143, New: NewHostFeedResource},
        {Order: 155, New: NewIncidentEpisodeMemberResource},
        {Order: 157, New: NewIncidentEpisodeOnCallRuleOwningTeamResource},
        {Order: 198, New: NewIncomingCallPolicyEscalationRuleResource},
        {Order: 240, New: NewMonitorCustomFieldResource},
        {Order: 328, New: NewRumApplicationLabelRuleResource},
        {Order: 330, New: NewRumApplicationTeamOwnerResource},
        {Order: 390, New: NewServiceResource},
        {Order: 406, New: NewServiceUserOwnerResource},
    }, nil)
}
