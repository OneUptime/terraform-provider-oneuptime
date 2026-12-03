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
        {Order: 311, New: NewOnCallPolicyLabelRuleResource},
        {Order: 341, New: NewInventoryItemCustomFieldResource},
        {Order: 356, New: NewIncidentVideoCallResource},
        {Order: 360, New: NewMonitorFeedResource},
        {Order: 366, New: NewXcpNgPoolFeedResource},
        {Order: 404, New: NewNetworkSiteAssignmentRuleResource},
        {Order: 441, New: NewServerlessFunctionResource},
    }, nil)
}
