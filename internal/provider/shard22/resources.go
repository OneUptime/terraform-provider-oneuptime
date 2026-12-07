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
        {Order: 166, New: NewIncidentEpisodeStateTimelineResource},
        {Order: 177, New: NewIncidentPrivacyRuleResource},
        {Order: 181, New: NewIncidentEpisodeOnCallRuleResource},
        {Order: 239, New: NewWorkflowOwnerRuleResource},
        {Order: 295, New: NewScheduledMaintenanceTemplateUserOwnerResource},
        {Order: 314, New: NewOnCallPolicyOwnerRuleResource},
        {Order: 375, New: NewServiceFeedResource},
        {Order: 389, New: NewOidCollectionTemplateResource},
        {Order: 422, New: NewDockerSwarmClusterUserOwnerResource},
        {Order: 452, New: NewCloudCostLineItemResource},
        {Order: 481, New: NewSavedProductAnalyticsViewResource},
    }, nil)
}
