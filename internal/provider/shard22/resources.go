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
        {Order: 236, New: NewWorkflowOwnerRuleResource},
        {Order: 292, New: NewScheduledMaintenanceTemplateUserOwnerResource},
        {Order: 309, New: NewOnCallPolicyOwnerRuleResource},
        {Order: 369, New: NewServiceFeedResource},
        {Order: 383, New: NewOidCollectionTemplateResource},
        {Order: 416, New: NewDockerSwarmClusterUserOwnerResource},
        {Order: 446, New: NewCloudCostLineItemResource},
        {Order: 475, New: NewSavedProductAnalyticsViewResource},
    }, nil)
}
