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
        {Order: 131, New: NewAlertStateResource},
        {Order: 155, New: NewAlertEpisodeOnCallRuleResource},
        {Order: 244, New: NewStatusPageGroupResource},
        {Order: 262, New: NewScheduledMaintenanceFeedResource},
        {Order: 286, New: NewMonitorUserOwnerResource},
        {Order: 289, New: NewStatusPageTeamOwnerResource},
        {Order: 313, New: NewIncomingCallPolicyTeamOwnerResource},
        {Order: 325, New: NewProbeUserOwnerResource},
        {Order: 336, New: NewSourceMapResource},
        {Order: 341, New: NewServiceCustomFieldResource},
        {Order: 348, New: NewDashboardTeamOwnerResource},
        {Order: 360, New: NewDockerHostFeedResource},
        {Order: 431, New: NewXcpNgPoolUserOwnerResource},
    }, nil)
}
