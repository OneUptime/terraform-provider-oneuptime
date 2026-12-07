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
        {Order: 215, New: NewPodmanHostOwnerRuleResource},
        {Order: 240, New: NewWorkflowLabelRuleResource},
        {Order: 252, New: NewStatusPageSubscriberResource},
        {Order: 267, New: NewWorkflowTeamOwnerResource},
        {Order: 302, New: NewOnCallPolicyScheduleResource},
        {Order: 313, New: NewOnCallPolicyLabelRuleResource},
        {Order: 343, New: NewInventoryItemCustomFieldResource},
        {Order: 358, New: NewIncidentVideoCallResource},
        {Order: 362, New: NewMonitorFeedResource},
        {Order: 368, New: NewXcpNgPoolFeedResource},
        {Order: 406, New: NewNetworkSiteAssignmentRuleResource},
        {Order: 443, New: NewServerlessFunctionResource},
    }, nil)
}
