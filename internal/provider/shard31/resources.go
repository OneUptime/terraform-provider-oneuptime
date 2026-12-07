package shard31

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard31", []OrderedResource{
        {Order: 48, New: NewResidencyRuleResource},
        {Order: 77, New: NewLlmCostBudgetResource},
        {Order: 78, New: NewLlmModelPriceResource},
        {Order: 103, New: NewIncomingRequestSecretResource},
        {Order: 110, New: NewIncidentCustomFieldResource},
        {Order: 203, New: NewPublicNoteApprovalStepResource},
        {Order: 356, New: NewWorkspaceNotificationRuleOwningTeamResource},
        {Order: 374, New: NewCloudResourceFeedResource},
        {Order: 378, New: NewOnCallTimeLogResource},
        {Order: 445, New: NewServerlessFunctionUserOwnerResource},
        {Order: 451, New: NewCloudCostGroupResource},
    }, nil)
}
