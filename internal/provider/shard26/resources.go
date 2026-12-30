package shard26

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard26", []OrderedResource{
        {Order: 13, New: NewAlertEpisodeOnCallRuleResource},
        {Order: 35, New: NewAlertStateResource},
        {Order: 75, New: NewDashboardTeamOwnerResource},
        {Order: 93, New: NewDataProductResource},
        {Order: 118, New: NewDockerHostFeedResource},
        {Order: 201, New: NewIncomingCallPolicyTeamOwnerResource},
        {Order: 249, New: NewMonitorUserOwnerResource},
        {Order: 282, New: NewEscalationRuleResource},
        {Order: 316, New: NewProbeUserOwnerResource},
        {Order: 347, New: NewScheduledMaintenanceFeedResource},
        {Order: 392, New: NewServiceCustomFieldResource},
        {Order: 414, New: NewStatusPageGroupResource},
        {Order: 422, New: NewStatusPageTeamOwnerResource},
        {Order: 442, New: NewTeamMemberResource},
        {Order: 451, New: NewSourceMapResource},
        {Order: 483, New: NewXcpNgPoolUserOwnerResource},
    }, nil)
}
