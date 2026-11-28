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
        {Order: 243, New: NewStatusPageGroupResource},
        {Order: 261, New: NewScheduledMaintenanceFeedResource},
        {Order: 285, New: NewMonitorUserOwnerResource},
        {Order: 288, New: NewStatusPageTeamOwnerResource},
        {Order: 312, New: NewIncomingCallPolicyTeamOwnerResource},
        {Order: 324, New: NewProbeUserOwnerResource},
        {Order: 335, New: NewSourceMapResource},
        {Order: 346, New: NewDashboardTeamOwnerResource},
        {Order: 358, New: NewDockerHostFeedResource},
        {Order: 429, New: NewXcpNgPoolUserOwnerResource},
    }, nil)
}
