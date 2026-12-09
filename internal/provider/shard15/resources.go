package shard15

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard15", []OrderedResource{
        {Order: 16, New: NewExceptionSavedViewResource},
        {Order: 89, New: NewSmtpConfigResource},
        {Order: 193, New: NewSloErrorBudgetPolicyTierResource},
        {Order: 216, New: NewPodmanHostOwnerRuleResource},
        {Order: 241, New: NewWorkflowLabelRuleResource},
        {Order: 253, New: NewStatusPageSubscriberResource},
        {Order: 268, New: NewWorkflowTeamOwnerResource},
        {Order: 303, New: NewOnCallPolicyScheduleResource},
        {Order: 314, New: NewOnCallPolicyLabelRuleResource},
        {Order: 344, New: NewInventoryItemCustomFieldResource},
        {Order: 359, New: NewIncidentVideoCallResource},
        {Order: 363, New: NewMonitorFeedResource},
        {Order: 369, New: NewXcpNgPoolFeedResource},
        {Order: 407, New: NewNetworkSiteAssignmentRuleResource},
        {Order: 444, New: NewServerlessFunctionResource},
    }, nil)
}
