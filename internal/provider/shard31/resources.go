package shard31

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard31", []OrderedResource{
        {Order: 53, New: NewCloudCostGroupResource},
        {Order: 61, New: NewCloudResourceFeedResource},
        {Order: 99, New: NewResidencyRuleResource},
        {Order: 150, New: NewIncidentCustomFieldResource},
        {Order: 203, New: NewIncomingRequestSecretResource},
        {Order: 220, New: NewLlmCostBudgetResource},
        {Order: 221, New: NewLlmModelPriceResource},
        {Order: 296, New: NewOnCallTimeLogResource},
        {Order: 325, New: NewPublicNoteApprovalStepResource},
        {Order: 389, New: NewServerlessFunctionUserOwnerResource},
        {Order: 475, New: NewWorkspaceNotificationRuleOwningTeamResource},
    }, nil)
}
