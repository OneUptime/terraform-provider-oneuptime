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
        {Order: 237, New: NewWorkflowLabelRuleResource},
        {Order: 249, New: NewStatusPageSubscriberResource},
        {Order: 264, New: NewWorkflowTeamOwnerResource},
        {Order: 299, New: NewOnCallPolicyScheduleResource},
        {Order: 308, New: NewOnCallPolicyLabelRuleResource},
        {Order: 338, New: NewInventoryItemCustomFieldResource},
        {Order: 352, New: NewIncidentVideoCallResource},
        {Order: 356, New: NewMonitorFeedResource},
        {Order: 362, New: NewXcpNgPoolFeedResource},
        {Order: 400, New: NewNetworkSiteAssignmentRuleResource},
        {Order: 437, New: NewServerlessFunctionResource},
    }, nil)
}
