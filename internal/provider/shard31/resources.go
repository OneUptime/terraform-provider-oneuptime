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
        {Order: 201, New: NewPublicNoteApprovalStepResource},
        {Order: 352, New: NewWorkspaceNotificationRuleOwningTeamResource},
        {Order: 370, New: NewCloudResourceFeedResource},
        {Order: 374, New: NewOnCallTimeLogResource},
        {Order: 441, New: NewServerlessFunctionUserOwnerResource},
        {Order: 447, New: NewCloudCostGroupResource},
    }, nil)
}
