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
        {Order: 312, New: NewOnCallPolicyOwnerRuleResource},
        {Order: 373, New: NewServiceFeedResource},
        {Order: 387, New: NewOidCollectionTemplateResource},
        {Order: 420, New: NewDockerSwarmClusterUserOwnerResource},
        {Order: 450, New: NewCloudCostLineItemResource},
        {Order: 479, New: NewSavedProductAnalyticsViewResource},
    }, nil)
}
