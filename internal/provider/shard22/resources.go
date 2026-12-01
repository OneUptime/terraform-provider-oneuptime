package shard22

import (
    . "github.com/oneuptime/terraform-provider-oneuptime/internal/provider"
)

// The resources this package holds, handed to internal/provider with their
// places among the provider's, and the deprecated aliases among them (its
// shards.go).
func init() {
    RegisterResources("shard22", []OrderedResource{
        {Order: 11, New: NewApiKeyResource},
        {Order: 32, New: NewSecurityCasePriorityResource},
        {Order: 47, New: NewComplianceSettingResource},
        {Order: 107, New: NewIncidentStateResource},
        {Order: 164, New: NewIncidentEpisodeStateTimelineResource},
        {Order: 175, New: NewIncidentPrivacyRuleResource},
        {Order: 179, New: NewIncidentEpisodeOnCallRuleResource},
        {Order: 237, New: NewWorkflowOwnerRuleResource},
        {Order: 293, New: NewScheduledMaintenanceTemplateUserOwnerResource},
        {Order: 310, New: NewOnCallPolicyOwnerRuleResource},
        {Order: 371, New: NewServiceFeedResource},
        {Order: 385, New: NewOidCollectionTemplateResource},
        {Order: 418, New: NewDockerSwarmClusterUserOwnerResource},
        {Order: 448, New: NewCloudCostLineItemResource},
        {Order: 477, New: NewSavedProductAnalyticsViewResource},
    }, nil)
}
