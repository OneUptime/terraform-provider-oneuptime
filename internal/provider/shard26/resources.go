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
        {Order: 247, New: NewStatusPageGroupResource},
        {Order: 265, New: NewScheduledMaintenanceFeedResource},
        {Order: 289, New: NewMonitorUserOwnerResource},
        {Order: 292, New: NewStatusPageTeamOwnerResource},
        {Order: 318, New: NewIncomingCallPolicyTeamOwnerResource},
        {Order: 330, New: NewProbeUserOwnerResource},
        {Order: 341, New: NewSourceMapResource},
        {Order: 346, New: NewServiceCustomFieldResource},
        {Order: 353, New: NewDashboardTeamOwnerResource},
        {Order: 365, New: NewDockerHostFeedResource},
        {Order: 436, New: NewXcpNgPoolUserOwnerResource},
    }, nil)
}
