package shard15

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard15", []OrderedResource{
        {Order: 130, New: NewExceptionSavedViewResource},
        {Order: 195, New: NewIncidentVideoCallResource},
        {Order: 205, New: NewInventoryItemCustomFieldResource},
        {Order: 241, New: NewMonitorFeedResource},
        {Order: 272, New: NewNetworkSiteAssignmentRuleResource},
        {Order: 288, New: NewOnCallPolicyLabelRuleResource},
        {Order: 291, New: NewOnCallPolicyScheduleResource},
        {Order: 311, New: NewPodmanHostOwnerRuleResource},
        {Order: 385, New: NewServerlessFunctionResource},
        {Order: 397, New: NewSloErrorBudgetPolicyTierResource},
        {Order: 407, New: NewSmtpConfigResource},
        {Order: 428, New: NewStatusPageSubscriberResource},
        {Order: 469, New: NewWorkflowLabelRuleResource},
        {Order: 471, New: NewWorkflowTeamOwnerResource},
        {Order: 479, New: NewXcpNgPoolFeedResource},
    }, nil)
}
