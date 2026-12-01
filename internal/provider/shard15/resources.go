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
        {Order: 191, New: NewSloErrorBudgetPolicyTierResource},
        {Order: 213, New: NewPodmanHostOwnerRuleResource},
        {Order: 238, New: NewWorkflowLabelRuleResource},
        {Order: 250, New: NewStatusPageSubscriberResource},
        {Order: 265, New: NewWorkflowTeamOwnerResource},
        {Order: 300, New: NewOnCallPolicyScheduleResource},
        {Order: 309, New: NewOnCallPolicyLabelRuleResource},
        {Order: 339, New: NewInventoryItemCustomFieldResource},
        {Order: 354, New: NewIncidentVideoCallResource},
        {Order: 358, New: NewMonitorFeedResource},
        {Order: 364, New: NewXcpNgPoolFeedResource},
        {Order: 402, New: NewNetworkSiteAssignmentRuleResource},
        {Order: 439, New: NewServerlessFunctionResource},
    }, nil)
}
