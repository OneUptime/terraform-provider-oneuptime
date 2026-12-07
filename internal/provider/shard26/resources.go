package shard26

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard26", []OrderedResource{
        {Order: 4, New: NewTeamMemberResource},
        {Order: 53, New: NewDataProductResource},
        {Order: 93, New: NewEscalationRuleResource},
        {Order: 133, New: NewAlertStateResource},
        {Order: 157, New: NewAlertEpisodeOnCallRuleResource},
        {Order: 246, New: NewStatusPageGroupResource},
        {Order: 264, New: NewScheduledMaintenanceFeedResource},
        {Order: 288, New: NewMonitorUserOwnerResource},
        {Order: 291, New: NewStatusPageTeamOwnerResource},
        {Order: 317, New: NewIncomingCallPolicyTeamOwnerResource},
        {Order: 329, New: NewProbeUserOwnerResource},
        {Order: 340, New: NewSourceMapResource},
        {Order: 345, New: NewServiceCustomFieldResource},
        {Order: 352, New: NewDashboardTeamOwnerResource},
        {Order: 364, New: NewDockerHostFeedResource},
        {Order: 435, New: NewXcpNgPoolUserOwnerResource},
    }, nil)
}
